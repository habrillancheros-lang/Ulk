---
agent: context-audit
path: agents/session/55-context-audit.md
description: Régression structurelle de context-audit

expect_name: context-audit
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Phase 0 — Prérequis"
  - "Phase 1 — Audit MCP Servers"
  - "Phase 2 — Audit CLAUDE.md"
  - "Phase 3 — Audit Skills"
  - "Phase 4 — Audit Settings"
  - "Phase 5 — Audit Housekeeping"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 8
---

# Justification — context-audit

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
