# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**ulk** is an AI-assisted development toolkit — a lightweight monorepo of 45+ specialized AI agents for Claude Code.

- **agents/** — Agent definitions (custom commands)
- **packages/core** — Shared TypeScript library (parser, types, GitHub client)
- **packages/status-board** — Project tracking dashboard
- **site/** — Documentation (GitHub Pages)
- **cheatheet/** — Doc generator (Node.js, no dependencies)
- **install.sh** — Installateur (install / uninstall / check / verify)

## Essential Commands

```bash
node cheatheet/generate-unified-docs.js   # Generate ulk.md
node cheatheet/generate-registry.cjs     # Regenerate agents/registry.json + registry.md
node cheatheet/generate-commands.cjs     # Regenerate commands/ from agents/ (auto-run by install.sh)
./install.sh                              # Install agents (compile + run ulk install)
./install.sh --with-vps --with-teams     # With VPS + Agent Teams
./uninstall.sh                            # Remove installation
./tools/check-tools.sh                   # CLI + Skills diagnostic
./install.sh --check                      # idem
./install.sh --verify                     # Vérifier l'installation
./install.sh --uninstall                  # Désinstaller
```

### Options install.sh

```bash
./install.sh                              # Installation de base (inclut Figma + Swift + Flutter skills)
./install.sh --with-vps                   # + agents VPS
./install.sh --with-teams                 # + Agent Teams (expérimental)
./install.sh --with-figma-mcp             # + configurer le serveur MCP Figma automatiquement
./install.sh --with-addy-skills           # + skills addyosmani
./install.sh --with-a11y-skills           # + skills accessibilité (RAWeb/RAAM)
./install.sh --with-obsidian-skills       # + skills Obsidian (kepano)
./install.sh --with-nothing-design        # + skill Nothing design system (dominikmartn)
./install.sh --with-memory-loop           # + hooks memory loop
./install.sh --dry-run                    # Simuler sans modifier
```

### Community Skills (bundlés par défaut)

Figma (7) : figma-use, figma-implement-design, figma-code-connect, figma-generate-library, figma-generate-design, figma-create-design-system-rules, figma-create-new-file — installés sous `~/.claude/skills/figma-*/`
Swift (7) : SwiftUI Pro, SwiftData Pro, Concurrency Pro, Testing Pro, iOS A11y, Architecture, Security — installés sous `~/.claude/skills/swift-*/`
Flutter (2) : Flutter Tester, OWASP Mobile Security — installés sous `~/.claude/skills/flutter-*/`
context-audit (1) : `/context-audit` — health score 0-100, détecte token waste (MCP inutiles · CLAUDE.md bloaté · skills surdimensionnées · settings manquants) — installé sous `~/.claude/skills/context-audit/`

Sources : `community-skills/figma/` (Figma Inc., Figma Terms) · `community-skills/swift/` (twostraws + communauté) · `community-skills/flutter/` (Harishwarrior) · `community-skills/nothing/` (dominikmartn, MIT) · `community-skills/context-audit/` (Vesely/skills)

## CLI Tools

**Priority rule**: CLI available → use it (0 tokens). No CLI + MCP configured → use MCP. Neither → inform user.

Key CLIs: `gh` (GitHub), `vercel` (deploy), `neonctl` (DB), `gws` (Google), `resend` (email).
LLM-local: `apfel` (macOS 26+) — delegue les micro-taches (extraction, classification, resume) a Apple Intelligence (gratuit, local, 0 tokens Claude). Install : `brew install Arthur-Ficial/tap/apfel`. Protocole : `agents/_shared/apfel-protocol.md`. 10 agents integres : godspeed, 2b3, vision, robocop, shuri, friday, strange, lovecraft, sargeras, ed209. Log cumulatif : `docs/apfel-report.md`.
MCP-only: Figma, Notion, Linear (no viable CLI).

Full registry: `tools/cli-registry.json` · Skills: `~/.claude/skills/ulk-*/` · `swift-*/` · `flutter-*/`

## Agent System

Primary entry: `/ulk:bruce` (or `"bruce"`) — auto-detects project state, orchestrates all agents.

Key agents: Bruce (25) orchestrator · Godspeed (00) diagnostic · Shuri (01) docs pipeline · Task Runner (04) · 2b3 (08) checkpoint · Robocop (11) error fix · Blackemperor (18) multi-mode · Sargeras (45) 10-axis audit · Rodin (46) Socratic · Tony (50) engineer-in-chief (brief → stack + archi + timing) · Strange (16) reverse doc + **prompt reverse-engineering** · ED-209 (52) security audit · **Routine (53)** cloud routine architect · **CI Guard (54)** CI/CD auto-fix · **Context Audit (55)** token waste + health score · **Killbill (56)** cost killer + killswitch Vercel/GitHub/Neon

Agent folders: `orchestrators/` · `docs/` · `audit/` · `session/` · `mobile/` · `sync/` · `specials/` · `routines/` + `analyze/` · `deploy/` · `test/` · `frontend/` · `vps/`

Agent numbering: numéros globaux préservés, prochain: **57**. Registry: `agents/registry.json` (auto-généré via `node cheatheet/generate-registry.cjs`).

Agent phases (frontmatter `phase:`): define · plan · build · verify · review · ship · orchestrator. Grille complète: `agents/_shared/phase-grid.md`.

## Memory

8 agents with persistent memory via `.claude/agents/` + `memory: local`. Stored in `~/.claude/agent-memory-local/<agent>/`.

Orchestrators pass `CONTEXTE PROJET:` blocks to sub-agents (saves 3-10K tokens/agent).

State files: `docs/spec.md` (spec) · `docs/todo.md` (Monoboard Kanban) · `CLAUDE.md` (this)

### Knowledge Vault Loop (Obsidian-compatible)

Cross-session memory via Obsidian-compatible vault. Three commands on `lovecraft (47)`:

- **`lovecraft memory capture`** — `MEMORY.md` (project root) → `docs/_memory/<category>/` (delegates to obsidian-vault 39)
- **`lovecraft memory distribute`** — `docs/_memory/` → `CLAUDE.md` block `<!-- vault:begin -->...<!-- vault:end -->` (delegates to shuri 01 mode=sync)
- **`lovecraft memory surface`** — read-only summary for godspeed/bruce/gandalf

Auto-integration: 2b3 (Phase 5.7) captures, godspeed (Phase 1.5) surfaces, gandalf (Phase 5) audits health.

Opt-in hooks: `./install.sh --with-memory-loop` copies `.claude/hooks-examples/memory-loop.json` (manual merge into `~/.claude/settings.json` required).

Spec: `agents/_shared/memory-protocol.md`

## Path-Specific Rules (`.claude/rules/`)

- `agents-authoring.md` — agent creation conventions (`agents/**`)
- `frontend-agents.md` — frontend agent rules (`agents/frontend/**`)
- `cheatheet.md` — doc generator rules (`cheatheet/**`)
- `packages.md` — build & test commands (`packages/**`)
- `native-features.md` — /batch, auto memory, /schedule (key agents)
- `session-practices.md` — session hygiene, Gandalf usage

## Plugins Officiels Anthropic (intégrés)

Principe : **ne pas réinventer** — les agents ulk délèguent aux plugins officiels quand ils couvrent le besoin.
Référence complète : `agents/_shared/plugins-protocol.md`

| Plugin | Skill / Commande | Utilisé par | Rôle |
|--------|-----------------|-------------|------|
| `feature-dev` | `/feature-dev` | task-runner (04) | Workflow 7 phases pour features M/L/XL |
| `code-simplifier` | `/simplify` | vision (05), 2b3 (08) | Simplification code récemment modifié |
| `commit-commands` | `/commit` | 2b3 (08), task-runner (04) | Commit adapté au style du repo |
| `commit-commands` | `/commit-push-pr` | blackemperor (18) mode=ship | Commit + push + PR automatique |
| `pr-review-toolkit` | `/pr-review-toolkit:review-pr` | 2b3 (08) Phase 4.5, blackemperor (18) mode=release | Review diff : bugs, types, tests, erreurs silencieuses |
| `frontend-design` | `/frontend-design` | brique (frontend/01) | UI production-grade avec esthétique distinctive |
| `claude-md-management` | `/claude-md-improver` | claude-md-optimizer (42) | Audit CLAUDE.md avec scoring A-F (100pts) |
| `claude-md-management` | `/claude-md-management:revise-claude-md` | shuri (01) sync, 2b3 (08) | Mise à jour CLAUDE.md avec learnings |
| `claude-code-setup` | `/claude-automation-recommender` | tony (50) from-scratch | Recommander MCP, Skills, Hooks, Plugins |

Prérequis : plugins installés via le marketplace Claude Code (`~/.claude/plugins/`).

## Skills Figma (bundlées)

Skills officielles Figma pour design → code. Installées dans `~/.claude/skills/figma-*/`.  
Référence complète : `agents/_shared/figma-protocol.md` · Source : `community-skills/figma/`

| Skill | Invocation | Agent principal |
|-------|-----------|----------------|
| figma-implement-design | `/figma-implement-design [url]` | brique (frontend/01) |
| figma-use | `/figma-use [demande]` | brique (frontend/01) |
| figma-create-design-system-rules | `/figma-create-design-system-rules` | brique (frontend/01) |
| figma-code-connect | `/figma-code-connect` | brique (frontend/01) |
| figma-generate-library | `/figma-generate-library` | agamotto (17) |
| figma-generate-design | `/figma-generate-design` | brique (frontend/01) |
| figma-create-new-file | `/figma-create-new-file [type] [nom]` | brique (frontend/01) |

MCP Figma : `claude mcp add --transport http figma https://mcp.figma.com/mcp`  
Ou via install.sh : `./install.sh --with-figma-mcp`

