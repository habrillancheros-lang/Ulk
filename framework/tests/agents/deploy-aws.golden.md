---
agent: deploy-aws
path: agents/deploy/aws.md
description: Régression structurelle de deploy-aws

expect_name: deploy-aws
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Mission"
  - "Phase 1 : Choix de Stratégie"
  - "Stratégie 1 : S3 + CloudFront (Sites Statiques)"
  - "Stratégie 2 : ECS Fargate (Containers)"
  - "Stratégie 3 : Elastic Beanstalk"
  - "CI/CD with GitHub Actions"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 0
---

# Justification — deploy-aws

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
