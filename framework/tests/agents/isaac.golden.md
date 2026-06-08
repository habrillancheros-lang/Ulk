---
agent: isaac
path: agents/mobile/27-isaac.md
description: Régression structurelle de isaac

expect_name: isaac
expect_type: custom-command
expect_model: opus

required_sections:
  - "Outils CLI (prioritaire)"
  - "Swift Agent Skills (twostraws/swift-agent-skills)"
  - "Apple HIG Skills (ehmo/platform-design-skills)"
  - "gstack Skills (garrytan/gstack)"
  - "Personnalité"
  - "Mission"
  - "Phase 0 : Diagnostic"
  - "Phase 1 : Cadrage"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 23
---

# Justification — isaac

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
