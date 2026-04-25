---
agent: ranma
path: agents/frontend/31-ranma.md
description: Régression structurelle de ranma

expect_name: ranma
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Mission"
  - "Migrations Supportées"
  - "Phase 1 : Exploration du Projet Source"
  - "Phase 2 : Questions Interactives"
  - "Phase 3 : Analyse de Compatibilité"
  - "Phase 4 : Génération du Plan de Migration"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 62
---

# Justification — ranma

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
