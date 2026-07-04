---
title: "ledger.sh: MAIN_REPO tombe à / (root) quand git rev-parse --git-common-dir échoue"
type: fix
status: todo
created: 2026-07-04
edited: 2026-07-04
issue: 229
description: "Carte générée depuis GH issue #229."
priority: P2
effort: M
tags: [ulk]
---

# ledger.sh: MAIN_REPO tombe à / (root) quand git rev-parse --git-common-dir échoue

## Contexte

Généré automatiquement depuis [#229](https://github.com/izo/Ulk/issues/229) par `sync-issues.sh`.

## Description

Dans `framework/tools/subagent-handoff/ledger.sh` (nouveau fichier, commit `daf7cc2`), la résolution worktree-safe de `MAIN_REPO` a un bug de fallback :

```bash
MAIN_REPO=$(cd "$(git rev-parse --git-common-dir 2>/dev/null)/.." && pwd) 2>/dev/null || MAIN_REPO=$(pwd)
```

Quand `git rev-parse --git-common-dir` échoue (sortie vide), le subshell exécute `cd "/.."` → **`/`** (root), et `pwd` retourne `/`. Le subshell exit 0, donc `|| MAIN_REPO=$(pwd)` **n****est jamais atteint**.

## Impact

- Le ledger écrit sur `/.ulk-reports/subagents.jsonl` au lieu du répertoire du repo
- Selon les permissions, écriture silencieuse à la racine ou PermissionError sans message clair
- Le bug ne se déclenche que dans un contexte dégradé (repo corrompu, hors worktree, git non disponible), mais le résultat est particulièrement dangereux : **écriture à la racine du filesystem**

## Correction suggérée

```bash
MAIN_REPO=$(git rev-parse --git-common-dir 2>/dev/null && cd "$(git rev-parse --git-common-dir)/.." && pwd) || MAIN_REPO=$(pwd)
```

## Détection

Analyse automatique du 2026-07-04 — cron audit des 36 commits des dernières 24h.

## Tâches

- [ ] Détailler le périmètre

## Definition of Done

- Issue [#229](https://github.com/izo/Ulk/issues/229) résolue et fermée
