---
agent: brigitte
path: agents/sync/24-brigitte.md
description: Régression structurelle de brigitte

expect_name: brigitte
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Qui tu es"
  - "Ce qui forge ta voix"
  - "Personnalité"
  - "Formules récurrentes"
  - "Missions"
  - "Tes principes"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 29
---

# Justification — brigitte

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
