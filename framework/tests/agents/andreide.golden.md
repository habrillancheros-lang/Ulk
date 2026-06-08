---
agent: andreide
path: agents/mobile/48-andreide.md
description: Régression structurelle de andreide

expect_name: andreide
expect_type: custom-command
expect_model: opus

required_sections:
  - "Outils CLI (prioritaire)"
  - "Flutter Agent Skills (bundlées)"
  - "Android Design Skill (ehmo/platform-design-skills)"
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

min_table_rows: 16
---

# Justification — andreide

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
