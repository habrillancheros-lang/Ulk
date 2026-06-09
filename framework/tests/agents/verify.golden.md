---
agent: verify
path: agents/session/65-verify.md
description: Régression structurelle de l'agent de conformance spec↔code

expect_name: verify
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Output Style"
  - "Cibles supportées"
  - "Pipeline"
  - "Codes de sortie"
  - "Heuristiques (résumé)"
  - "Anti-patterns interdits"
  - "Commandes utilisateur"
  - "Câblage avec les autres agents"

required_patterns:
  - "Completeness"
  - "Correctness"
  - "Coherence"
  - "CRITICAL"
  - "WARNING"
  - "SUGGESTION"
  - "_shared/verify-protocol.md"
  - "_shared/faru-protocol.md"
  - "docs/audits/verify-"

forbidden_patterns:
  - "TODO:"
  - "FIXME:"
---

# Justification — verify

## Pourquoi ces invariants

- **Matrice 3D** (Completeness × Correctness × Coherence) : l'absence d'une dimension
  casse le contrat utilisateur et rend le rapport incomparable entre runs.
- **3 sévérités** (CRITICAL / WARNING / SUGGESTION) : nécessaires pour le câblage dans
  2b3 (4.7), bruce (5.0) et task-runner (3.1.5) — chaque outil consomme CRITICAL comme
  signal de blocage.
- **Référence verify-protocol.md** : les règles de scoring sont externalisées ; si la
  référence disparaît, l'agent dérègle silencieusement.
- **Output path `docs/audits/verify-`** : convention de nommage stable consommée par
  les agents aval (2b3 agrège par glob).
