---
agent: tony
date: 2026-05-05
mode: audit
project: ulk-go-installer
version: v5.0.0-dev
stack: Go 1.26.2, Cobra v1.10.2, Bubbletea v1.3.10, Lipgloss v1.1.0
status: draft
tags: [cli, go, installer, spec, audit]
related: "[[docs/todo-go-installer]]"
---

# Spec narrative — Installateur Go ulk v5

> Audit réalisé par Tony (50) le 2026-05-05. Arc de référence : ULK-265 → ULK-271.
> Kanban des tâches : [[docs/todo-go-installer]]

## 1. Contexte & périmètre

`framework/cli/` est le CLI Go d'ulk. Il remplace `install.sh` (wrapper de 6 lignes depuis v6.x) et constitue le seul point d'entrée officiel. Module `github.com/izo/ulk` · Go 1.26.2 · dépendances TUI : Bubbletea + Lipgloss (Charm).

Le CLI expose **9 commandes** dans le binaire actuel (`install`, `install-deps`, `update`, `uninstall`, `status`, `verify`, `check`, `ma`) dont 2 implémentées mais **non câblées** dans `root.go` (`doctor`, `self-update` — fichiers avec suffix " 2" macOS Finder).

> [!NOTE] Hors périmètre
> `framework/cli/app/` est un scaffold Wails GUI avec son propre `go.mod`. Il n'est pas compilé par le CLI principal et sort du périmètre de cette spec.

## 2. Architecture packages

```
framework/cli/
├── main.go                     point d'entrée → cmd.Execute()
├── cmd/
│   ├── root.go                 cobra root, version ldflags
│   ├── install.go              ulk install (43 modules, TUI, audit-only)
│   ├── install_deps.go         ulk install-deps (cli-registry.json)
│   ├── update.go               ulk update (checksums + diff)
│   ├── uninstall.go            ulk uninstall [--module | --all]
│   ├── status.go               ulk status + verify + check [--impact]
│   ├── ma.go                   ulk ma <agent> <prompt> (SSE stream)
│   ├── doctor 2.go             ⚠ NON CÂBLÉ — suffix " 2" macOS Finder
│   └── selfupdate 2.go         ⚠ NON CÂBLÉ — suffix " 2" macOS Finder
├── internal/
│   ├── installer/
│   │   ├── catalog.go          All []Installable (43 modules, ordonnés)
│   │   ├── module.go           interface Installable + Context
│   │   ├── base.go             struct base (champs communs)
│   │   ├── skill.go            SkillModule
│   │   ├── hook.go             HookModule
│   │   ├── config_module.go    ConfigModule (statusLine, env)
│   │   ├── mcp.go              MCPModule (claude mcp add)
│   │   ├── external.go         ExternalModule (npm/npx)
│   │   ├── bundle.go           BundleModule (cli-registry catégorie)
│   │   ├── noop.go             NoopModule (vps, managed-agents)
│   │   ├── installer.go        Installer.Run() orchestration
│   │   ├── state.go            State, Load/Save atomique
│   │   ├── rollback.go         Backup/Restore/Cleanup
│   │   └── helpers.go          fsCopyDir/File, fsSkillDir
│   ├── config/
│   │   └── hooks.go            MergeHooks, InjectStatusLine, SetEnvVar
│   ├── registry/
│   │   ├── cli_tools.go        CLIRegistry, ByCategories
│   │   └── diff.go             ComputeChecksums, Diff (SHA256)
│   └── module/                 ⚠ DEAD CODE — jamais importé
├── tui/
│   ├── wizard.go               bubbletea wizard (sélection modules)
│   ├── progress.go             barre progression + fallback
│   └── status.go               RenderModuleTable
└── .goreleaser.yml             darwin+linux × amd64+arm64
```

## 3. Système de modules (43 modules, 7 types)

Défini dans `internal/installer/catalog.go`. Ordre préservé pour le TUI wizard.

### 3.1 Types de module

| Type | Rôle |
|------|------|
| `SkillModule` | community-skills → `~/.claude/skills/<prefix>*` |
| `HookModule` | merge fixture JSON → `settings.json` + copie `.sh` → `~/.claude/hooks/` |
| `ConfigModule` | injecte `statusLine` ou var d'env dans `settings.json`/`settings.local.json` |
| `MCPModule` | `claude mcp add --transport <t> <name> <url>` (idempotent) |
| `ExternalModule` | `npm install -g` / `npx skills add` / message seulement |
| `BundleModule` | CLIs d'une catégorie depuis `cli-registry.json` |
| `NoopModule` | placeholder (logic ailleurs : vps → copyCommands, managed-agents → cmd/install.go) |

