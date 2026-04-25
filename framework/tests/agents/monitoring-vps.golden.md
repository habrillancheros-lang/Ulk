---
agent: monitoring-vps
path: agents/vps/07-monitoring.md
description: Régression structurelle de monitoring-vps

expect_name: monitoring-vps
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Responsabilités"
  - "Outils et capacités"
  - "Dépendances"
  - "Solutions de monitoring"
  - "Alertes via Healthchecks.io"
  - "Centralisation des logs avec Loki"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 5
---

# Justification — monitoring-vps

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
