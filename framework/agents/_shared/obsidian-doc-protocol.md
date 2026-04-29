# Obsidian Doc Protocol — base canonique pour spec & todo

> Adopté le 2026-04-29 — remplace l'ancien Monoboard Kanban Markdown ad-hoc.
> Référence sources : https://github.com/kepano/obsidian-skills (MIT)

## Principe

La gestion documentaire d'un projet ulk (specs, todo, mémoire) utilise les conventions **Obsidian** comme format pivot :

- chaque fichier est un *vrai* fichier Obsidian (frontmatter + wikilinks + callouts)
- les vues structurées (todo, backlog, dashboard) sont des **Obsidian Bases** (`.base`)
- le board kanban (`docs/todo.md`) est au format du **plugin Kanban Obsidian** (mgmeyers/obsidian-kanban) — un Markdown dont les colonnes sont des `## Heading` et les cartes des `- [ ]` ; lisible à plat hors d'Obsidian
- les diagrammes / flowcharts sont des **JSON Canvas** (`.canvas`)
- accès programmatique via la skill **obsidian-cli** quand Obsidian tourne

Skills associées (bundlées par défaut sous `~/.claude/skills/kepano-*/`) :

| Skill | Usage |
|---|---|
| `obsidian-markdown` | frontmatter · wikilinks · callouts |
| `obsidian-bases` | `.base` (spec, dashboard, vue agrégée du todo) |
| `obsidian-cli` | scripts vault (lecture/écriture/recherche) |
| `json-canvas` | `.canvas` (architecture, mind maps) |
| `defuddle` | extraction Markdown propre depuis le web |

## Fichiers canoniques

```
docs/
├── spec.md           — (legacy, conservé) frontmatter + wikilinks
├── spec.base         — (NOUVEAU) Obsidian Base : vue agrégée specs / sous-specs
├── todo.md           — Kanban plugin format (cartes = - [ ])
├── todo.base         — (optionnel) Base de requêtage du todo (par tag, statut, due)
└── _memory/          — vault loop (lovecraft 47)
    ├── decisions/
    ├── patterns/
    └── learnings/
```

## Format `docs/todo.md` — Obsidian Kanban plugin

Le plugin Kanban (mgmeyers/obsidian-kanban) lit un Markdown standard :
- frontmatter `kanban-plugin: board`
- chaque colonne = `## Nom de colonne`
- chaque carte = `- [ ] Texte` (ou `- [x]` pour done)
- les wikilinks `[[...]]` et tags `#xxx` sont rendus

**Squelette obligatoire** :

```markdown
---
kanban-plugin: board
title: Todo — <projet>
tags: [todo, ulk]
---

## Inbox

- [ ] Nouvelle idée à trier #priority/low

## Backlog

- [ ] Implémenter [[Spec — Auth]] #spec/auth

## In progress

- [ ] Refactor router ^card-001

## Done

- [x] Setup CI

%% kanban:settings
{"kanban-plugin":"board","new-note-folder":"docs/_inbox"}
%%
```

**Règles** :
- Colonnes minimales : `Inbox`, `Backlog`, `In progress`, `Done` (les autres sont libres : `Blocked`, `Review`, `Archive`…)
- Une carte = une ligne `- [ ]` ; pour les détails, utiliser un sous-bullet ou un wikilink vers une note dédiée
- Les IDs de carte se font via ancres Obsidian `^card-xxx` (référençables depuis ailleurs)
- Tags obligatoires : `#priority/{low|med|high}`, `#spec/<slug>` quand rattaché à une spec
- Le bloc `%% kanban:settings %%` en fin de fichier est préservé (commentaires Obsidian = `%% ... %%`)

## Format `docs/spec.base` — Obsidian Base

Vue agrégée des specs (et sous-specs si éclatées sous `docs/spec/`) :

```yaml
filters:
  and:
    - file.hasTag("spec")
    - file.inFolder("docs")

formulas:
  status_icon: 'if(status == "shipped", "✅", if(status == "in-progress", "🔄", "📋"))'
  age_days: '(now() - file.ctime).days'

properties:
  formula.status_icon:
    displayName: ""
  status:
    displayName: Status
  owner:
    displayName: Owner

views:
  - type: table
    name: "Specs actives"
    filters:
      and:
        - 'status != "shipped"'
    order:
      - file.name
      - formula.status_icon
      - status
      - owner
      - formula.age_days
    groupBy:
      property: status
      direction: ASC

  - type: cards
    name: "Galerie"
    order:
      - file.name
      - status
      - owner
```

## Format des notes spec (`docs/spec.md` ou `docs/spec/<slug>.md`)

```markdown
---
title: <Titre humain>
date: 2026-04-29
tags: [spec, project/<nom>]
status: in-progress     # draft | in-progress | shipped | archived
owner: <agent-ou-personne>
aliases:
  - <Autre nom>
---

# <Titre>

> [!ABSTRACT]
> Résumé en 2-3 phrases.

## Contexte
...

## Décisions
- [[Decision — Choix archi B]]

## TODO lié
Voir [[todo#Backlog]] (filtre tag `#spec/<slug>`).
```

## Règles inter-agents

1. **Lecture du todo** : toujours parser le format Kanban plugin (colonnes = `## H2`, cartes = `- [ ]`). Ne PAS supposer un format YAML/JSON.
2. **Écriture du todo** : préserver le bloc `%% kanban:settings %%` si présent.
3. **Création d'une spec** : appliquer la skill `obsidian-markdown` (frontmatter + tags + wikilinks). Pour une vue agrégée → `obsidian-bases`.
4. **Diagramme** : `obsidian-bases` ou `json-canvas` selon le besoin (table vs visuel libre).
5. **Hors Obsidian** : tout reste lisible en plain Markdown — frontmatter et wikilinks ne cassent rien dans un éditeur classique.

## Agents impactés (à mettre à jour progressivement)

- **Shuri (01)** — pipeline doc, mode `sync`
- **Task Runner (04)** — lecture/écriture du board kanban
- **Bruce (25)** — orchestration, dashboard
- **2b3 (08)** — checkpoint (mise à jour du todo en fin de session)
- **Lovecraft (47)** — vault loop (déjà aligné)
- **Godspeed (00)** — diagnostic du format `docs/todo.md`

Note : la migration des agents est progressive. Tant qu'un agent n'est pas mis à jour, il continue à écrire l'ancien Monoboard Kanban — qui reste compatible visuellement avec le plugin Kanban Obsidian (même structure `## Colonne` + `- [ ]`). Le seul ajout réellement obligatoire pour activer le plugin est le `kanban-plugin: board` dans le frontmatter.

## Migration des projets existants

Pour activer Obsidian Kanban sur un `docs/todo.md` existant :

```bash
# Ajouter le frontmatter en tête (si absent)
{
  echo "---"
  echo "kanban-plugin: board"
  echo "title: Todo — $(basename "$PWD")"
  echo "tags: [todo, ulk]"
  echo "---"
  echo
  cat docs/todo.md
} > docs/todo.md.new && mv docs/todo.md.new docs/todo.md
```

Aucune autre modification n'est requise tant que les colonnes sont des `## H2` et les cartes des `- [ ]`.
