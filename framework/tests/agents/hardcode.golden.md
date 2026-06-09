---
agent: hardcode
path: agents/audit/72-hardcode.md
description: Régression structurelle de hardcode

expect_name: hardcode
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Phase 0 — Contexte & Scope"
  - "Phase 1 — Scan des 4 Types"
  - "Phase 2 — Analyse & Rapport"
  - "Résumé"
  - "🔴 CRITIQUE — N issues"
  - "🟠 HAUTE — N issues"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 19
---

# Justification — hardcode

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
