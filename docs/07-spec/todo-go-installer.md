---
kanban-plugin: board
project: ulk-go-installer
title: Todo — CLI Go installateur v5
tags: [todo, cli, go, ulk]
---

## Backlog

## Todo

## In Progress

## Done

- [x] #GO-D01 [done] `ulk install` — 43 modules, flags --with-*, --dry-run, --no-tui, --audit-only, --profile (ULK-265)
- [x] #GO-D02 [done] `ulk install-deps` — lecture cli-registry.json, filtre priority, install interactive (ULK-266)
- [x] #GO-D03 [done] TUI wizard bubbletea — sélection modules premier run, toggle/all/confirm (ULK-267)
- [x] #GO-D04 [done] Rollback system — Backup/Restore/Cleanup `~/.ulk/backups/` (ULK-268)
- [x] #GO-D05 [done] `ulk update` — SHA256 checksums 12 buckets, diff, --check, --force (ULK-269)
- [x] #GO-D06 [done] `ulk ma` — Managed Agents SSE stream, ids.json lookup (ULK-270)
- [x] #GO-D07 [done] `ulk status` + `ulk verify` + `ulk check [--impact]` (ULK-271)
- [x] #GO-D08 [done] CI : test.yml (ubuntu+macos, -race) + release.yml (goreleaser + Homebrew tap)
- [x] #GO-D09 [done] `.goreleaser.yml` — darwin+linux×amd64+arm64+windows, Homebrew template
- [x] #GO-D10 [done] 43 modules catalog — 7 types (Skill, Hook, Config, MCP, External, Bundle, Noop)
- [x] #GO-D11 [done] `internal/config/hooks.go` — MergeHooks idempotent, InjectStatusLine, SetEnvVar
- [x] #GO-D12 [done] ~85 fonctions de test unitaires sur 8 packages + 7 tests E2E intégration, CI -race active
- [x] #GO-001 [done] Renommer 5 fichiers " 2" (macOS Finder) — doctor.go, selfupdate.go, status_not_installed.txtar, module.go, module_test.go
- [x] #GO-002 [done] `SchemaVersion = 1` + `State.SchemaVersion int` dans `internal/installer/state.go`
- [x] #GO-003 [done] `doctorCmd` + `selfUpdateCmd` câblés via `init()` (auto-résolu par GO-001)
- [x] #GO-004 [done] `cmd/migrate.go` — migration state.json v0→v1, idempotent, --dry-run
- [x] #GO-005 [done] `ulk completion bash|zsh|fish` — gratuit via Cobra v1.10.2
- [x] #GO-006 [done] `framework/cli/MIGRATION.md` — guide v4→v5 + secret HOMEBREW_TAP_TOKEN
- [x] #GO-007 [done] `framework/cli/CHANGELOG.md` — arc ULK-265→271 + GO-001..010
- [x] #GO-008 [done] SHA256 verification dans `cmd/selfupdate.go` — checksums.txt avant remplacement binaire
- [x] #GO-009 [done] 6 buckets manquants dans `registry/diff.go` : hue, caveman, caveman-output, logo-generator, symbols, architecture-diagram
- [x] #GO-010 [done] 7 tests E2E intégration : help, status, install --dry-run, doctor, migrate, self-update --check, completion
- [x] #GO-011 [done] Tag `v5.0.0-rc.1` poussé — release.yml déclenché
- [x] #GO-012 [done] Supprimer `internal/module/` (dead code)
- [x] #GO-013 [done] `framework/cli/app/` → `_archive/app/` (Wails GUI hors scope)
- [x] #GO-014 [done] `ulk rollback` exposé — Restore depuis state.Backup + --dry-run
- [x] #GO-015 [done] Build Windows dans `.goreleaser.yml` + archive `.zip`
- [x] #GO-016 [done] `ulk status --json` + `ulk check --json` — sortie machine-readable
- [x] #GO-017 [done] Coverage gate CI — seuil 70% dans `test-go` job
- [x] #GO-018 [done] `HOMEBREW_TAP_TOKEN` documenté dans MIGRATION.md
- [x] #GO-019 [done] `ulk doctor` vérifie rtk, pandoc, defuddle, notesmd-cli avec hints d'install

%% kanban:settings
{"kanban-plugin":"board","monoboard-background-gradient":"retroFuture"}
%%
