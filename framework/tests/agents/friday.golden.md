---
agent: friday
path: agents/docs/09-friday.md
description: Régression structurelle de friday

expect_name: friday
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Mission"
  - "Phase C1 : Exploration des sources"
  - "Phase C2 : Synthèse et génération"
  - "Résumé"
  - "Stack technique"
  - "Architecture"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 9
---

# Justification — friday

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
