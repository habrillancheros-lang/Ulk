# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**ulk** is an AI-assisted development toolkit — a monorepo of 80 specialized AI agents for Claude Code.

- **framework/agents/** — Agent definitions (custom commands)
- **framework/packages/core** — Shared TypeScript library (parser, types, GitHub client)
- **framework/packages/status-board** — Project tracking dashboard
- **framework/schemas/** — JSON Schemas shared between JS/TS packages (todo, spec, project, dashboard, recettage)
- **site/** — Documentation (GitHub Pages, Astro)
- **framework/cheatheet/** — Doc generator (Node.js, no dependencies)
- **install.sh** — Installateur (install / uninstall / check / verify)

## Essential Commands

```bash
node framework/cheatheet/generate-registry.cjs     # Regenerate framework/agents/registry.json + registry.md
node framework/cheatheet/generate-commands.cjs     # Regenerate commands/ from agents/ (auto-run by install.sh)
./install.sh                              # Install agents (compile + run ulk install)
./install.sh --with-vps --with-teams     # With VPS + Agent Teams
./uninstall.sh                            # Remove installation
./framework/tools/check-tools.sh                   # CLI + Skills diagnostic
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
./install.sh --with-hue-skill             # + skill Hue design language generator (dominikmartn)
./install.sh --with-memory-loop           # + hooks memory loop
./install.sh --with-xavier-hook           # + hook SessionStart Xavier (carte contexte + mini-diff, 0 tokens Claude)
./install.sh --with-cli-telemetry         # + hook CLI usage tracking → ./framework/tools/cli-report.sh
./install.sh --with-logo-generator-skill  # + skill logo-generator (SVG+PNG logos via Gemini API, requiert GEMINI_API_KEY)
./install.sh --with-cwb-app-icon          # + skill cwb-app-icon (SnapAI → AppIcon natif iOS/macOS, requiert clé OpenAI)
./install.sh --dry-run                    # Simuler sans modifier
```

### Community Skills (bundlés par défaut)

Figma (7) : figma-use, figma-implement-design, figma-code-connect, figma-generate-library, figma-generate-design, figma-create-design-system-rules, figma-create-new-file — installés sous `~/.claude/skills/figma-*/`
Swift (7) : SwiftUI Pro, SwiftData Pro, Concurrency Pro, Testing Pro, iOS A11y, Architecture, Security — installés sous `~/.claude/skills/swift-*/`
Flutter (2) : Flutter Tester, OWASP Mobile Security — installés sous `~/.claude/skills/flutter-*/`
context-audit (1) : `/context-audit` — health score 0-100, détecte token waste (MCP inutiles · CLAUDE.md bloaté · skills surdimensionnées · settings manquants) — installé sous `~/.claude/skills/context-audit/`
architecture-diagram (1) : `/architecture-diagram` — diagrammes d'architecture HTML+SVG self-contained, $0, aucune API, 100% local (Cocoon-AI, MIT) — installé sous `~/.claude/skills/architecture-diagram/` · hint d'invocation depuis shuri (01) et strange (16)

cwb-app-icon (1, opt-in) : `/cwb-app-icon` — génère AppIcon.appiconset natif via SnapAI (IA, ~$0.04) + mobicon · iOS 26 Liquid Glass · macOS/watchOS · installé sous `~/.claude/skills/cwb-app-icon/` via `--with-cwb-app-icon`
hue (1, opt-in) : `/hue` — génère un design language complet (design-model.yaml + SKILL.md + tokens + composants + previews HTML) à partir d'une marque, URL, screenshots ou codebase · installé sous `~/.claude/skills/hue/` via `--with-hue-skill`
logo-generator (1, opt-in) : `/logo-generator` — génère logos SVG+PNG via Google Gemini API (~$0.01-0.05/image, requiert `GEMINI_API_KEY`) · pipeline 5 phases (brief → concepts → SVG → PNG → showcase) · installé sous `~/.claude/skills/logo-generator/` via `--with-logo-generator-skill` · hint d'invocation depuis Stark (58)

Sources : `framework/community-skills/figma/` (Figma Inc., Figma Terms) · `framework/community-skills/swift/` (twostraws + communauté) · `framework/community-skills/flutter/` (Harishwarrior) · `framework/community-skills/nothing/` (dominikmartn, MIT) · `framework/community-skills/hue/` (dominikmartn, MIT) · `framework/community-skills/context-audit/` (Vesely/skills) · `framework/community-skills/cwb-app-icon/` (Code with Beto, MIT — adapté natif par ulk) · `framework/community-skills/architecture-diagram/` (Cocoon-AI, MIT) · `framework/community-skills/logo-generator/` (op7418, MIT)

## CLI Tools

**Priority rule**: CLI available → use it (0 tokens). No CLI + MCP configured → use MCP. Neither → inform user.

Key CLIs: `gh` (GitHub), `vercel` (deploy), `neonctl` (DB), `gws` (Google), `resend` (email).
LLM-local: `apfel` **(optionnel, macOS 26+ Apple Silicon)** + `ollama gemma3:1b` **(optionnel, multiplateforme)** — délèguent les micro-tâches (classification, TODO/secrets, commit message) à un LLM local gratuit. apfel = fichiers courts (<4K tokens), ollama = diffs longs (128K ctx). Install : `brew install Arthur-Ficial/tap/apfel` · `brew install ollama && ollama pull gemma3:1b`. Protocole unifié : `framework/agents/_shared/local-llm-protocol.md`. Utilisé par godspeed (00) et 2b3 (08) uniquement ; fallback Claude si aucun.
MCP-only: Figma, Linear (no viable CLI). Notion: CLI-first (`notion` via `brew install notion-cli` + `notion auth`) — fallback MCP. Protocole: `framework/agents/_shared/notion-protocol.md`.

Full registry: `framework/tools/cli-registry.json` · Skills: `~/.claude/skills/ulk-*/` · `swift-*/` · `flutter-*/`

## Agent System

Primary entry: `/ulk:bruce` (or `"bruce"`) — auto-detects project state, orchestrates all agents.

Key agents: Bruce (25) orchestrator · Godspeed (00) diagnostic · Shuri (01) docs pipeline · Task Runner (04) · 2b3 (08) checkpoint · Robocop (11) error fix · Blackemperor (18) multi-mode · Sargeras (45) 10-axis audit · Rodin (46) Socratic · Tony (50) engineer-in-chief (brief → stack + archi + timing) · Strange (16) reverse doc + **prompt reverse-engineering** · ED-209 (52) security audit · **Routine (53)** cloud routine architect · **CI Guard (54)** CI/CD auto-fix · **Context Audit (55)** token waste + health score · **Killbill (56)** cost killer + killswitch Vercel/GitHub/Neon · **Xavier (57)** vérificateur de contexte de travail (comptes/machine/restrictions) · **Stark (58)** designer en chef (brief/marque/URL → design system complet via Hue)

Agent folders: `orchestrators/` · `docs/` · `audit/` · `session/` · `mobile/` · `sync/` · `routines/` + `analyze/` · `deploy/` · `test/` · `frontend/` · `vps/` · `specials/` (quarantaine, vide)

Agent numbering: numéros globaux préservés, prochain: **59**. Registry: `framework/agents/registry.json` (auto-généré via `node framework/cheatheet/generate-registry.cjs`).

Agent phases (frontmatter `phase:`): define · plan · build · verify · review · ship · orchestrator. Grille complète: `framework/agents/_shared/phase-grid.md`.

## Memory

9 agents with persistent memory via `.claude/agents/` + `memory: local`. Stored in `~/.claude/agent-memory-local/<agent>/`.

Orchestrators pass `CONTEXTE PROJET:` blocks to sub-agents (saves 3-10K tokens/agent).

State files: `docs/spec.md` (spec) · `docs/todo.md` (Monoboard Kanban) · `CLAUDE.md` (this)

### Knowledge Vault Loop (Obsidian-compatible)

Cross-session memory via Obsidian-compatible vault. Three commands on `lovecraft (47)`:

- **`lovecraft memory capture`** — `MEMORY.md` (project root) → `docs/_memory/<category>/` (delegates to obsidian-vault 39)
- **`lovecraft memory distribute`** — `docs/_memory/` → `CLAUDE.md` block `<!-- vault:begin -->...<!-- vault:end -->` (delegates to shuri 01 mode=sync)
- **`lovecraft memory surface`** — read-only summary for godspeed/bruce/gandalf

Auto-integration: 2b3 (Phase 5.7) captures, godspeed (Phase 1.5) surfaces, gandalf (Phase 5) audits health.

Opt-in hooks: `./install.sh --with-memory-loop` copies `.claude/hooks-examples/memory-loop.json` (manual merge into `~/.claude/settings.json` required).

Spec: `framework/agents/_shared/memory-protocol.md`

## Path-Specific Rules (`.claude/rules/`)

- `agents-authoring.md` — agent creation conventions (`framework/agents/**`)
- `frontend-agents.md` — frontend agent rules (`framework/agents/frontend/**`)
- `cheatheet.md` — doc generator rules (`framework/cheatheet/**`)
- `packages.md` — build & test commands (`framework/packages/**`)
- `native-features.md` — /batch, auto memory, /schedule (key agents)
- `session-practices.md` — **4 règles d'hygiène de contexte** (`/rewind`, `/clear`, sub-agents, `/compact` proactif), Gandalf usage

## Hygiène de contexte (4 règles obligatoires)

Référence canonique : `framework/agents/_shared/context-hygiene-protocol.md` — héritée par tous les agents via `base-rules.md`.

1. **`/rewind`** au lieu de corriger — quand Claude dérive, recule au dernier checkpoint propre et reformule
2. **`/clear`** quand on change de tâche — nouvelle tâche = nouvelle session (après commit + todo + état externe)
3. **Sub-agents** pour explorations lourdes — contexte propre, retourne juste la synthèse
4. **`/compact` proactif à 50-60%** — avec instruction explicite (préserve X, oublie Y), avant le compact auto à 80%

Audit : agent `gandalf` (34, vérifie les 4 règles) · skill `/context-audit` (score 0-100)

## Plugins Officiels Anthropic (intégrés)

Principe : **ne pas réinventer** — déléguer aux plugins officiels quand ils couvrent le besoin.
Référence complète : `framework/agents/_shared/plugins-protocol.md`

Plugins clés : `/feature-dev` (task-runner) · `/simplify` (vision, 2b3) · `/commit` (2b3) · `/pr-review-toolkit:review-pr` (2b3, blackemperor) · `/frontend-design` (brique) · `/claude-md-improver` (claude-md-optimizer)

Prérequis : plugins installés via le marketplace Claude Code (`~/.claude/plugins/`).

## Skills Figma (bundlées)

Skills officielles Figma → code. Installées dans `~/.claude/skills/figma-*/`.
Référence complète : `framework/agents/_shared/figma-protocol.md`

Invocations : `/figma-implement-design [url]` · `/figma-use` · `/figma-code-connect` · `/figma-generate-design` · `/figma-create-new-file [type] [nom]`

MCP Figma : `./install.sh --with-figma-mcp` ou `claude mcp add --transport http figma https://mcp.figma.com/mcp`

## Cloud Routines

Sessions autonomes sans machine locale. Référence : `framework/agents/_shared/routines-protocol.md`

Créer : `/schedule` · `https://claude.ai/code/routines` · `"routine"` → agent 53

Triggers recommandés : 2b3 daily 18h · godspeed weekly · robocop/ci-guard `check_suite.completed` (failed) · sargeras weekly Monday · lovecraft daily 8h · ed209 monthly

## Important Notes

- `package.json` at root is for workspaces (packages/*, site) — agents themselves are dependency-free Markdown
- Agent Teams: experimental, activated via `.claude/settings.local.json`
- GitHub Pages: https://izo.github.io/ulk/ — auto-deploy on `main` push
- Mastery tips: `framework/agents/_shared/claude-code-mastery.md`
- Upgrade existing install: `git pull && ./install.sh`
