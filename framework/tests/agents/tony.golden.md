---
agent: tony
path: agents/orchestrators/50-tony.md
description: Régression structurelle de tony

expect_name: tony
expect_type: custom-command
expect_model: opus

required_sections:
  - "Personnalité"
  - "Mission"
  - "Persistent Memory — Continuité Inter-Sessions"
  - "tony_user_preferences"
  - "tony_project_history"
  - "Phase 0 : Détection du Mode"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 25
---

# Justification — tony

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
