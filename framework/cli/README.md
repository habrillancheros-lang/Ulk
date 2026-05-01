# ulk Go CLI

The `ulk` binary is the installer and lifecycle manager for the ulk agent collection. It replaces the legacy `install.sh` Bash script with a self-contained Go binary that works identically on macOS and Linux without any runtime dependencies.

## Architecture

```
framework/cli/
├── main.go                    — entry point
├── cmd/                       — cobra commands (one file per command)
│   ├── root.go                — root command + version
│   ├── install.go             — ulk install (flags, TUI wizard, audit)
│   ├── uninstall.go           — ulk uninstall [--module KEY | --all]
│   ├── update.go              — ulk update [--check | --force]
│   ├── status.go              — ulk status / verify / check
│   ├── doctor.go              — ulk doctor [--fix] [--json]
│   ├── migrate.go             — ulk migrate (state v1 → v2)
│   ├── selfupdate.go          — ulk self-update [--check | --version X]
│   └── ma.go                  — ulk ma <agent> "<prompt>" (Managed Agents)
├── internal/
│   ├── assets/                — go:embed tree (populated at release build)
│   ├── config/                — settings.json hook merging
│   ├── installer/             — core installation logic
│   │   ├── modules.go         — Module catalog (44 modules)
│   │   ├── state.go           — state.json schema v2 (ModuleState, Load/Save)
│   │   ├── installer.go       — Installer.Run() orchestrator
│   │   └── rollback.go        — atomic backup/restore
│   ├── module/                — Module interface + Registry
│   └── registry/              — checksum-based change detection
└── tui/                       — lipgloss TUI components
```

## State schema v2

`~/.ulk/state.json` stores the installation state. The schema was bumped to v2 to support richer per-module metadata:

```json
{
  "schemaVersion": 2,
  "version": "5.0.0",
  "source": "github.com/izo/ulk",
  "claudeDir": "~/.claude",
  "modules": {
    "figma-skills": { "enabled": true, "version": "" },
    "vps":          { "enabled": false, "version": "" }
  },
  "checksums": {},
  "installedAt": "2026-01-01T00:00:00Z",
  "updatedAt":   "2026-01-01T00:00:00Z"
}
```

`Load()` auto-migrates v1 (`modules: {"figma-skills": true}`) to v2 in memory. Run `ulk migrate` to persist the upgrade.

## Module system

A module is an entry in `modules.go` (`installer.Module` struct). Key fields:

| Field            | Purpose |
|------------------|---------|
| `Key`            | state.json identifier (`"figma-skills"`) |
| `Flag`           | `--with-*` CLI flag (`"--with-figma-skills"`) |
| `Label`          | TUI display name |
| `Description`    | One-line TUI description |
| `EnabledByDefault` | Installed on bare `ulk install` |
| `CLIBundle`      | Non-empty → CLI detection module (no file copy) |
| `Experimental`   | Shown with `(exp)` badge in TUI |

### Adding a new module

1. Add an entry to `All` in `internal/installer/modules.go`:

```go
{
    Key:              "my-feature",
    Flag:             "--with-my-feature",
    Label:            "My Feature",
    Description:      "One-line description shown in TUI",
    EnabledByDefault: false,
},
```

2. Add the corresponding `--with-my-feature` flag in `cmd/install.go` (`installFlags` struct + `f.BoolVar` in `init()`).

3. Wire it in `applyFlags()` inside `cmd/install.go`:

```go
if flags.withMyFeature {
    state.SetEnabled("my-feature", true)
}
```

4. If the module installs a community skill, add a step in `copyCommunitySkills()` in `internal/installer/installer.go`.

5. If the module installs a hook script, add an entry in `copyHookScripts()`.

6. Update `TestAllHas44Modules` in `modules_test.go` to the new count.

## Release build (go:embed)

The binary embeds the ulk asset tree via `internal/assets/`. In development builds the `PLACEHOLDER` files are embedded and `IsPopulated()` returns false — the installer reads from disk instead. For releases, goreleaser runs `make embed` first:

```makefile
embed:
	rsync -a --delete framework/agents/     framework/cli/internal/assets/agents/
	rsync -a --delete framework/skills/     framework/cli/internal/assets/skills/
	rsync -a --delete framework/community-skills/ framework/cli/internal/assets/community-skills/
	rsync -a --delete .claude/hooks-examples/ framework/cli/internal/assets/hooks/
	rm -f framework/cli/internal/assets/*/PLACEHOLDER
```

Then `go build` embeds the real files and the binary becomes fully self-contained. The binary size with just the Bash placeholders is ~10 MB; with all agents embedded it will be ~15–20 MB (well under the 50 MB UPX threshold).

## Architectural decisions

### GO-180 — Binary size

Current binary with placeholder assets: **~10 MB** (well under the 50 MB UPX threshold). With all agents embedded at release build, expect **~15–20 MB**. UPX is not needed.

### GO-181 — SQLite strategy (context-mode module)

**Decision: `modernc.org/sqlite` (pure Go)**

| | `modernc.org/sqlite` | `mattn/go-sqlite3` |
|-|---------------------|--------------------|
| CGO required | No | Yes |
| Cross-compilation | Trivial | Requires matching CC |
| Binary size delta | ~5 MB | ~1 MB |
| Performance | ~15% slower | Fastest |
| goreleaser matrix | Zero config | Per-arch CC setup |

Rationale: context-mode is not performance-critical (invoked on tool output, not hot path). The CGO-free build simplifies the release matrix significantly. Revisit if SQLite perf becomes a bottleneck.

### GO-182 — macOS Gatekeeper (notarization)

**Decision: document `xattr` workaround, skip Apple Developer ID for now**

Apple Developer ID costs $99/year and requires a US Apple account. For an open-source tool:

1. **Free workaround** (documented in install pages): `xattr -dr com.apple.quarantine /usr/local/bin/ulk`
2. **Homebrew tap**: binaries installed via `brew install izo/tap/ulk` are not quarantined.
3. **Future**: when the project has budget/sponsorship, add Developer ID signing in goreleaser via `codesign`.

## Development

```bash
cd framework/cli

# Run tests
go test -race ./...

# Coverage (target: ≥85% on internal/installer and internal/module)
go test -coverprofile=/tmp/cover.out ./internal/installer/... ./internal/module/...
go tool cover -func=/tmp/cover.out | grep total

# Build binary
go build -o ulk .

# Run E2E testscript tests
go test -run TestScript ./cmd/
```

## Commands

| Command | Description |
|---------|-------------|
| `ulk install [flags]` | Install agents + skills into `~/.claude` |
| `ulk uninstall [--module KEY\|--all]` | Remove agents/skills |
| `ulk update [--check\|--force]` | Update changed buckets |
| `ulk status [--json]` | Show version + module table |
| `ulk verify [--json]` | Verify installation integrity |
| `ulk check [--json]` | Diagnose CLI tools + skills |
| `ulk doctor [--fix] [--json]` | Diagnose + auto-fix issues |
| `ulk migrate [--dry-run]` | Upgrade state.json v1 → v2 |
| `ulk self-update [--check]` | Update the ulk binary itself |
| `ulk ma <agent> "<prompt>"` | Invoke a Managed Agent |
| `ulk completion bash\|zsh\|fish\|powershell` | Shell completion |
