---
title: CI minimal test.yml OU full-local formalisé (--no-verify loggué)
type: chore
status: todo
assigned: task-runner
description: Régression structurelle n°1 du sargeras 2026-07-04 (Infra 6/10, −1.0) — depuis ef8de6f7 « full local », zéro CI cloud et gate 100% local bypassable par git push --no-verify sans trace. Trancher entre rétablir un test.yml minimal (go test + node --test + biome sur PR) ou formaliser la doctrine full-local avec bypass loggué.
created: 2026-07-04
edited: 2026-07-04
links:
  - "[[2026-07-04-CHORE-govulncheck-gate-deps]]"
priority: high
effort: M
tags: [ci, infra, sargeras, gate]
---

# CI minimal OU full-local formalisé

Source : `docs/audits/sargeras-2026-07-04.md` § 8 Infrastructure (P1, top action #2).

Depuis `ef8de6f7` (« full local »), `.github/` ne contient plus que FUNDING.yml +
ISSUE_TEMPLATE. Le gate qualité repose entièrement sur `.git/hooks/pre-push` —
bypassable par `git push --no-verify` **sans journalisation**, et vulnérable au
désync hooks déjà observé en multi-sessions (pattern récurrent, cf. mémoire).

## Décision à trancher (AskUserQuestion avant build)

**Option A — CI minimal cloud** : `test.yml` sur PR + push main (go test ./... ·
node --test framework/tests/ · biome check · check-doc-counts.cjs). Filet
indépendant de la machine locale.

**Option B — full-local formalisé** : doctrine écrite dans `_shared/` +
journalisation des bypass (`--no-verify` → `.ulk-reports/sentinel-log.jsonl`) +
resync automatique `.git/hooks/` en SessionStart.

## Critères de done

- [ ] Décision A ou B actée et documentée (WHY dans la carte)
- [ ] Si A : workflow vert sur une PR de test
- [ ] Si B : bypass loggué démontré + resync hooks automatisé
- [ ] Le sargeras suivant ne peut plus citer « bypass non loggué »
