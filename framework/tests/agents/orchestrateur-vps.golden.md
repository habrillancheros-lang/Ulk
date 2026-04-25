---
agent: orchestrateur-vps
path: agents/vps/00-orchestrateur.md
description: Régression structurelle de orchestrateur-vps

expect_name: orchestrateur-vps
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Responsabilités principales"
  - "Agents disponibles"
  - "Niveaux de validation"
  - "Patterns d'orchestration"
  - "Workflow général"
  - "Scénarios courants"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 0
---

# Justification — orchestrateur-vps

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
