---
title: ulk Go Installer — Refonte v5
agent: tony
mode: audit
date: 2026-05-01
status: draft
version_target: 5.0.0
language: fr
tags: [installer, go, cli, refonte, v5]
related:
  - "[[01-cahier-des-charges]]"
  - "[[02-doc-technique]]"
  - "[[06-architecture]]"
  - "[[CLAUDE]]"
  - "[[todo-go-installer]]"
---

# ulk Go Installer — Refonte v5

> [!info] TL;DR
> Le Go CLI existant (`framework/cli/`, **1 433 LoC**) couvre **~40 %** de la surface fonctionnelle de `install.sh` (**2 663 LoC** Bash répartis sur 4 fichiers). Cette spec décrit la refonte big-bang v5.0 : binaire `ulk` autonome (go:embed), distribution Homebrew, parité totale puis dépassement (transactions, état versionné, output `--json`, plugins discoverable, self-update).

> [!warning] Décision utilisateur (2026-05-01)
> 1. **Big-bang** — v5.0 = `ulk` Go seul source de vérité. `install.sh` thin wrapper jusqu'à v5.1 puis suppression.
> 2. **Distribution** — Homebrew tap (`brew install izo/tap/ulk`) + GitHub releases via `goreleaser` (binaires signés).
> 3. **Embed** — `go:embed` `framework/agents/`, `framework/skills/`, `framework/community-skills/` → binaire autonome (~30 MB, plus de dépendance au repo source).

---

## 1. Pourquoi refondre `install.sh`

> [!quote] User
> "install.sh est nul, il faut faire mieux"

### 1.1 Failles structurelles de `install.sh`

| # | Problème | Impact | Symptôme |
|---|----------|--------|----------|
| 1 | **Quadruple duplication par module** | Toute évolution touche 4 endroits | flag init L80–117 + parse case L124–191 + appel fonction L582–911 + ligne summary L922–1027 |
| 2 | **Pas de transaction** | Échec à 70 % laisse `~/.claude` corrompu | `set -euo pipefail` n'annule rien |
| 3 | **JSON merge fragile** | Hooks settings.json cassés silencieusement | `jq` / Python inline (200+ LoC pour un seul hook) |
| 4 | **state.json non lu** | Re-install repart de zéro | Pas d'idempotence garantie |
| 5 | **Pas de tests automatisés** | Régressions invisibles | 2 663 LoC sans couverture |
| 6 | **gum doublé partout** | Maintenance × 2 | Chaque message a sa version `_gum_ok` et son fallback |
| 7 | **Pas d'output structuré** | Inutilisable en CI | Tout est stdout brut |
| 8 | **`install-remote.sh` clone le repo entier** | Lent, pas de signature | curl|bash → `tar xz` → `exec install.sh` |
| 9 | **Pas de versioning du state.json** | Migration future impossible | Aucun champ `schemaVersion` |
| 10 | **Pas de self-update** | Updates manuels (`git pull && ./install.sh`) | Aucune notion de release |

### 1.2 Ce que le Go CLI a déjà bien fait (à conserver et renforcer)

> [!check] Acquis du Go CLI (1 433 LoC, 5 packages, tous tests passent)
> - **Backup + Rollback** atomique (`internal/installer/rollback.go`) — couvre l'angle mort #2
> - **state.json atomique** (`os.Rename` via `.tmp`)
> - **Checksums SHA256 par bucket** → diff incrémental (`internal/registry/diff.go`) → `ulk update`
> - **Hooks merge typé** avec dedup `(matcher, command)` (`internal/config/hooks.go`)
> - **TUI bubbletea** wizard + progress bar + status table
> - **Couverture tests** : `installer`, `registry`, `config`, `tui`, `cmd` (tous `ok`)
> - **Cobra** : aide, complétion, sous-commandes (`install`, `uninstall`, `update`, `status`, `verify`, `check`, `ma`)
> - **Audit-only mode** (`--audit-only`) → `.ulk-reports/audit-*.json` ou `ma-audit-*.json`

