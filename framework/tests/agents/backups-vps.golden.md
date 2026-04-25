---
agent: backups-vps
path: agents/vps/08-backups.md
description: Régression structurelle de backups-vps

expect_name: backups-vps
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Outils et capacités"
  - "Dépendances"
  - "Responsabilités"
  - "Stratégie de sauvegarde 3-2-1"
  - "Script de backup PostgreSQL"
  - "Script de backup MySQL"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 3
---

# Justification — backups-vps

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
