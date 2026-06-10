---
title: "ulk dashboard — Spec produit complète v1.0 (app compagnon)"
type: spec
status: done
priority: critical
assigned: izo
created: 2026-05-23
edited: 2026-06-04
description: Spec produit v1.0 de l'app compagnon ulk dashboard — TUI interactif Go cross-platform (macOS/Linux/Windows) avec détection de mises à jour, actions interactives (toggle modules, install CLIs, supprimer skills) et statut enrichi.
---

# ulk dashboard — Spec produit v1.0 (app compagnon)

> Mathieu (61) — Senior Product Strategist · 2026-05-23
>
> "Un dashboard de gestionnaire de packages, c'est comme une planche de contact : tu vois tout d'un coup d'oeil, tu sélectionnes ce qui t'intéresse, et tu agis sans quitter la table lumineuse."

---

## 1. Vision produit

**Problème résolu** : ulk s'installe et se maintient en CLI. Puissant, mais opaque : l'état réel du système (ce qui est installé, ce qui est à jour, ce qui est cassé) nécessite plusieurs commandes manuelles. Les mises à jour passent inaperçues. Les actions répétitives (toggle un module, installer une CLI manquante) exigent de mémoriser des flags.

**Vision v1.0** : `ulk dashboard` devient la **surface de contrôle principale** de l'installation ulk — un outil qui montre tout l'état en un coup d'oeil, alerte sur les dérives, et permet d'agir sans quitter le terminal.

**Ce que ce n'est PAS** : un remplaçant du CLI (`ulk install`, `ulk doctor`, etc.) — c'est une **couche de présentation et d'action** sur ces commandes. La logique reste dans le CLI Go.

---

## 2. Périmètre v1.0

### 2.1 Ce qui existe déjà (lecture seule, v0 — base à préserver)

| Onglet | Données | Source |
|--------|---------|--------|
| Overview | Agents / Skills / Commands / Version · Doctor health | `ulk status --json` · `ulk doctor --json` |
| Modules | Activés / désactivés · commande `--with-X` | `ulk status --json` `.modules` |
| CLIs | Required / recommended / optional · version · installé ? | PATH probe |
| MCPs | Nom · transport | `~/.claude/mcp.json` |
| Skills | Liste dossiers | `~/.claude/skills/` |

Navigation clavier : tab/←→/1-5 · ↑↓/jk · r refresh · q quit · export HTML `--html`

### 2.2 Nouvelles fonctionnalités v1.0

| Feature | Priorité | Sous-carte |
|---------|----------|-----------|
| Détection mises à jour (ulk + CLIs + skills) | P0 | [[2026-05-23-FEAT-dashboard-update-detection]] |
| Actions interactives (toggle modules, install CLI, supprimer skill) | P0 | [[2026-05-23-FEAT-dashboard-interactive-actions]] |
| Onglet Agents (liste, filtrage, copie commande) | P1 | inclus dans cette carte |
| Filtrage / recherche dans les onglets | P1 | [[2026-05-23-FEAT-dashboard-filtering-search]] |
| Notifications terminal + statusbar ulk | P2 | [[2026-05-23-FEAT-dashboard-notifications-statusbar]] |

---

## 3. Architecture technique recommandée

### 3.1 Pattern général pour les actions

Bubble Tea supporte l'exécution de processus externes via `tea.ExecProcess`. Pattern recommandé pour toutes les actions interactives :

```
Action demandée (touche)
  → Dialog de confirmation (modal overlay Bubble Tea)
    → Confirmation (y/Enter)
      → tea.ExecProcess(cmd, func(err) tea.Msg)  ← prend le contrôle du terminal
        → Logs streaming en temps réel (stdout/stderr)
          → ActionResultMsg{ok, details}
            → Refresh snapshot automatique
```

**Pourquoi `tea.ExecProcess` plutôt que `exec.Command` + pipe** :

- `tea.ExecProcess` cède temporairement le contrôle du terminal au processus fils — stdout/stderr s'affichent nativement (couleurs, progress bars du CLI ulk)
- Pas de buffering à implémenter, pas de widget de log à maintenir
- Au retour, Bubble Tea reprend la main et on peut afficher un résumé

> **Alternative pour les actions courtes** (< 2s, pas de logs utiles) : `exec.Command` classique dans une `tea.Cmd` goroutine, avec spinner Bubble Tea pendant l'exécution.

### 3.2 Confirmation dialogs

Pattern overlay (pas de screen dédié) :

```go
type confirmDialog struct {
    message  string
    action   string          // label du bouton confirm ("Install", "Delete", "Toggle on")
    onConfirm tea.Cmd
    onCancel  tea.Cmd
}
```

