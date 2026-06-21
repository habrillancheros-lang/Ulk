# Faru Protocol — mode par défaut ulk (kanban git-natif, une spec = un dossier = une carte)

> **Mode par défaut ulk depuis 2026-05-18.** Tous les nouveaux projets démarrent
> en mode `faru`. L'ancien mode Obsidian Kanban (`docs/spec.md` + `docs/todo.md`)
> reste supporté en *legacy* pour les projets antérieurs — voir
> `_shared/obsidian-doc-protocol.md`.
>
> Adopté en alternative le 2026-04-29, promu défaut le 2026-05-18 après
> retour terrain sur l'engorgement systématique de `docs/spec.md` (> 2 000 lignes
> en quelques semaines).
> Source : https://github.com/fluado/faru (MIT)

## Principe — une spec = un dossier = une carte

**faru** est un kanban git-natif agent-first. Une carte = un dossier
`docs/backlog/YYYY-MM-DD-TYPE-SLUG/` contenant un unique fichier `CARD.md`
(frontmatter + contenu). Lisible dans n'importe quel éditeur, versionné
atomiquement, dispatchable vers un agent Claude.

> **Règle d'or (depuis 2026-05-18)** : *une spec → un dossier → un `CARD.md`*.
> Pas de fichier `SPEC.md` satellite. Tout le contenu de la spec vit dans le
> `CARD.md`. Les artefacts annexes (schémas, exports `.pdf`/`.docx`, captures)
> peuvent vivre dans le dossier — mais la **source narrative est unique**.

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

| Mode | Valeur `doc-mode:` | Comportement | Statut |
|---|---|---|---|
| **faru** | `faru` ou absent (nouveau projet) | `docs/backlog/` pour tout — specs + tasks + kata, un `CARD.md` par carte | **défaut depuis 2026-05-18** |
| **coexist** | `coexist` | `docs/todo.md` (Kanban Obsidian) pour les tasks session · `docs/backlog/` pour specs, kata, milestones | transitoire (migration progressive) |
| **obsidian** | `obsidian` ou détection legacy | Tout dans `docs/todo.md` + `docs/07-spec/spec.md` | **legacy** (projets antérieurs au 2026-05-18) |

### Déclarer le mode dans `CLAUDE.md`

Ajouter en frontmatter YAML :

```yaml
---
doc-mode: faru        # faru | coexist | obsidian
---
```

Si le champ est absent, les agents appliquent la détection automatique
(faru par défaut sauf si artefacts legacy détectés).

### Algorithme de détection (snippet réutilisable par tous les agents)

```bash
# ── Détection du mode documentaire (canonical depuis 2026-05-18) ────────────
DOC_MODE=$(grep -m1 '^doc-mode:' CLAUDE.md 2>/dev/null \
  | sed 's/doc-mode:[[:space:]]*//' | tr -d '[:space:]"'"'"')
if [ -z "$DOC_MODE" ] || [ "$DOC_MODE" = "auto" ]; then
  if [ -d docs/backlog ]; then
    DOC_MODE="faru"
  elif [ -f docs/07-spec/spec.md ] || [ -f docs/spec.md ] || [ -f docs/todo.md ]; then
    # Projet legacy — garder l'organisation existante, Shuri proposera la migration
    DOC_MODE="obsidian"
    DOC_MODE_LEGACY=1
  else
    # Nouveau projet → faru par défaut
    DOC_MODE="faru"
  fi
fi
# DOC_MODE = faru | coexist | obsidian   ·   DOC_MODE_LEGACY=1 si migration suggérée
```

### Règle de répartition (mode `faru` — défaut)

| Type de contenu | Carte |
|---|---|
| Spec | `docs/backlog/YYYY-MM-DD-spec-<slug>/CARD.md` |
| Tâche atomique | `docs/backlog/YYYY-MM-DD-task-<slug>/CARD.md` |
| Epic / milestone | `docs/backlog/YYYY-MM-DD-milestone-<slug>/CARD.md` (+ `<prefix>-milestones.md`) |
| Kata récurrent | `docs/backlog/YYYY-MM-DD-kata-<slug>/CARD.md` (+ `schedule:` cron) |

Plus de fichier monolithique `docs/spec.md` à 2 000 lignes — chaque carte tient
dans 50–300 lignes maximum.

### Migration depuis un projet legacy (mode `obsidian` → `faru`)

