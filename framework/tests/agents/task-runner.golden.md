---
agent: task-runner
path: agents/session/04-task-runner.md
description: Régression structurelle de l'exécuteur de tâches

expect_name: task-runner
expect_type: custom-command

required_sections:
  - "Mission"
  - "Phase 1 : État des lieux"
  - "Phase 2 : Implémentation"
  - "Phase 3 : Complétion"
  - "Phase 4 : Boucle continue"
  - "Phase 5 : Reporting"
  - "Règles absolues"

required_patterns:
  - "docs/todo.md"
  - "P0"
  - "P1"
  - "/feature-dev"
  - "/batch"
  - "tdd-protocol"

forbidden_patterns:
  - "TODO:"
  - "FIXME:"
  - "XXX:"

min_table_rows: 3
---

# Justification — task-runner

## Pourquoi ces invariants

- **Pipeline 1 → 5** : état des lieux → impl → complétion → boucle → reporting.
  En particulier, Phase 4 (boucle continue) doit exister pour que le mode
  `/batch` autonome fonctionne.
- **Mention `/feature-dev`** : task-runner délègue désormais à ce plugin
  officiel pour la planification d'implémentation. Régression évidente si
  quelqu'un retire la délégation par erreur.
- **3 colonnes Kanban (Backlog / In Progress / Done)** : task-runner déplace
  les tâches entre ces colonnes. Sans ces références, les transitions
  d'état échouent.
- **P0 / P1** : task-runner priorise par P0 d'abord. Sans ces littéraux,
  l'algorithme de priorisation est cassé.
