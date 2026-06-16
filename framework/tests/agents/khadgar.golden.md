---
agent: khadgar
path: agents/frontend/02-khadgar.md
description: Régression structurelle de khadgar (ex-frontend-qa)

expect_name: khadgar
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Skill shadcn/ui (recommandé)"
  - "Modes disponibles"
  - "Phase 1 : Discovery"
  - "Phase 2 : Audit Execution"
  - "Phase W0 : Setup"
  - "Phase W1 : Rapport HTML (sections identiques à la recette)"
  - "Key Statistics (2025-2026)"
  - "Landing Audit Framework (150 points)"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 28
---

# Justification — khadgar (ex-frontend-qa)

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
