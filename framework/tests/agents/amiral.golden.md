---
agent: amiral
path: agents/audit/41-amiral.md
description: Régression structurelle de amiral

expect_name: amiral
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Outils"
  - "Mission"
  - "Cas d'usage"
  - "Mode orchestré (contexte reçu)"
  - "Phase 0 : Cadrage"
  - "Phase 1 : Reconnaissance"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 26
---

# Justification — amiral

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
