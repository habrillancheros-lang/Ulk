---
kanban-plugin: board
project: ulk-go-installer
title: Todo — CLI Go installateur v5
tags: [todo, cli, go, ulk]
---

## Backlog

- [ ] #GO-001 [P0] Renommer les 5 fichiers " 2" : `cmd/doctor 2.go` → `cmd/doctor.go`, `cmd/selfupdate 2.go` → `cmd/selfupdate.go`, `internal/module/module 2.go` + `module_test 2.go`, `cmd/testdata/status_not_installed 2.txtar` #fix #effort-XS
- [ ] #GO-002 [P0] Ajouter `SchemaVersion int` dans `State` struct + constante `SchemaVersion = 1` dans `internal/installer/state.go` (requis par doctor.go) #fix #effort-XS
- [ ] #GO-003 [P0] Câbler `doctorCmd` et `selfUpdateCmd` dans `cmd/root.go` via `rootCmd.AddCommand()` #fix #effort-XS
- [ ] #GO-004 [P1] `cmd/migrate.go` — migration `~/.ulk/state.json` entre schema versions (v1→v2 : backup hooks existants, update Modules map, rollback auto) #feat #effort-M
- [ ] #GO-005 [P1] `cmd/completion.go` — bash/zsh/fish via Cobra built-in `completion` subcommand #feat #effort-S
- [ ] #GO-006 [P1] `framework/cli/MIGRATION.md` — guide migration v4→v5 (state.json, nouvelles options, --with-* flags, secret HOMEBREW_TAP_TOKEN) #doc #effort-S
- [ ] #GO-007 [P1] `framework/cli/CHANGELOG.md` — entrées arc ULK-265→271 (install/install-deps/update/TUI/rollback/ma/43 modules) #doc #effort-S
- [ ] #GO-008 [P1] SHA256 verification dans `cmd/selfupdate.go` — télécharger `checksums.txt`, vérifier hash binaire avant remplacement #security #effort-S
- [ ] #GO-009 [P1] Ajouter buckets manquants dans `internal/registry/diff.go` pour 6 modules ULK-265→271 : hue, caveman, caveman-output, logo-generator, symbols, architecture-diagram #fix #effort-XS
- [ ] #GO-010 [P1] Tests E2E `.txtar` — ajouter 5+ fichiers : `ulk install --dry-run`, `ulk verify` (pass), `ulk doctor` (pass + --fix), `ulk update --check`, `ulk uninstall --all` #test #effort-M
- [ ] #GO-011 [P1] Tag `v5.0.0-rc.1` après GO-001→GO-010 — push tag pour déclencher release.yml + valider Homebrew tap end-to-end #release #effort-XS
- [ ] #GO-012 [P2] Supprimer `internal/module/` (dead code) — Registry abstraction jamais importée, doublon de `internal/installer/catalog.go` #refactor #effort-XS
- [ ] #GO-013 [P2] Archiver / sortir `framework/cli/app/` du module CLI principal (Wails GUI scaffold avec `go.mod` indépendant) #cleanup #effort-XS
- [ ] #GO-014 [P2] Exposer `ulk rollback` en CLI — wraps `installer.NewRollback().Restore(state.Backup, claudeDir)` #feat #effort-S
- [ ] #GO-015 [P2] Build Windows dans `.goreleaser.yml` — ajouter `windows` aux `goos` + archive `.zip` #feat #effort-XS
- [ ] #GO-016 [P2] `ulk check --json` + `ulk status --json` — sortie JSON machine-readable pour CI #feat #effort-S
- [ ] #GO-017 [P2] Coverage gate CI — `go test -coverprofile` + fail si < 80% par package (step dans `test-go` job) #ci #effort-S
- [ ] #GO-018 [P2] Documenter + confirmer secret `HOMEBREW_TAP_TOKEN` dans MIGRATION.md #ops #effort-XS
- [ ] #GO-019 [P2] `ulk doctor` — ajouter checks pour CLIs `required` de `cli-registry.json` (rtk, pandoc, defuddle, notesmd-cli) avec hint d'install #feat #effort-S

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
- [x] #GO-D09 [done] `.goreleaser.yml` — darwin+linux × amd64+arm64, Homebrew template
- [x] #GO-D10 [done] 43 modules catalog — 7 types (Skill, Hook, Config, MCP, External, Bundle, Noop)
- [x] #GO-D11 [done] `internal/config/hooks.go` — MergeHooks idempotent, InjectStatusLine, SetEnvVar
- [x] #GO-D12 [done] ~85 fonctions de test unitaires sur 8 packages, CI -race active

%% kanban:settings
{"kanban-plugin":"board","monoboard-background-gradient":"retroFuture"}
%%
