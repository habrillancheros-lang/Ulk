# Faru Protocol — mode kanban git-natif pour specs, todos et bases documentaires

> Adopté le 2026-04-29 — alternative à l'Obsidian Kanban plugin pour les projets
> qui préfèrent le modèle **un fichier = une carte**.
> Source : https://github.com/fluado/faru (MIT)

## Principe

**faru** est un kanban git-natif agent-first. Contrairement au format Obsidian
(un fichier `.md` pour tout le board), faru stocke chaque carte comme un dossier
dans `docs/backlog/` — lisible dans n'importe quel éditeur, versionné atomiquement,
dispatchable vers un agent Claude.

Avantages clés face à `docs/todo.md` (Obsidian Kanban) :

| Dimension | Obsidian Kanban (`docs/todo.md`) | faru (`docs/backlog/`) |
|---|---|---|
| Granularité | Toutes les cartes dans un seul fichier | Un dossier par carte (diff atomique) |
| Specs liées | Wikilinks vers `docs/spec/*.md` | `CARD.md` + fichiers satellites dans le dossier |
| Bases documentaires | `.base` Obsidian (requiert app desktop) | Board faru (CLI + live reload, headless) |
| Agent dispatch | Manuel (copier-coller la carte) | Natif (`faru dispatch` → driver Antigravity/CDP) |
| Dojo / kata récurrents | Non supporté | Oui (scheduler cron intégré) |
| Git | Fichier unique, diffs bruités | Commit par carte (`board: <titre>`) |
| Live reload | Requiert Obsidian ouvert | OUI (`faru` — serveur local) |

## Règle de décision — quel mode choisir ?

### Trois modes

| Mode | Valeur `doc-mode:` | Comportement |
|---|---|---|
| **obsidian** | `obsidian` | Tout dans `docs/todo.md` + `docs/spec.md` (mode historique) |
| **coexist** | `coexist` ou absent + `docs/backlog/` présent | `docs/todo.md` pour les tasks session · `docs/backlog/` pour specs, kata, milestones |
| **faru** | `faru` | `docs/backlog/` pour tout (tasks + specs + kata) |

### Déclarer le mode dans `CLAUDE.md`

Ajouter en frontmatter YAML :

```yaml
---
doc-mode: coexist    # obsidian | coexist | faru
---
```

Si le champ est absent, les agents appliquent la détection automatique.

### Algorithme de détection (snippet réutilisable par tous les agents)

```bash
# ── Détection du mode documentaire ──────────────────────────────────────────
DOC_MODE=$(grep -m1 '^doc-mode:' CLAUDE.md 2>/dev/null \
  | sed 's/doc-mode:[[:space:]]*//' | tr -d '[:space:]"'"'"')
if [ -z "$DOC_MODE" ] || [ "$DOC_MODE" = "auto" ]; then
  [ -d docs/backlog ] && DOC_MODE="coexist" || DOC_MODE="obsidian"
fi
# DOC_MODE = obsidian | coexist | faru
```

### Règle de répartition (mode `coexist` — recommandé)

| Type de contenu | Durée/Nature | Outil |
|---|---|---|
| Tâche de session | < 1 jour, atomique | `docs/todo.md` (Obsidian Kanban) |
| Epic / milestone | Multi-jours, structuré | `docs/backlog/YYYY-MM-DD-milestone-*/` (faru) |
| Spec | Documentaire long-courrier | `docs/backlog/YYYY-MM-DD-spec-*/` (faru) |
| Kata récurrent | Cron, dojo | `docs/backlog/YYYY-MM-DD-kata-*/` (faru) |

Les deux modes sont **compatibles** dans un même projet grâce à `coexist`.

## Install

```bash
npm install -g github:fluado/faru    # installation globale (non publié sur npm registry)
# ou
npx github:fluado/faru               # usage ponctuel sans install global
```

**Vérification** : `faru --version`

**Dépendance** : Node.js 18+ · `git` initialisé dans le projet.

## Structure de répertoire

```
docs/backlog/
├── 2026-04-29-spec-auth-system/
│   ├── CARD.md                    # carte principale (frontmatter + description)
│   └── SPEC.md                    # spec détaillée (optionnel, lié depuis CARD.md)
├── 2026-04-29-task-setup-ci/
│   └── CARD.md
├── 2026-04-29-kata-daily-audit/
│   ├── CARD.md                    # kata récurrent
│   └── findings/                  # rapports de runs dojo
│       └── 2026-04-29.md
└── 2026-04-29-milestone-v2/
    ├── v2-milestones.md           # suivi progression (PREFIX-milestones.md — lu par faru)
    └── CARD.md
```

> **Convention milestones** : le fichier de suivi doit suivre le pattern `PREFIX-milestones.md`
> (ex : `v2-milestones.md`, `auth-milestones.md`). faru le détecte automatiquement et affiche
> la progression `● X/Y` sur la carte. `MILESTONE.md` (sans préfixe) n'est pas reconnu par le board.

