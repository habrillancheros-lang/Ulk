---
agent: ci-guard
path: agents/routines/54-ci-guard.md
description: Régression structurelle de ci-guard

expect_name: ci-guard
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Outils"
  - "Modes d'invocation"
  - "Phase 0 : Lecture du contexte"
  - "Phase 1 : Reconnaissance du repo"
  - "Phase 2 : Lecture des logs d'échec"
  - "Phase 3 : Diagnostic et corrélation"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 6
---

# Justification — ci-guard

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