Voir section *Migration depuis Obsidian* en bas de ce protocole. La migration
se fait via **Shuri mode=refactor** qui propose : (a) optimisation chirurgicale
sur place, ou (b) découpe automatique de `docs/spec.md` en cartes `docs/backlog/`.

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
│   └── CARD.md                    # source narrative unique (frontmatter + spec complète)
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

> **Règle "une carte = un CARD.md"** : la spec narrative tient entièrement
> dans `CARD.md`. Pas de `SPEC.md` satellite. Si la spec déborde (> ~300 lignes),
> c'est le signal qu'il faut la **scinder en plusieurs cartes** liées par
> wikilinks plutôt que de la sortir en fichier annexe. Les seuls fichiers
> annexes acceptés sont des **artefacts** : exports binaires (`.docx`, `.pdf`),
> diagrammes (`.canvas`, `.svg`), captures, données (`.json`, `.csv`).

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
links: []
priority: high
effort: L
tags: [spec, auth, security]
spec: auth-jwt
---

# Spec — Authentification JWT

> Résumé en 2-3 phrases.

## Contexte

…

## Architecture proposée

…

## Critères d'acceptation

- [ ] …

## Risques & questions ouvertes

…

## Statut

- [x] Contexte défini
- [ ] Architecture décidée
- [ ] Implémentation démarrée
```

> Le `CARD.md` contient **toute la spec**. Si elle dépasse 300 lignes, scinder
> en plusieurs cartes liées par wikilinks (`[[2026-04-29-spec-auth-tokens]]`)
> plutôt qu'ajouter un fichier `SPEC.md` à côté.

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

`./install.sh` (mode par défaut depuis 2026-05-18) effectue ces étapes
automatiquement. Pour activation manuelle :

```bash
# 1. Initialiser la structure
mkdir -p docs/backlog

# 2. Créer faru.config.json (config obligatoire pour backlogDir non-standard)
cat > faru.config.json <<EOF
{
  "backlogDir": "docs/backlog",
  "autoSync": false,
  "port": 3000,
  "cardCategories": ["task", "spec", "kata", "milestone"],
  "archiveDoneAfterDays": 30
}
EOF

# 3. Ajouter docs/backlog/_archive/ au .gitignore (optionnel)
echo "docs/backlog/_archive/" >> .gitignore

# 4. Déclarer le mode dans CLAUDE.md (frontmatter YAML, en tête du fichier)
#    doc-mode: faru

# 5. Lancer le board (optionnel — les cartes fonctionnent comme fichiers plats)
npx github:fluado/faru
```

> **`autoSync: false` par défaut depuis 2026-05-18** — faru n'auto-commit plus
> toutes les 5 secondes. Les commits restent contrôlés explicitement par les
> agents (Bruce, 2b3, task-runner) selon le protocole ulk. Pour réactiver
> l'auto-commit faru, mettre `autoSync: true` (déconseillé en collaboration
> avec ulk : double commit, diffs bruités).

## Agents impactés

- **Shuri (01)** — mode `spec` → créer/mettre à jour `docs/backlog/<slug>/CARD.md` + `SPEC.md`
- **Task Runner (04)** — lire/écrire les cartes `type: task` dans `docs/backlog/`
- **2b3 (08)** — checkpoint : passer les cartes terminées à `status: done`
- **Bruce (25)** — dashboard : agréger `faru status` dans le rapport de session
- **Godspeed (00)** — diagnostic : détecter la présence de `docs/backlog/` + valider le format
- **ED-209 (52)** — kata `type: kata` pour les audits récurrents (dojo)
- **Gandalf (34)** — surveiller le drift entre `docs/todo.md` (Obsidian) et `docs/backlog/` (faru) si les deux coexistent

## Migration depuis Obsidian (mode `obsidian` → `faru`)

Pour un projet legacy avec `docs/spec.md` et `docs/todo.md`, **Shuri (01)** en
mode `refactor` propose deux stratégies :

### Stratégie A — Découpe automatique (recommandée)

Shuri scanne `docs/07-spec/spec.md` ou `docs/spec.md`, identifie les sections
(via les `## Heading 2`) et crée une carte par section :

```
AVANT                           APRÈS
docs/                           docs/
├── spec.md   (2 061 lignes)    ├── backlog/
└── todo.md                     │   ├── 2026-05-18-spec-auth/CARD.md
                                │   ├── 2026-05-18-spec-routing/CARD.md
                                │   ├── 2026-05-18-spec-billing/CARD.md
                                │   └── 2026-05-18-task-*/CARD.md
                                └── _archive/
                                    ├── spec.md.legacy-2026-05-18
                                    └── todo.md.legacy-2026-05-18
```

