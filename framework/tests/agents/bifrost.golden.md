---
agent: bifrost
path: agents/sync/21-bifrost.md
description: Régression structurelle de bifrost

expect_name: bifrost
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Mission"
  - "Prérequis communs"
  - "Phase I1 : Collecte"
  - "Phase I2 : Consolidation"
  - "Phase I3 : Génération"
  - "Vue d'ensemble"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 28
---

# Justification — bifrost

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
