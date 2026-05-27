---
agent: hardcode
path: agents/audit/72-hardcode.md
description: Régression structurelle de l'agent d'audit de données hardcodées

expect_name: hardcode
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Phase 0 — Contexte & Scope"
  - "Phase 1 — Scan des 4 Types"
  - "Phase 2 — Analyse & Rapport"
  - "Phase 3 — Fix automatique"
  - "Phase 4 — Recommandations post-audit"

required_patterns:
  - "secrets"
  - "magic"
  - "PII"
  - "nocheck"
  - "hardcode-ok"
  - ".env"
  - "constants"
  - "docs/audits/hardcode-"
  - "ed209"
  - "# nocheck"

forbidden_patterns:
  - "TODO:"
  - "FIXME:"
  - "git add -A"
  - "git add ."
---

# Justification — hardcode

## Pourquoi ces invariants

- **4 types de Phase 1** : Secrets, Config env, Magic numbers, PII — le cœur
  de l'agent. En supprimer un laisse passer une catégorie entière.
- **Pragma `# nocheck`** : mécanisme de bypass obligatoire en mode strict.
  Sans lui, le hook est inutilisable sur les projets avec des cas légitimes.
- **`.env` et `constants`** : les deux destinations de fix standard.
  L'agent doit toujours proposer ces migrations.
- **Rapport `docs/audits/hardcode-`** : convention de nommage ulk.
  Si elle change, les scripts de CI Guard ne trouvent plus les rapports.
- **Distinction ed209** : table obligatoire pour éviter la confusion entre
  hardcode (données en dur) et ed209 (OWASP/injection/auth).
