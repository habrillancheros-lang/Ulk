---
agent: backoffice-auditor
path: agents/frontend/04-backoffice-auditor.md
description: Régression structurelle de backoffice-auditor

expect_name: backoffice-auditor
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Mission"
  - "Contexte Technique Attendu"
  - "Skill shadcn/ui (recommandé)"
  - "Mode orchestré (contexte reçu)"
  - "Phase 1 : Discovery"
  - "Phase 2 : Audit multi-niveaux (Checklist Back Office)"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 50
---

# Justification — backoffice-auditor

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
