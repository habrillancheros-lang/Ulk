# Changelog — ulk CLI Go

## v5.0.0-dev (arc ULK-265 → ULK-271 + GO-001..GO-011)

### Nouvelles commandes

- **`ulk doctor`** — diagnostique l'installation (state.json, commands, agents, skills, prérequis) avec `--fix` auto-correcteur et `--json` machine-readable (GO-001)
- **`ulk self-update`** — mise à jour atomique du binaire depuis GitHub Releases avec vérification SHA256 (GO-001, GO-008)
- **`ulk migrate`** — migration idempotente de `~/.ulk/state.json` vers le schema courant (GO-004)
- **`ulk completion bash|zsh|fish`** — autocomplétion shell via Cobra built-in (GO-005)

### Améliorations

- **SchemaVersion** — `State.SchemaVersion` (int) + constante `installer.SchemaVersion = 1` dans `state.go` (GO-002)
- **Checksums complets** — 6 buckets ajoutés dans `registry/diff.go` : `hue`, `caveman`, `caveman-output`, `logo-generator`, `symbols`, `architecture-diagram` ; `ulk update` détecte désormais les changements dans ces sources (GO-009)
- **Tests d'intégration** — 7 scénarios E2E dans `cmd/integration_test.go` : help, status, install --dry-run, doctor, migrate, self-update --check, completion (GO-010)

### Arc ULK-265 → ULK-271 (phase refactor architectural)

| Phase | Ticket | Livrable |
|-------|--------|---------|
| 0 | ULK-265 | Interface `Installable` + 6 types de modules typés |
| 1 | ULK-266 | 6 skills manquantes au catalogue |
| 2 | ULK-267 | 5 hooks unifiés + RTK base |
| 3 | ULK-268 | `ConfigModule`, `MCPModule`, `ExternalModule` |
| 4 | ULK-269 | 12 bundles via `cli-registry.json` |
| 5+6 | ULK-270+271 | `compileAgents`, `install-deps`, `check --impact`, wrapper `install.sh` |

### Catalogue modules (43 modules, 7 types)

`Skill` · `Hook` · `Config` · `MCP` · `External` · `Bundle` · `Noop`

Voir `internal/installer/catalog.go` pour la liste complète.

### Distribution

- Goreleaser : `darwin` + `linux` × `amd64` + `arm64` (`.tar.gz`)
- CI : `go test -race -count=1 ./...` sur ubuntu + macos
- Homebrew tap : `izo/homebrew-ulk` (requiert `HOMEBREW_TAP_TOKEN`)

---

## v4.x (archive — arc bash)

Voir `CLAUDE.md` + `install.sh` historique. L'arc bash est désormais un wrapper de 6 lignes vers `ulk install`.
