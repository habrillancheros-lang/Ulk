---
agent: shuri
path: agents/docs/01-shuri.md
description: Régression structurelle du pipeline documentation (spec/todo/sync/convert)

expect_name: shuri
expect_type: custom-command

required_sections:
  - "Mission"
  - "Mode orchestré (contexte reçu)"
  - "Phase S1 : Exploration"
  - "Phase S2 : Interrogation"
  - "Phase S3 : Rédaction de docs/spec.md"
  - "Phase T1 : Lecture de la spec"
  - "Phase T2 : Découpage en tâches"
  - "Phase T3 : Priorisation"
  - "Phase T4 : Rédaction Obsidian Kanban plugin"
  - "Backlog"
  - "Todo"
  - "In Progress"
  - "Blocked"
  - "Done"

required_patterns:
  - "docs/spec.md"
  - "docs/todo.md"
  - "Obsidian Kanban plugin"
  - "kanban-plugin: board"
  - "| **spec** |"
  - "| **todo** |"
  - "| **sync** |"
  - "| **convert** |"
  - "| **full** |"
  - "P0"
  - "P1"
  - "P2"

forbidden_patterns:
  - "TODO:"
  - "FIXME:"
  - "XXX:"

min_table_rows: 10
---

# Justification — shuri

## Pourquoi ces invariants

- **5 modes (spec/todo/sync/convert/full)** : Shuri est polymorphe. Chaque
  mode a ses propres phases. Si un mode disparaît du document, Bruce
  l'invoque toujours mais Shuri ne sait plus quoi faire.
- **Phases S1→S3 et T1→T4** : pipeline strict pour `mode=spec` et `mode=todo`.
  Réordonner ou fusionner ces phases casse la cohérence des outputs.
- **5 colonnes Obsidian Kanban (Backlog/Todo/In Progress/Blocked/Done)** :
  structure imposée par le format plugin Kanban Obsidian
  (`kanban-plugin: board`, voir `_shared/obsidian-doc-protocol.md`). Si une
  colonne disparaît, les todo.md générés deviennent invalides.
- **Priorités P0-P2** : convention partagée avec task-runner et bruce. Doit
  rester stable.
