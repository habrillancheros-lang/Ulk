---
title: CI Go CLI — root cause des failures préexistantes
type: task
status: todo
assigned: task-runner
description: Identifier et corriger les failures Go CLI préexistantes dans la CI (non-regression PRs #158/#160) — retirer les steps diagnostic une fois résolu
created: 2026-05-18
edited: 2026-05-18
links: []
priority: medium
effort: S
tags: [ulk, ci, go, cli]
---

# CI Go CLI — root cause des failures préexistantes

**CI-GO-FOLLOWUP** · [P2]

PRs #158 et #160 mergent avec failures Go CLI préexistantes (non régression liée à ces PRs).

3 commits diagnostic ajoutés sur la branche caveman-shrink :
- `4c72da6` — placeholder `main_test.go` pour covdata
- `e855f2a` — gate coverage tolérant aux exit-codes
- `4b3f6bd` — `set -x` + `go test -v` + step diagnostic

## Reste à faire

1. **Lire les logs verbose** du prochain run CI sur `main` après merge #160
2. **Identifier** le test/package qui exit ≠ 0
3. **Corriger** la cause racine
4. **Retirer** la step diagnostic et le `set -x` une fois résolu (conserver uniquement le placeholder + gate robuste)

## Critères de done

- [ ] Logs CI lus, root cause identifiée (`test X` dans `package Y`)
- [ ] Fix appliqué
- [ ] Steps diagnostic retirés (`set -x`, step verbose)
- [ ] CI verte sur `main` (tous tests Go passants)
- [ ] Commit propre sans debug artifacts
