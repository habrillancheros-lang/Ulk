---
agent: project-decomposer
path: agents/orchestrators/35-project-decomposer.md
description: Régression structurelle de project-decomposer

expect_name: project-decomposer
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Mission"
  - "Mode orchestré (contexte reçu)"
  - "Phase 1 : Comprendre le projet"
  - "Phase 2 : Clarifier"
  - "Phase 3 : Décomposer et générer"
  - "Étape N : [Titre] [emoji catégorie]"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 8
---

# Justification — project-decomposer

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