> **Convention de nommage** : `YYYY-MM-DD-TYPE-SLUG/` — le préfixe date donne
> l'ordre chronologique de création. `TYPE` : `spec` · `task` · `kata` · `milestone`.

## Format `CARD.md`

### Carte todo (tâche)

```markdown
---
title: Setup CI avec GitHub Actions
type: task
status: todo
assigned: task-runner
description: Configurer GitHub Actions pour tests + lint.
created: 2026-04-29
edited: 2026-04-29
links: []
priority: high
effort: S
tags: [ci, devops]
---

# Setup CI avec GitHub Actions

Configurer le pipeline GitHub Actions pour les tests unitaires + lint.

## Critères de done

- [ ] Workflow `.github/workflows/ci.yml` créé
- [ ] Tests passent en CI
- [ ] Badge CI dans README
```

### Carte spec

```markdown
---
title: Spec — Authentification JWT
type: spec
status: wip
assigned: shuri
description: Spec complète du système d'authentification JWT.
created: 2026-04-29
edited: 2026-04-29
links:
  - docs/spec.md
priority: high
effort: L
tags: [spec, auth, security]
spec: auth-jwt
---

# Spec — Authentification JWT

> Résumé en 2-3 phrases.

Voir [SPEC.md](./SPEC.md) pour la spec détaillée.

## Statut

- [x] Contexte défini
- [ ] Architecture décidée
- [ ] Implémentation démarrée
```

### Carte kata (dojo — tâche récurrente)

```markdown
---
title: Audit quotidien des dépendances
type: kata
status: todo
assigned: ed209
description: Audit npm quotidien et consignation des nouvelles vulnérabilités.
created: 2026-04-29
edited: 2026-04-29
links: []
schedule: "0 8 * * 1-5"     # cron — chaque jour ouvrable à 8h
tags: [security, deps]
---

# Audit quotidien des dépendances

Lancer `npm audit` et consigner les vulnérabilités nouvelles dans `findings/`.
```

## Champs frontmatter obligatoires et valeurs

| Champ | Obligatoire | Valeurs |
|---|---|---|
| `title` | **oui** | Texte libre |
| `type` | **oui** | `task` · `spec` · `kata` · `milestone` (doit figurer dans `cardCategories`) |
| `status` | **oui** | `todo` · `wip` · `done` |
| `assigned` | **oui** | Nom de l'agent ou git username (⚠️ `assigned` — pas `assignee`) |
| `created` | **oui** | `YYYY-MM-DD` |
| `edited` | **oui** | `YYYY-MM-DD` — mise à jour à chaque modification |
| `description` | **oui** | Une ligne — affiché dans la tile du board |
| `links` | **oui** | Tableau de chemins (peut être vide `[]`) |
| `priority` | recommandé | `critical` · `high` · `medium` · `low` |
| `effort` | recommandé | `XS` · `S` · `M` · `L` · `XL` · `XXL` |
| `tags` | recommandé | Liste de tags kebab-case |
| `spec` | si type=spec | Slug de la spec (ex : `auth-jwt`) |
| `schedule` | si type=kata | Expression cron |

## CLI faru — commandes principales

```bash
faru                              # démarre le board (localhost:3000, live reload)
faru new task "Titre de la tâche" # crée une carte task dans docs/backlog/
faru new spec "Titre de la spec"  # crée une carte spec dans docs/backlog/
faru new kata "Titre du kata"     # crée une carte kata dans docs/backlog/
faru dispatch <slug>              # dispatche la carte vers un agent (driver CDP)
faru dojo                         # liste les kata et leur prochain run
faru dojo run <slug>              # exécute un kata manuellement
faru status                       # résumé : todo/wip/done par type
faru archive <slug>               # marque done + déplace vers docs/backlog/_archive/
```

**Git auto-commit** : faru auto-commit toutes les 5 secondes quand le board
est actif, avec le préfixe `board: <titre de la carte>`. Ce comportement est
désactivable avec `--no-watch`.

## Protocole d'utilisation par les agents

```
si command -v faru && [ -d docs/backlog ] :
    → utiliser faru CLI (creation, dispatch, status)
sinon si [ -d docs/backlog ] :
    → lire/écrire directement les CARD.md (frontmatter + contenu)
sinon :
    → fallback Obsidian Kanban (docs/todo.md) — voir obsidian-doc-protocol.md
```

### Créer une carte (agent)

```bash
# Via CLI faru (crée CARD.md avec valeurs par défaut — éditer ensuite)
faru new task "Refactoriser le routeur"

# Via fichier direct (si CLI absent — champs requis complets)
mkdir -p "docs/backlog/$(date +%Y-%m-%d)-task-refactoriser-routeur"
cat > "docs/backlog/$(date +%Y-%m-%d)-task-refactoriser-routeur/CARD.md" <<EOF
---
title: Refactoriser le routeur
type: task
status: todo
assigned: task-runner
description: Refactoriser le module de routage pour réduire la complexité cyclomatique.
created: $(date +%Y-%m-%d)
edited: $(date +%Y-%m-%d)
links: []
priority: high
effort: M
tags: [refactor, routing]
---

# Refactoriser le routeur

Description de la tâche.
EOF
git add docs/backlog/ && git commit -m "board: Refactoriser le routeur"
```