Rendu : overlay centré avec border `lipgloss.RoundedBorder()`, touche `y`/`Enter` = confirm, `n`/`Esc` = cancel, afficher la commande CLI qui sera exécutée (transparence).

### 3.3 Data model enrichi

```go
// Ajouter au Snapshot existant
type updateStatus struct {
    HasUpdate    bool
    CurrentVer   string
    LatestVer    string
    CheckedAt    time.Time
    CheckError   string
}

type Snapshot struct {
    // ... existant ...
    UlkUpdate    *updateStatus        // ulk self-update
    CLIUpdates   map[string]updateStatus  // par cmd
    SkillUpdates map[string]updateStatus  // par slug
}
```

### 3.4 Onglet Agents (nouveau)

Source : `framework/agents/registry.json` (déjà généré par `generate-registry.cjs`).
Lecture : `json.Unmarshal` du fichier registry.json au moment du snapshot.

```go
type agentEntry struct {
    Name        string
    Number      string
    Description string
    Invocation  string
    Phase       string
    Model       string
    Category    string  // dossier parent (orchestrators, session, audit, etc.)
}
```

Affichage : liste filtrée par catégorie (segmented selector) · copier la commande d'invocation sur `c` · afficher description complète sur `Enter`.

### 3.5 Refresh automatique

Interval configurable (défaut : 30s) via variable d'env `ULK_DASHBOARD_REFRESH`. Implémentation : `tea.Every(interval, func(t time.Time) tea.Msg)`.

---

## 4. Onglet Agents (spec détaillée)

### Données

Lire `<ulk-repo>/framework/agents/registry.json`. Chemin résolu depuis la variable d'env `ULK_REPO` (si définie) ou par détection heuristique (`~/.ulk/repo`, `$(which ulk)/../..`).

Fallback gracieux si registry.json introuvable : afficher message + hint `node framework/cheatheet/generate-registry.cjs`.

### Navigation

- `↑↓/jk` : scroll liste
- `Enter` : expand/collapse description complète
- `c` : copy invocation command au presse-papier (`pbcopy` macOS, `xclip`/`xsel` Linux, `clip` Windows)
- `f` : focus filtre (voir [[2026-05-23-FEAT-dashboard-filtering-search]])

### Affichage par ligne

```
  ✓  25:bruce        orchestrators   opus   /ulk:bruce or "bruce"
  ✓  01:shuri        docs            sonnet /ulk:shuri
  ✓  45:sargeras     audit           opus   /ulk:sargeras
```

Colonnes : numéro:nom · catégorie · modèle · invocation

---

## 5. Roadmap priorisée

### P0 — Foundation (sprint 1, ~3-5j)

1. **Détection mises à jour ulk** : `git fetch` + compare tags → badge "Update available" dans Overview. Bloquant pour toute la feature "companion utile".
2. **Actions interactives — modules toggle** : `install.sh --with-X` / `ulk clean --module X` depuis l'onglet Modules. Feature la plus demandée, la plus visible.
3. **Actions interactives — install CLI manquante** : bouton sur les CLIs `✗` dans l'onglet CLIs. Quick win à fort impact.

### P1 — Valeur ajoutée (sprint 2, ~2-3j)

4. **Onglet Agents** : liste registry.json avec copy invocation. Zero infra supplémentaire.
5. **Supprimer skill** : `rm -rf ~/.claude/skills/<slug>` avec confirmation. Complémentaire au toggle modules.
6. **Filtrage / recherche** : `/` pour filter dans chaque onglet. UX essentielle quand la liste grossit (93 agents, 15 CLIs, 20+ skills).
7. **Détection mises à jour CLIs** : compare version installed vs latest GitHub release. P1 car nécessite des appels réseau (latence).

### P2 — Polish & extras (sprint 3, ~2j)

8. **Détection mises à jour skills** : `git fetch` par skill externe depuis `skills-sources.json`. Moins critique (skills moins fréquemment mises à jour).
9. **Notifications terminal** : alertes visuelles dans le statusbar ulk (`--with-statusline`) quand des mises à jour sont disponibles.
10. **Refresh auto (30s)** : `tea.Every` pour garder le snapshot frais en session longue.
11. **Export HTML enrichi** : inclure les nouvelles données (agents, update status) dans le rapport HTML.

---

## 6. Quick wins vs features à risque

### Quick wins (< 1 jour chacun)

| Feature | Effort | Raison |
|---------|--------|--------|
| Install CLI manquante via `brew/npm/pip/go install` | XS | Commandes triviales, `tea.ExecProcess` direct |
| Supprimer skill | XS | `os.RemoveAll` + refresh — pas de CLI externe |
| Onglet Agents (lecture seule) | S | JSON file read, pas d'appel réseau |
| Copier commande invocation (onglet Agents) | XS | `exec.Command("pbcopy")` — 5 lignes |
| Refresh auto | XS | `tea.Every` — 3 lignes |

