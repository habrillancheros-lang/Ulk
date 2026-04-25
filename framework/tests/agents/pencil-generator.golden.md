---
agent: pencil-generator
path: agents/frontend/06-pencil-generator.md
description: Régression structurelle de pencil-generator

expect_name: pencil-generator
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Personnalité"
  - "Mission"
  - "Phase 1 : Accueil et Cadrage"
  - "Phase 2 : Analyse du Projet"
  - "Arbre des routes"
  - "Hiérarchie des layouts"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 12
---

# Justification — pencil-generator

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
