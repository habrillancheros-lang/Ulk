---
agent: strange
path: agents/docs/16-strange.md
description: Régression structurelle de strange

expect_name: strange
expect_type: custom-command
expect_model: opus

required_sections:
  - "Mission"
  - "Quand utiliser Strange vs shuri"
  - "Philosophie : Code-First, Doc-Second"
  - "Phase 1 : Reconnaissance du code"
  - "Phase 2 : Lecture du CLAUDE.md et de la doc existante"
  - "Phase 3 : Questions ciblées"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 14
---

# Justification — strange

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
