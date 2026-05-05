---
agent: frodo
path: agents/audit/62-frodo.md
description: Régression structurelle de l'auditeur générationnel ulk

expect_name: frodo
expect_type: custom-command
expect_model: opus

required_sections:
  - "Mission"
  - "Phase 0 — Détection projet (skip si `CONTEXTE PROJET:` reçu)"
  - "Phase 1 — Mode interactif (cadrage)"
  - "Phase 2 — Chargement de la skill"
  - "Phase 3 — Inventaire (skill Phase 1)"
  - "Phase 4 — Collecte de signaux par dimension (skill Phase 2)"
  - "Phase 5 — Scoring (skill Phase 3)"
  - "Phase 6 — Frictions & recommandations (skill Phases 4-5)"
  - "Phase 7 — Production des livrables"
  - "Format de sortie obligatoire (rapport markdown)"
  - "Mode orchestré (`CONTEXTE PROJET:` reçu)"
  - "Règles absolues"
  - "Quand NE PAS utiliser Frodo"
  - "Handoff Matrix"
  - "Démarrage"
  - "Intégration"

required_patterns:
  - "docs/generational-audit/"
  - "Boomers"
  - "Gen X"
  - "Millennials"
  - "Gen Z"
  - "Gen Alpha"
  - "ui-patterns"
  - "interaction-models"
  - "accessibility"
  - "content-density"
  - "trust-signals"
  - "docs/audits/frodo-YYYY-MM-DD.md"
  - "docs/audits/frodo-YYYY-MM-DD.json"
  - "audit-schema.json"
  - "validate.py"
  - "AskUserQuestionTool"
  - "Pas d'invention de signaux"
  - "essentialisation"
  - "agathe (60)"
  - "mathieu (61)"
  - "Stark (58)"
  - "a11y-auditor"
  - "shuri (01)"

forbidden_patterns:
  - "TODO:"
  - "FIXME:"
  - "XXX:"
  - "model: sonnet"

min_table_rows: 20
---

# Justification — frodo

## Pourquoi ces invariants

- **5 cohortes nommées** (Boomers, Gen X, Millennials, Gen Z, Gen Alpha) : si
  une seule disparaît, le contrat de l'agent est brisé. Le scoring est
  5×5 par construction.
- **5 dimensions nommées** (ui-patterns, interaction-models, accessibility,
  content-density, trust-signals) : pondération fixée (20/20/25/20/15) ; perdre
  une dimension casse le calcul du score /100.
- **`docs/generational-audit/` référencé** : Frodo n'est qu'un thin wrapper
  sur la skill. Si le chemin disparaît du prompt, l'agent perd sa source de
  vérité et risque d'inventer des critères.
- **Deux livrables imposés** (`.md` + `.json` + `validate.py`) : la sortie
  JSON doit rester exploitable par d'autres outils. Si la validation
  schémas saute, le contrat machine se dégrade.
- **`AskUserQuestionTool`** : Frodo demande marché géo + cible avant de
  scorer. Sans cette étape, il fait des hypothèses occidentales par défaut.
- **`Pas d'invention de signaux` + `essentialisation`** : règles absolues
  contre la dérive « les Gen Z préfèrent X ». Si elles disparaissent, le
  rapport perd sa rigueur épistémique.
- **Connexions inter-agents** (agathe 60, mdr 61, Stark 58, a11y-auditor 06,
  shuri 01) : Frodo n'est pas isolé — il pointe explicitement vers les
  agents qui prennent le relais selon le finding. Si ces handoffs sautent,
  Frodo devient un cul-de-sac.
- **`model: opus`** : Frodo synthétise 5 cohortes × 5 dimensions + sources
  multiples ; un downgrade en sonnet dégraderait la qualité des
  recommandations triées par impact/effort.

## Quand mettre à jour ce golden

- Ajout d'une 6e dimension ou cohorte → mettre à jour les `required_patterns`
  ET `docs/generational-audit/criteria/` ou `references/` dans le même commit.
- Renommage de phase (« Phase 4 » → « Phase 4 — Collecte ») → mettre à jour
  `required_sections`.
- Changement de chemin de sortie (`docs/audits/frodo-*` → autre) → bouger en
  parallèle dans `framework/agents/CLAUDE.md` § File Outputs.
