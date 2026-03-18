# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## About the Name 🐺

**Bruce**, whose real name is **Ulk**, is a Swedish Vallhund — a thousand-year-old Viking dog breed, stocky and fearless, nicknamed "the Viking's dog".

Like his ancestor who accompanied drakkars across Nordic seas, Ulk accompanies developers through oceans of code. Small but mighty, he never backs down from any challenge: security audits, legacy code refactoring, or deployments at 3 AM.

> The name "ulk" means "wolf" in Old Norse. Because beneath his adorable appearance, Bruce is a fierce guardian of code quality.

## Project Overview

**ulk** is a comprehensive AI-assisted development toolkit organized as a **lightweight monorepo**:

### Core Modules
- **agents/** - Collection of specialized AI agents for common development tasks
- **commands/** - Installable Custom Commands for Claude Code
- **site/** - Main documentation site (GitHub Pages)

### Packages (`packages/`)
- **@ulk/core** - Shared TypeScript library (parser, types, GitHub client)
- **@ulk/status-board** - Unified dashboard for project tracking
- **@ulk/vscode** - VS Code extension (planned)
- **@ulk/nova** - Nova extension (planned)
- **@ulk/apple** - macOS app (SwiftUI, NavigationSplitView, Nord theme, Claude Code CLI integration, favorites, todo viewer, Agent Teams launcher)

### Cross-Platform Contract
- **schemas/** - JSON Schema definitions for data exchange between JS and Swift packages

## Essential Commands

### Documentation Generator (cheatheet/)

```bash
# Generate ulk.md from all sources
node cheatheet/generate-unified-docs.js

# Test locally (runs generator + starts dev server)
cd cheatheet && ./serve.sh [port]  # Default: 8000

# Trigger GitHub Pages deployment manually
gh workflow run deploy.yml

# Check deployment status
gh run list --workflow=deploy.yml
```

### Agent Skills

The `agents/` directory contains specialized AI agents that can be invoked as needed:

**Primary Entry Point:**
- `25-bruce.md` - **Main entry point** (`/ulk:agents:bruce` or just `"bruce"`): Product Manager orchestrator that starts, resumes, or accompanies any project. Diagnoses state via Godspeed, then **checks docs/todo.md format (Phase 0.5 — proposes kanban conversion if legacy, displays Kanban column stats in Resume mode)**, then orchestrates all agents.

**Sub-Agents & Specialists (00-39):**
- `00-godspeed.md` - Diagnostic sub-agent: scans project, detects stack, classifies state, returns structured report. **Detects docs/todo.md format (kanban/legacy) and reports column stats** (backlog/todo/in_progress/blocked/done). Called by Bruce automatically.
- `01-spec-writer.md` - Analyzes projects to generate comprehensive docs/spec.md files (supports all stacks)
- `02-todo-generator.md` - Creates actionable TODO lists from specifications in **Monoboard Kanban format** (kanban-plugin: board, structured PREFIX-NNN IDs, effort/zone tags, Obsidian board compatible)
- `03-sync-local.md` - Synchronizes LOCAL documentation (spec, CLAUDE, README)
- `04-task-runner.md` - Executes and tracks development tasks (`/batch`: autonomous, `/schedule`: planned, Automemory velocity tracking)
- `05-code-auditor.md` - Performs code quality and architecture audits (complementary to native Code Review, `/schedule` for recurring audits)
- `06-a11y-auditor.md` - Performs WCAG 2.1/2.2 accessibility audits (context-protocol enabled)
- `07-perf-auditor.md` - Performs performance audits (Core Web Vitals, bundle analysis, context-protocol enabled)
- `08-2b3.md` - End-of-session checkpoint (non-interactive): verify code → **CLAUDE.md conformity check (Phase 1.5)** → update docs → update todo → simplify → **Code Review (Phase 4.5)** → commit. Works on git diff only. Automemory for recurring patterns, `/schedule` for daily checkpoints.
- `09-context-generator.md` - Generates llm.txt snapshot (15K chars max)
- `11-robocop.md` - Detective and fixer for all error types (runtime, compilation, tests, linting) - works directly or via GitHub issues. `/batch` for auto-fix loops, **Agent Teams for multi-hypothesis debugging**. **Checks docs/todo.md before fixing (finds related task, marks in-progress), then updates todo after fix (marks done or creates #FIX-NNN Monoboard Kanban card).**
- `13-documentalist.md` - Manages /docs folder (organize, clean, validate frontmatter, **Kanban validation**)
- `17-code-simplifier.md` - Codebase simplification audit, then applies via official code-simplifier plugin
- `18-blackemperor.md` - **Unified orchestrator**: 5 modes (audit, legacy, release, review, ship). **Phase 0 universal todo check in all modes** (detects format, proposes kanban conversion if legacy). Mode=review writes tasks in Monoboard Kanban format (#REV-NNN cards in ## Todo column).
- `21-notion-importer.md` - Imports Notion page with links → generates spec_notion.md + todo_notion.md in /docs
- `24-brigitte.md` - **Unified comms + sync**: friendly communications for non-tech teams AND bidirectional Notion/Linear sync
- `26-picsou.md` - Hosting cost estimator: analyzes infrastructure, compares providers, generates cost reports
- `27-steve.md` - **Unified Apple orchestrator**: audits web projects, designs API, AND generates SwiftUI starter kit
- `31-ranma.md` - Migration planning agent: analyzes source project and generates detailed migration plan
- `32-seo-auditor.md` - SEO & GEO audit: technical SEO, on-page, performance, and GEO (AI citations)
- `33-kanban-converter.md` - **Kanban converter**: converts any todo.md (ulk priority format, Obsidian basic, free sections) to Monoboard Kanban format with PREFIX-NNN IDs, inline tags, backup, dry-run mode
- `34-gandalf.md` - Context guardian: monitors context usage, **Automemory** for persistent alerts, `/schedule` for proactive health checks, enforces session discipline, prevents context rot
- `35-project-decomposer.md` - Project decomposer: analyzes documents (specs, PRD, briefs) and generates step-by-step Claude Code prompts in docs/prompt/
- `36-marketing-maestro.md` - Marketing orchestrator for showcase sites: CRO, copywriting, digital presence
- `37-beetlejuice.md` - Markdown to Notion QA: transforms Markdown into enriched Notion databases
- `38-sensei.md` - Learning/explaining agent: explains code, generates ASCII diagrams and HTML visualizations
- `39-obsidian-vault.md` - Obsidian vault generator: transforms /docs into a complete Obsidian vault (.obsidian setup, YAML frontmatter, wikilinks), converts all todo files to Obsidian Kanban boards, generates a Map of Content (_HOME.md)
- `40-astride.md` - Snobisme de combat: sarcastic code review, real-life advice with bad faith, consultant parody. Always gives excellent advice wrapped in contempt.
- `41-amiral.md` - **Generalizability auditor**: analyzes code, features, dev state, secrets, couplings, dependencies to prepare an autonomous, open-source or reusable version. Generates report (`docs/reports/amiral-YYYYMMDD.md`) with scoring /100 and proposes an "amiral" branch with actionable Claude Code prompts.

**Frontend Agents (15-frontend/):**
- `15-frontend/00-orchestrateur.md` - **Frontend orchestrator**: coordinates all frontend agents, context-protocol, design-system-rules detection, Agent Teams for audit-complet
- `15-frontend/01-brique.md` - **Adaptive Figma/HTML → shadcn/ui**: Auto-detects stack (React/Vue, Next/Nuxt), uses design system rules for pixel-perfect conversion (95-100% fidelity), generates code adapted to target framework
- `15-frontend/02-frontend-qa.md` - **Unified frontend QA**: 3 modes (full audit, landing page, shadcn deep audit)
- `15-frontend/03-visual-auditor.md` - Visual audit via Chrome DevTools MCP: screenshots, DOM/CSS analysis, visual performance
- `15-frontend/04-backoffice-auditor.md` - Back Office consistency auditor: Next.js (App Router) + Shadcn UI expert, audits UX/UI coherence, proposes standardization plans
- `15-frontend/05-svg-analyzer.md` - Analyzes React/Next.js projects, inventories pages and shadcn/ui components, generates SVG
- `15-frontend/06-pencil-generator.md` - Next.js to Pencil: analyzes pages, layouts, generates .pen files with design tokens
- `15-frontend/07-shadcn-migrator.md` - **shadcn/ui migration planner**: analyzes URL + local codebase, inventories existing UI components, generates prioritized migration plan to pure shadcn/ui
- `15-frontend/checklists/` - Reference checklists (UX, UI, Tailwind, shadcn, code) for comprehensive frontend QA
- `15-frontend/design-system/` - Design system rules documentation: Figma → Tailwind/shadcn token mapping for exact conversion

**Stack Analyzers (10-analyze/):**
- `10-analyze/astro.md` - In-depth Astro analysis (Islands, Content Collections)
- `10-analyze/next.md` - In-depth Next.js analysis (App Router, Server/Client)
- `10-analyze/nuxt.md` - In-depth Nuxt analysis (SSR, hydration, Nuxt UI)
- `10-analyze/spip.md` - In-depth SPIP analysis (squelettes, boucles, CVT)
- `10-analyze/swiftui.md` - In-depth SwiftUI analysis (MVVM, TCA, multi-platform)

### Global Installation (Custom Commands)

Install agents globally to use them in any project:

```bash
# Install (creates symlink to ~/.claude/commands/ulk)
./install.sh

# Install with VPS agents
./install.sh --with-vps

# Install with Agent Teams (swarm multi-agents)
./install.sh --with-teams

# Combine flags
./install.sh --global --with-vps --with-teams
```

#### Uninstallation

```bash
# Interactive uninstall (with confirmation)
./uninstall.sh

# Force uninstall (no confirmation)
./uninstall.sh --force

# Preview what would be removed
./uninstall.sh --dry-run
```

The uninstaller removes:
- `~/.claude/commands/ulk` - Current installation
- `~/.claude/commands/woodman` - Legacy installation (if present)
- `~/.claude/commands/wm` - Legacy installation (if present)

Once installed, invoke the main entry point anywhere:
```
/ulk:agents:bruce           # Main entry point — start, resume, or manage any project
```

#### Référence Rapide des Skills

| Agent | Skill Name (exact) | Invocation Naturelle |
|-------|-------------------|----------------------|
| **Bruce** | `ulk:agents:bruce` | "bruce", "ulk" |
| **Godspeed** | `ulk:agents:godspeed` | "diagnostic", "où commencer" |
| **Spec Writer** | `ulk:agents:spec-writer` | "génère spec", "documentation" |
| **Todo Generator** | `ulk:agents:todo-generator` | "créer todo", "liste de tâches" |
| **Task Runner** | `ulk:agents:task-runner` | "prochaine tâche", "continuer" |
| **Robocop** | `ulk:agents:robocop` | "fix this error", "répare ça" |
| **Blackemperor** | `ulk:agents:blackemperor` | "audit complet", "pre-release" |
| **Code Auditor** | `ulk:agents:code-auditor` | "audit code" |
| **A11y Auditor** | `ulk:agents:a11y-auditor` | "audit accessibilité" |
| **Perf Auditor** | `ulk:agents:perf-auditor` | "audit performance" |
| **2b3** | `ulk:agents:2b3` | "checkpoint", "on commit", "wrap up", "fin de session" |
| **Brigitte** | `ulk:agents:brigitte` | "sync notion", "sync linear" |
| **Steve** | `ulk:agents:steve` | "API mobile", "SwiftUI" |
| **Gandalf** | `ulk:agents:gandalf` | "context check", "hygiene" |
| **Picsou** | `ulk:agents:picsou` | "coûts hébergement" |
| **Kanban Converter** | `ulk:agents:kanban-converter` | "convertir todo", "monoboard" |
| **Sensei** | `ulk:agents:sensei` | "explique ce code" |
| **Obsidian Vault** | `ulk:agents:obsidian-vault` | "obsidian vault", "docs obsidian" |
| **Amiral** | `ulk:agents:amiral` | "amiral", "généraliser", "open-source", "fork propre" |

Bruce can route to any specialist. You can also invoke agents directly:
```
/ulk:agents:spec-writer
/ulk:agents:todo-generator
/ulk:agents:robocop
/ulk:agents:blackemperor       # Unified orchestrator (audit, legacy, release, review, ship)
/ulk:agents:steve              # Unified Apple (API + SwiftUI)
/ulk:agents:brigitte           # Unified comms + Notion/Linear sync
/ulk:agents:beetlejuice        # Markdown → Notion QA
/ulk:agents:gandalf
/ulk:agents:project-decomposer # Decompose project into Claude Code prompts
/ulk:agents:sensei             # Learning/explaining agent
/ulk:agents:obsidian-vault    # /docs → Obsidian vault + todos → Kanban boards
/ulk:agents:amiral            # Generalizability audit → amiral branch + prompts
/ulk:analyze:nuxt

# Frontend agents (15-frontend/)
/ulk:frontend:orchestrateur    # Frontend orchestrator
/ulk:frontend:brique           # Figma/HTML → shadcn/ui (auto-detects React/Vue, uses design rules)
/ulk:frontend:qa               # Unified frontend QA (full, landing, shadcn)
/ulk:frontend:visual           # Visual audit via Chrome DevTools
/ulk:frontend:backoffice       # Back Office consistency (Next.js + Shadcn)
/ulk:frontend:svg              # SVG analyzer
/ulk:frontend:pencil           # Next.js → Pencil .pen files
/ulk:frontend:shadcn-migrator  # URL + code → plan migration shadcn/ui
```

The `commands/` directory contains the installable version of agents formatted for Claude Code Custom Commands.

### Status Board (`packages/status-board/`)

Unified dashboard for tracking Ulk-managed projects:

```bash
cd packages/status-board

# Install dependencies
npm install

# Create config
cp status-board.config.example.json status-board.config.json
# Edit to add your repos

# Fetch project data and generate dashboard
npm run start all

# Start local dev server
npm run serve
```

**Configuration** (`status-board.config.json`):
```json
{
  "projects": [
    { "repo": "owner/repo-name" },
    { "repo": "owner/another-repo", "name": "Display Name" }
  ],
  "outputDir": "./public/data"
}
```

Set `GITHUB_TOKEN` env var for private repositories.

### Core Package (`packages/core/`)

Shared TypeScript library used by all JS/TS packages:

```bash
cd packages/core
npm install
npm run build
```

Exports:
- `parseTodoFile()` / `parseSpecFile()` - Parse markdown files
- `GitHubClient` - GitHub API wrapper
- TypeScript types for all data structures

### macOS App (`packages/apple/`)

Native SwiftUI app for managing ulk agents and projects. MVVM architecture with `NavigationSplitView` (3-column layout).

```bash
cd packages/apple
xcodegen generate
xcodebuild -project UlkApp.xcodeproj -scheme UlkApp -destination 'platform=macOS' build
```

**Features:**
- **Agent sidebar** — 35+ agents loaded from repo, installed, and custom sources
- **Favorites** — Pin/unpin agents via context menu, dedicated section at top of sidebar (persisted via UserDefaults)
- **Quick commands** — 8-button grid (Go, Status, Next, Fix, Audit, Ship, Sync, Plan)
- **Chat** — Streaming CLI interaction via `claude --print`
- **Right panel** — 4 tabs: Browser, Editor, Project, Terminal (Cmd+1/2/3/4)
- **Project tab** — Parses `docs/todo.md`, displays todos with stats, progress bar, status filters
- **Agent Teams launcher** — 4 predefined templates (Full Audit, Feature Build, Bug Hunt, Code Review), modal with member preview
- **Session persistence** — JSON files in `~/Library/Application Support/Ulk/sessions/`
- **Auto-update** — Git fetch/pull from ulk repo, re-install commands

**Key models:**
- `Agent` / `AgentCategory` — Agent definitions with SF Symbol icons
- `TodoItem` / `TodoFile` / `ProjectData` — Codable models matching `schemas/*.schema.json`
- `TeamTemplate` / `TeamMember` — Predefined Agent Teams configurations

**Build requirements:** macOS 14.0+, Swift 5.9, Xcode 15+, XcodeGen

## Architecture

### Documentation Pipeline (cheatheet/)

```
generate-unified-docs.js
    ├── sources[] array
    │   ├── awesomeclaude.ai/code-cheatsheet
    │   ├── github.com/github/spec-kit
    │   └── claude.ai (Anthropic)
    │
    ├── YAML frontmatter generation
    │   ├── version, title, description
    │   ├── sources metadata
    │   └── logo references
    │
    ├── Content template
    │   ├── Part 1: Claude Code (installation, shortcuts, commands, MCP, etc.)
    │   ├── Part 2: Speckit (workflow, commands, best practices)
    │   └── Credits & resources
    │
    └── Outputs
        ├── ulk.md (generated markdown with frontmatter)
        └── index.html (GitHub Pages interface)
            ├── marked.js for rendering
            ├── Nord theme (dark/light)
            └── IBM Plex fonts
```

### GitHub Actions Deployment

**File**: `.github/workflows/deploy.yml`

**Triggers**:
- Push to `main` branch
- Manual dispatch via Actions tab
- Weekly schedule (Sunday at midnight UTC) for automatic documentation refresh

**Pipeline**:
1. Checkout repository
2. Setup Node.js 18
3. Run `node generate-unified-docs.js` to regenerate docs
4. Use existing `index.html` from repository (Nord theme, IBM Plex fonts)
5. Deploy to GitHub Pages

**Live URL**: https://izo.github.io/ulk/

### Agent System

The `agents/` directory contains markdown-based agent definitions with:
- **Frontmatter**: name, description, tools, model
- **Instructions**: Detailed agent behavior and workflows
- **Pattern detection**: Stack-specific logic (Swift, Nuxt, Laravel, WordPress, SPIP, Python, Go, Rust, etc.)

Agents use `AskUserQuestionTool` for interactive information gathering and adapt their approach based on detected project patterns.

**Primary Workflow — Bruce as entry point**:
```bash
# Start any session (Bruce auto-detects project state via Godspeed diagnostic)
"bruce" → scans project → adapts: Start (new) / Resume (existing) / Revival (legacy) / Ship (ready)

# New project: idea → production
"bruce" → Discovery → spec-writer → todo-generator → task-runner → audits → sync → finalize

# Resume existing project
"bruce" → diagnostic → shows status + progress → "next" to continue tasks

# Quick commands via Bruce
"go"        → launch most logical action based on context
"status"    → re-run Godspeed diagnostic
"next"      → next task
"fix"       → robocop
"audit"     → code-auditor
"audit all" → parallel audits (code + perf + a11y + seo)
"review"    → blackemperor mode=review (complétude vs spec/prompt)
"ship"      → blackemperor mode=ship
"gogogo"    → blackemperor turbo mode
"sync"      → brigitte (Notion/Linear)
"help"      → list all available agents
```

**Direct agent invocation (bypassing Bruce)**:
```bash
# Error fixing
"Fix this error: [error message]" → robocop diagnoses and fixes
"Fix GitHub issue #42" → robocop reads, fixes, verifies, closes issue

# Unified orchestrator (5 modes)
"Audit complet" → blackemperor mode=audit
"Legacy revival" → blackemperor mode=legacy
"Pre-release check" → blackemperor mode=release → GO/NO-GO
"Review mon code" → blackemperor mode=review → matrice complétude
"Ship it!" → blackemperor mode=ship

# Import from Notion
"Import from Notion" → notion-importer extracts page + links

# Hosting cost estimation
"Combien ça coûte ?" → picsou scans infrastructure, compares providers

# Apple API
"steve" → API design + SwiftUI starter kit generation

# Context hygiene
"gandalf" → health check: context %, focus, external state

# Project decomposition
"decompose" → analyze docs and generate Claude Code prompts in docs/prompt/

# Learning mode
"sensei" → interactive learning with ASCII diagrams and HTML visualizations

# Plan mode
"plan" → activate planning before implementation

# Parallel work
"parallel" → git worktree setup for parallel Claude sessions

# Agent Teams (experimental)
"team" → coordinated team of Claude instances
```

### Design System Rules (Frontend)

L'agent **brique** (`15-frontend/01-brique.md`) utilise un système de design rules pour garantir une conversion Figma → shadcn/ui pixel-perfect.

**Qu'est-ce qu'une design rule ?**
Un fichier JSON qui mappe les tokens de design Figma (couleurs, spacing, typo, composants) vers les classes Tailwind et composants shadcn/ui du projet cible.

**Setup (via skill Claude Code natif)** :
```bash
/figma:create-design-system-rules

# Génère : .figma/design-system-rules.json
# Contient : mapping exact Figma → Tailwind/shadcn
```

**Workflow brique avec design rules** :
1. Phase 0 : Détecte automatiquement la stack (React/Next.js ou Vue/Nuxt)
2. Phase 0 : Charge les design rules si disponibles
3. Phase 1-3 : Convertit avec mapping exact des tokens
4. Output : Code adapté au framework avec fidélité 95-100%

**Avantages** :
- Sans rules : ~70-80% fidélité (approximations)
- Avec rules : ~95-100% fidélité (tokens exacts)
- Adaptatif : même fichier de rules pour React et Vue
- Réutilisable : une génération par projet suffit

**Documentation** : `agents/15-frontend/design-system/README.md`
**Schéma JSON** : `schemas/figma-design-system-rules.schema.json`

## Key Files & Responsibilities

### Generated Files (Never Edit Manually)
- `cheatheet/ulk.md` - Always regenerate using the generator script

### Source Files (Edit These)

| File | Purpose |
|------|---------|
| `cheatheet/generate-unified-docs.js` | Core generator - modify `sources[]` array and `content` template |
| `cheatheet/index.html` | GitHub Pages interface (Nord theme, marked.js rendering) |
| `cheatheet/serve.sh` | Local dev server script (runs generator + HTTP server) |
| `.github/workflows/deploy.yml` | CI/CD configuration (Node 18, weekly cron schedule) |
| `agents/*.md` | Agent definitions with frontmatter and instructions |
| `sifrei - scribe/scribe.md` | Context generator prompt (concept — llm.txt deprecated, use CLAUDE.md) |
| `docs/spec.md` | Project specification document (generated by spec-writer) |
| `docs/todo.md` | Prioritized task list (generated by todo-generator) |

### Configuration Files

| File | Purpose |
|------|---------|
| `.claude/settings.local.json` | Pre-approved permissions for common operations |
| `.nojekyll` | Prevents Jekyll processing on GitHub Pages |
| `cheatheet/CLAUDE.md` | Module-specific instructions (cheatheet only) |
| `cheatheet/DEPLOY.md` | Deployment guide |

### Assets

Located at repository root:
- `ulk.png` (1.8MB) - Main logo for documentation header (⚠️ Should be optimized)
- `ulk-mini.png` (16x16px) - Mini logo for footer/favicon

## Development Workflow

### When Adding Documentation Sources

1. Edit `cheatheet/generate-unified-docs.js`
2. Add to `sources[]` array with: name, url, description, maintainer
3. Add corresponding content section in the `content` template string
4. Test: `node cheatheet/generate-unified-docs.js`
5. Verify: `cd cheatheet && ./serve.sh` and check http://localhost:8000
6. Commit and push to trigger automatic deployment

### When Modifying the Generator

Always test locally before committing:
```bash
# Test generation
node cheatheet/generate-unified-docs.js

# Verify output
cat cheatheet/ulk.md | head -50

# Test web interface
cd cheatheet && ./serve.sh 8000
```

### Version Management

Keep version synchronized across three locations:
1. `cheatheet/generate-unified-docs.js` - Line 40: `version: "X.Y.Z"`
2. `cheatheet/README.md` - Badge section
3. Generated `cheatheet/ulk.md` frontmatter (auto-updated by script)

### When Creating New Agents

1. Create `agents/NN-agent-name.md` with frontmatter:
   ```yaml
   ---
   name: agent-name
   description: Brief description of what this agent does
   tools: View, Read, Grep, Glob, Bash, Write, AskUserQuestionTool
   model: opus
   ---
   ```
2. Add detailed instructions following the pattern in existing agents
3. Include pattern detection logic if stack-specific (see 01-spec-writer.md for examples)
4. Test agent thoroughly before committing

## File Structure

Lightweight monorepo with independent packages:

```
ulk/
├── packages/                     # TypeScript/Swift packages
│   ├── core/                     # @ulk/core - Shared library
│   │   ├── src/
│   │   │   ├── index.ts          # Package exports
│   │   │   ├── types.ts          # Type definitions
│   │   │   ├── parser.ts         # todo.md/spec.md parser
│   │   │   └── github.ts         # GitHub API client
│   │   ├── package.json
│   │   └── tsconfig.json
│   │
│   ├── status-board/             # @ulk/status-board - Dashboard
│   │   ├── src/
│   │   │   ├── cli.ts            # CLI entry point
│   │   │   ├── config.ts         # Configuration loader
│   │   │   ├── fetch.ts          # GitHub data fetching
│   │   │   └── generate.ts       # Static file generation
│   │   ├── public/
│   │   │   └── index.html        # Dashboard UI
│   │   ├── package.json
│   │   └── README.md
│   │
│   └── apple/                    # @ulk/apple - macOS app (SwiftUI)
│       ├── project.yml           # XcodeGen configuration
│       ├── README.md
│       ├── UlkApp/
│       │   ├── App/              # @main, menus, keyboard shortcuts
│       │   ├── Models/           # Agent, ChatMessage, ProjectData, AgentTeam
│       │   ├── ViewModels/       # SidebarViewModel (favorites), ChatViewModel, ProjectViewModel
│       │   ├── Views/            # ContentView, Sidebar/, Chat/, Editor/, Teams/, Terminal/, Settings/
│       │   ├── Services/         # ClaudeCodeService, AgentParser, TodoParser
│       │   ├── Theme/            # NordTheme (Nord palette), AppConstants, DesignTokens
│       │   └── Resources/        # Assets, entitlements
│       └── UlkAppTests/
│
├── schemas/                      # JSON Schema (JS ↔ Swift contract)
│   ├── todo.schema.json          # → Swift: TodoItem (in ProjectData.swift)
│   ├── todo-file.schema.json     # → Swift: TodoFile (in ProjectData.swift)
│   ├── project.schema.json       # → Swift: ProjectData (in ProjectData.swift)
│   ├── dashboard.schema.json
│   └── README.md
│
├── agents/                       # AI agent definitions
│   ├── 00-godspeed.md           # Entry point agent
│   ├── 01-spec-writer.md
│   ├── 02-todo-generator.md
│   ├── ...
│   ├── 10-analyze/              # Stack-specific analyzers
│   ├── 15-frontend/             # Frontend specialists
│   │   ├── 00-orchestrateur.md  # Frontend orchestrator
│   │   ├── 01-brique.md         # Figma/HTML → shadcn/ui (adaptive, pixel-perfect)
│   │   ├── 02-frontend-qa.md    # Unified frontend QA
│   │   ├── 03-visual-auditor.md # Visual audit via Chrome DevTools
│   │   ├── 04-backoffice-auditor.md # Back Office consistency
│   │   ├── 05-svg-analyzer.md   # SVG analyzer
│   │   ├── 06-pencil-generator.md # Next.js → Pencil
│   │   ├── checklists/          # Frontend QA checklists
│   │   │   ├── ux-checklist.md
│   │   │   ├── ui-checklist.md
│   │   │   ├── tailwind-checklist.md
│   │   │   ├── shadcn-checklist.md
│   │   │   └── code-checklist.md
│   │   └── design-system/       # Design system rules documentation
│   │       └── README.md        # Token mapping guide
│
├── site/                         # Main documentation site
│   ├── index.html
│   └── data/
│
├── .github/workflows/
│   └── deploy.yml
│
├── install.sh                    # Global installation script
├── uninstall.sh
├── ulk.png
├── CLAUDE.md                     # This file
└── .nojekyll
```

## Important Notes

### Documentation Pipeline
- The generator script combines static content with dynamic source information
- YAML frontmatter is stripped by index.html before markdown rendering
- Nord theme adapts to system dark/light mode preference
- The site is fully static - no server-side processing required
- No `package.json` - intentionally using vanilla Node.js without dependencies

### Permissions
- `.claude/settings.local.json` pre-approves common git, GitHub CLI, and documentation generation commands
- WebFetch is allowed for awesomeclaude.ai and github.com (documentation sources)
- All git operations (add, commit, push, tag, release) are pre-approved
- MCP servers enabled: `shadcn` and all project-level servers

### GitHub Pages Deployment
- Requires Pages to be enabled: Settings > Pages > Source: GitHub Actions
- `.nojekyll` file is critical - prevents Jekyll from ignoring files with underscores
- Deployment happens automatically on push to main
- Weekly auto-refresh (Sunday midnight UTC) ensures documentation stays current
- Files are deployed from repository root (not from cheatheet/)

### Agent Best Practices
- Agents should use `AskUserQuestionTool` for interactive workflows
- Pattern detection (Swift, Nuxt, Laravel, WordPress, SPIP, etc.) should drive agent behavior
- Agents should announce phases clearly ("Phase 1: Exploration", "Phase 2: Questions", etc.)
- Never generate content without sufficient information gathering
- Most agents use `model: opus` for complex analysis tasks

## LLM Session Best Practices

These practices help maximize effectiveness when working with Claude Code and avoid common pitfalls.

### Context Management (The 50% Rule)

LLMs are non-deterministic by nature. Everything in the context window is either signal or noise:
- What was signal 5 prompts ago is now noise
- Models struggle to distinguish signal/noise beyond 40-50% context usage
- "Context rot" causes sudden forgetfulness even with 50% remaining

**Rules:**
- **NEVER exceed 50% context** and expect good results
- Use `/clear` proactively when approaching 40%
- Persist state externally (issues, docs/todo.md) before clearing
- Use subagents for exploration to avoid polluting the main context

### One Session = One Task

Avoid the "pair programming buddy" trap where entropy piles onto non-determinism:
- Don't chain unrelated tasks in one session
- Don't run marathon 3-hour sessions
- Each task: start → implement → commit → /clear

**Good:**
```
"Implement feature A" → commit → /clear
"Implement feature B" → commit → /clear
```

**Bad:**
```
"Do feature A, then B, then fix that bug, also..."
```

### Predictable Workflows

Use consistent patterns for each task:

1. **START**: Read task from issue/todo, read relevant files
2. **RESEARCH** (subagent): Explore code, identify impacts
3. **PLAN** (subagent): Propose approach, list steps
4. **IMPLEMENT**: Execute plan, test incrementally, commit often
5. **REVIEW**: Verify result, update issue/todo, /clear

### External State Persistence

Never rely solely on context for critical state. Use:
- **Issue trackers** (GitHub/Linear): Best for collaboration
- **docs/todo.md**: Simple, versioned, local
- **Session notes**: For complex multi-step tasks

Before `/clear`:
- [ ] Changes committed
- [ ] Issue/todo updated
- [ ] Next steps documented

### Context Hygiene

- Keep CLAUDE.md concise and focused
- Use Rules/Skills files for reusable patterns
- Minimize MCP tools to reduce context overhead
- Clean up unused configuration

### Anti-Patterns to Avoid

| Anti-Pattern | Problem | Solution |
|--------------|---------|----------|
| "Buddy mode" | Excessive validation wastes context | Keep exchanges transactional |
| Infinite exploration | Reading 20 files pollutes context | Use subagents for exploration |
| Multi-tasking | Fragmented focus, confused context | One task per session |
| Ignoring context % | Context rot causes failures | Monitor and /clear proactively |

### Using Gandalf

The `gandalf` agent helps enforce these practices:
- `gandalf` - Full health check
- `gandalf status` - Quick context evaluation
- `gandalf save` - Guide to persist state
- `gandalf rules` - Best practices reminder

Invoke when:
- Session feels long or unfocused
- Claude starts forgetting things
- Before starting a new major task

### Known Constraints
- **Folder names with spaces**: Aesthetic choice that may cause issues in some CLI contexts
- **Large logo file**: `ulk.png` is 1.8MB and should be optimized (convert to WebP or compress)
- **No package.json**: Intentional design decision to keep the project dependency-free
- **Scribe not implemented**: `sifrei - scribe/` contains only conceptual documentation, no working implementation

## Claude Code Native Features Integration

The agents leverage these native Claude Code features for enhanced automation:

### `/batch` — Autonomous Multi-Task Execution

Replaces the deprecated `/ralph-loop` and limited `/loop`. Executes multiple agents sequentially with native completion detection.

**Used by**: task-runner (04), code-simplifier (17), bruce (25), blackemperor (18)

```bash
# Autonomous task execution
/batch "Execute P0 tasks from docs/todo.md one by one until completed"

# Batch simplification
/batch "For each priority file from audit report, invoke /simplify, verify tests, commit"
```

**Rule**: Always group commits — never create one PR per task/file.

### Automemory — Inter-Session Persistence

Claude remembers information between sessions. Agents persist project state, user preferences, and metrics.

**Used by**: gandalf (34), bruce (25), godspeed (00), task-runner (04), 2b3 (08)

| Agent | Persists |
|-------|----------|
| **gandalf** | Context %, alerts, zone, recommendations |
| **bruce** | Project state, stack, last/next task, user preferences |
| **godspeed** | Diagnostic cache (expires on new commit) |
| **task-runner** | Velocity metrics, category adjustments, recurring blockers |
| **2b3** | Recurring issues (lint warnings, console.logs), simplification success rate |

### `/schedule` — Scheduled Tasks

Cron-like scheduling for proactive automation.

**Used by**: code-auditor (05), gandalf (34), 2b3 (08), task-runner (04)

```bash
# Weekly code audit
/schedule "Run code-auditor" --cron "0 9 * * 1"

# Daily checkpoint
/schedule "Run 2b3 checkpoint" --cron "0 18 * * *"

# Proactive context guardian
/schedule "Run gandalf status" --trigger "context_threshold:30%"
```

### Code Review (Native) — PR-Level Quality Gate

Native code review detects bugs, regressions, and security issues at the PR/diff level.

**Used by**: 2b3 (08, Phase 4.5), bruce (25, Phase 5), blackemperor (18, modes review + release)

**3 complementary review levels in ulk**:

| Tool | Scope | Focus |
|------|-------|-------|
| **Code Review natif** | PR / diff | Bugs, regressions, security |
| **code-auditor** (05) | Full codebase | Architecture, debt, tests (8 dimensions, score /10) |
| **blackemperor review** | Code vs spec | Completeness matrix (requirements coverage) |

### `/simplify` — Built-in Simplification

Native skill that spawns 3 parallel agents (code reuse, quality, efficiency). Already integrated in code-simplifier (17) and 2b3 (08).

---

## Claude Code Mastery (Boris Cherny Tips)

These tips come from Boris Cherny, creator of Claude Code, and are documented in detail in `agents/_shared/claude-code-mastery.md`.

### Parallel Work with Git Worktrees

The biggest productivity lever: run 3-5 git worktrees simultaneously, each with its own Claude session.

```bash
# Create worktrees
git worktree add ../project-feature-a feature-a
git worktree add ../project-analysis main  # Read-only analysis

# Shell aliases (~/.zshrc)
alias za='cd ../project-feature-a && claude'
alias zb='cd ../project-feature-b && claude'
alias zc='cd ../project-analysis && claude'  # Logs, BigQuery, analysis
```

### Plan Mode First

For complex tasks, always start in Plan mode:

1. Activate Plan mode (`shift+tab` or "plan mode")
2. Invest in an exhaustive plan (files, dependencies, edge cases)
3. Optional: Have a 2nd instance review as "Staff Engineer"
4. Implement according to the validated plan
5. If it deviates → return to Plan mode immediately

### Auto-Fix Pattern

Claude can solve most bugs alone **with the right context**:

```
❌ "Find file X, line Y, change Z to W"
✅ "This test fails. Fix."
```

- Slack MCP: Paste thread link → "fix"
- CI fails: "Go fix the failing CI tests"
- Docker logs: Point to logs → "diagnose and fix"

### Self-Improvement Loop

After each significant fix:

```
"Update CLAUDE.md to avoid making this mistake in the future."
```

### Advanced Prompting

| Pattern | Usage |
|---------|-------|
| **Challenge** | "Push me hard on these changes. Don't PR until I pass your test." |
| **Proof** | "Prove it works. Compare behavior between main and this branch." |
| **Elegant** | "Knowing what you know now, throw this away and implement the elegant solution." |

### Subagents

Add "use subagents" to any request for more compute power:

```
"Explore this codebase. Use subagents."
"Analyze these 5 files. Use 5 subagents."
```

### Agent Teams (Experimental)

> Official docs: https://code.claude.com/docs/en/agent-teams

Coordinate multiple Claude Code instances working together as a team. One session acts as lead, others as teammates. Unlike subagents, teammates communicate with each other directly via a shared mailbox, coordinate through a shared task list, and work independently in their own context windows.

**Activation:** `./install.sh --with-teams` or add `CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS=1` in settings.json.
**Status:** Activated in this project via `.claude/settings.local.json`.

```
# Parallel audit with cross-findings
"Create an agent team to audit this repo. Spawn 3 reviewers:
one for security, one for performance, one for test coverage."

# Debug with competing hypotheses
"Spawn 5 teammates to investigate this bug with different theories.
Have them challenge each other's findings."

# Multi-layer feature implementation
"Create a team: one for backend/API, one for frontend/UI, one for tests."
```

**Display modes:** `"teammateMode"` in settings.json or `claude --teammate-mode`
- **auto** (default): split panes if tmux detected, otherwise in-process
- **in-process**: all teammates in main terminal (`Shift+Up/Down` to navigate, `Ctrl+T` for task list)
- **split panes**: each teammate in its own panel (requires tmux or iTerm2)

**Control modes:**
- **Delegate mode** (`shift+tab`): lead coordinates only, doesn't implement
- **Plan approval**: teammates plan first, lead approves before implementation

**Key rules:**
- Two teammates must never modify the same file
- Lead consolidates shared files after teammates finish
- Include task-specific context in spawn prompts (lead's conversation history does not transfer)
- Max 5 teammates per team
- Lead shuts down teammates, then cleans up team resources
- Tell lead to wait for teammates if it starts implementing itself

**Limitations:** No session resumption for teammates, one team per session, no nested teams, split panes require tmux/iTerm2.

Orchestrators (blackemperor, bruce) support Agent Teams for their parallel phases.

### Voice Dictation

We speak 3x faster than we type. Use dictation for richer prompts:
- macOS: `fn + fn` (double tap)

### Learning Mode (Sensei)

Use the `sensei` agent for learning:
- Explain code with ASCII diagrams
- Generate HTML visualizations
- Understand PRs
- Learn new technologies

## Troubleshooting

### Documentation not updating on GitHub Pages
- Check Actions tab for deployment logs
- Verify workflow permissions (contents: read, pages: write)
- Ensure ulk.md is being generated (check workflow logs)
- Note: The workflow runs from root but generates files in cheatheet/

### Generator script fails
- Check Node.js version (requires >= 14.0.0)
- Verify logo files exist at repository root (not in cheatheet/)
- Check sources[] array for valid URLs
- Ensure you're running from repository root or cheatheet/ directory

### Local server not working
- Ensure serve.sh has execute permissions: `chmod +x cheatheet/serve.sh`
- Try manual server: `cd cheatheet && python3 -m http.server 8000`
- Server expects to be run from cheatheet/ directory

### Spaces in folder names causing issues
- If CLI tools fail, consider escaping paths: `"sifrei - scribe/"`
- Or navigate into directory first: `cd "sifrei - scribe"`
- This is a known tradeoff for aesthetic naming
