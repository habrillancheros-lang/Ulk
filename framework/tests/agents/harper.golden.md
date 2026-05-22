---
agent: harper
path: agents/audit/66-harper.md
description: Régression structurelle de l'adversarial reviewer ulk

expect_name: harper
expect_type: custom-command
expect_model: opus

required_sections:
  - "Phase 0 — Périmètre de review"
  - "Phase 1 — Configuration de la compétition"
  - "Phase 2 — Spawn parallèle des reviewers adversariaux"
  - "Phase 3 — Collecte, dédoublonnage, ranking"
  - "Phase 4 — Format de sortie obligatoire"
  - "Phase 5 — Codes de sortie"
  - "Variantes & paramètres"
  - "Règles absolues"
  - "Quand NE PAS utiliser Harper"
  - "Câblage avec les autres agents"
  - "Notes de portage"

required_patterns:
  - "Task tool"
  - "subagent_type"
  - "general-purpose"
  - "parallèle"
  - "compétition"
  - "carrot"
  - "cookie"
  - "fresh eyes"
  - "AskUserQuestion"
  - "CRITICAL"
  - "WARNING"
  - "MINOR"
  - "Dédoublonnage"
  - "Spawn parallèle obligatoire"
  - "Pas d'auto-review"
  - "Pas de fix"
  - "docs/audits/harper-"
  - "sargeras"
  - "verify"
  - "ed209"
  - "robocop"
  - "2b3"
  - "bruce"
  - "Jesse Vincent"
  - "Harper Reed"
  - "blog.fsck.com"

forbidden_patterns:
  - "TODO:"
  - "FIXME:"
  - "XXX:"
  - "model: sonnet"

min_table_rows: 8
---

# Justification — harper

## Pourquoi ces invariants

- **5 phases nommées (0 → 5)** : harper est un pipeline strict
  scope → config → spawn → collect → format → exit. Perdre une phase
  casse soit la qualité (pas de dédoublonnage = doublons reportés), soit
  l'orchestration (pas de codes de sortie = pas d'intégration CI).
- **`Spawn parallèle obligatoire`** : c'est *la* règle non-négociable.
  Lancer les reviewers en séquence détruit l'indépendance — bénéfice nul,
  coût × N. Si cette règle disparaît, harper devient une review séquentielle
  déguisée.
- **`carrot` + `cookie` + `fresh eyes`** : trois leviers psychologiques de la
  méthode (compétition performative + reformulation neutre). Sans eux,
  harper n'est plus la même technique, juste un "code-review" générique.
- **3 sévérités CRITICAL / WARNING / MINOR** : grille standard ulk
  (cf. base-rules.md + verify-protocol.md). Doit rester alignée sur les
  autres auditeurs pour que les rapports soient comparables.
- **`Pas d'auto-review` + `Pas de fix`** : délimitations strictes du rôle.
  Sans elles, harper dérive soit en clone de sargeras (audit projet entier),
  soit en clone de robocop (qui fixe). Les deux ruinent sa proposition de
  valeur unique.
- **`AskUserQuestion`** : périmètre ambigu = sélection utilisateur obligatoire
  (héritage base-rules.md). Sans cette règle, harper review n'importe quoi
  par défaut — pire que pas de review.
- **Connexions explicites (sargeras, verify, ed209, robocop, 2b3, bruce)** :
  harper n'est pas un cul-de-sac. Il pointe vers les agents qui prennent le
  relais selon le finding. Si ces handoffs sautent, harper devient orphelin.
- **Crédit `Jesse Vincent` + `Harper Reed` + URL** : convention ulk pour les
  agents portés depuis un travail externe (cf. verify → opsx/Fission-AI,
  frodo → audit générationnel). Sans crédit, on perd la traçabilité de la
  source.
- **`model: opus`** : harper orchestre N reviewers parallèles, dédoublonne
  les findings, gère les divergences. Un downgrade sonnet dégraderait la
  qualité du dédoublonnage (qui est sémantique, pas mécanique).

## Quand mettre à jour ce golden

- Ajout d'une 6e phase → `required_sections` (et CLAUDE.md doit suivre).
- Changement du chemin de sortie (`docs/audits/harper-*` → autre) → bouger
  en parallèle dans `framework/agents/CLAUDE.md` § File Outputs.
- Renommage / suppression d'une variante (`--reviewers`, `--stick`,
  `--specialized`, `--silent`, `--report`) → garder les exemples vivants.
- Ajout d'un câblage agent (ex: harper appelé par un nouvel orchestrateur)
  → ajouter au tableau "Câblage avec les autres agents" ET au required_pattern.