### 3.2 Répartition des 43 modules

| Groupe | Modules | Par défaut |
|--------|---------|-----------|
| Skills bundlées | figma-skills, swift-skills, flutter-skills, context-audit, symbols, architecture-diagram, obsidian-skills | oui |
| Skills optionnelles | addy-skills, a11y-skills, nothing-design, cwb-app-icon, hue, caveman, caveman-output, logo-generator | non |
| Hooks | rtk-hook, memory-loop, xavier-hook, cli-telemetry, accountability, context-mode, refusal-scope, sentinel | rtk-hook oui |
| Config/MCP/Infra | statusline, figma-mcp, agent-teams | non |
| Externes | faru, kami, code-graph | non |
| CLI bundles | cloud-clis, database-clis, security-clis, notif-clis, container-clis, monitoring-clis, ai-clis, doc-clis, data-clis, design-clis, devops-clis, mobile-clis | non |
| Spéciaux | vps (NoopModule), managed-agents (NoopModule) | non |

## 4. Flux `ulk install`

```
cmd/install.go::runInstall()
  1. parseInstallFlags()       — tous les --with-* / --dry-run / --audit-only / --profile
  2. resolveSourceDir()        — ULK_SOURCE > binaire voisin > cwd
  3. resolveClaudeDir()        — CLAUDE_DIR > ~/.claude
  4. loadOrNewState()          — charge ~/.ulk/state.json ou NewState() si absent
  5. applyFlags()              — ADDITIF SEULEMENT : --with-* active, ne désactive jamais
  6. applyProfile()            — web/ios/mobile/full ajuste les skills mobiles
  7. TUI wizard si premier run + !noTUI + !dryRun
  8. auditOnly → runAuditReport() (JSON → .ulk-reports/, aucune écriture dans ~/.claude)
  9. installer.NewRollback().Backup() — snapshot commands/ulk + agents/ulk-* + skills ulk-*
  10. installer.New(opts).Run()
      ├─ compileAgents()       — node generate-commands.cjs (fail-soft si node absent)
      ├─ createDirs()          — commands, agents, skills, hooks
      ├─ copyCommands()        — framework/commands/ → ~/.claude/commands/ulk/
      ├─ copySubagents()       — .claude/agents/*.md → ~/.claude/agents/ulk-*.md
      ├─ copyUlkSkills()       — framework/skills/*/ → ~/.claude/skills/ulk-*/
      └─ for m in All { if enabled → m.Install(ctx) }
  11. installer.Save(state)    — écrit ~/.ulk/state.json atomiquement (DERNIER appel)
  12. rb.Cleanup(backup)       — supprime backup si succès total
```

> [!WARNING] Invariant critique
> `Save(state)` est appelé **en dernier**, après toutes les copies. En cas d'erreur : rollback → restore → l'état précédent est intact avant toute modification de `state.json`.

## 5. État persistant — `~/.ulk/state.json`

```go
type State struct {
    Version     string
    Source      string
    InstalledAt time.Time
    UpdatedAt   time.Time
    Modules     map[string]bool    // clé module → activé
    Checksums   map[string]string  // bucket → "sha256:<hex>"
    ClaudeDir   string
    Backup      *BackupInfo
    // SchemaVersion int  ← MANQUANT (requis par doctor 2.go)
}
```

Écriture atomique : `WriteFile(tmp)` + `Rename(tmp → target)`. Test dédié : `TestSaveAtomic`.

> [!BUG] SchemaVersion manquant
> `cmd/doctor 2.go` référence `state.SchemaVersion` et la constante `installer.SchemaVersion`. Ni l'un ni l'autre n'existent dans `state.go`. Le fichier doctor ne compilerait pas si renommé.

## 6. Rollback

`internal/installer/rollback.go` · Backup root : `~/.ulk/backups/<version>/`

Scope : `commands/ulk/` + `agents/ulk-*.md` + `skills/<prefixes ulk-owned>*`. Les skills utilisateur non-ulk sont **préservées** — jamais incluses dans backup ni touchées par `uninstall --all`.

Pas de commande `ulk rollback` exposée — le mécanisme existe en interne mais n'a pas de surface CLI.

## 7. Mise à jour intelligente

`ulk update` : calcule `ComputeChecksums(sourceDir, modules)` (SHA256 déterministe par bucket), compare avec `state.Checksums` via `Diff(stored, fresh)`, applique les changements uniquement sur les buckets modifiés.

