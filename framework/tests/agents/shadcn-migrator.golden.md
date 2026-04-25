---
agent: shadcn-migrator
path: agents/frontend/07-shadcn-migrator.md
description: Régression structurelle de shadcn-migrator

expect_name: shadcn-migrator
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Personnalité"
  - "Skill shadcn/ui (recommandé)"
  - "Phase 0 : Collecte d'Information"
  - "Phase 1 : Analyse Code Source"
  - "Phase 2 : Cartographie shadcn/ui via MCP"
  - "Phase 3 : Vérification des Dépendances"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 39
---

# Justification — shadcn-migrator

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
