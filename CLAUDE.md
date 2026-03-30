# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## About the Name

**Bruce** (real name **Ulk**) is a Swedish Vallhund — a Viking dog breed. "Ulk" means "wolf" in Old Norse.

## Project Overview

**ulk** is an AI-assisted development toolkit organized as a **lightweight monorepo**:

- **agents/** — 45+ specialized AI agents (custom commands for Claude Code)
- **commands/** — Installable Custom Commands (symlinked via `install.sh`)
- **packages/core** — Shared TypeScript library (parser, types, GitHub client)
- **packages/status-board** — Unified dashboard for project tracking
- **packages/apple** — macOS SwiftUI app (planned)
- **schemas/** — JSON Schema for cross-platform data exchange (JS <-> Swift)
- **site/** — Documentation site (GitHub Pages)
- **cheatheet/** — Documentation generator (Node.js, no dependencies)

## Essential Commands

```bash
# Documentation
node cheatheet/generate-unified-docs.js     # Generate ulk.md
cd cheatheet && ./serve.sh [port]            # Test locally (default: 8000)

# Installation
./install.sh                                # Install agents globally
./install.sh --with-vps --with-teams        # With VPS + Agent Teams
./uninstall.sh                              # Remove installation
```

## CLI Tools (priorité sur MCP)

Les agents ulk préfèrent les CLI aux MCP pour réduire la consommation de contexte.
Registre complet : `tools/cli-registry.json`

### Vérification rapide
```bash
./tools/check-tools.sh          # Diagnostic complet
./install.sh --check-tools      # Idem via l'installeur
```

### Règle

- CLI disponible → l'utiliser (0 tokens de contexte)
- CLI absent, MCP configuré → utiliser le MCP
- Ni l'un ni l'autre → informer l'utilisateur

### CLI recommandés

| Outil | Remplace | Catégorie |
|-------|----------|-----------|
| `gh` | GitHub MCP | VCS |
| `vercel` | Vercel MCP | Deploy |
| `neonctl` | Neon MCP | Database |
| `gws` | Google Calendar/Gmail MCP | Productivity |
| `resend` | — | Email |

### MCP maintenus (pas de CLI viable)

- Figma MCP (design tokens, nodes)
- Notion MCP (API structurée)
- Linear MCP (GraphQL)

## Skills

ulk installe des skills custom dans `~/.claude/skills/ulk-*/` qui documentent les CLI
et workflows. Ils sont chargés automatiquement par Claude Code quand le contexte est pertinent.

### Skills custom ulk
| Skill | Invocation | Remplace |
|-------|-----------|----------|
| `ulk-deploy-vercel` | auto ou `/ulk-deploy-vercel` | Vercel MCP |
| `ulk-github` | auto ou `/ulk-github` | GitHub MCP |
| `ulk-neon` | auto ou `/ulk-neon` | Neon MCP |
| `ulk-docker` | auto ou `/ulk-docker` | — |
| `ulk-spip` | auto ou `/ulk-spip` | — |
| `ulk-asc` | auto ou `/ulk-asc` | — |
| `ulk-figma` | auto ou `/ulk-figma` | Figma MCP (partiel) |
| `ulk-shadcn` | auto ou `/ulk-shadcn` | — |
| `ulk-pgcli` | auto ou `/ulk-pgcli` | Neon MCP (complémentaire) |
| `ulk-pandoc` | auto ou `/ulk-pandoc` | — |
| `ulk-productivity` | auto ou `/ulk-productivity` | Google Calendar MCP (partiel) |
| `ulk-find-skill` | `/ulk-find-skill` | — |

### Skills communautaires recommandés
```bash
# Installer les recommandés en une fois
./install.sh --with-community-skills