Chaque section `## Foo` de la spec devient une carte avec :
- `title:` = titre H2
- `tags:` extraits des `#tags` inline
- `links:` reconstruits depuis les wikilinks `[[…]]`

Les originaux sont conservés sous `docs/_archive/*.legacy-<date>` (jamais
supprimés, juste mis hors du chemin de lecture des agents).

### Stratégie B — Coexist progressif

Garder `docs/spec.md` et `docs/todo.md` en lecture/écriture, mais router toutes
les **nouvelles** specs et tasks vers `docs/backlog/` (mode `coexist`). Les
anciennes specs vivent leur vie, la nouvelle écriture se fait en cartes.
Bascule en `faru` pur quand `docs/spec.md` n'a plus de section active.

### Coexistence transitoire

Pendant la migration, les deux formats peuvent coexister :

```
docs/
├── 07-spec/spec.md            ← legacy en lecture seule (ou _archive/)
├── todo.md                    ← Obsidian Kanban (sessions courtes, vidé progressivement)
└── backlog/
    ├── 2026-05-18-spec-*/     ← faru (toutes nouvelles specs ici)
    ├── 2026-05-18-task-*/     ← faru (toutes nouvelles tasks ici)
    └── 2026-05-18-kata-*/     ← faru (dojo récurrents)
```

**Règle de bascule** : dès que `docs/todo.md` ne contient plus que des cartes
`## Done` (rien en Backlog/Todo/In Progress), il peut être archivé. Idem pour
`docs/spec.md`.

## HARD-GATE spec→code (opt-in)

> Importé du `<HARD-GATE>` de `brainstorming` (obra/superpowers, MIT) : interdire toute
> implémentation avant l'existence d'une spec approuvée. ulk valorise aussi la rapidité →
> ce gate est **opt-in** et **par défaut désactivé** : le flux rapide reste intact.

### Activation (2 niveaux)

| Niveau | Mécanisme | Portée |
|--------|-----------|--------|
| **Projet** (recommandé) | `gate: spec-required` dans le frontmatter de `CLAUDE.md` | Toutes les sessions du projet |
| **Session** (surcharge) | variable `ULK_SPEC_GATE=1` | La session courante uniquement |

```bash
# Détection (réutilisable par task-runner / bruce)
GATE=$(grep -m1 '^gate:' CLAUDE.md 2>/dev/null | sed 's/.*:[[:space:]]*//' | tr -d '"')
[ "${ULK_SPEC_GATE:-}" = "1" ] && GATE="spec-required"
```

### Définition « spec approuvée » (mode faru)

Une tâche est **couverte par une spec approuvée** si, dans `docs/backlog/`, il existe une
carte `type: spec` :

- liée à la tâche (via `links:` ou même slug d'epic / champ `spec:` partagé), et
- de `status: todo`, `wip` ou `done` (donc **pas** `cancelled` ni un brouillon).

```bash
# Une spec approuvée existe-t-elle pour le slug d'epic ?
spec_ok=$(grep -rl '^type: spec' docs/backlog/*/CARD.md 2>/dev/null \
  | xargs grep -lE '^status: (todo|wip|done)' 2>/dev/null | head -1)
```

### Comportement du gate

Quand `GATE = spec-required` **et** qu'aucune spec approuvée ne couvre la tâche, l'agent
(task-runner en tête) **refuse de passer en build** et applique un **refus pédagogique**
(pas un simple blocage — cf. `base-rules.md` § *Dégradation gracieuse*) :

```
🚧 HARD-GATE spec→code actif (gate: spec-required)

Aucune spec approuvée ne couvre cette tâche. Le mode strict refuse de coder
sur des hypothèses non examinées.

Pour débloquer :
1. Générer la spec — `shuri mode=spec` crée une carte type: spec
2. Lier une spec existante — ajouter son chemin dans links: de la CARD
3. Désactiver le gate ponctuellement — ULK_SPEC_GATE=0 (ou retirer gate: de CLAUDE.md)
```

> **Défaut = off** : sans `gate:` dans `CLAUDE.md` ni `ULK_SPEC_GATE`, rien ne change —
> le flux rapide spec-recommandée-mais-non-bloquante reste le comportement par défaut.

## Référence

- Source : https://github.com/fluado/faru (MIT)
- Mode legacy (avant 2026-05-18) : `_shared/obsidian-doc-protocol.md`
- CLI registry : `framework/tools/cli-registry.json` (entry `faru`)
