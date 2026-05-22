---
agent: minitel
path: agents/audit/67-minitel.md
description: Régression structurelle de l'UX writer ulk (microcopy + voice & tone)

expect_name: minitel
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Personnalité"
  - "Les 4 standards qualité (socle ux-writing)"
  - "Ton & Style (minitel qui parle)"
  - "La skill `ux-writing` (dépendance)"
  - "Mode 1 — write (générer la microcopy)"
  - "Mode 2 — audit (revue de la copy UI existante)"
  - "Mode 3 — voice (établir le voice & tone)"
  - "Mode 4 — localize (adaptation FR ⇄ EN, jargon-free)"
  - "Patterns de microcopy (lexique de référence)"
  - "Coexistence & Handoff Matrix"
  - "Règles Absolues"

required_patterns:
  - "ux-writing"
  - "Purposeful"
  - "Conversational"
  - "microcopy"
  - "Chaque mot a un job"
  - "On écrit pour le lecteur"
  - "docs/voice.md"
  - "docs/audits/minitel-"
  - "Le placeholder n'est pas un label"

forbidden_patterns:
  - "TODO:"
  - "FIXME:"
  - "XXX:"
  - "model: opus"

min_table_rows: 40
---

# Justification — minitel

## Pourquoi ces invariants

- **`Les 4 standards qualité`** : socle de la skill `ux-writing` (Purposeful ·
  Concise · Conversational · Clear) et grille de lecture permanente de minitel.
  Leur disparition viderait l'agent de sa méthode.
- **4 modes (write/audit/voice/localize)** : le contrat minitel. `write` génère,
  `audit` note l'existant, `voice` pose le voice chart, `localize` adapte FR/EN
  sans calque. En perdre un détruit une posture entière.
- **`La skill ux-writing (dépendance)`** : minitel s'appuie sur une skill externe
  déclarée dans `skills-sources.json`. La section garantit que la dépendance et
  son install (`ulk skills update`) restent documentées.
- **`expect_model: sonnet` + `model: opus` interdit** : minitel est une tâche de
  contenu focalisée → sonnet. Un glissement vers opus alourdirait inutilement les
  invocations.
- **`docs/voice.md` / `docs/audits/minitel-`** : les deux livrables canoniques
  (voice chart maintenu + rapport d'audit scoré). Leur présence garantit que la
  source de vérité voice et le chemin de rapport ne dérivent pas.
- **`Le placeholder n'est pas un label`** : règle-signature anti-pattern de
  formulaire. Sa disparition signalerait un appauvrissement du lexique microcopy.
- **`Chaque mot a un job` / `On écrit pour le lecteur`** : les deux devises du
  personnage (reader-first + concision disciplinée). Le cœur de l'identité.

## Volume tableaux ≥ 40

minitel a : 4 standards (tableau), repères/benchmarks, livrable copy (write),
grille d'audit 5 axes, voice chart + tone + lexique, table de localisation,
types d'erreurs (4 lignes), handoff matrix (8 lignes). 40 est conservateur.
