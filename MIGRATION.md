# Migration Guide — ulk v4 → v5

## What changed

ulk v5 replaces the Bash installer (`install.sh`, 2 600+ LoC) with a compiled Go binary that ships everything embedded. The `install.sh` script remains as a thin delegation wrapper; it will be removed in v5.1.

## Upgrade steps

### Option A — Homebrew (recommended)

```bash
brew tap izo/tap
brew install izo/tap/ulk
ulk install
```

### Option B — Binary installer (curl)

```bash
curl -fsSL https://raw.githubusercontent.com/izo/ulk/main/install-remote.sh | bash
ulk install
```

### Option C — keep using install.sh

`install.sh` auto-delegates to `ulk install` when the Go binary is present. If the binary is not installed yet, it falls back to the legacy Bash logic as before.

## State file migration (state.json)

v5 introduces **schemaVersion 2**: `Modules` is now `map[string]ModuleState{enabled, version}` instead of `map[string]bool`.

`ulk install` migrates automatically on the first run. To migrate manually without reinstalling:

```bash
ulk migrate
```

The command is a no-op if already at v2. It preserves all module enable/disable choices.

## New commands

| Command | Description |
|---------|-------------|
| `ulk migrate` | Migrate state.json v1 → v2 |
| `ulk doctor [--fix]` | Diagnose and auto-fix installation issues |
| `ulk self-update` | Update the ulk binary from GitHub Releases |
| `ulk completion bash\|zsh\|fish` | Generate shell completion script |

## Breaking changes

- `state.json` schemaVersion 1 is still **readable** (auto-converted in memory) but `ulk migrate` must be run to make it writable as v2.
- The `--with-claude-design-skills` flag has been removed (functionality merged into default install).

## Rollback

If you need to go back to v4.x:

```bash
git checkout v4.3.0
./install.sh
```

Your `state.json` will be downgraded automatically on the next v4 install.