---

## 2. Écart fonctionnel — Inventaire complet

### 2.1 Modules manquants (Go CLI vs install.sh)

> [!fail] 18 modules à porter — `internal/installer/modules.go` ne déclare que 15 entrées sur 33

| Module install.sh | Statut Go | Type |
|------------------|-----------|------|
| `--with-vps` | ✅ | agent set |
| `--with-teams` | ✅ | settings.json |
| `--with-figma-mcp` | ✅ (parsé seulement) | MCP config |
| `--with-stitch-mcp` | ❌ | MCP config |
| `--with-addy-skills` | ✅ | skills |
| `--with-a11y-skills` | ✅ | skills + scripts/references |
| `--without-obsidian-skills` | ✅ (default on) | skills |
| `--with-nothing-design` | ✅ | skill |
| `--with-hue-skill` | ❌ | skill |
| `--with-logo-generator-skill` | ❌ | skill (Gemini API) |
| `--with-kami-skill` | ❌ | skill via marketplace |
| `--with-caveman-skill` | ❌ | skill (compress) |
| `--with-caveman-output-skill` | ❌ | skill (output mode) |
| `--with-cwb-app-icon` | ✅ | skill (SnapAI) |
| `--with-memory-loop` | ✅ | hook merge |
| `--with-xavier-hook` | ✅ | hook merge |
| `--with-cli-telemetry` | ✅ | hook merge |
| `--with-accountability` | ❌ | hook + script ~200 LoC |
| `--with-context-mode` | ❌ | hook + SQLite + skill |
| `--with-refusal-scope` | ❌ | hook validation |
| `--with-sentinel` | ❌ | hook cascade pre-push/deploy |
| `--with-statusline` | ❌ | statusline-command.sh |
| `--with-managed-agents` | ✅ | shell-out node generator |
| `--with-faru` | ❌ | npm install + .faru config |
| `--with-code-graph` | ❌ | hint Python (no-install actuellement) |
| `--with-cloud-clis` | ❌ | bundle CLI |
| `--with-database-clis` | ❌ | bundle CLI |
| `--with-security-clis` | ❌ | bundle CLI |
| `--with-notif-clis` | ❌ | bundle CLI |
| `--with-container-clis` | ❌ | bundle CLI |
| `--with-monitoring-clis` | ❌ | bundle CLI |
| `--with-ai-clis` | ❌ | bundle CLI |
| `--with-doc-clis` | ❌ | bundle CLI |
| `--with-data-clis` | ❌ | bundle CLI |
| `--with-design-clis` | ❌ | bundle CLI |
| `--with-devops-clis` | ❌ | bundle CLI |
| `--with-mobile-clis` | ❌ | bundle CLI |

### 2.2 Modules implicites (bundlés base, absents de `modules.go`)

> [!bug] À ajouter au registre — install.sh les copie inconditionnellement
> - `symbols` (LSP TS, navigation tokens-efficient)
> - `architecture-diagram` (HTML+SVG, $0)
> - `rtk-hook` (PreToolUse compression de sortie verbose, base depuis 2026-04-27)

### 2.3 Modes manquants

| Mode install.sh | Statut Go |
|-----------------|-----------|
| `install` | ✅ |
| `uninstall` | ✅ |
| `--check` | ✅ (`ulk check`) |
| `--verify` | ✅ (`ulk verify`) |
| `--status` | ✅ (`ulk status`) |
| `--install-deps [dir]` | ❌ |
| `--dry-run` | ✅ |
| `--audit-only` | ✅ |
| `--impact` | ❌ |
| `--no-interactive` | ✅ (`--no-tui`) |
| `--profile <web\|ios\|mobile\|full>` | ✅ |
| `update` | ✅ (Go-only) |
| `self-update` | ❌ (à créer pour binaire release) |
| `migrate` | ❌ (state schema) |
| `doctor` | ❌ (consolide check + verify + drift) |

---

## 3. États du système (state machine)

