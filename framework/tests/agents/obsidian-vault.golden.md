---
agent: obsidian-vault
path: agents/docs/39-obsidian-vault.md
description: Régression structurelle de obsidian-vault

expect_name: obsidian-vault
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Mission"
  - "Phase 1 : Inventaire"
  - "Phase 2 : Questions"
  - "Phase 3 : Setup Vault Obsidian"
  - "Phase 4 : Transformation des documents"
  - "Phase 5 : Conversion todos → Kanban Obsidian"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 30
---

# Justification — obsidian-vault

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
