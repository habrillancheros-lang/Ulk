---
agent: benjamin
path: agents/analyze/64-benjamin.md
description: Régression structurelle de benjamin

expect_name: benjamin
expect_type: custom-command
expect_model: opus

required_sections:
  - "Personnalité"
  - "Mission"
  - "Trois Angles Caractéristiques"
  - "Mode orchestré (contexte reçu de Tony)"
  - "Mode 1 — challenge"
  - "Benjamin — Challenge"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 13
---

# Justification — benjamin

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
