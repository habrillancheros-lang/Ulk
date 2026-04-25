---
agent: deploy-netlify
path: agents/deploy/netlify.md
description: Régression structurelle de deploy-netlify

expect_name: deploy-netlify
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Mission"
  - "Phase 1 : Détection"
  - "Phase 2 : Configuration"
  - "Phase 3 : Déploiement"
  - "Phase 4 : Configuration Post-Déploiement"
  - "Phase 5 : Rapport"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 0
---

# Justification — deploy-netlify

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
