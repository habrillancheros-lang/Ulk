---
agent: deploy-docker
path: agents/deploy/docker.md
description: Régression structurelle de deploy-docker

expect_name: deploy-docker
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Mission"
  - "Phase 1 : Détection Stack"
  - "Phase 2 : Dockerfile Generation"
  - "Phase 3 : docker-compose.yml"
  - "Phase 4 : Build & Deploy"
  - "Phase 5 : .dockerignore"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 0
---

# Justification — deploy-docker

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
