---
title: Polissage lint/format (gofmt, shebang hooks, validation target)
type: chore
status: todo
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

- [ ] `gofmt -w` sur les 4 fichiers non conformes : `framework/cli/cmd/clean.go`, `tui/dashboard/html.go`, `tui/dashboard/model.go`, `tui/launcher.go`
- [ ] Ajouter un check `gofmt -l` en pre-commit (échouer si sortie non vide)
- [ ] `scripts/hooks/hardcode-check.sh:22,30` — `local` sous `#!/bin/sh` (SC3043) → passer le shebang en `#!/usr/bin/env bash` (cohérence avec `sentinel.sh` déjà en bash) ; ajouter une exemption fichier JSON (`.claude/hooks-examples/simplify-ignore.json:5` — `_upstream` URL attribution légitime, JSON ne supporte pas `# nocheck`)
- [ ] `framework/cheatheet/generate-commands.cjs:93` — CWE-22 : valider l'entrée `--target` (`^[a-z0-9-]+$`) avant le `require()` dynamique de l'adapter
- [ ] `framework/cli/tui/dashboard/model.go:926-927` — réutiliser `collectSnapshot()` (html.go:46) au lieu de dupliquer la collecte du snapshot

## Definition of Done

- `gofmt -l framework/cli/` → sortie vide · check en pre-commit
- `hardcode-check.sh` en bash sans warning ShellCheck SC3043
- `generate-commands.cjs` valide `--target` avant `require()`
- `go test ./...` + cheatheet tests verts
