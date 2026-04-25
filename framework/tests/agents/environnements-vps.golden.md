---
agent: environnements-vps
path: agents/vps/15-environnements.md
description: Régression structurelle de environnements-vps

expect_name: environnements-vps
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Outils et capacités"
  - "Dépendances"
  - "Structure recommandée"
  - "Configuration par environnement"
  - "Réseaux Docker isolés"
  - "docker-compose par environnement"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 2
---

# Justification — environnements-vps

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