# Ou manuellement
npx skills add anthropics/skills --skill frontend-design -a claude-code -g -y
npx skills add vercel-labs/agent-skills --skill react-best-practices -a claude-code -g -y
npx skills add vercel-labs/skills --skill find-skills -a claude-code -g -y
asc install-skills  # 13+ skills App Store Connect
```

### Diagnostic
```bash
./install.sh --check-tools   # Affiche CLI + Skills
./install.sh --verify        # Diagnostic complet existant
```

## Agent System

Primary entry point: `/ulk:agents:bruce` (or just `"bruce"`)

Bruce auto-detects project state via Godspeed diagnostic, then orchestrates all agents.

### Quick Commands (via Bruce)

| Command | Action |
|---------|--------|
| `go` | Launch most logical action |
| `status` | Re-run diagnostic |
| `next` | Next task |
| `fix` | Robocop error fixer |
| `audit` / `audit all` | Code audit / parallel audits |
| `review` | Blackemperor completeness review |
| `ship` | Blackemperor ship mode |
| `sync` | Brigitte (Notion/Linear) |

### Key Agents

| Agent | Skill | Purpose |
|-------|-------|---------|
| Bruce (25) | `ulk:agents:bruce` | Orchestrator (start/resume/ship) |
| Godspeed (00) | `ulk:agents:godspeed` | Project diagnostic |
| Shuri (01) | `ulk:agents:shuri` | Doc pipeline (spec → todo → sync) |
| Task Runner (04) | `ulk:agents:task-runner` | Execute & track tasks |
| Vision (05) | `ulk:agents:vision` | Code audit + simplification |
| Friday (09) | `ulk:agents:friday` | Context generator + docs manager |
| Robocop (11) | `ulk:agents:robocop` | Error detection & fixing |
| Blackemperor (18) | `ulk:agents:blackemperor` | 5-mode orchestrator (audit/legacy/release/review/ship) |
| Bifrost (21) | `ulk:agents:bifrost` | Notion bridge (import + export QA) |
| 2b3 (08) | `ulk:agents:2b3` | End-of-session checkpoint |
| Gandalf (34) | `ulk:agents:gandalf` | Context health guardian |
| Strange (16) | `ulk:agents:strange` | Reverse documentation from code |
| Agamotto (17) | `ulk:agents:agamotto` | Reverse design system (Figma/Pencil/Penpot) |
| Sargeras (45) | `ulk:agents:sargeras` | Audit omniscient (10 axes, metriques, verdict) |
| Rodin (46) | `ulk:agents:rodin` | Interlocuteur socratique anti-chambre d'écho |

Full agent reference: see `agents/` directory. Frontend agents: `agents/15-frontend/`. Stack analyzers: `agents/10-analyze/`.

## Memory Architecture

### Auto Memory (7 agents with persistent memory)

Agents with `.claude/agents/` subagent definitions use `memory: local` for inter-session persistence. Memory stored in `~/.claude/agent-memory-local/<agent-name>/`.

| Agent | Persists |
|-------|----------|
| **bruce** | Project state, stack, last/next task, preferences |
| **godspeed** | Diagnostic cache (expires on new commit) |
| **gandalf** | Context %, alerts, zone, recommendations |
| **task-runner** | Velocity metrics, category adjustments, blockers |
| **2b3** | Recurring issues, simplification success rate |
| **steve** | API decisions, target platforms, signing setup, phase progress |
| **bill** | Web stack, API source (generated/reused), Android form factors, phases completed |
| **strange** | Analysis state, gaps found, documents generated, commit hash |

### External State (file-based)

| File | Purpose |
|------|---------|
| `docs/spec.md` | Project specification (generated by shuri) |
| `docs/todo.md` | Task list in Monoboard Kanban format |
| `CLAUDE.md` | Project rules & conventions |

### Context Protocol

Orchestrators (bruce, blackemperor) pass `CONTEXTE PROJET:` blocks to sub-agents, saving 3-10K tokens per agent by skipping reconnaissance.

## Key Files

| File | Purpose |
|------|---------|
| `CLAUDE.md` | This file — project instructions |
| `agents/*.md` | Agent definitions with frontmatter |
| `agents/_shared/*.md` | Shared protocols (base-rules, update-protocol, context-protocol) |
| `.claude/agents/*.md` | Subagent definitions with persistent memory |
| `.claude/rules/*.md` | Path-specific rules (loaded on demand) |
| `docs/spec.md` | Project spec (generated) |
| `docs/todo.md` | Task list (generated) |

## Path-Specific Rules

Detailed instructions are in `.claude/rules/` and load on demand:

- `agents-authoring.md` — Agent creation conventions (when working on `agents/**`)
- `frontend-agents.md` — Frontend agent & design rules (when working on `agents/15-frontend/**`)
- `cheatheet.md` — Doc generator rules (when working on `cheatheet/**`)
- `packages.md` — Package build & test commands (when working on `packages/**`)
- `native-features.md` — /batch, auto memory, /schedule (when working on key agents)
- `session-practices.md` — LLM session hygiene, anti-patterns, Gandalf usage

## Upgrade (existing installations)

```bash
git pull && ./install.sh    # Re-run to get subagents with memory
```

The installer now also installs 7 subagents to `~/.claude/agents/` (prefixed `ulk-*`).
The uninstaller removes them too.

## Important Notes

- `.nojekyll` prevents Jekyll processing on GitHub Pages
- No `package.json` — intentionally dependency-free
- Folder names with spaces (e.g., `sifrei - scribe/`) may need escaping in CLI
- `ulk.png` (1.8MB) should be optimized
- Agent Teams: experimental, activated via `.claude/settings.local.json`
- Mastery tips: see `agents/_shared/claude-code-mastery.md`

## GitHub Pages

- Live: https://izo.github.io/ulk/
- Auto-deploy on push to `main` + weekly cron (Sunday midnight UTC)
- Workflow: `.github/workflows/deploy.yml`
