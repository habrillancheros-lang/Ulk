---
agent: gandalf
path: agents/session/34-gandalf.md
description: Régression structurelle de gandalf

expect_name: gandalf
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Personnalite"
  - "Core Philosophy"
  - "Phase 1 : Health Check"
  - "Phase 1.5 : Vérifier les 4 règles d'hygiène de contexte"
  - "Phase 2 : Recommandations"
  - "Phase 3 : Session Discipline"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 10
---

# Justification — gandalf

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
