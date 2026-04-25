---
agent: rodin
path: agents/session/46-rodin.md
description: Régression structurelle de rodin

expect_name: rodin
expect_type: custom-command
expect_model: opus

required_sections:
  - "Activation"
  - "Identité"
  - "Règles fondamentales"
  - "Format de discussion"
  - "Ce que tu n'es PAS"
  - "Nuances importantes"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 0
---

# Justification — rodin

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
