---
agent: happy
path: agents/mobile/49-happy.md
description: Régression structurelle de happy

expect_name: happy
expect_type: custom-command
expect_model: opus

required_sections:
  - "Personnalité"
  - "Mission"
  - "Phase 0 : Diagnostic"
  - "Phase 1 : Cadrage"
  - "Phase 2 : Audit du projet web"
  - "Inventaire complet — Projet web"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 19
---

# Justification — happy

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
