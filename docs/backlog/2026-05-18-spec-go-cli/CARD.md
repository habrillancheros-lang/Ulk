---
title: Spec — CLI Go ulk v5 (installateur natif)
type: spec
status: done
assigned: shuri
description: Architecture, modules, flux install, TUI, état persistant, rollback, distribution Go — audit Tony 2026-05-05
created: 2026-05-18
edited: 2026-05-18
links:
  - "[[2026-05-18-spec-go-installer-screens]]"
  - "[[2026-05-18-spec-ulk-core]]"
priority: high
effort: L
tags: [spec, cli, go, installer, cobra, bubbletea]
spec: go-cli
---

# Spec — CLI Go ulk v5

> Audit réalisé par Tony (50) le 2026-05-05. Version v5.0.0-rc.1.
> Source archivée : `docs/_archive/07-spec-legacy-2026-05-18/spec-go-installer.md`
> Arc de référence : ULK-265 → ULK-271. Toutes les tâches GO-001..GO-019 : **done**.

## 1. Contexte

`framework/cli/` est le CLI Go d'ulk. Remplace `install.sh` (wrapper 15 lignes depuis v6.x). Module `github.com/izo/ulk` · Go 1.26.2 · TUI : Bubbletea + Lipgloss (Charm).

**13 commandes** : install, install-deps, update, uninstall, status, verify, check, ma, doctor, self-update, migrate, rollback, completion.

## 2. Architecture packages

```
framework/cli/
├── main.go                  point d'entrée → cmd.Execute()
├── cmd/
│   ├── root.go              cobra root, version ldflags
│   ├── install.go           ulk install (43 modules, TUI, audit-only)
│   ├── install_deps.go      ulk install-deps (cli-registry.json)
│   ├── update.go            ulk update (checksums + diff)
│   ├── uninstall.go         ulk uninstall [--module | --all]
│   ├── status.go            ulk status + verify + check [--impact]
│   ├── ma.go                ulk ma <agent> <prompt> (SSE stream)
│   ├── doctor.go            ulk doctor [--fix] [--json]
│   ├── selfupdate.go        ulk self-update [--check] [--version]
│   ├── migrate.go           ulk migrate (state.json v0→v1)
│   └── rollback.go          ulk rollback [--dry-run]
├── internal/
│   ├── installer/
│   │   ├── catalog.go       All []Installable (43 modules)
│   │   ├── state.go         State + SchemaVersion, Save atomique
│   │   └── rollback.go      Backup/Restore/Cleanup
│   ├── config/hooks.go      MergeHooks, InjectStatusLine, SetEnvVar
│   └── registry/diff.go     ComputeChecksums (SHA256, 18 buckets)
├── tui/
│   ├── wizard.go            sélection modules premier run
│   ├── progress.go          barre progression + fallback CI
│   └── status.go            RenderModuleTable
└── .goreleaser.yml          darwin+linux+windows × amd64+arm64
```

## 3. Système de modules (43 modules, 7 types)

| Type | Rôle |
|------|------|
| `SkillModule` | community-skills → `~/.claude/skills/<prefix>*` |
| `HookModule` | merge fixture JSON → `settings.json` + copie `.sh` |
| `ConfigModule` | injecte `statusLine` ou var d'env dans `settings.json` |
| `MCPModule` | `claude mcp add --transport <t> <name> <url>` (idempotent) |
| `ExternalModule` | `npm install -g` / `npx skills add` |
| `BundleModule` | CLIs d'une catégorie depuis `cli-registry.json` |
| `NoopModule` | placeholder (vps, managed-agents) |

**Modules par défaut** : figma-skills, swift-skills, flutter-skills, context-audit, symbols, architecture-diagram, obsidian-skills, rtk-hook (8 actifs).

## 4. Flux `ulk install`

```
1. parseInstallFlags()       — tous les --with-* / --dry-run / --audit-only
2. resolveSourceDir()        — ULK_SOURCE > binaire voisin > cwd
3. loadOrNewState()          — ~/.ulk/state.json ou NewState()
4. applyFlags()              — ADDITIF SEULEMENT : --with-* active, ne désactive jamais
5. TUI wizard si premier run + !noTUI
6. auditOnly → runAuditReport() (JSON → .ulk-reports/)
7. installer.NewRollback().Backup()
8. installer.New(opts).Run()
   ├─ compileAgents()   — node generate-commands.cjs
   ├─ createDirs()
   ├─ copyCommands/Subagents/UlkSkills()
   └─ for m in All { if enabled → m.Install(ctx) }
9. installer.Save(state)   — DERNIER appel (atomique)
10. rb.Cleanup(backup)      — supprime backup si succès total
```

> **Invariant critique** : `Save(state)` est appelé en dernier. En cas d'erreur : rollback → restore → état précédent intact.

## 5. État persistant — `~/.ulk/state.json`

```go
type State struct {
    Version     string
    Source      string
    SchemaVersion int           // v1 (depuis GO-002)
    InstalledAt time.Time
    UpdatedAt   time.Time
    Modules     map[string]bool // clé module → activé
    Checksums   map[string]string // bucket → "sha256:<hex>"
    ClaudeDir   string
    Backup      *BackupInfo
}
```

Écriture atomique : `WriteFile(tmp)` + `Rename(tmp → target)`.

## 6. Rollback

Scope : `commands/ulk/` + `agents/ulk-*.md` + `skills/<préfixes ulk-owned>*`.
Skills utilisateur non-ulk **préservées**.

`ulk rollback [--dry-run]` — expose le mécanisme en surface CLI (GO-014 done).

## 7. Mise à jour intelligente

`ulk update` : SHA256 déterministe sur 18 buckets → compare → applique uniquement les buckets modifiés.

`ulk self-update` : télécharge depuis GitHub Releases, vérifie SHA256 via `checksums.txt`, remplace atomiquement.

## 8. TUI (Bubbletea + Lipgloss)

| Composant | Rôle |
|-----------|------|
| `wizardModel` | Sélection modules premier run (↑↓ · space · a · enter) |
| `progressModel` | Barre █░ step/detail. Fallback `ProgressPrinter` si non-interactif |
| `RenderModuleTable` | Tableau ✓/○ pour `ulk status` |

## 9. Distribution & CI

**Release** (`release.yml`) : tag `v*` → `go test ./...` → goreleaser (darwin+linux+windows × amd64+arm64) → Homebrew tap.

**CI continu** (`test.yml`) : `ubuntu + macos × go test -race -count=1 ./...` + coverage gate 70%.

## 10. Tests

~85 fonctions de test + 7 tests E2E `.txtar`. CI `-race` active ubuntu + macos. Coverage gate 70%.

| Package | Périmètre |
|---------|-----------|
| `cmd/` | flags, helpers, flows |
| `internal/installer/` | full flow, catalog, state I/O |
| `internal/config/` | MergeHooks idempotence |
| `internal/registry/` | SHA256 checksums, Diff |
| `tui/` | TUI models |

## 11. Toutes les lacunes P0/P1 du rapport Tony (2026-05-05) : résolues

Voir `docs/_archive/07-spec-legacy-2026-05-18/spec-go-installer.md` §11 pour la liste complète originale.

Statut au 2026-05-18 : GO-001 à GO-019 tous **done** (kanban archivé dans `todo-go-installer.md`).
