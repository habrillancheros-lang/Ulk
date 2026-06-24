---
title: Polissage lint/format (gofmt, shebang hooks, validation target)
type: chore
status: done
assigned: vision
created: 2026-06-24
edited: 2026-06-24
description: 4 fichiers Go non gofmt, hardcode-check.sh utilise local sous sh, generate-commands.cjs require() dynamique non validé depuis --target.
priority: P3
effort: XS
tags: [ulk, code-quality, lint, format, hooks]
---

# Polissage lint/format

## Contexte

Audits vision (05) + ED-209 (52) du 2026-06-24 (findings **S2** + **S3** 🟡 + generate-commands.cjs CWE-22 🟡). Dette de propreté à faible risque, regroupée en une passe.

## Tâches

- [x] `gofmt -w` : `launcher.go` + `install_deps.go` (les autres — clean.go/html.go/model.go — déjà formatés dans les cartes précédentes). `gofmt -l framework/cli/` = vide.
- [x] Check `gofmt -l framework/cli/` ajouté en pre-commit (étape 4, échoue si non vide) + copie `.git/hooks/` synchronisée
- [x] `hardcode-check.sh` : shebang → `#!/usr/bin/env bash` (SC3043 `local`) + `pre-commit` l'invoque via `bash`. Exemption `.claude/hooks-examples/` **déjà présente** (ligne 28, faite antérieurement) — rien à ajouter.
- [x] `generate-commands.cjs:loadAdapter` : guard `^[a-z0-9-]+$` avant le `require()` dynamique (CWE-22) — testé : `--target='../evil'` rejeté
- [x] `model.go:loadSnapshot` délègue à `collectSnapshot()` (html.go) — supprime la duplication **et** récupère `StatusOK` + `Cache` (l'ancien chemin TUI avait encore le pattern silencieux)

## Definition of Done

- `gofmt -l framework/cli/` → sortie vide · check en pre-commit
- `hardcode-check.sh` en bash sans warning ShellCheck SC3043
- `generate-commands.cjs` valide `--target` avant `require()`
- `go test ./...` + cheatheet tests verts
