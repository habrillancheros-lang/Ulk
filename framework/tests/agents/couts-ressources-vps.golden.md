---
agent: couts-ressources-vps
path: agents/vps/09-couts-ressources.md
description: Régression structurelle de couts-ressources-vps

expect_name: couts-ressources-vps
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Outils et capacités"
  - "Dépendances"
  - "Responsabilités"
  - "Analyse des ressources"
  - "Limites de ressources Docker"
  - "Script d'optimisation"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 2
---

# Justification — couts-ressources-vps

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
