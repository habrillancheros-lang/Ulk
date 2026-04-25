---
agent: deploy-cloudflare
path: agents/deploy/cloudflare.md
description: Régression structurelle de deploy-cloudflare

expect_name: deploy-cloudflare
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Mission"
  - "Phase 1 : Choix du Mode"
  - "Mode 1 : Cloudflare Pages"
  - "Mode 2 : Cloudflare Workers"
  - "Phase 3 : Bindings"
  - "Phase 4 : Custom Domains"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 0
---

# Justification — deploy-cloudflare

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
