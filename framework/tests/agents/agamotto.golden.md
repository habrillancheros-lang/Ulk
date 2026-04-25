---
agent: agamotto
path: agents/docs/17-agamotto.md
description: Régression structurelle de agamotto

expect_name: agamotto
expect_type: custom-command
expect_model: opus

required_sections:
  - "Mission"
  - "Quand utiliser Agamotto"
  - "Philosophie : Design-First, Doc-Second"
  - "Phase 1 : Detection de la source design"
  - "Phase 2 : Lecture de la documentation existante"
  - "Phase 3 : Questions ciblees"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 7
---

# Justification — agamotto

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
