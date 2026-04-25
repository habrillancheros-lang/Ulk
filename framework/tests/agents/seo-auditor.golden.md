---
agent: seo-auditor
path: agents/audit/32-seo-auditor.md
description: Régression structurelle de seo-auditor

expect_name: seo-auditor
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Mission"
  - "Contexte 2025-2026"
  - "Mode orchestré (contexte reçu)"
  - "Phase 1 : Reconnaissance"
  - "Phase 2 : Audit SEO Technique"
  - "Phase 3 : Audit SEO On-Page"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 21
---

# Justification — seo-auditor

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
