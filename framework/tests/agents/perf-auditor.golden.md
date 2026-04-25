---
agent: perf-auditor
path: agents/audit/07-perf-auditor.md
description: Régression structurelle de perf-auditor

expect_name: perf-auditor
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Mission"
  - "Mode orchestré (contexte reçu)"
  - "Phase 1 : Reconnaissance"
  - "Phase 2 : Audit Frontend"
  - "Phase 3 : Audit Backend"
  - "Phase 4 : Audit Infrastructure"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 31
---

# Justification — perf-auditor

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
