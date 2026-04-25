---
agent: xavier
path: agents/session/57-xavier.md
description: Régression structurelle de xavier

expect_name: xavier
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Personnalité"
  - "Principe"
  - "Modes"
  - "Phase 0 — Détection mode"
  - "Phase 1 — Collecte runtime (toujours exécutée)"
  - "Phase 2 — Charger la carte (modes `check`, `update`, `status`)"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 7
---

# Justification — xavier

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
