---
agent: analyze-swiftui
path: agents/analyze/swiftui.md
description: Régression structurelle de analyze-swiftui

expect_name: analyze-swiftui
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Mission"
  - "Phase 1 : Détection de la stack"
  - "Phase 2 : Inventaire des Views"
  - "Phase 3 : Analyse de l'architecture"
  - "Phase 4 : Problèmes et optimisations"
  - "Phase 5 : Composants personnalisés analysables"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 13
---

# Justification — analyze-swiftui

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
