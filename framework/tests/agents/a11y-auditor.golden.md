---
agent: a11y-auditor
path: agents/audit/06-a11y-auditor.md
description: Régression structurelle de a11y-auditor

expect_name: a11y-auditor
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Mission"
  - "Mode orchestré (contexte reçu)"
  - "Phase 1 : Reconnaissance"
  - "Phase 2 : Audit automatisé"
  - "Phase 3 : Vérifications WCAG"
  - "Phase 4 : Audit par composant"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 52
---

# Justification — a11y-auditor

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
