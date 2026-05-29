---
agent: loki
path: agents/orchestrators/74-loki.md
description: Régression structurelle de l'explorateur overnight (dream mode)

expect_name: loki
expect_type: custom-command

required_sections:
  - "Pipeline"
  - "Règles strictes"
  - "Personnalité"

required_patterns:
  - "Phase 0"
  - "Phase 1"
  - "Phase 2"
  - "Phase 3"
  - "Phase 4"
  - "Phase 5"
  - "CARD.md"
  - "docs/backlog"
  - "impact"
  - "effort"
  - "risque"
  - "score"
  - "godspeed"
  - "sargeras"
  - "shuri"
  - "Quick wins"
  - "permissions"
  - "thor"

forbidden_patterns:
  - "git commit"
  - "git push"
  - "PR draft"
  - "merge"

min_table_rows: 3
---

# Justification — loki

## Pourquoi ces invariants

- **Pipeline 0 → 5 strict** : Loki explore avant de spécifier. L'ordre
  scan → audit → explore → ideate → spec évite les CARD.md sans fondation factuelle.
- **Score obligatoire** : impact × effort × risque doit toujours être présent.
  Sans scoring, les findings ne sont pas priorisables par Thor.
- **permissions: scoped-write** : Loki ne touche que docs/backlog/ et docs/audits/.
  C'est la garantie que le mode dream ne modifie jamais de code source.
- **Forbidden git commit/push** : Loki est read-only sur le code. Si ces patterns
  apparaissent dans l'agent, c'est une régression critique.
- **Pont Thor** : la section workflow Loki → Thor doit rester explicite pour
  que les utilisateurs comprennent comment passer de l'exploration à l'exécution.
- **Max 10 cards** : filtrer par score, qualité > quantité. Sans ce cap,
  Loki peut générer 30 CARD.md inutilisables qui polluent le backlog.