> [!abstract] Modèle d'états observable
> Le système est entièrement déterminé par 3 sources : `~/.ulk/state.json`, `~/.claude/`, et le binaire (`ulk --version` + checksums embed).

```
                                      ┌──────────────────┐
                                      │  NOT_INSTALLED   │
                                      │ (no state.json)  │
                                      └────────┬─────────┘
                                               │ install
                                               ▼
                                ┌────────────────────────────┐
                                │   FRESH_INSTALL_PENDING    │
                                │  (wizard / --no-tui args)  │
                                └────────┬───────────────────┘
                                         │ run installer
                ┌────────────────────────┼────────────────────────┐
                │                        │                        │
              error                  success                 SIGKILL/disk
                │                        │                        │
                ▼                        ▼                        ▼
    ┌──────────────────────┐  ┌────────────────────┐  ┌──────────────────────┐
    │ ROLLBACK_AVAILABLE   │  │     INSTALLED      │  │ PARTIALLY_INSTALLED  │
    │ (auto-restore + log) │  │ (state.json valid) │  │ (no state.json save) │
    └──────────────────────┘  └────────┬───────────┘  └──────────────────────┘
                                       │
              ┌──────────┬─────────────┼──────────────┬──────────────┐
              │          │             │              │              │
           re-install   update      uninstall      drift         migrate
              │          │             │              │              │
              ▼          ▼             ▼              ▼              ▼
         INSTALLED  INSTALLED'   NOT_INSTALLED  DRIFTED     OUTDATED_STATE
         (idempot)  (checksum    (cleanup +     (modules    (schemaVersion
                     diff)        state.del)     vs disk)    bump)
```

### 3.1 États discrets

| État | Détecteur | Sortie commande |
|------|-----------|-----------------|
| `NOT_INSTALLED` | `~/.ulk/state.json` absent | `ulk status` → "not installed" |
| `INSTALLED` | state.json valide + checksums OK | `ulk status` → table modules |
| `DRIFTED` | state.json valide + checksums divergents binaire | `ulk update --check` |
| `PARTIALLY_INSTALLED` | `~/.ulk/backups/<v>/` existant + state.json absent | `ulk doctor` → propose restore |
| `OUTDATED_STATE` | `state.SchemaVersion < currentSchema` | `ulk migrate` requis |
| `OUTDATED_BINARY` | state.Version > binaire.Version | warn + suggestion `ulk self-update` |
| `CORRUPTED` | state.json invalid JSON | `ulk doctor` → propose re-init |
| `EXTERNAL_DRIFT` | fichiers `~/.claude/skills/ulk-*/` modifiés hors-ulk | `ulk verify --strict` |

### 3.2 Transitions critiques

> [!danger] Invariants à respecter
> 1. **`state.json` est écrit en dernier** (atomique via `.tmp` + rename) — déjà respecté
> 2. **Backup créé avant toute mutation** — déjà respecté
> 3. **Restore automatique sur erreur** — déjà respecté
> 4. **Cleanup backup uniquement après save state** — déjà respecté
> 5. *(nouveau)* **`SchemaVersion` doit être migré avant lecture** — à implémenter
> 6. *(nouveau)* **Hash binaire embed stocké dans state** → détection drift sans accès aux sources

---

## 4. Architecture cible v5.0

