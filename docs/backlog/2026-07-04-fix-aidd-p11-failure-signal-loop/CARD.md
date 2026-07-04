---
title: "AIDD P11 — Boucle échec→signal systémique (feedback-loop + behavioral evals)"
type: fix
status: todo
created: 2026-07-04
edited: 2026-07-04
description: "Gaps #3 et #4 audit AIDD — la boucle détection→patch des échecs IA est opt-in ou manuelle."
priority: P2
effort: S
tags: [ulk, aidd]
---

# AIDD P11 — Boucle échec→signal systémique (feedback-loop + behavioral evals)

## Contexte

Carte fille de l'audit `docs/audits/aidd-alignment-2026-07-04.md` (issue #232), gaps #3 + #4 (Qualité).

**P11 Treat AI failure as a signal 🟠** — la posture existe en doctrine (`/rewind`, robocop),
mais la boucle *systémique* est fragile :
- `framework/agents/audit/69-feedback-loop.md:36` — `exit 1` net si `accountability.jsonl`
  absent, alors que les patterns 1 (commits revertés) et 4 (sessions abandonnées) n'ont
  besoin que de git
- `_shared/model-policy.md:255` — behavioral evals live manuels, absents de tout gate ;
  le run **mock** (`framework/tests/agents-behavioral/`) ne tourne pas en pre-push

## Tâches

- [ ] Dégradation gracieuse de feedback-loop sans `accountability.jsonl` : patterns git-only (1 & 4) exécutés, patterns 2 & 3 signalés « nécessite --with-accountability »
- [ ] Câbler feedback-loop en routine planifiée mensuelle (`routine 53` / `_shared/routines-protocol.md`)
- [ ] Ajouter le run mock des behavioral evals (`agents-behavioral/eval-runner.test.mjs`) à `scripts/hooks/pre-push` (le live reste manuel à chaque sortie de modèle)

## Definition of Done

- `feedback-loop` produit un rapport utile sur un repo sans accountability (patterns git-only)
- Le pre-push versionné exécute les behavioral evals mock ; hook installé resynchronisé
- Audit AIDD P11 repasserait 🟢
