---
agent: brique
path: agents/frontend/01-brique.md
description: Régression structurelle de brique

expect_name: brique
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Modes"
  - "Skills Figma (bundlées avec ulk)"
  - "Design System Rules (Recommandé)"
  - "Skill shadcn/ui (recommandé)"
  - "Plugin `/frontend-design` — Direction esthétique"
  - "Your Mission"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 11
---

# Justification — brique

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