```
framework/cli/
├── main.go                      # entrypoint (cobra)
├── go.mod                       # module: github.com/izo/ulk (renommer ?)
│
├── cmd/                         # commandes cobra (1 fichier = 1 cmd)
│   ├── root.go
│   ├── install.go
│   ├── uninstall.go
│   ├── update.go               # checksum diff
│   ├── self_update.go          # ⭐ NEW — pull release binary
│   ├── status.go
│   ├── verify.go
│   ├── check.go
│   ├── doctor.go               # ⭐ NEW — diag + auto-fix
│   ├── migrate.go              # ⭐ NEW — state schema migration
│   ├── ma.go                   # managed agents SSE
│   └── completion.go           # ⭐ NEW — shell completion gen
│
├── internal/
│   ├── installer/              # cœur de l'installation
│   │   ├── installer.go        # orchestrateur
│   │   ├── modules.go          # ⭐ ÉTENDU — 33 modules typés
│   │   ├── state.go            # ⭐ ÉTENDU — schemaVersion + migrations
│   │   ├── rollback.go
│   │   ├── plugins.go          # ⭐ NEW — plugin discovery (.ulk/plugins.json)
│   │   └── ...
│   ├── module/                 # ⭐ NEW — 1 fichier = 1 module
│   │   ├── module.go           # interface Module
│   │   ├── skill.go            # SkillModule (figma, swift, hue, kami…)
│   │   ├── hook.go             # HookModule (memory-loop, xavier, sentinel…)
│   │   ├── mcp.go              # MCPModule (figma-mcp, stitch-mcp)
│   │   ├── cli_bundle.go       # CLIBundleModule (cloud, container, ai…)
│   │   ├── statusline.go
│   │   ├── accountability.go
│   │   ├── context_mode.go     # + SQLite migrations embarquées
│   │   ├── sentinel.go         # cascade pre-push/deploy
│   │   ├── refusal_scope.go
│   │   ├── faru.go
│   │   ├── managed_agents.go   # remplace shell-out node
│   │   └── teams.go
│   ├── config/
│   │   ├── hooks.go            # merge JSON typé (déjà OK)
│   │   ├── settings.go         # ⭐ NEW — wrapper settings.json complet
│   │   └── claude.go           # detection ~/.claude
│   ├── registry/
│   │   ├── checksums.go        # ⭐ ÉTENDU — buckets dynamiques par module
│   │   ├── diff.go
│   │   └── cli_registry.go     # ⭐ NEW — parser cli-registry.json
│   ├── llmlocal/               # ⭐ NEW — apfel + ollama detection
│   ├── output/                 # ⭐ NEW — JSON / TTY / no-color sink
│   └── version/                # ⭐ NEW — semver compare, embed version
│
├── tui/
│   ├── wizard.go               # ⭐ ÉTENDU — multi-step (profile → modules → confirm)
│   ├── progress.go
│   ├── status.go
│   └── doctor.go               # ⭐ NEW — interactive doctor view
│
├── assets/                     # ⭐ NEW — go:embed root
│   ├── agents/                 # symlink vers ../../../agents
│   ├── skills/
│   ├── community-skills/
│   ├── hooks/                  # hooks-examples/*.json + scripts .sh
│   ├── statusline/
│   └── managed-agents/
│
└── testdata/                   # fixtures pour testscript
```

### 4.1 Module = interface

```go
// internal/module/module.go
type Module interface {
    Key() string              // "figma-skills"
    Flag() string             // "--with-figma-skills"
    Label() string            // "Figma skills (7)"
    Description() string
    EnabledByDefault() bool
    Experimental() bool
    DependsOn() []string
    
    // Lifecycle — toutes opérations idempotentes, transactionnelles
    Install(ctx Context) error
    Uninstall(ctx Context) error
    Verify(ctx Context) ([]Check, error)
    Checksum(fs embed.FS) (string, error)
}
```

> [!note] Bénéfice immédiat
> Élimine les **4 niveaux de duplication** d'`install.sh`. Ajouter un module = créer un fichier dans `internal/module/`, l'enregistrer dans `module.Registry`. C'est tout.

### 4.2 Distribution

```bash
# Cible utilisateur final
brew install izo/tap/ulk          # macOS / Linuxbrew (recommandé)
go install github.com/izo/ulk@latest    # devs Go
curl -fsSL ulk.regrets.app/install | sh # wrapper qui pull le binaire goreleaser

ulk install                        # plus de clone repo nécessaire (embed)
ulk install --with-vps --profile=ios
ulk update                         # diff checksum, ré-applique deltas
ulk self-update                    # pull dernière release GitHub
```

