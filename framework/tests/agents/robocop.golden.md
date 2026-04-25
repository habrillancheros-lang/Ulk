---
agent: robocop
path: agents/session/11-robocop.md
description: Régression structurelle du chasseur et correcteur d'erreurs

expect_name: robocop
expect_type: custom-command
expect_model: opus

required_sections:
  - "Core Capabilities"
  - "Workflow Phases"
  - "Error Type Patterns"
  - "Important Rules"
  - "Output Format"

required_patterns:
  - "gh"
  - "GitHub"
  - "Direct Fix Mode"
  - "GitHub Issue Mode"
  - "Investigation Mode"

forbidden_patterns:
  - "TODO:"
  - "FIXME:"
  - "XXX:"

min_table_rows: 3
---

# Justification — robocop

## Pourquoi ces invariants

- **5 modes (Direct Fix / GitHub Issue / Investigation / Prevention / Auto-Fix)** :
  robocop s'adapte au contexte de l'erreur. Si un mode disparaît, une catégorie
  entière de bugs (ex. ceux venant d'une GitHub Issue) ne peut plus être traitée
  par la voie optimale.
- **Intégration `gh`** : robocop lit les issues GitHub et peut les fermer après
  correction. Sans cette intégration, le workflow issue → fix → close est rompu —
  régression silencieuse (robocop "fixe" mais l'issue reste ouverte).
- **`Workflow Phases`** : pipeline de traitement d'erreur. Sans cette section,
  robocop improvise son ordre d'analyse, dégradant la reproductibilité des fixes.
- **`model: opus`** : robocop doit raisonner sur des erreurs ambiguës
  (stack traces complexes, interactions entre modules). Sonnet rate plus souvent
  le root cause sur les bugs multi-fichiers.