## Cloud Routines (Claude Code Routines)

Sessions Claude Code cloud autonomes — tournent sans machine locale, sans approbation humaine.
Docs : `https://code.claude.com/docs/en/routines` · Protocole partagé : `agents/_shared/routines-protocol.md`

**Créer une routine** : `/schedule` en CLI · ou `https://claude.ai/code/routines` · ou `"routine"` → agent 53

| Agent → Routine | Trigger optimal | Fréquence/Event |
|-----------------|----------------|-----------------|
| `2b3` (08) checkpoint | Schedule | Daily 18h |
| `godspeed` (00) diagnostic | Schedule | Weekly |
| `robocop` (11) / `ci-guard` (54) | GitHub `check_suite.completed` (failed) | Réactif |
| `strange` (16) reverse doc | GitHub `pull_request.closed` (merged) | Réactif |
| `sargeras` (45) audit | Schedule | Weekly Monday |
| `lovecraft` (47) memory loop | Schedule | Daily 8h |
| `ed209` (52) security | Schedule | Monthly |

**Agents Routines** (`agents/routines/`) :
- `53-routine.md` — Routine Architect : convertit un agent ULK en prompt self-contained + config trigger
- `54-ci-guard.md` — CI Guard : GitHub trigger `check_suite.completed` → corrèle + draft PR fix

## Important Notes

- `package.json` at root is for workspaces (packages/*, site) — agents themselves are dependency-free Markdown
- `ulk.png` optimized (1.8MB → 179KB via pngquant — ULK-020 done)
- Agent Teams: experimental, activated via `.claude/settings.local.json`
- GitHub Pages: https://izo.github.io/ulk/ — auto-deploy on `main` push
- Mastery tips: `agents/_shared/claude-code-mastery.md`
- Upgrade existing install: `git pull && ./install.sh`