### Features à risque

| Feature | Risque | Mitigation |
|---------|--------|------------|
| Détection mises à jour CLIs | Appels réseau vers GitHub API → rate limit (60 req/h unauthenticated) | Cache résultat dans `~/.ulk-reports/update-cache.json` (TTL 1h). Pas d'auth requise pour la plupart. |
| Toggle module ON (install) | `install.sh` peut prendre 30-120s selon modules | Feedback progress via `tea.ExecProcess` stdout ; spinner + message "Installing…" |
| Toggle module OFF (uninstall) | `ulk clean --module X` — commande à implémenter si inexistante | Vérifier si `ulk clean` supporte le flag `--module`. Sinon : `rm` ciblé des fichiers connus. |
| Détection chemin repo ulk | `ULK_REPO` non définie → heuristique fragile | Documenter `ULK_REPO` dans le help. Fallback : skip onglet Agents + message explicite. |
| Mise à jour ulk (git pull) | Requiert que le repo soit cloné localement (pas d'install via curl pipe) | Détecter si git repo + `git pull` ; sinon afficher instruction manuelle. |

---

## 7. Risques produit

| Risque | Probabilité | Impact | Mitigation |
|--------|-------------|--------|------------|
| Actions destructives sans confirmation | Faible | Élevé | Toute action irréversible (rm, toggle off) **obligatoirement** précédée d'un confirm dialog avec description de ce qui sera fait |
| Dérive entre dashboard et CLI (nouveaux flags non détectés) | Moyen | Moyen | Lire `framework/skills-sources.json` + `cli-registry.json` dynamiquement, pas de hardcode dans le TUI |
| Latence sur update checks (réseau) | Moyen | Faible | Cache TTL 1h + async (pas bloquant au démarrage) + opt-out via flag `--no-update-check` |
| Incompatibilité Windows (pbcopy, brew) | Faible | Faible | Guard OS (`runtime.GOOS`) sur toutes les commandes platform-specific |
| Overflow scroll sur listes longues (93 agents) | Certain | Faible | Filtrage obligatoire sur onglet Agents ; virtualisation simple (slice viewport) |

---

## 8. Critères de done (v1.0)

- [x] Détection mises à jour ulk (badge dans Overview si update dispo)
- [x] Toggle module ON : lance `ulk module toggle <key> on` via ExecProcess, affiche logs
- [x] Toggle module OFF : `ulk module toggle <key> off` → Uninstall() + state.json avec confirmation
- [x] Install CLI manquante : 1 touche depuis onglet CLIs, logs streaming
- [x] Supprimer skill : confirmation dialog + `rm -rf ~/.claude/skills/<slug>` + refresh
- [x] Onglet Agents : liste depuis registry.json, copie invocation
- [x] Filtrage texte (`/`) dans onglets CLIs, Skills, Agents
- [x] Refresh auto 30s (configurable `ULK_DASHBOARD_REFRESH`)
- [x] Export HTML `--html` inclut onglet Agents + update status
- [x] Aucune action destructive sans confirmation dialog explicite
- [x] Tests unitaires sur les nouvelles commandes (toggle, update check)
- [x] Help mis à jour (`ulk dashboard --help`)

---

## 9. Sous-cartes liées

- [[2026-05-23-FEAT-dashboard-update-detection]] — détection mises à jour ulk + CLIs + skills
- [[2026-05-23-FEAT-dashboard-interactive-actions]] — actions toggle/install/delete
- [[2026-05-23-FEAT-dashboard-filtering-search]] — recherche et filtrage
- [[2026-05-23-FEAT-dashboard-notifications-statusbar]] — notifications terminal

## 10. Liens

- Code existant : `framework/cli/tui/dashboard/model.go` · `html.go` · `cmd/dashboard.go`
- Registry agents : `framework/agents/registry.json`
- Registry CLIs : `framework/tools/cli-registry.json`
- Skills sources : `framework/skills-sources.json`
- Carte TUI v0 (done) : [[2026-05-23-FEATURE-ULK-DASHBOARD-TUI]]
- Carte HTML export : [[2026-05-23-FEATURE-ULK-DASHBOARD-HTML]]
- Carte pivot (suppression SwiftUI) : [[2026-05-06-FEATURE-MACOS-COMPANION-APP]]

## Changelog

- 2026-05-23 · mathieu (61) · création spec produit complète v1.0
- 2026-06-04 · impl · toggle module ON/OFF : cmd/module.go + dashboard cursor + confirm + 2 tests