`.goreleaser.yaml` à créer — builds darwin (amd64+arm64), linux (amd64+arm64), Homebrew formula auto-pushed.

---

## 5. Modèle de données — `state.json` v2

```json
{
  "schemaVersion": 2,
  "version": "5.0.0",
  "binaryHash": "sha256:abc123…",
  "source": "embed",
  "installedAt": "2026-05-01T11:30:00Z",
  "updatedAt": "2026-05-01T11:30:00Z",
  "claudeDir": "/Users/izo/.claude",
  "profile": "full",
  "modules": {
    "figma-skills": { "enabled": true, "version": "1.0.0" },
    "swift-skills": { "enabled": true, "version": "1.0.0" },
    "hue-skill": { "enabled": false }
  },
  "checksums": {
    "commands": "sha256:…",
    "skills/ulk": "sha256:…"
  },
  "history": [
    { "action": "install", "at": "...", "version": "5.0.0", "duration": 4.2 }
  ],
  "backup": null
}
```

**Migration v1 → v2** : champ `Modules` change de `map[string]bool` à `map[string]ModuleState{Enabled, Version}`. `cmd/migrate.go` lit la v1 et upgrade en place avec backup.

---

## 6. Commandes — Surface CLI complète

```
ulk                              # affiche version + lien aide
ulk install [flags]              # install / re-install (idempotent)
ulk uninstall --module=X | --all
ulk update [--check] [--force]   # diff checksums
ulk self-update                  # pull GitHub release binary
ulk status [--json]
ulk verify [--strict]            # détecte drift externe
ulk check                        # CLI tools + skills
ulk doctor [--fix]               # consolide verify + check + auto-fix
ulk migrate                      # state.json schema upgrade
ulk completion bash|zsh|fish
ulk ma <agent> "<prompt>"        # SSE managed agent
```

### 6.1 Flags `ulk install`

| Flag | Module / Effet |
|------|---------------|
| `--profile=web\|ios\|mobile\|full` | bundle de modules |
| `--with-X` | active module X (33 flags listés §2.1) |
| `--without-obsidian-skills` | seul opt-out (Obsidian = default on) |
| `--dry-run` | simule, n'écrit rien |
| `--audit-only` | écrit JSON, n'écrit pas dans `~/.claude` |
| `--impact` | rapport diff vs état antérieur (nouveau, ULK-244 like) |
| `--no-tui` | non-interactif (CI) |
| `--json` | output structuré (toutes les commandes) |
| `--source=<dir>` | dev-mode (override embed) |
| `--profile-default=full` | écrit le profile dans state pour re-runs |

---

## 7. Hooks complexes — Modules clés à porter

> [!warning] Ces 5 modules concentrent la complexité
> Chaque module a son fichier `internal/module/<name>.go` avec sa logique d'install/uninstall/verify et ses fixtures embarquées.

### 7.1 `accountability` (audit trail mutations)

- **Cible** : `<projet>/.ulk-reports/accountability.jsonl`
- **Hook** : `PostToolUse` matchers `Edit|Write|MultiEdit|NotebookEdit|Bash`
- **Action** : append JSONL `{ts, tool, file, agent, project}`
- **Test** : seed un projet, lance Edit, vérifie ligne ajoutée
- **Code embed** : 1 script Bash (~50 LoC) ou pure Go via `~/.claude/hooks/accountability` binaire

### 7.2 `context-mode` (token interception)

- **Cible** : `~/.claude/state/context-mode.sqlite`
- **Hook** : `PostToolUse` Bash + MCP, intercepte > 2 K tokens → ID + pointeur
- **Skill** : `/context-mode query|list|stats|purge` (sqlite3 direct)
- **Embed** : schema SQL + script Python intercepteur + fichiers SKILL.md

### 7.3 `sentinel` (cascade pre-push / pre-deploy)

