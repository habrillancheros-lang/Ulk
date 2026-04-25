---
agent: godspeed
path: agents/session/00-godspeed.md
description: Régression structurelle du diagnostic — appelé par tous les orchestrateurs

expect_name: godspeed
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Mission"
  - "Phase 1 : Scan Rapide"
  - "Phase 2 : Classification"
  - "Phase 3 : Rapport"
  - "Règles Absolues"

required_patterns:
  - "GODSPEED DIAGNOSTIC"
  - "etat"
  - "NEW"
  - "SPECCED"
  - "PLANNED"
  - "IN_PROGRESS"
  - "ADVANCED"
  - "NEAR_DONE"
  - "LEGACY"
  - "RELEASE_READY"
  - "stack"
  - "spec.md"
  - "todo.md"

forbidden_patterns:
  - "TODO:"
  - "FIXME:"
  - "XXX:"

min_table_rows: 5
---

# Justification — godspeed

## Pourquoi ces invariants

- **8 états de classification** (NEW, SPECCED, PLANNED, IN_PROGRESS, ADVANCED,
  NEAR_DONE, LEGACY, RELEASE_READY) : contrat strict avec Bruce. Bruce route
  sur ces valeurs littérales — en perdre une casse le routing.
- **Format de rapport `GODSPEED DIAGNOSTIC`** : header attendu par les
  orchestrateurs en aval pour parser le rapport.
- **Phases 1→3** : pipeline scan → classification → rapport. Ordre critique :
  classifier avant de scanner produit un rapport vide.
- **`model: sonnet`** : Godspeed n'a pas besoin d'opus (tâche déterministe de
  scan + classification). Si quelqu'un upgrade à opus par erreur, on perd ~3x
  en coût pour aucun bénéfice.
