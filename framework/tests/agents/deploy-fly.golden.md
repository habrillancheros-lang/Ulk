---
agent: deploy-fly
path: agents/deploy/fly.md
description: Régression structurelle de deploy-fly

expect_name: deploy-fly
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Outils"
  - "Quand utiliser Fly.io"
  - "Phase 1 : Détection du projet"
  - "Phase 2 : Configuration"
  - "Phase 3 : Déploiement"
  - "Phase 4 : Configuration avancée"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 3
---

# Justification — deploy-fly

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
