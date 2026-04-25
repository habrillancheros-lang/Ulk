---
agent: visual-auditor
path: agents/frontend/03-visual-auditor.md
description: Régression structurelle de visual-auditor

expect_name: visual-auditor
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Mission"
  - "Prerequis"
  - "Phase 0 : Detection du Mode"
  - "Phase 1 : Configuration"
  - "Phase 2 : Capture"
  - "Phase 3 : Performance"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 18
---

# Justification — visual-auditor

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