- **Cible** : `~/.claude/hooks/sentinel.sh` + `<projet>/.ulk-reports/sentinel-log.jsonl`
- **Comportement** : avant `git push` → invoque xavier+ed209 ; avant `vercel deploy` → killbill+ed209
- **Mode** : `remind` (avertit) | `block` (refuse)
- **Unlock** : `touch .ulk/sentinel-cleared`

### 7.4 `refusal-scope` (governance)

- **Hook** : `UserPromptSubmit` qui parse le frontmatter `refuses:` de l'agent invoqué et bloque si match
- **Test** : agent avec `refuses: [secrets]` + prompt contenant `OPENAI_API_KEY` → bloqué

### 7.5 `statusline`

- **Cible** : `~/.claude/statusline-command.sh` (référencé dans settings.json)
- **Sortie** : `cwd · model · ctx% · P0 Kanban · git hash`
- **Source data** : `docs/todo.md` (parse kanban), `git rev-parse --short HEAD`, `claude` env

---

## 8. Tests

> [!success] Stratégie 3-niveaux

| Niveau | Outil | Couverture cible |
|--------|-------|-----------------|
| **Unit** | `go test ./...` | Modules registry, state, hooks merge, checksums, migrations (≥ 85 %) |
| **Intégration** | [`testscript`](https://pkg.go.dev/github.com/rogpeppe/go-internal/testscript) | install / update / uninstall E2E sur faux `~/.claude` (TempDir) |
| **End-to-end** | GitHub Actions matrix | macOS-14 (arm64) + ubuntu-22.04 + macOS-13 (amd64) |

Tests obligatoires :

- [ ] `install` puis `install` (idempotent, state inchangé sauf `updatedAt`)
- [ ] `install` interrompu (kill -9) → `doctor` détecte + restore
- [ ] `install` → `update` (sans changement) → "already up to date"
- [ ] `update --force` → checksums recalculés
- [ ] `uninstall --module=swift-skills` → fichiers supprimés, state à jour
- [ ] `uninstall --all` → `~/.claude/{commands/ulk,agents/ulk-*,skills/ulk-*}` vide + state.json supprimé
- [ ] `migrate` v1 → v2 préserve les modules activés
- [ ] `verify --strict` détecte fichier modifié hors-ulk
- [ ] `doctor --fix` répare un state.json corrompu
- [ ] `--json` produit JSON valide pour install/status/verify/check/doctor

---

## 9. Plan de migration

### Phase 0 — Préparation (1 j)

- Créer `docs/spec-go-installer.md` ✅ (ce document)
- Créer `docs/todo-go-installer.md` ✅ (kanban)
- Tag `v4.3.0` (état actuel) pour rollback safety

### Phase 1 — Parité modules (2 sem)

> [!todo] Bloc principal — porter les 18 modules manquants
> Voir `[[todo-go-installer]]` colonne **Phase 1**.

- Refactor `modules.go` → interface `Module`
- 18 modules portés (1 fichier par module sous `internal/module/`)
- Embed de toutes les fixtures (`assets/hooks/*.json`, scripts shell, schemas SQL)
- Tests unitaires par module

### Phase 2 — Modes & UX (1 sem)

- `ulk doctor`, `ulk migrate`, `ulk self-update`, `ulk completion`
- Output `--json` partout
- Wizard multi-step (profile → modules → confirm)
- Progress bar bubbletea câblée sur Installer.Run()

### Phase 3 — Distribution (3 j)

- `.goreleaser.yaml` (darwin/linux × amd64/arm64)
- Homebrew tap `izo/homebrew-tap` (auto-push via goreleaser)
- `install-remote.sh` réécrit (10 LoC : detect arch + download binary + verify SHA256)
- README + site/cli.astro mis à jour

### Phase 4 — Soak + cutover (1 sem)

- v5.0.0-rc.1 publié, dogfood sur projets internes
- `install.sh` réduit à un thin wrapper avec deprecation warning (déjà en partie le cas L43-45)
- Documentation migration utilisateurs (CHANGELOG, MIGRATION.md)

### Phase 5 — Suppression `install.sh` (v5.1, +1 mois)

- Suppression `install.sh`, `install-remote.sh`, `framework/install/*.sh` (-2 663 LoC Bash)
- Suppression `uninstall.sh` wrapper

---

## 10. Risques & Mitigations

| Risque | Probabilité | Impact | Mitigation |
|--------|-------------|--------|------------|
| Embed > 50 MB ralentit `brew install` | M | M | Compression UPX si > 30 MB ; sinon split community-skills hybride |
| Hooks SQLite (context-mode) cross-platform fragile | M | H | `modernc.org/sqlite` (pure Go, no CGO) |
| Migration state v1 → v2 casse une install | F | H | Backup automatique avant migrate ; tests sur fixtures v1 réelles |
| Goreleaser signing macOS (notarization) | M | M | Apple Developer ID requis ; sinon `xattr -dr com.apple.quarantine` côté user |
| `install-remote.sh` cassé pendant transition | F | H | Garder l'ancien fonctionnel pendant rc.1 ; switch DNS au cutover |
| Plugin discovery (étape future) ouvre RCE | F | H | Allowlist signatures, `~/.ulk/plugins.json` éditable user only |

---

## 11. Timing estimé (solo, senior)

| Phase | Effort | Calendrier |
|-------|--------|-----------|
| Phase 0 — prep | 0,5 j | J1 |
| Phase 1 — parité 18 modules | 8–10 j | S1–S2 |
| Phase 2 — modes & UX | 4–5 j | S2–S3 |
| Phase 3 — distribution | 2–3 j | S3 |
| Phase 4 — soak + cutover rc.1 | 4–5 j | S4 |
| Phase 5 — suppression Bash | 1 j | M+1 |

**MVP utilisable** (parité fonctionnelle complète) : **3 semaines**.
**v5.0.0 GA** (doctor + self-update + Homebrew + signed) : **4 semaines**.

> [!info] ±30 % — dépend de la nature exacte de chaque hook complexe (context-mode et sentinel sont les plus risqués).

---

## 12. Décisions ouvertes (à trancher en Phase 0)

> [!question] Trois choix qui n'ont pas besoin d'être bloquants pour démarrer mais qu'il faut nommer

1. **Module path Go** — `github.com/izo/ulk` (actuel) reste-t-il OK ? L'org GitHub est `izo`, mais le repo est aussi `ulk-ai/ulk`. Recommandation : conserver pour ne pas casser les imports.
2. **CLI bundles (`--with-cloud-clis`, etc.)** — Le binaire ne peut pas installer `aws`/`docker`/etc. lui-même de manière portable. Comportement recommandé : **détecte l'OS, suggère la commande `brew install …`**, et marque le bundle "registered" dans state.json (parité du comportement Bash). Pas d'appel `brew` direct.
3. **App Wails dormante** (`framework/cli/app/`) — Garder, archiver dans `archive/` ou supprimer ? Recommandation : déplacer dans `framework/cli/_archive/` jusqu'à décision sur ulk-app desktop.

---

## 13. Handoff

Cette spec alimente :

- `[[todo-go-installer]]` — kanban Obsidian avec tâches `GO-001` à `GO-NN`
- Agent `task-runner` (04) pour implémentation par lots
- Agent `ci-guard` (54) pour wiring CI matrix tests
- Agent `2b3` (08) pour checkpoints fin de phase
- Agent `picsou` (26) pour cost estimate distribution Homebrew (gratuit) vs notarization Apple ($99/an)

> [!cite] Sources
> - `framework/cli/cmd/install.go` (425 L)
> - `framework/cli/internal/installer/{installer,modules,state,rollback}.go` (~700 L)
> - `framework/cli/internal/{config,registry}/*.go` (~250 L)
> - `framework/cli/tui/*.go` (~290 L)
> - `install.sh` (1 116 L)
> - `framework/install/{skills,uninstall,check}.sh` (1 449 L)
> - `install-remote.sh` (94 L), `uninstall.sh` (4 L)
