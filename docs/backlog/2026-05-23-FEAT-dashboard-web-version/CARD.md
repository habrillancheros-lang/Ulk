---
title: "ulk dashboard — Version web (serve local vs export statique vs cloud)"
type: feature
status: done
completed: 2026-05-23
priority: high
assigned: izo
created: 2026-05-23
edited: 2026-06-04
parent: "[[2026-05-23-SPEC-ulk-dashboard-companion-v1]]"
description: Évaluation des 3 modes de déploiement web du dashboard et recommandation tranchée — `ulk dashboard --serve` (serveur HTTP local Go) vs export statique amélioré (`--html` avec JS polling) vs page cloud sur ulk.regrets.app.
---

# ulk dashboard — Version web

## Contexte

`ulk dashboard --html` existe déjà (465L, Catppuccin Mocha, zéro CDN, self-contained). C'est un snapshot statique one-shot — utile pour partager, inutile pour monitorer. L'utilisateur veut une vraie version web.

Trois options. Voici l'évaluation.

---

## Évaluation des 3 options

### Option A — `ulk dashboard --serve` (serveur HTTP local Go)

**Principe** : `net/http` embedded dans le binaire `ulk`, écoute sur `localhost:PORT` (défaut 7171). Le frontend est le template HTML existant enrichi de JS polling. fsnotify surveille `~/.claude/` et invalide le snapshot côté serveur.

**Architecture** :

```
ulk dashboard --serve [--port 7171] [--no-open]
  → démarrage net/http server (goroutine)
  → open http://localhost:7171 (macOS: open, Linux: xdg-open)
  → goroutine fsnotify sur ~/.claude/ → invalide cache snapshot
  → GET /api/snapshot → JSON (identique au Snapshot struct existant)
  → GET /api/stream (SSE) → push d'un event "updated" quand snapshot invalide
  → GET / → page HTML statique (le template existant enrichi)
  → le JS de la page: EventSource("/api/stream") → fetch /api/snapshot → re-render
```

**Ce que ça coûte en Go** : ~150 lignes. `net/http` est stdlib. `fsnotify` est déjà une dépendance commune dans les toolchains Go. Le Snapshot struct et la logique de collecte (`collectSnapshot()`) sont réutilisés tels quels depuis `html.go`.

**Avantages** :
- Refresh automatique réel (SSE push, pas de polling)
- Fonctionne offline (zéro dépendance réseau pour le rendu)
- Actions depuis le web potentiellement possibles (endpoints POST) avec garde-fous
- Un seul binaire — pas de build frontend séparé
- Authentification triviale : server bind sur `127.0.0.1` uniquement, inaccessible depuis l'extérieur

**Inconvénients** :
- Port qui traine si on oublie de killer le process (mitigé : `q` ou `Ctrl+C` dans le terminal qui a lancé `--serve`)
- FSnotify = dépendance supplémentaire (petite)

---

### Option B — Export statique amélioré (`--html` avec JS polling)

**Principe** : garder `--html` tel quel mais injecter un bloc `<script>` qui appelle `fetch("http://localhost:PORT/api/snapshot")` toutes les 30s. Le fichier reste self-contained pour le partage, mais "s'anime" si un serveur local tourne.

**Verdict : à rejeter**. Hybride incohérent. Le fichier est soit partageable (static, self-contained, sans serveur), soit live (avec serveur) — mais pas les deux en même temps proprement. Quand on partage le fichier à quelqu'un, le fetch vers `localhost` va silencieusement échouer. Et si on veut le live, autant faire l'Option A proprement. L'Option B est la dette de conception déguisée en pragmatisme.

**`--html` conservé tel quel** pour le cas d'usage partage/snapshot. Évolution uniquement : inclure l'onglet Agents et le statut des mises à jour dans le rendu. Pas de JS dynamique ajouté.

---

### Option C — Page Astro/Next sur ulk.regrets.app

**Principe** : un endpoint `/dashboard` sur le site déjà déployé (Astro + Vercel), qui call une API (webhook ? SSE via Cloudflare Workers ?) vers la machine locale de l'utilisateur.

**Verdict : à rejeter pour v1.0**. Problème fondamental : le site public ne peut pas appeler `~/.claude/` sur la machine locale de l'utilisateur. Il faudrait un agent de tunneling (ngrok, Cloudflare Tunnel, ou un daemon local qui pushe vers une DB cloud) — infrastructure disproportionnée pour afficher l'état d'une installation locale. Coût de maintenance, surface d'attaque, complexité. C'est de la technique pour résoudre un problème qui n'existe pas : les utilisateurs ulk sont des devs avec un terminal, pas des managers qui veulent un dashboard cloud.