### Mettre à jour le statut (agent)

```bash
# Passage todo → wip
sed -i 's/^status: todo/status: wip/' docs/backlog/2026-04-29-task-refactoriser-routeur/CARD.md
git add docs/backlog/2026-04-29-task-refactoriser-routeur/ && git commit -m "board: wip — Refactoriser le routeur"

# Passage wip → done
sed -i 's/^status: wip/status: done/' docs/backlog/2026-04-29-task-refactoriser-routeur/CARD.md
git add docs/backlog/2026-04-29-task-refactoriser-routeur/ && git commit -m "board: done — Refactoriser le routeur"
```

### Lire le board (agent)

```bash
# Résumé rapide
faru status

# Lister toutes les cartes wip
grep -rl "^status: wip" docs/backlog/*/CARD.md

# Lire une carte
cat docs/backlog/2026-04-29-spec-auth-system/CARD.md
```

## Bases documentaires en mode faru

En mode faru, la **base documentaire des specs** est le board lui-même, filtré
par `type: spec`. Plus besoin de `docs/spec.base` (Obsidian Base).

```bash
# Vue "specs actives"
grep -rl "^type: spec" docs/backlog/*/CARD.md \
  | xargs grep -l "^status: wip\|^status: todo" \
  | sort

# Vue "specs par priorité"
faru status --type spec --group priority
```

Pour une vue riche (tableau, cards, groupBy), utiliser `faru` (board web).

### Mapping ulk → faru

| Concept ulk | Format Obsidian | Format faru |
|---|---|---|
| Tâche todo | `- [ ] **[ULK-NNN]** Description` dans `docs/todo.md` | `docs/backlog/YYYY-MM-DD-task-slug/CARD.md` |
| Spec | `docs/spec.md` ou `docs/spec/<slug>.md` | `docs/backlog/YYYY-MM-DD-spec-slug/CARD.md` + `SPEC.md` |
| Base documentaire | `docs/spec.base` (Obsidian Base) | Board faru filtré `type: spec` |
| Colonne kanban | `## In progress` dans `docs/todo.md` | Champ `status: wip` |
| Tâche récurrente | Absent (hors Obsidian) | `docs/backlog/kata-slug/CARD.md` + `schedule:` cron |
| Mémoire vault | `docs/_memory/` (lovecraft) | Compatible : `docs/backlog/memory-*/CARD.md` optionnel |

## Activation dans un projet ulk

```bash
# 1. Initialiser la structure
mkdir -p docs/backlog

# 2. Créer faru.config.json (config obligatoire pour backlogDir non-standard)
cat > faru.config.json <<EOF
{
  "backlogDir": "docs/backlog",
  "autoSync": true,
  "port": 3000,
  "cardCategories": ["task", "spec", "kata", "milestone"],
  "archiveDoneAfterDays": 30
}
EOF

# 3. Ajouter docs/backlog/_archive/ au .gitignore (optionnel)
echo "docs/backlog/_archive/" >> .gitignore

# 4. Lancer le board
npx github:fluado/faru
```

## Agents impactés

- **Shuri (01)** — mode `spec` → créer/mettre à jour `docs/backlog/<slug>/CARD.md` + `SPEC.md`
- **Task Runner (04)** — lire/écrire les cartes `type: task` dans `docs/backlog/`
- **2b3 (08)** — checkpoint : passer les cartes terminées à `status: done`
- **Bruce (25)** — dashboard : agréger `faru status` dans le rapport de session
- **Godspeed (00)** — diagnostic : détecter la présence de `docs/backlog/` + valider le format
- **ED-209 (52)** — kata `type: kata` pour les audits récurrents (dojo)
- **Gandalf (34)** — surveiller le drift entre `docs/todo.md` (Obsidian) et `docs/backlog/` (faru) si les deux coexistent

## Coexistence avec Obsidian Kanban

Les deux formats peuvent coexister dans le même projet :

```
docs/
├── todo.md       ← Obsidian Kanban (session, tâches courtes)
└── spec.md       ← Obsidian spec (legacy ou référence)
docs/backlog/
├── 2026-04-29-spec-auth/   ← faru (specs long-courrier)
└── 2026-04-29-kata-*/      ← faru (dojo récurrents)
```

**Règle de séparation recommandée** :
- `docs/todo.md` → tâches de session (durée < 1 jour, gérées par Task Runner)
- `docs/backlog/` → specs, milestones, kata récurrents (durée > 1 jour ou récurrents)

## Référence

- Source : https://github.com/fluado/faru (MIT)
- Protocole complémentaire : `_shared/obsidian-doc-protocol.md` (Obsidian mode)
- CLI registry : `framework/tools/cli-registry.json` (entry `faru`)
