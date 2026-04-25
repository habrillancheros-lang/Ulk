---
agent: sensei
path: agents/session/38-sensei.md
description: Régression structurelle de sensei

expect_name: sensei
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Outils"
  - "Personnalité"
  - "Phase 1 : Évaluation"
  - "Phase 2 : Modes d'Explication"
  - "📖 Explication : [nom du fichier/fonction]"
  - "📝 Explication PR #[N] : [Titre]"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 14
---

# Justification — sensei

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
