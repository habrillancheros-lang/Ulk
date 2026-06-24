---
title: Supprimer le code mort CLI + ajouter deadcode en CI
type: chore
status: todo
assigned: vision
created: 2026-06-24
edited: 2026-06-24
description: ~28 fonctions mortes dans le CLI Go (migration Build*Content non soldée, exports no-op). Nettoyer et prévenir la récurrence via deadcode en CI.
priority: P2
effort: S
tags: [ulk, code-quality, dead-code, go, cli]
---

# Supprimer le code mort CLI + ajouter deadcode en CI

## Contexte

Audit vision (05) du 2026-06-24 (`docs/audits/vision-2026-06-24.md`, findings **W1** + **W2** 🟠). `deadcode` confirme 28 fonctions inatteignables, séquelles de deux migrations non nettoyées.

## Tâches

- [ ] `framework/cli/tui/output.go:37-509` — supprimer les ~24 helpers `Print*` inatteignables (migration vers `Build*Content`)
- [ ] `framework/cli/cmd/export.go:119,266,488` — `buildAgentsMD`/`buildGeminiMD`/`groupByCategory` morts derrière les no-op `exportCodex`/`exportGemini` (`_ = registry`) → supprimer ou recâbler explicitement (décider si l'export AgentsMD/GeminiMD doit revivre)
- [ ] Passe `deadcode ./...` pour confirmer 0 résidu après suppression
- [ ] Ajouter `deadcode` au pipeline CI (ou pre-commit) pour bloquer la récurrence
- [ ] `go test ./...` vert après nettoyage

## Definition of Done

- `deadcode ./...` ne signale plus de fonction morte dans `framework/cli/`
- `deadcode` câblé en CI/pre-commit
- Tests Go verts (358+)