> [!BUG] Buckets manquants
> 6 modules livrés dans l'arc ULK-265→271 n'ont pas de bucket dans `registry/diff.go` : `hue`, `caveman`, `caveman-output`, `logo-generator`, `symbols`, `architecture-diagram`. `ulk update` ne détecte pas les changements dans ces sources.

## 8. TUI (Bubbletea + Lipgloss)

| Composant | Fichier | Rôle |
|-----------|---------|------|
| `wizardModel` | `tui/wizard.go` | Sélection modules premier run (↑↓ · space toggle · a all · enter confirm) |
| `progressModel` | `tui/progress.go` | Barre █░ avec step/detail. Fallback `ProgressPrinter` si non-interactif |
| `RenderModuleTable` | `tui/status.go` | Tableau ✓/○ pour `ulk status` |

## 9. Distribution & CI

**Release pipeline** (`release.yml`) : tag `v*` → `go test ./...` → goreleaser (darwin+linux × amd64+arm64) → goreleaser-homebrew-action (requiert `HOMEBREW_TAP_TOKEN`).

**CI continu** (`test.yml`) : `test-go` ubuntu + macos × `go test -race -count=1 ./...` + `go build`.

> [!NOTE] Windows absent
> `.goreleaser.yml` cible uniquement `darwin` et `linux`. Pas de build ni d'archive Windows.

## 10. Couverture de tests

~85 fonctions de test sur 8 packages. CI `-race` active sur ubuntu + macos.

| Package | Tests | Périmètre |
|---------|-------|-----------|
| `cmd/` | install_test, status_test, uninstall_test | flags, helpers, flows |
| `internal/installer/` | installer_test, modules_test, state_test, rollback_test | full flow, catalog, state I/O |
| `internal/config/` | hooks_test | MergeHooks idempotence (3 fixtures) |
| `internal/registry/` | diff_test | SHA256 checksums, Diff |
| `tui/` | wizard_test, progress_test, status_test | TUI models |

**1 seul test E2E** `.txtar` : `cmd/testdata/status_not_installed 2.txtar` — non exécuté (suffix " 2").

## 11. Lacunes identifiées

### P0 — Bloquants

| Lacune | Localisation | Impact |
|--------|-------------|--------|
| Fichiers " 2" macOS Finder non compilés : `cmd/doctor 2.go`, `cmd/selfupdate 2.go`, `internal/module/module 2.go`, `internal/module/module_test 2.go`, `cmd/testdata/status_not_installed 2.txtar` | `cmd/`, `internal/module/`, `cmd/testdata/` | doctor + self-update inaccessibles ; test E2E non exécuté |
| `State.SchemaVersion` + `installer.SchemaVersion` absents | `internal/installer/state.go` | doctor.go ne compilerait pas une fois renommé |
| `doctorCmd` + `selfUpdateCmd` non enregistrés dans `rootCmd.AddCommand()` | `cmd/root.go` | Commandes inexistantes dans le binaire |

### P1 — Arc ULK-265→271 manquant

| Lacune | Note |
|--------|------|
| `cmd/migrate.go` absent | migration schema `~/.ulk/state.json` v1→v2 |
| `cmd/completion.go` absent | Cobra built-in `completion` subcommand |
| `framework/cli/MIGRATION.md` absent | — |
| `framework/cli/CHANGELOG.md` absent | — |
| Buckets checksums incomplets (`diff.go`) | hue, caveman, caveman-output, logo-generator, symbols, architecture-diagram |
| `ulk self-update` sans vérification SHA256 | télécharge + remplace sans vérifier `checksums.txt` |
| Tests E2E `.txtar` insuffisants | 1 existant non exécuté, besoin de 5+ scénarios |
| Tag `v5.0.0-rc.1` absent | bloque validation Homebrew end-to-end |

### P2 — Améliorations

| Lacune |
|--------|
| `internal/module/` = dead code (Registry jamais importée, doublon de catalog.go) |
| `framework/cli/app/` Wails GUI scaffold = bruit dans le module CLI |
| Pas de commande `ulk rollback` exposée |
| Build Windows absent dans `.goreleaser.yml` |
| `ulk check` + `ulk status` sans flag `--json` |
| Coverage gate absent en CI |
| Secret `HOMEBREW_TAP_TOKEN` à documenter |
| `ulk doctor` ne vérifie pas les CLIs `required` de `cli-registry.json` |

## 12. Prochaine étape

Kanban des tâches : [[docs/todo-go-installer]]
