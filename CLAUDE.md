# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**ulk** is an AI-assisted development toolkit — a lightweight monorepo of 45+ specialized AI agents for Claude Code.

- **agents/** — Agent definitions (custom commands)
- **packages/core** — Shared TypeScript library (parser, types, GitHub client)
- **packages/status-board** — Project tracking dashboard
- **site/** — Documentation (GitHub Pages)
- **cheatheet/** — Doc generator (Node.js, no dependencies)

## Essential Commands

```bash
node cheatheet/generate-unified-docs.js   # Generate ulk.md
./install.sh                              # Install agents globally
./install.sh --with-vps --with-teams     # With VPS + Agent Teams
./uninstall.sh                            # Remove installation
./tools/check-tools.sh                   # CLI + Skills diagnostic
```

## CLI Tools

**Priority rule**: CLI available → use it (0 tokens). No CLI + MCP configured → use MCP. Neither → inform user.

Key CLIs: `gh` (GitHub), `vercel` (deploy), `neonctl` (DB), `gws` (Google), `resend` (email).
MCP-only: Figma, Notion, Linear (no viable CLI).

Full registry: `tools/cli-registry.json` · Skills: `~/.claude/skills/ulk-*/`

## Agent System

Primary entry: `/ulk:bruce` (or `"bruce"`) — auto-detects project state, orchestrates all agents.

Key agents: Bruce (25) orchestrator · Godspeed (00) diagnostic · Shuri (01) docs pipeline · Task Runner (04) · 2b3 (08) checkpoint · Robocop (11) error fix · Blackemperor (18) multi-mode · Sargeras (45) 10-axis audit · Rodin (46) Socratic · Tony (50) engineer-in-chief (brief → stack + archi + timing)

Frontend agents: `agents/15-frontend/` · Stack analyzers: `agents/10-analyze/`

Agent numbering (fichiers racine): 00-01, 04-09, 11, 15-18, 21, 24-27, 31-32, 34-36, 38-50. Trous individuels: 02-03, 13-14, 19-20, 22-23, 28-30, 33, 37. Prochain: 51.
Dossiers-collections (namespace distinct): 10-analyze/, 11-deploy/, 12-test/, 15-frontend/. ⚠️ 11-robocop.md et 11-deploy/ coexistent intentionnellement.

## Memory

8 agents with persistent memory via `.claude/agents/` + `memory: local`. Stored in `~/.claude/agent-memory-local/<agent>/`.

Orchestrators pass `CONTEXTE PROJET:` blocks to sub-agents (saves 3-10K tokens/agent).

State files: `docs/spec.md` (spec) · `docs/todo.md` (Monoboard Kanban) · `CLAUDE.md` (this)

## Path-Specific Rules (`.claude/rules/`)

- `agents-authoring.md` — agent creation conventions (`agents/**`)
- `frontend-agents.md` — frontend agent rules (`agents/15-frontend/**`)
- `cheatheet.md` — doc generator rules (`cheatheet/**`)
- `packages.md` — build & test commands (`packages/**`)
- `native-features.md` — /batch, auto memory, /schedule (key agents)
- `session-practices.md` — session hygiene, Gandalf usage

## Important Notes

- No `package.json` — intentionally dependency-free
- `ulk.png` optimized (1.8MB → 179KB via pngquant — ULK-020 done)
- Agent Teams: experimental, activated via `.claude/settings.local.json`
- GitHub Pages: https://izo.github.io/ulk/ — auto-deploy on `main` push
- Mastery tips: `agents/_shared/claude-code-mastery.md`
- Upgrade existing install: `git pull && ./install.sh`
