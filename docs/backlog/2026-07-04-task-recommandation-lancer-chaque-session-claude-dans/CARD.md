---
title: "Recommandation : lancer chaque session Claude dans son propre worktree"
type: task
status: wip
created: 2026-07-04
edited: 2026-07-04
issue: 228
description: "Carte générée depuis GH issue #228."
priority: P2
effort: M
tags: [ulk]
---

# Recommandation : lancer chaque session Claude dans son propre worktree

## Contexte

Généré automatiquement depuis [#228]() par `sync-issues.sh`.

Collision constatée entre sessions Claude lancées sur un même repo. Quand
plusieurs sessions agissent sur la même copie de travail, elles interfèrent
entre elles (modifications concurrentes, conflits). Observé en conditions
réelles le 2026-07-04 : pendant la session de traitement de cette carte,
`CLAUDE.md` et `registry.json` ont été modifiés par une session concurrente.

## Recommandation

Lancer chaque session Claude sur ce repo dans son propre **worktree git** —
chaque worktree isole le répertoire de travail, la branche courante, l'index
et les fichiers modifiés, tout en partageant le même dépôt `.git`.

## Périmètre (validé 2026-07-04)

Trois briques — wrapper CLI + hook de détection + doc :

1. **`ulk wt`** (Go, `framework/cli/cmd/wt.go` + tests) :
   - `ulk wt new <slug> [--branch] [--base] [--launch]` — crée
     `../<repo>-wt-<slug>` sur la branche `wt/<slug>` (frère du repo
     principal, résolu via `git rev-parse --git-common-dir` — fonctionne
     aussi depuis un worktree), `--launch` exec claude dedans.
   - `ulk wt list` — worktrees du repo courant.
   - `ulk wt done <slug> [--force] [--keep-branch]` — supprime le worktree.
     **Politique (choix Mathieu)** : on protège le TRAVAIL, pas la branche —
     un worktree sale bloque (`--force` pour passer outre) ; une branche non
     mergée survit (`git branch -d` fail-safe, signalé).
2. **Hook `worktree-guard`** (opt-in `--with-worktree-guard`) :
   SessionStart/SessionEnd, lockfiles `.ulk/sessions/<session_id>` (PID
   Claude via `$PPID` du wrapper), purge PID mort ou > 24h, avertissement
   propose-only si ≥ 1 autre session vivante partage l'arbre. Une session
   déjà dans un worktree lié ne locke pas et n'est pas avertie. 0 token hors
   collision. Fichiers : `framework/tools/hooks/worktree-guard.sh`,
   `.claude/hooks-examples/worktree-guard.json`, `HookModule` catalog.go.
3. **Doc** : `_shared/worktree-protocol.md` § Sessions interactives ·
   `_shared/claude-code-mastery.md` §1 (raccourci ulk wt) ·
   `.claude/rules/session-practices.md` (signal) ·
   `.claude/rules/install-reference.md` (flag) · `framework/agents/CLAUDE.md`
   (table _shared).

Alternatives natives documentées : outil `EnterWorktree` (la session s'isole
elle-même) et `git worktree add` manuel.

## Tâches

- [x] Détailler le périmètre
- [x] `ulk wt new|list|done` + 6 tests Go (suite complète verte)
- [x] Hook worktree-guard + fixture + module installateur + flag
- [x] Doc (protocole, mastery, session-practices, install-reference)
- [x] Review du diff (gate : 1 Critical `err` shadowé corrigé + test) puis merge → main (`d5a3bc39` + `39e81013`, merge no-ff, 390 tests Go verts post-merge)
- [ ] Fermer #228

## Definition of Done

- Issue [#228]() résolue et fermée
