---
agent: minitel
path: agents/audit/67-minitel.md
description: Régression structurelle de minitel

expect_name: minitel
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Personnalité"
  - "Les 4 standards qualité (socle ux-writing)"
  - "Ton & Style (minitel qui parle)"
  - "Mode orchestré (contexte reçu)"
  - "La skill `ux-writing` (dépendance)"
  - "Source de vérité — `docs/voice.md` + `docs/design.md`"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 27
---

# Justification — minitel

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
