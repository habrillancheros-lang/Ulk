---
agent: routine
path: agents/routines/53-routine.md
description: Régression structurelle de routine

expect_name: routine
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Phase 0 : Détection du contexte"
  - "Phase 1 : Questionnaire (max 5 questions)"
  - "Phase 2 : Lecture de l'agent source"
  - "Phase 3 : Génération du prompt self-contained"
  - "Objectif"
  - "Périmètre"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 3
---

# Justification — routine

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
