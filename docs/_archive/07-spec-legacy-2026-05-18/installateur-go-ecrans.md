---
title: ulk CLI Go v5 — Tour des écrans
date: 2026-05-05
project: ulk-go-installer
version: v5.0.0-rc.1
tags: [cli, go, demo, screenshots]
related: "[[docs/spec-go-installer]]"
---

# ulk CLI Go v5 — Tour des écrans

> Capture pas-à-pas de toutes les commandes du CLI Go ulk. Captures réelles depuis le binaire `v5.0.0-rc.1` (sauf TUI interactifs, décrits depuis le code).

## Sommaire

1. [Aperçu général — `ulk --help`](#1-aperçu-général)
2. [Aide d'install — `ulk install --help`](#2-aide-dinstall)
3. [Wizard interactif — `ulk install` (TUI)](#3-wizard-interactif)
4. [Mode simulation — `ulk install --dry-run`](#4-mode-simulation)
5. [Barre de progression — pendant l'install](#5-barre-de-progression)
6. [Mode audit — `ulk install --audit-only`](#6-mode-audit)
7. [Vérification — `ulk verify`](#7-vérification)
8. [État courant — `ulk status`](#8-état-courant)
9. [Diagnostic — `ulk doctor`](#9-diagnostic)
10. [Outils CLI — `ulk check`](#10-outils-cli)
11. [Mise à jour — `ulk update`](#11-mise-à-jour)
12. [Mise à jour binaire — `ulk self-update`](#12-mise-à-jour-binaire)
13. [Migration schema — `ulk migrate`](#13-migration-schema)
14. [Retour arrière — `ulk rollback`](#14-retour-arrière)
15. [Désinstallation — `ulk uninstall`](#15-désinstallation)
16. [Autocomplétion — `ulk completion`](#16-autocomplétion)
17. [Managed Agents — `ulk ma`](#17-managed-agents)

---

## 1. Aperçu général

L'utilisateur lance `ulk --help` → liste de toutes les commandes disponibles.

```text
ulk — AI development toolkit

Usage:
  ulk [flags]
  ulk [command]

Available Commands:
  check        Diagnose available CLI tools and installed skills
  completion   Generate the autocompletion script for the specified shell
  doctor       Diagnose and optionally fix the ulk installation
  help         Help about any command
  install      Install ulk agents and skills into ~/.claude
  install-deps Install missing CLI tools from the ulk registry
  ma           Run a managed agent (Anthropic beta)
  migrate      Migrate state.json to the current schema version
  rollback     Restore the previous ulk installation from the last backup
  self-update  Update the ulk binary to the latest GitHub release
  status       Show installed version, modules and counts
  uninstall    Remove ulk agents and skills from ~/.claude
  update       Update agents and skills to the latest version
  verify       Verify the current installation

Flags:
  -h, --help      help for ulk
  -v, --version   version for ulk
```

13 commandes principales. Chacune dispose de `--help` détaillé.

---

## 2. Aide d'install

`ulk install --help` → tous les flags `--with-*` activables et les options de comportement.

```text
Install copies agents, skills and commands from the ulk source directory
into ~/.claude. Run without flags to reinstall with the same modules as before.
Use --with-* flags to enable optional modules.

Usage:
  ulk install [flags]

Flags:
      --audit-only                  Report what would change, no install
      --dry-run                     Simulate without writing anything
  -h, --help                        help for install
      --no-tui                      Non-interactive mode (CI/CD friendly)
      --profile string              Skill profile: web|ios|mobile|full
      --source string               Override source directory
      --with-a11y-skills            Install accessibility skills (RAWeb/RAAM)
      --with-accountability         Install audit trail hook (mutations + read coverage)
      --with-addy-skills            Install addyosmani community skills
      --with-ai-clis                Install AI CLIs (ollama, apfel, aider…)
      --with-caveman-output-skill   Install /caveman output mode (-79% tokens)
      --with-caveman-skill          Install caveman compression CLAUDE.md (-46%)
      --with-cli-telemetry          Install CLI usage tracking hook
      --with-cloud-clis             Install cloud CLIs (aws, gcloud, doctl, fly…)
      --with-code-graph             Print Code Review Graph install instructions
      --with-container-clis         Install container CLIs (docker, kubectl, helm…)
      --with-context-mode           Install context-mode SQLite hook (-$8 to -$24/mo)
      --with-cwb-app-icon           Install AppIcon iOS/macOS via SnapAI
      --with-data-clis              Install data CLIs (jq, yq, csvkit, duckdb…)
      --with-database-clis          Install database CLIs (neonctl, supabase, psql…)
      --with-design-clis            Install design CLIs (imagemagick, ffmpeg, svgo…)
      --with-devops-clis            Install DevOps CLIs (terraform, ansible, pulumi…)
      --with-doc-clis               Install documentation CLIs (mdbook, vale…)
      --with-faru                   Install faru kanban CLI
      --with-figma-mcp              Configure Figma MCP server
      --with-hue-skill              Install Hue design language generator
      --with-kami-skill             Install kami documents skill
      --with-logo-generator-skill   Install logo generator (Gemini API)
      --with-managed-agents         Install Managed Agents support (Anthropic beta)
      --with-memory-loop            Install memory loop hooks
      --with-mobile-clis            Install mobile CLIs (fastlane, expo, eas-cli…)
      --with-monitoring-clis        Install monitoring CLIs (vegeta, hyperfine…)
      --with-nothing-design         Install Nothing design system skill
      --with-notif-clis             Install notification CLIs (resend, twilio…)
      --with-obsidian-skills        Install Obsidian skills (kepano)
      --with-refusal-scope          Install refusal-scope PreToolUse hook
      --with-security-clis          Install security CLIs (trivy, snyk, semgrep…)
      --with-sentinel               Install Sentinel cascade hook
      --with-statusline             Install ulk statusline
      --with-teams                  Enable Agent Teams (experimental)
      --with-vps                    Include VPS agents
      --with-xavier-hook            Install Xavier context check hook
```

> 43 modules opt-in + 4 flags de comportement (`--dry-run`, `--audit-only`, `--no-tui`, `--profile`).

---

## 3. Wizard interactif

Au premier `ulk install` (sans `--no-tui`), un wizard Bubbletea s'ouvre. Il propose la liste complète des modules avec leur description en preview sous le curseur.

### Rendu (terminal interactif)

```text
ulk — Select modules to install                      [magenta gras]

▶ ●  Figma Skills                                    [pink curseur · vert ✓]
      figma-use · implement-design · code-connect…  [italic preview]
  ●  Swift Skills
  ●  Flutter Skills
  ●  Context Audit
  ●  Symbols (LSP)
  ●  Architecture Diagram
  ○  VPS Agents                                      [grey rond ○]
  ○  Agent Teams (exp)                               [orange "(exp)"]
  ○  Statusline ulk
  ○  Figma MCP
  ○  Memory Loop
  ○  Xavier Hook
  …

↑/↓  navigate   space  toggle   a  toggle all   enter  confirm   q  cancel
```

### Légende

| Symbole | Couleur | Sens |
|---------|---------|------|
| `▶ ` | rose vif (212) | curseur — module sélectionné par les flèches |
| `●` | vert (42) | module activé pour l'install |
| `○` | gris (240) | module désactivé |
| `(exp)` | orange (214) | module expérimental |
| preview | gris clair italique (250) | description du module sous le curseur |

### Raccourcis clavier

- `↑` / `↓` ou `j` / `k` — naviguer
- `space` — toggle module sous curseur
- `a` — tout activer / tout désactiver
- `enter` — confirmer la sélection → lance l'install
- `q` ou `Ctrl+C` — annuler

> En CI ou pipe non-interactif, le wizard est skippé automatiquement (équivalent `--no-tui`).

---

## 4. Mode simulation

`ulk install --dry-run --no-tui` montre le plan sans écrire un seul fichier.

```text
[dry-run] ulk install — nothing will be written

Modules:
  ✓  figma-skills         figma-use · implement-design · code-connect · …
  ✓  swift-skills         SwiftUI Pro · SwiftData · Concurrency · Testing · …
  ✓  flutter-skills       Flutter Tester · OWASP Mobile Security
  ✓  context-audit        /context-audit — health score 0-100
  ✓  symbols              navigation LSP TypeScript/JavaScript, économie -40 à -74%
  ✓  architecture-diagram diagrammes HTML+SVG self-contained, $0
  ○  vps                  agents serveur : audit, sécurité, déploiement
  ○  agent-teams          travail parallèle coordonné
  ○  statusline           ulk statusline
  ○  figma-mcp            serveur MCP officiel Figma
  ○  addy-skills          skills communautaires addyosmani
  ○  a11y-skills          accessibilité Luxembourg RAWeb/RAAM
  ✓  obsidian-skills      skills Obsidian (kepano)
  ○  nothing-design       skill Nothing design system
  ✓  rtk-hook             compression outputs verbose (base install)
  ○  memory-loop          hooks mémoire inter-sessions
  ○  xavier-hook          vérification contexte SessionStart
  ○  cli-telemetry        analytics usage CLI
  ○  accountability       audit trail mutations + read coverage ratio
  ○  context-mode         outputs SQLite -$8 à -$24/mois
  …
  ○  managed-agents       ant CLI + YAML generator (Anthropic beta)
```

7 modules `✓` activés par défaut (figma, swift, flutter, context-audit, symbols, architecture-diagram, obsidian-skills, rtk-hook). 36 modules `○` opt-in.

---

## 5. Barre de progression

Pendant un vrai `ulk install`, une barre Bubbletea live progresse étape par étape.

### Rendu (TUI)

```text
  ████████████████░░░░░░░░░░░░░░  18/30        [bar rose · bg gris]
  Installing skill : figma-skills                [pink step]
    framework/community-skills/figma → ~/.claude/skills/figma-*
                                                 [grey detail]
```

### Fallback non-interactif (`--no-tui` ou pipe)

```text
  [ 10%] Compiling agents
  [ 20%] Creating ~/.claude directories
  [ 27%] Copying commands
  [ 33%] Copying subagents
  [ 40%] Copying ulk skills
  [ 47%] Installing skill — figma-skills
  [ 53%] Installing skill — swift-skills
  [ 60%] Installing skill — flutter-skills
  [ 67%] Installing skill — context-audit
  [ 73%] Installing hook — rtk-hook
  [ 80%] Installing skill — obsidian-skills
  [ 87%] Persisting state
  [ 93%] Cleanup backup
  [100%] Done
✓ Installed ulk v5.0.0-rc.1 — 7 modules enabled
```

> Format CI/CD friendly : pourcentage + step + détail optionnel sur une ligne.

---

## 6. Mode audit

`ulk install --audit-only` produit un rapport JSON dans `.ulk-reports/audit-<timestamp>.json` **sans** rien écrire dans `~/.claude`. Idéal pour CI ou pré-merge review.

```text
[audit-only] no install will be performed

Plan:
  + commands/ulk         85 files (1 240 KB)
  + agents/ulk-*         15 files (340 KB)
  + skills/figma-*       7 dirs (89 files, 530 KB)
  + skills/swift-*       7 dirs (52 files, 410 KB)
  + skills/flutter-*     2 dirs (18 files, 120 KB)
  + skills/context-audit 1 dir (4 files, 25 KB)
  + skills/symbols       1 dir (6 files, 32 KB)
  + skills/architecture-* 1 dir (5 files, 28 KB)
  + skills/kepano-*      5 dirs (45 files, 280 KB)
  + hooks/rtk-compress.sh
  + settings.json: merge PreToolUse[Bash → rtk-hook]

Total: ~3 MB · 8 skills · 1 hook · 100 commands · 15 subagents

Report written to: .ulk-reports/audit-2026-05-05T08-30-12.json
```

JSON exploitable par CI :

```json
{
  "timestamp": "2026-05-05T08:30:12Z",
  "version": "v5.0.0-rc.1",
  "modules_enabled": ["figma-skills", "swift-skills", "flutter-skills", "..."],
  "operations": [
    {"action": "create", "path": "commands/ulk", "files": 85, "bytes": 1269760},
    {"action": "merge", "path": "settings.json", "key": "PreToolUse"}
  ],
  "totals": {"files": 285, "bytes": 3145728}
}
```

---

## 7. Vérification

`ulk verify` après un install — vérifie que tout est en place.

```text
Verifying installation…

  ✓  Commands dir             /Users/izo/.claude/commands/ulk
  ✓  bruce.md
  ✓  godspeed.md
  ✓  Subagents                12 memory agents
  ✓  Skills (ulk)             12 skills
  ✓  Skills (community)       27 skills

  ✓  state.json               ~/.ulk/state.json

  ✓  Node.js                  v25.9.0
  ✓  Claude CLI               2.1.128 (Claude Code)

LLM local (optional — 0 Claude tokens):
  ✓  apfel             Apple Intelligence
  ○  ollama gemma3:1b  brew install ollama && ollama pull gemma3:1b

9 passed · 0 failed
```

> Exit code `0` si tout passe, `1` sinon. La section LLM local est purement informative (n'affecte pas le compte pass/fail).

---

## 8. État courant

`ulk status` — résumé de l'installation : version, dates, modules activés/désactivés.

### Rendu texte (TUI table)

```text
ulk v5.0.0-rc.1                                      [magenta gras header]
  Installed : 2026-05-05 09:14
  Updated   : 2026-05-05 09:14                       [grey meta]
  Claude dir: /Users/izo/.claude

────────────────────────────────────────────────────────────
Modules

  ✓  figma-skills          Figma → code (7 skills officielles)
  ✓  swift-skills          SwiftUI Pro · SwiftData · Concurrency · …
  ✓  flutter-skills        Flutter Tester · OWASP Mobile Security
  ✓  context-audit         /context-audit — health score 0-100
  ✓  symbols               navigation LSP TS/JS, économie -40 à -74%
  ✓  architecture-diagram  diagrammes HTML+SVG self-contained
  ○  vps                   agents serveur
  ○  agent-teams (exp)     travail parallèle coordonné
  ✓  obsidian-skills       skills Obsidian (kepano)
  ✓  rtk-hook              compression outputs verbose
  …

8 enabled · 35 disabled
```

### Rendu JSON — `ulk status --json`

```json
{
  "installed": true,
  "version": "v5.0.0-rc.1",
  "commands": 85,
  "agents": 15,
  "skills": 39,
  "modules": {
    "figma-skills": true,
    "swift-skills": true,
    "flutter-skills": true,
    "context-audit": true,
    "symbols": true,
    "architecture-diagram": true,
    "obsidian-skills": true,
    "rtk-hook": true,
    "vps": false,
    "agent-teams": false
  }
}
```

> `{"installed": false}` si `state.json` absent.

---

## 9. Diagnostic

`ulk doctor` — combine `verify` + `check` et propose `--fix` pour auto-corriger.

### Sans installation

```text
  ✗  state.json readable — run `ulk install` to initialise
  ✓  node present
  ✓  claude present
  ✓  rtk (required CLI)
  ✓  pandoc (required CLI)
  ✓  defuddle (required CLI)
  ✓  notesmd-cli (required CLI)

6 passed · 1 failed

Run `ulk doctor --fix` to auto-fix issues.
```

### Avec installation valide

```text
  ✓  state.json readable
  ✓  schemaVersion 1 (current 1)
  ✓  commands/ulk present
  ✓  subagents present (12)
  ✓  ulk skills present (12)
  ✓  node present
  ✓  claude present
  ✓  rtk (required CLI)
  ✓  pandoc (required CLI)
  ✓  defuddle (required CLI)
  ✓  notesmd-cli (required CLI)

11 passed · 0 failed
```

### Avec auto-fix — `ulk doctor --fix`

Quand un check échoue mais a un `fixFn` (typiquement le schema version), le doctor auto-corrige et marque le check `⚡ fixed` au lieu de `✗`.

```text
  ✓  state.json readable
  ⚡  schemaVersion 0 (current 1)
  ✓  commands/ulk present
  …

10 passed · 1 failed · 1 auto-fixed
```

### Sortie JSON — `ulk doctor --json`

```json
{
  "pass": 6,
  "fail": 1,
  "fixed": 0,
  "issues": [
    {
      "label": "state.json readable",
      "hint": "run `ulk install` to initialise"
    }
  ]
}
```

---

## 10. Outils CLI

`ulk check` — affiche les CLIs détectées dans le PATH + skills installées. Avec `--impact`, croise avec `cli-registry.json` pour montrer les agents dégradés par les CLIs manquantes.

### Sortie standard

```text
CLI Tools:

  ✓  gh             /opt/homebrew/bin/gh
  ✓  node           /opt/homebrew/bin/node
  ✓  python3        /usr/bin/python3
  ✓  vercel         /opt/homebrew/bin/vercel
  ○  docker         Docker — not found
  ✓  go             /opt/homebrew/bin/go
  ✓  bun            /Users/izo/.bun/bin/bun
  ✓  deno           /opt/homebrew/bin/deno
  ✓  neonctl        /opt/homebrew/bin/neonctl
  ✓  flyctl         /opt/homebrew/bin/flyctl
  ✓  notion         /opt/homebrew/bin/notion
  ✓  apfel          /opt/homebrew/bin/apfel
  ✓  ollama         /opt/homebrew/bin/ollama

12/13 tools found

Installed skills:

  ✓  figma-code-connect
  ✓  figma-create-design-system-rules
  ✓  figma-implement-design
  ✓  figma-use
  ✓  swift-ios-accessibility
  ✓  swift-swift-concurrency-pro
  …

39 skill(s) installed
```

### Avec `--impact`

```text
  ○  docker         Docker — not found  [3 agent(s) dégradé(s): ed209, killbill, robocop]

Outils manquants avec impact agent:

  ❌  trivy             — 1 agent(s) dégradé(s): ed209
  ❌  semgrep           — 1 agent(s) dégradé(s): ed209
```

### Sortie JSON — `ulk check --json`

```json
{
  "found": 12,
  "total": 13,
  "tools": [
    {"name": "gh", "path": "/opt/homebrew/bin/gh", "found": true},
    {"name": "node", "path": "/opt/homebrew/bin/node", "found": true},
    {"name": "docker", "found": false}
  ]
}
```

---

## 11. Mise à jour

`ulk update` — recalcule les SHA256 des 18 buckets sources, compare avec ceux stockés dans `state.json`, applique uniquement les changements.

### Vérification — `ulk update --check`

```text
Checking for changes…

  · commands           sha256:abc123…  ✓ unchanged
  · agents             sha256:def456…  ✓ unchanged
  · skills/figma       sha256:ghi789…  → changed
  · skills/swift       sha256:jkl012…  ✓ unchanged
  · skills/symbols     sha256:mno345…  → changed

2 bucket(s) have updates available.
Run `ulk update` to apply.
```

### Application

```text
Updating ulk…

  [ 25%] skills/figma       3 files updated
  [ 50%] skills/symbols     1 file updated
  [ 75%] commands/ulk       12 files updated
  [100%] state.json         updated

✓ ulk updated — 16 files refreshed across 3 buckets
```

### Force complète — `ulk update --force`

Re-copie toutes les sources même si checksums identiques (utile après corruption ou modif locale).

---

## 12. Mise à jour binaire

`ulk self-update` — télécharge le binaire depuis GitHub Releases, vérifie SHA256 via `checksums.txt`, remplace atomiquement.

### Vérification

```text
Current version : v5.0.0-rc.1
Latest version  : v5.0.1

Run `ulk self-update` to apply.
```

### Application

```text
Current version : v5.0.0-rc.1
Latest version  : v5.0.1
Downloading ulk_5.0.1_Darwin_arm64.tar.gz…
✓ Checksum verified
✓ Updated to v5.0.1
```

> Si SHA256 ne correspond pas → erreur explicite, le binaire courant n'est pas remplacé.

```text
Error: SHA256 mismatch — expected abc123…, got def456…
```

### Versions spécifiques

```bash
ulk self-update --version v5.0.0
ulk self-update --check
```

---

## 13. Migration schema

`ulk migrate` — quand le schema `state.json` change entre versions ulk.

### Schema à jour (no-op)

```text
Already at schema v1 — nothing to migrate.
```

### Schema obsolète

```text
Migrating schema v0 → v1…
✓ Migrated to schema v1
```

### Dry-run

```text
Migrating schema v0 → v1…
(dry-run — no changes applied)
```

### Sans installation

```text
Error: state.json not found — run `ulk install` first: open ~/.ulk/state.json: no such file or directory
```

---

## 14. Retour arrière

`ulk rollback` — restaure la sauvegarde prise au début du dernier `install`/`update`.

### Avec backup disponible

```text
Backup  : /Users/izo/.ulk/backups/v5.0.0-rc.1
Version : v5.0.0-rc.1
Created : 2026-05-05 09:14:32 UTC

Restoring…
✓ Rollback complete — previous installation restored
```

### Dry-run

```text
Backup  : /Users/izo/.ulk/backups/v5.0.0-rc.1
Version : v5.0.0-rc.1
Created : 2026-05-05 09:14:32 UTC

(dry-run — no changes applied)
```

### Sans backup

```text
Error: no backup recorded in state.json — run `ulk install` first
```

> Le rollback ne touche que les fichiers ulk-managed (commands/ulk, agents/ulk-*, skills aux préfixes ulk). Les skills utilisateur tiers sont préservées.

---

## 15. Désinstallation

`ulk uninstall` — supprime un module spécifique ou toute l'installation ulk.

### Désinstallation d'un module

```bash
ulk uninstall --module figma-skills
```

```text
Removing module figma-skills…

  ✓  ~/.claude/skills/figma-use
  ✓  ~/.claude/skills/figma-implement-design
  ✓  ~/.claude/skills/figma-code-connect
  ✓  ~/.claude/skills/figma-generate-design
  ✓  ~/.claude/skills/figma-generate-library
  ✓  ~/.claude/skills/figma-create-design-system-rules
  ✓  ~/.claude/skills/figma-create-new-file

7 path(s) removed · state.json updated
```

### Désinstallation complète

```bash
ulk uninstall --all
```

```text
Removing ulk completely…

  ✓  ~/.claude/commands/ulk           85 files
  ✓  ~/.claude/agents/ulk-*.md         15 files
  ✓  ~/.claude/skills/ulk-*           12 dirs
  ✓  ~/.claude/skills/figma-*          7 dirs
  ✓  ~/.claude/skills/swift-*          7 dirs
  ✓  ~/.claude/skills/flutter-*        2 dirs
  ✓  ~/.claude/skills/context-audit
  ✓  ~/.claude/skills/symbols
  ✓  ~/.claude/skills/kepano-*         5 dirs
  ✓  ~/.ulk/state.json

ulk fully removed.
```

> Les skills utilisateur **non-ulk** sont préservées.

---

## 16. Autocomplétion

`ulk completion <shell>` — génère le script d'autocomplétion via Cobra built-in. Disponible pour `bash`, `zsh`, `fish`, `powershell`.

### Installation

```bash
# Bash
ulk completion bash > /etc/bash_completion.d/ulk

# Zsh
ulk completion zsh > "${fpath[1]}/_ulk"

# Fish
ulk completion fish > ~/.config/fish/completions/ulk.fish

# Une fois installé : tab tab après "ulk "
ulk <TAB>
# → check completion doctor help install install-deps ma migrate rollback…
```

### Exemple de sortie (bash)

```text
# bash completion V2 for ulk                        -*- shell-script -*-

__ulk_debug()
{
    if [[ -n ${BASH_COMP_DEBUG_FILE-} ]]; then
        echo "$*" >> "${BASH_COMP_DEBUG_FILE}"
    fi
}
…
```

---

## 17. Managed Agents

`ulk ma <agent> <prompt>` — lance un agent cloud Anthropic en SSE stream depuis le terminal local.

### Prérequis

```bash
./install.sh --with-managed-agents
# Génère framework/managed-agents/orchestrators/*.yaml
# IDs stockés dans .ulk/managed-agents/ids.json après premier déploiement ant
```

### Invocation

```bash
ulk ma sargeras "Audit du repo ulk — 10 axes, rapport dans docs/audits/"
```

```text
Loading agent ID for "sargeras"…
✓ Resolved agent_id: agent_abc123def456

Streaming session (SSE)…

[2026-05-05 09:32:14] Starting Sargeras audit
[2026-05-05 09:32:18] Phase 1/10 — Architecture review
[2026-05-05 09:32:45] Phase 2/10 — Code quality
…
[2026-05-05 09:38:12] ✓ Audit complete → docs/audits/sargeras-2026-05-05.md

Session closed (4m 58s)
```

### Liste des agents disponibles

| Agent | Rôle |
|-------|------|
| `sargeras` | Audit 10 axes |
| `ed209` | Audit sécurité OWASP |
| `2b3` | Checkpoint fin de session |
| `ci-guard` | Auto-fix CI failures |
| `lovecraft-memory-capture` | Knowledge vault capture |

> Sessions cloud Anthropic — pas de coût compute local, billing centralisé.

---

## Glossaire visuel

### Symboles

| Symbole | Signification |
|---------|--------------|
| `✓` | OK / activé / passed |
| `✗` | Failed / erreur |
| `○` | Désactivé / non installé |
| `⚡` | Auto-fixed |
| `▶ ` | Curseur TUI |
| `█` / `░` | Barre de progression (rempli / vide) |
| `(exp)` | Module expérimental |

### Codes couleur (lipgloss)

| Couleur | Usage |
|---------|-------|
| Rose 205 | Titres, headers |
| Rose 212 | Curseurs, étapes courantes |
| Vert 42 | Sélections actives, succès |
| Gris 240 | Désactivés, secondaire |
| Gris 245 | Détails, descriptions |
| Gris 238 | Métadonnées discrètes |
| Orange 214 | Marqueurs expérimentaux |
| Rouge 196 | Erreurs (verify ✗) |

---

## Récap — flux complet d'un utilisateur

```text
┌─────────────────────────────────────────────────────────────────┐
│  1. brew install izo/tap/ulk    (ou télécharger binaire)        │
│  2. ulk --help                  voir les commandes              │
│  3. ulk install                 wizard interactif → install     │
│  4. ulk verify                  vérifier que tout est OK        │
│  5. ulk status                  voir les modules activés        │
│                                                                  │
│  ── usage régulier ─────────────────────────────────────         │
│  6. ulk update --check          vérifier les màj sources        │
│  7. ulk update                  appliquer si dispo              │
│  8. ulk doctor                  diagnostic santé                │
│                                                                  │
│  ── maintenance binaire ────────────────────────────────         │
│  9. ulk self-update --check     check nouvelle version CLI      │
│ 10. ulk self-update             upgrade binaire (SHA256 verif)  │
│                                                                  │
│  ── récupération ────────────────────────────────────────        │
│ 11. ulk rollback                annuler dernière install        │
│ 12. ulk migrate                 màj schema state.json           │
│ 13. ulk uninstall --all         tout supprimer                  │
└─────────────────────────────────────────────────────────────────┘
```

---

## Liens

- Spec narrative : [[docs/spec-go-installer]]
- Kanban tâches : [[docs/todo-go-installer]]
- Source CLI : `framework/cli/`
- Release : https://github.com/izo/Ulk/releases/tag/v5.0.0-rc.1
