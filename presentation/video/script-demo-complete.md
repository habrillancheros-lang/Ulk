---
titre: "Script vidéo — démo complète d'ulk"
type: video-script
date: 2026-04-25
auteur: math.drouet
duree_cible: 18-22 min
format: tutorial / live coding
livrables:
  - video MP4 1080p
  - chapitres YouTube
  - thumbnail
sources:
  - /Users/izo/Dev/Docs/Ulk/CLAUDE.md
  - /Users/izo/Dev/Docs/Ulk/framework/agents/registry.json
---

# Script vidéo — démo complète d'ulk

## Brief

Démontrer ulk de bout en bout sur un projet réel : **« une app web qui transforme un screenshot en composant React »** (volontairement simple pour rester sous 20 min). On couvre les 3 use cases en un seul fil narratif :

1. **From scratch → prod** (scènes 2-7).
2. **Audit projet existant** (scènes 8-9, on audite ce qu'on vient de produire).
3. **Workflow quotidien** (scène 10, on simule J+1).

## Cible

Tous : dev avancés, débutants Claude, tech leads. Le rythme accélère sur les briques évidentes et ralentit sur les agents.

## Matériel à préparer

- Terminal full screen, police 18+.
- Repo vide `~/projets/snap2react/`.
- Compte GitHub, compte Vercel, compte Neon (free tier).
- Claude Code installé + ulk déjà clone (mais pas encore installé pour montrer `./install.sh`).
- OBS configuré : caméra coin bas-droit (optionnel), capture terminal + Claude.

## Chapitres (à publier en description YouTube)

| Timecode | Chapitre |
|---|---|
| 00:00 | Intro — le problème |
| 01:30 | Installer ulk |
| 02:30 | Bruce : point d'entrée |
| 04:00 | Tony : stack + archi |
| 06:30 | Shuri : spec + todo |
| 08:30 | Implémentation guidée |
| 12:00 | 2b3 : checkpoint propre |
| 13:00 | Sargeras : audit avant prod |
| 15:00 | Killbill : kill les coûts dormants |
| 16:30 | Xavier + déploiement |
| 18:00 | J+1 : routine quotidienne |
| 20:00 | Récap + suite |

---

## Scène 1 — Intro (00:00 → 01:30)

**Caméra** : visage cadré, plan poitrine.

**Voix off** :

> « Claude Code, c'est puissant. Mais sur un projet réel, on répète les mêmes prompts : diagnostique le repo, écris-moi une spec, audite la sécu, fais un commit propre. ulk industrialise ça. 80 agents, un par tâche, tous en markdown, zéro dépendance. Démonstration sur un projet from scratch, en 20 minutes. »

**Capture d'écran** : `framework/agents/registry.json` ouvert, scrollable. Surligner `count: 80`.

**Texte à l'écran** : `ulk · 80 agents · démo from-scratch en 20 min`.

---

## Scène 2 — Installer ulk (01:30 → 02:30)

**Terminal** :

```bash
cd ~/projets/ulk
./install.sh --check
./install.sh
```

**Voix off** :

> « `--check` vérifie ce qui est déjà en place. L'installation copie les agents dans `~/.claude/agents/`, les commandes dans `~/.claude/commands/`, et les skills tierces dans `~/.claude/skills/`. Aucune compilation lourde. »

**Capture** : la sortie de `./install.sh` jusqu'à `✓ ulk installé`.

**Insert texte** : `~/.claude/agents/ — 80 fichiers .md`.

---

## Scène 3 — Bruce, point d'entrée (02:30 → 04:00)

**Terminal Claude** :

```
cd ~/projets/snap2react
claude
```

**Dans Claude** :

```
/ulk:bruce
```

**Voix off** :

> « Bruce est l'agent à appeler en premier quand on ne sait pas qui appeler. Il commence par un diagnostic — il invoque Godspeed — puis route vers les bons agents. »

**Capture** : Bruce détecte un repo vide, propose : « projet from scratch détecté, je passe la main à Tony pour cadrer la stack ».

**Insert texte** : `Bruce (25) → Godspeed (00) → Tony (50)`.

---

## Scène 4 — Tony : stack + archi (04:00 → 06:30)

**Voix off** :

> « Tony, c'est l'engineer-in-chief. Il pose un questionnaire court, propose une stack, une archi, un timing. »

**Capture** : Tony pose les questions :

- Brief en 1-2 phrases.
- Type : web / mobile / API / CLI.
- Volume utilisateurs prévu.
- Contraintes (budget, deadline).

**Réponse à l'écran** :

> « App web qui transforme un screenshot d'UI en composant React. Solo dev. Vercel free tier. Deadline : démo dans 1 semaine. »

**Capture** : Tony propose :

```
Stack : Next.js 14 App Router + Tailwind + shadcn/ui
LLM   : claude-sonnet via API Anthropic
Storage : pas de DB pour la v0 (in-memory)
Deploy : Vercel
Auth  : aucune (v0 publique)
Timing : 5 phases × 1 jour
Handoff : Shuri (01)
```

---

## Scène 5 — Shuri : spec + todo (06:30 → 08:30)

**Voix off** :

> « Shuri reprend la sortie de Tony et produit la doc : `docs/spec.md`, `docs/todo.md` au format Monoboard Kanban, et synchronise `CLAUDE.md` et `README.md`. »

**Capture split** :

- Gauche : Claude qui exécute Shuri.
- Droite : VS Code qui ouvre `docs/spec.md` puis `docs/todo.md` à mesure qu'ils se créent.

**Insert texte** : `spec.md (frontmatter + sections) · todo.md (Backlog · Now · Doing · Done)`.

**Voix off** (suite) :

> « À ce stade, j'ai un scope écrit, un kanban, un README et un CLAUDE.md à jour. Je n'ai pas encore écrit une ligne de code. »

---

## Scène 6 — Implémentation guidée (08:30 → 12:00)

**Voix off** :

> « Pour ne pas faire toute l'implémentation à l'écran, je délègue à project-decomposer qui produit un fichier markdown avec tous les prompts à exécuter dans l'ordre. »

**Capture** :

```
/ulk:project-decomposer
```

→ Génère `docs/prompts.md` avec 8 prompts auto-suffisants.

**Voix off** :

> « Chaque prompt fonctionne même sans contexte préalable. C'est une assurance contre la dérive de contexte : si je `/clear` au milieu, le prochain prompt fonctionne quand même. »

**Capture timelapse** : exécution accélérée des 8 prompts (×4). On voit le code apparaître : layout, page d'upload, appel API Claude, rendu du composant React généré.

**Insert texte** : `8 prompts · 1 fichier .md · auto-suffisants`.

---

## Scène 7 — 2b3 : checkpoint propre (12:00 → 13:00)

**Voix off** :

> « En fin de phase, 2b3. Il vérifie l'état git, met à jour le todo, capture la mémoire, propose un message de commit — qu'il peut déléguer à un LLM local gratuit, apfel ou ollama, pour zéro token Claude. »

**Capture** :

```
/ulk:2b3
```

Sortie :

```
✓ git status propre
✓ docs/todo.md mis à jour (Doing → Done : 8 items)
✓ MEMORY.md capturé → docs/_memory/
✓ Message de commit suggéré (apfel local) :
  "feat(v0): screenshot → composant React via Claude API"
[Commit ? Y/n]
```

---

## Scène 8 — Sargeras : audit avant prod (13:00 → 15:00)

**Voix off** :

> « Avant de pousser en prod, audit complet. Sargeras, 10 axes, sécurité d'abord. »

**Capture** :

```
/ulk:sargeras
```

Sortie tronquée :

```
Sécurité       : 88/100  ⚠️  clé API Anthropic en .env (OK), pas de rate-limit
Performance    : 82/100
Architecture   : 90/100
Tests          : 45/100  ❌ aucun test
Doc            : 95/100
Code quality   : 78/100
CI/CD          : 0/100   ❌ aucun workflow GitHub Actions
A11y           : 70/100  ⚠️  contraste sur le bouton upload
Coûts cloud    : voir Killbill 56
Conformité     : voir ED-209 52
```

**Voix off** :

> « Tests à 45, CI à 0 — pour une démo c'est acceptable. Je note dans le todo et je passe à Killbill. »

---

## Scène 9 — Killbill : kill les coûts dormants (15:00 → 16:30)

**Voix off** :

> « Killbill audite Vercel, GitHub, Neon. Mode dry-run par défaut. Sur ce nouveau projet, on n'a rien à killer, mais sur mes autres projets… »

**Capture** :

```
/ulk:killbill
```

Sortie (volontairement sur le compte global) :

```
Vercel  : 3 projets dormants → $42/mois économisables
GitHub  : 2 actions runners auto-renouvelés → $18/mois
Neon    : 1 db dev jamais accédée depuis 90 jours → $25/mois
TOTAL   : $85/mois économisables
[DRY RUN — relancer avec --execute pour appliquer]
```

**Voix off** :

> « 85 dollars par mois identifiés en 30 secondes. C'est le genre d'audit qu'on devrait lancer en routine cloud chaque mois — agent Routine 53. »

---

## Scène 10 — Xavier + déploiement (16:30 → 18:00)

**Voix off** :

> « Avant un deploy en prod, Xavier vérifie que je suis sur le bon compte. »

**Capture** :

```
/ulk:xavier
```

Sortie :

```
Repo       : snap2react (origin: github.com/izo/snap2react) ✓
GitHub     : izo (compte attendu) ✓
Vercel     : math-drouet (compte personnel) ⚠️  vérifie
npm        : non utilisé ✓
Machine    : MacBook Pro M3 ✓
Restrictions : aucune
```

**Voix off** :

> « Vercel sur compte perso, c'est intentionnel pour une démo. Xavier marque ⚠️ pour qu'on confirme. Je déploie. »

**Terminal** :

```bash
vercel --prod
```

**Capture** : URL Vercel s'ouvre dans le navigateur, démo qui marche.

---

## Scène 11 — J+1 : routine quotidienne (18:00 → 20:00)

**Voix off** :

> « Lendemain. Je reprends. Routine matinale : Xavier, surface mémoire Lovecraft, Godspeed pulse. »

**Capture** (séquence rapide) :

```
/ulk:xavier
/ulk:lovecraft memory surface
/ulk:godspeed
```

**Voix off** :

> « Lovecraft me ressort les décisions d'hier en read-only — je n'ai pas à les relire dans `CLAUDE.md`. Godspeed me dit où j'en suis dans le todo. En 30 secondes, je suis dans le contexte. »

---

## Scène 12 — Récap + suite (20:00 → 22:00)

**Caméra** : visage.

**Voix off** :

> « En 20 minutes : projet cadré par Tony, doc générée par Shuri, code écrit avec project-decomposer + Claude Code, audité par Sargeras, contrôlé en coût par Killbill, vérifié en contexte par Xavier, déployé en prod. Et la routine quotidienne tient en 3 commandes. »

**Insert récap visuel** :

```
Bruce      → orchestrateur principal
Godspeed   → diagnostic
Tony       → stack + archi
Shuri      → doc
2b3        → checkpoint
Sargeras   → audit
Killbill   → coûts
Xavier     → contexte
Lovecraft  → mémoire
Robocop    → erreurs (non utilisé ici)
```

**Voix off (fin)** :

> « Le repo est sur izo.github.io/ulk. Les billets de blog détaillent chaque agent. Lien en description. À bientôt. »

---

## Annexes

### Captures à préparer en avance

- `framework/agents/registry.json` (scrollable).
- Sortie type de chaque agent (peut être triché si une vraie exécution est trop longue à filmer).
- Schéma d'archi visuel de Bruce → Godspeed → Tony → Shuri.
- Visuel des 4 règles d'hygiène de contexte.

### Pièges à éviter en tournage

- Ne pas exposer de clés API dans `.env`.
- Vérifier que les comptes affichés sont OK pour public.
- Avoir un fallback si Killbill renvoie un compte vide (montrer une capture pré-faite).

### Post-prod

- Sous-titres FR (auto + relecture).
- Chapitres YouTube (cf. tableau plus haut).
- Thumbnail : titre `80 agents pour Claude Code` + capture du diagnostic Bruce.

### Distribution

- YouTube (chaîne perso).
- LinkedIn (extrait 60s).
- Twitter/X (extrait 30s).
- Blog post #5 (use cases) lié.
