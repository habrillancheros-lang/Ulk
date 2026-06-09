---
agent: picsou
path: agents/audit/56-picsou.md
description: Régression structurelle de l'agent coût unique (estimation + audit + killswitch)

expect_name: picsou
expect_type: custom-command
expect_model: opus

required_sections:
  - "Personnalité"
  - "Agent coût unique"
  - "Modes"
  - "A.1 — Reconnaissance technique"
  - "A.4 — Comparaison providers"
  - "B.1 — Audit du gaspillage (internalisé, read-only)"
  - "B.3 — Double confirmation (OBLIGATOIRE avant kill)"
  - "B.4 — Exécution du killswitch"
  - "Mode api-budget — Rapport mensuel tokens Claude"
  - "Intégration Bruce (Phase 5.1)"
  - "Règles impératives"

required_patterns:
  - "picsou"
  - "KILL CONFIRM"
  - "api-budget"
  - "detach-github"
  - "Vercel"
  - "Neon"

forbidden_patterns:
  - "TODO:"
  - "FIXME:"
  - "Tarantino"
  - "Kill Bill"
  - "subagent_type: cutkiller"
---

# Golden file — picsou (56)

Golden **manuel** (picsou ∈ MANUAL_AGENTS) — agent coût unique issu de la fusion
2026-06-09 des deux agents historiques (kill-waste + estimation 26).

Invariants protégés :

- **Persona Picsou purgé de Kill Bill / Tarantino** : `forbidden_patterns` bloque
  toute régression du persona vers l'ancien thème Tarantino. Picsou = Balthazar
  Picsou (avare avisé), pas l'assassin au sabre.
- **Autosuffisance (`subagent_type: cutkiller` interdit)** : cutkiller (51) a été
  archivé. Picsou doit internaliser l'audit read-only, jamais le déléguer à un
  agent qui n'existe plus.
- **Cycle coût complet** : estimation (A.1–A.5) + audit/kill (B.0–B.6) + budget
  tokens. Les sections requises couvrent les trois piliers.
- **`KILL CONFIRM` + double confirmation** : garde-fou destructif non négociable.
- **`model: opus`** : Picsou exécute des killswitch destructifs et analyse des
  coûts multi-providers — pas de downgrade.
