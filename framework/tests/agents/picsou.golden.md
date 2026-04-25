---
agent: picsou
path: agents/audit/26-picsou.md
description: Régression structurelle de picsou

expect_name: picsou
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Personnalité"
  - "Mission"
  - "Phase 1 : Reconnaissance Technique"
  - "Phase 2 : Questions Utilisateur"
  - "Phase 3 : Calcul des Besoins"
  - "Phase 4 : Comparaison Providers"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 50
---

# Justification — picsou

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
