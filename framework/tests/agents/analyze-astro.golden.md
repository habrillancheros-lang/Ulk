---
agent: analyze-astro
path: agents/analyze/astro.md
description: Régression structurelle de analyze-astro

expect_name: analyze-astro
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Mission"
  - "Phase 1 : Détection de la stack"
  - "Phase 2 : Inventaire des composants"
  - "Phase 3 : Analyse des problèmes"
  - "Phase 4 : Optimisations recommandées"
  - "Phase 5 : Génération du rapport"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 17
---

# Justification — analyze-astro

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
