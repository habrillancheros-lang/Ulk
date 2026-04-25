---
agent: blackemperor
path: agents/orchestrators/18-blackemperor.md
description: Régression structurelle de blackemperor

expect_name: blackemperor
expect_type: custom-command
expect_model: opus

required_sections:
  - "Outils"
  - "Modes"
  - "Phase 0 : Todo Check (Universelle — tous les modes)"
  - "Mode: AUDIT (audit-complet)"
  - "Mode: LEGACY (legacy-revival)"
  - "Mode: RELEASE (pre-release)"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 41
---

# Justification — blackemperor

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