**Exception** : si ulk évolue vers un usage multi-machines (sync cloud des configs), revisiter en v2. Pas maintenant.

---

## Recommandation : Option A, `ulk dashboard --serve`

**Décision tranchée** : implémenter `ulk dashboard --serve` en Option A. Pas d'Option B (incohérence), pas d'Option C (surengineering).

---

## Spec détaillée — `ulk dashboard --serve`

### Commande

```bash
ulk dashboard --serve [--port 7171] [--no-open]
```

- `--port` : défaut 7171 (mnémonique : 7 onglets prévus à terme, 171 = "ulk" en leet approximatif)
- `--no-open` : ne pas ouvrir le navigateur (utile en SSH, en CI, ou si l'utilisateur veut ouvrir manuellement)

### Endpoints

| Endpoint | Méthode | Contenu |
|----------|---------|---------|
| `GET /` | — | Page HTML (template existant enrichi + JS EventSource) |
| `GET /api/snapshot` | — | JSON `Snapshot` struct complet |
| `GET /api/stream` | SSE | Event `data: updated\n\n` quand snapshot invalide |
| `POST /api/action` | JSON | Actions (toggle, install, delete) — voir section Actions |

### Refresh automatique

```
Server side:
  fsnotify.Watch(~/.claude/skills/, ~/.claude/mcp.json)
  → onChange: invalide le snapshot cache + broadcast SSE "updated"

Client side (JS injecté dans le template HTML):
  const es = new EventSource('/api/stream')
  es.onmessage = () => fetch('/api/snapshot').then(r => r.json()).then(renderSnapshot)
```

Fallback si SSE non supporté (edge case) : polling `fetch('/api/snapshot')` toutes les 30s.

### Template HTML enrichi

Le template existant dans `html.go` est **réutilisé et étendu** — pas réécrit. Différences vs le mode `--html` statique :

| Élément | Mode `--html` statique | Mode `--serve` live |
|---------|----------------------|---------------------|
| Données | Snapshot au moment du run | Refresh automatique via SSE |
| Onglet Agents | À ajouter (P1) | Idem |
| Update badges | Depuis cache JSON | Idem (pas de polling réseau côté JS) |
| Actions | Aucune | Boutons → POST /api/action |
| Pied de page | "Generated by ulk dashboard --html" | "Live · ulk dashboard --serve · localhost:7171" |

---

## UX web vs TUI — Ce qui change

### Ce qui est mieux en web

| Aspect | TUI | Web |
|--------|-----|-----|
| Copier une commande | Sélection manuelle dans le terminal | Bouton "copy" en 1 clic |
| Liens externes (docs, GitHub releases) | Non cliquables | `<a href>` natif |
| Filtrage/recherche | `/` + saisie | `<input>` natif avec placeholder + highlight |
| Partage de l'état | `--html` (snapshot) | URL localhost (session) |
| Lisibilité listes longues | Scroll TUI (↑↓) | Scroll natif navigateur + sticky headers |
| Actions (install, delete) | Confirm dialog TUI | Bouton + modal confirm HTML |
| Accessibilité | Zéro (terminal pur) | ARIA, focus management, screen readers |

### Ce qui est mieux (ou équivalent) en TUI

| Aspect | TUI | Web |
|--------|-----|-----|
| Vitesse de navigation | Immédiate (clavier) | Souris obligatoire pour les actions |
| Latence de démarrage | ~200ms | ~500ms (ouverture navigateur) |
| Intégration session | Déjà dans le terminal | Changement de contexte (navigateur) |
| Cross-platform sans navigateur | Oui | Nécessite un navigateur installé |
| SSH / headless | Natif | `--no-open` requis, navigateur sur la machine client |

**Conclusion UX** : le TUI reste le mode primaire pour les actions rapides et la navigation clavier. Le web est le mode secondaire pour la consultation enrichie, le copier-coller, et les contexts sans TTY propre (SSH distant affiché sur machine locale).

---

## Actions depuis le web — Périmètre et garde-fous

**Principe** : oui aux actions, avec une restriction stricte sur la surface d'attaque.

**Pourquoi autoriser les actions** : si le web est en lecture seule, l'utilisateur devra switcher au terminal pour agir — la friction qu'on essaie d'éliminer. Les actions depuis le web doivent être à parité avec le TUI.

**Garde-fous non négociables** :

1. **Server bind sur `127.0.0.1` uniquement** — jamais `0.0.0.0`. Inaccessible depuis le réseau local, encore moins depuis internet.
2. **Pas d'authentification requise** — le bind sur loopback est la sécurité. Ajouter un token session si et seulement si des signalements de sécurité émergent.
3. **Actions limitées à la whitelist** : toggle module (install.sh --with-X), delete skill (os.RemoveAll), install CLI (commandes connues depuis cli-registry.json). **Pas d'exécution de commande arbitraire.**
4. **Confirmation côté serveur** : le endpoint `POST /api/action` valide le champ `action` contre une enum. Toute action non listée → 400.
5. **Timeout** : chaque action a un timeout de 120s. Au-delà, le process est killé et une erreur est retournée.

**Endpoint `/api/action`** :

```json
// Request
{
  "type": "toggle_module",   // enum: toggle_module | install_cli | delete_skill | update_ulk
  "target": "caveman-output" // slug, cmd, ou module name
}

// Response stream (text/event-stream) ou JSON selon le type
{
  "status": "running" | "done" | "error",
  "log": "Installing caveman-output...\n✓ Done"
}
```

Actions longues (toggle_module, install_cli, update_ulk) → SSE stream des logs. Actions courtes (delete_skill) → JSON simple.

---

## Relation avec `--html` existant

**`--html` n'est pas remplacé — il reste**. Deux cas d'usage distincts :

| Mode | Usage | Quand utiliser |
|------|-------|----------------|
| `--html` | Snapshot one-shot, partageable, self-contained | Envoyer l'état à quelqu'un, archiver, CI report |
| `--serve` | Dashboard live, interactif, local | Monitorer pendant une session de travail |

Évolution de `--html` (indépendante de `--serve`) : ajouter l'onglet Agents et les badges update. Le template HTML est partagé entre les deux modes — une seule source de vérité dans `html.go`.

---

## Priorisation

**P1** — après les actions interactives TUI (P0).

Justification : le TUI interactif (toggle, install, delete) est la fondation. `--serve` réutilise exactement ces mécanismes (`/api/action` appelle la même logique que les touches TUI). Implémenter `--serve` avant les actions TUI reviendrait à construire l'interface avant la logique. En revanche, P1 et non P2 car le web apporte une vraie valeur différenciée (liens cliquables, copier-coller, accessibilité) que le TUI ne peut pas offrir.

**Séquence recommandée** :
1. P0 — Actions interactives TUI ([[2026-05-23-FEAT-dashboard-interactive-actions]])
2. P0 — Détection mises à jour ([[2026-05-23-FEAT-dashboard-update-detection]])
3. **P1 — `ulk dashboard --serve` (cette carte)**
4. P1 — Filtrage/recherche ([[2026-05-23-FEAT-dashboard-filtering-search]])

---

## Critères de done

- [ ] `ulk dashboard --serve [--port 7171] [--no-open]` démarre un serveur HTTP sur `127.0.0.1`
- [ ] `GET /` sert le template HTML existant enrichi (SSE JS injecté)
- [ ] `GET /api/snapshot` retourne le JSON Snapshot complet
- [ ] `GET /api/stream` (SSE) push un event "updated" quand `~/.claude/skills/` ou `mcp.json` change
- [ ] Le navigateur se refresh automatiquement sans reload manuel
- [ ] `POST /api/action` implémente la whitelist (toggle_module, install_cli, delete_skill, update_ulk)
- [ ] Server bind sur `127.0.0.1` uniquement (test: `curl http://0.0.0.0:7171` doit échouer)
- [ ] Bouton "copy" sur les commandes d'invocation (onglet Agents, Modules)
- [ ] Liens GitHub cliquables sur les CLIs (vers la page release)
- [ ] Filtrage `<input>` natif dans les onglets CLIs, Skills, Agents
- [ ] Actions depuis le web : modal confirm HTML avant toute action irréversible
- [ ] `--html` conservé, non modifié dans son comportement — template HTML partagé
- [ ] `--no-open` fonctionne (pas d'appel `open`/`xdg-open`)
- [ ] Message dans le terminal : `ulk dashboard · http://localhost:7171 · Ctrl+C to stop`
- [ ] Tests : server start/stop, endpoint /api/snapshot retourne JSON valide, action whitelist rejet d'un type inconnu

## Changelog

- 2026-05-23 · mathieu (61) · création — évaluation des 3 options + recommandation tranchée Option A
