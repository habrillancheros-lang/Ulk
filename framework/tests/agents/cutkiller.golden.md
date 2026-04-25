---
agent: cutkiller
path: agents/audit/51-cutkiller.md
description: Régression structurelle de cutkiller

expect_name: cutkiller
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Tarification de référence (2026)"
  - "Phase 0 — Détection des plateformes"
  - "Phase 1 — Questions d'orientation"
  - "Phase 2 — Audit Vercel"
  - "Phase 3 — Audit Neon"
  - "Phase 4 — Audit GitHub Actions"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 17
---

# Justification — cutkiller

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
