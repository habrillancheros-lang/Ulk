# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Overview

This directory contains specialized AI agent definitions for the ulk toolkit. Each agent is a markdown file with YAML frontmatter that defines a focused, autonomous sub-agent for specific development tasks.

## Agent Architecture

### Agent Definition Structure

Each agent file follows this pattern:

```markdown
---
name: agent-name
description: What the agent does and when to use it
tools: Tool1, Tool2, Tool3
model: opus | sonnet
---

# Agent [Name]

[Detailed instructions, phases, and workflows]
```

### Available Agents

| Agent | File | Model | Purpose |
|-------|------|-------|---------|
| **godspeed** | `00-godspeed.md` | sonnet | Entry point - analyzes project state and suggests relevant agents/actions |
| **spec-writer** | `01-spec-writer.md` | sonnet | Analyze projects and generate spec.md (all stacks) |
| **todo-generator** | `02-todo-generator.md` | sonnet | Convert spec.md into actionable todo.md in Monoboard Kanban format (kanban-plugin: board, PREFIX-NNN IDs, effort/zone tags) |
| **sync-local** | `03-sync-local.md` | sonnet | Sync LOCAL documentation (spec, CLAUDE, README) |
| **task-runner** | `04-task-runner.md` | sonnet | Execute tasks from todo.md with progress tracking |
| **code-auditor** | `05-code-auditor.md` | sonnet | Comprehensive code audit (quality, security, architecture) |
| **a11y-auditor** | `06-a11y-auditor.md` | sonnet | WCAG 2.1/2.2 accessibility audit |
| **perf-auditor** | `07-perf-auditor.md` | sonnet | Performance audit (Core Web Vitals, bundle, backend) |
| **2b3** | `08-2b3.md` | sonnet | End-of-session checkpoint: verify code (diff only), CLAUDE.md conformity check, update docs, update todo, simplify, commit |
| **context-generator** | `09-context-generator.md` | sonnet | Generate docs/context.md snapshot (15K chars max) for instant LLM onboarding — llm.txt deprecated |
| **robocop** | `11-robocop.md` | opus | Detective and fixer for all error types (runtime, compilation, tests, linting) - works directly or via GitHub issues |
| **documentalist** | `13-documentalist.md` | sonnet | Manage /docs folder - organize, clean, validate frontmatter, maintain documentation structure |
| **strange** | `16-strange.md` | opus | Reverse documentation: reconstitue cahier des charges, doc technique, doc utilisateur, user stories, glossaire, architecture à partir du code source → docs/rewrite/ |
| **code-simplifier** | `17-code-simplifier.md` | sonnet | Audit de simplification du codebase complet, puis applique via le plugin officiel code-simplifier |
| **blackemperor** | `18-blackemperor.md` | opus | Unified orchestrator: 4 modes (audit, legacy, release, ship) + Agent Teams support |
| **notion-importer** | `21-notion-importer.md` | sonnet | Import Notion page + links → generates spec_notion.md + todo_notion.md in /docs (unidirectional) |
| **brigitte** | `24-brigitte.md` | sonnet | Communications bienveillantes + bidirectional Notion/Linear sync |
| **bruce** | `25-bruce.md` | opus | Point d'entrée principal ulk - Product Manager orchestrator that starts, resumes, or accompanies any project via Godspeed diagnostic |
| **picsou** | `26-picsou.md` | sonnet | Hosting cost estimator - analyzes infrastructure, compares providers, generates cost reports |
| **steve** | `27-steve.md` | sonnet | Unified Apple orchestrator: audit web → API design → documentation + SwiftUI starter kit |
| **ranma** | `31-ranma.md` | sonnet | Migration planner - analyzes source, plans migration to target stack |
| **seo-auditor** | `32-seo-auditor.md` | sonnet | SEO & GEO audit - technical, on-page, performance, AI citations |
| **kanban-converter** | `33-kanban-converter.md` | sonnet | Convert any todo.md to Monoboard Kanban format - detects source format, maps to Kanban columns, generates PREFIX-NNN IDs, backup + dry-run |
| **gandalf** | `34-gandalf.md` | sonnet | Context guardian - session hygiene, discipline, context rot prevention |
| **marketing-maestro** | `36-marketing-maestro.md` | sonnet | Marketing orchestrator for showcase sites: CRO, copywriting, digital presence |
| **beetlejuice** | `37-beetlejuice.md` | sonnet | Markdown → Notion QA: transforms Markdown into enriched Notion databases |
| **sensei** | `38-sensei.md` | sonnet | Learning/explaining agent: code explanations, ASCII diagrams, HTML visualizations |
| **obsidian-vault** | `39-obsidian-vault.md` | sonnet | Transform /docs into a complete Obsidian vault: .obsidian setup, frontmatter, wikilinks, MOC, todos → Kanban boards |
| **amiral** | `41-amiral.md` | sonnet | Generalizability audit: analyzes code, secrets, couplings, deps to prepare autonomous/open-source version. Report + amiral branch prompts |

### Frontend Agents (15-frontend/)

| Agent | File | Model | Purpose |
|-------|------|-------|---------|
| **frontend-orchestrateur** | `15-frontend/00-orchestrateur.md` | sonnet | Frontend orchestrator - coordinates all frontend agents, provides unified entry point |
| **brique** | `15-frontend/01-brique.md` | sonnet | Figma OR HTML/Tailwind → shadcn/ui components (React/Vue) |
| **frontend-qa** | `15-frontend/02-frontend-qa.md` | sonnet | Unified frontend QA: 3 modes (full audit, landing page, shadcn deep audit) |
| **visual-auditor** | `15-frontend/03-visual-auditor.md` | sonnet | Visual audit via Chrome DevTools MCP: screenshots, DOM/CSS, visual performance |
| **backoffice-auditor** | `15-frontend/04-backoffice-auditor.md` | sonnet | Back Office consistency auditor: Next.js App Router + Shadcn UI, UX/UI standardization |
| **svg-analyzer** | `15-frontend/05-svg-analyzer.md` | sonnet | Analyzes React/Next.js projects, inventories all pages and shadcn/ui components, generates SVG mockups via Shad2SVG API |
| **pencil-generator** | `15-frontend/06-pencil-generator.md` | sonnet | Analyzes Next.js → generates .pen files with design tokens for Pencil |

### Stack Analyzers (10-analyze/)

In-depth technical analysis agents for specific stacks:

| Analyzer | File | Stack | Purpose |
|----------|------|-------|---------|
| **analyze-astro** | `10-analyze/astro.md` | Astro 3-5 | Islands Architecture, Content Collections, multi-framework optimization |
| **analyze-next** | `10-analyze/next.md` | Next.js 13-15 | App Router, Server/Client Components, shadcn/ui integration |
| **analyze-nuxt** | `10-analyze/nuxt.md` | Nuxt 3-4 | SSR/hydration, Nuxt UI v2/v3/v4, migration opportunities |
| **analyze-spip** | `10-analyze/spip.md` | SPIP 3-5 | Squelettes, boucles, CVT forms, plugin analysis |
| **analyze-swiftui** | `10-analyze/swiftui.md` | SwiftUI | MVVM/TCA, @Observable, SwiftData, multi-platform |

**All analyzers use sonnet model** for optimal performance on structured analysis tasks.

**See**: `10-analyze/README.md` for complete documentation.

### Deploy Agents (11-deploy/)

Automated deployment agents for various platforms:

| Agent | File | Platform | Purpose |
|-------|------|----------|---------|
| **deploy-vercel** | `11-deploy/vercel.md` | Vercel | Next.js, framework detection, preview/production deployments |
| **deploy-netlify** | `11-deploy/netlify.md` | Netlify | JAMstack, serverless functions, forms, redirects |
| **deploy-cloudflare** | `11-deploy/cloudflare.md` | Cloudflare | Pages (sites), Workers (edge functions), KV/D1/R2 storage |
| **deploy-docker** | `11-deploy/docker.md` | Docker | Multi-stage builds, docker-compose, registry push |
| **deploy-aws** | `11-deploy/aws.md` | AWS | S3+CloudFront, ECS Fargate, Elastic Beanstalk, Lambda |

**All deploy agents use sonnet model** for structured deployment automation.

**See**: `11-deploy/README.md` for complete documentation.

### Test Agents (12-test/)

Test automation agents for unit and E2E testing:

| Agent | File | Framework | Purpose |
|-------|------|-----------|---------|
| **test-unit** | `12-test/unit.md` | Jest, Vitest | Unit tests for functions, components, hooks; coverage reports |
| **test-e2e** | `12-test/e2e.md` | Playwright, Cypress | End-to-end testing, multi-browser, CI/CD integration |

**All test agents use sonnet model** for structured test generation and automation.

**See**: `12-test/README.md` for complete documentation.

### Frontend QA Checklists (15-frontend/checklists/)

Reference checklists for comprehensive frontend quality assurance:

| Checklist | File | Focus |
|-----------|------|-------|
| **ux-checklist** | `15-frontend/checklists/ux-checklist.md` | Navigation, user flows, accessibility, interactions, mobile |
| **ui-checklist** | `15-frontend/checklists/ui-checklist.md` | Visual consistency, typography, colors, spacing, dark mode |
| **tailwind-checklist** | `15-frontend/checklists/tailwind-checklist.md` | Configuration, class patterns, responsive, performance, v4 |
| **shadcn-checklist** | `15-frontend/checklists/shadcn-checklist.md` | Setup, component usage, theming, accessibility compliance |
| **code-checklist** | `15-frontend/checklists/code-checklist.md` | Architecture, components, state, naming, TypeScript, patterns |

**See**: `15-frontend/checklists/README.md` for complete documentation.

## Shared Architecture (_shared/)

The `_shared/` directory contains common templates and protocols used across agents to reduce token consumption and ensure consistency.

### Shared Files

| File | Purpose | Used By |
|------|---------|---------|
| `_shared/base-rules.md` | Common rules, formats, conventions, scoring | All agents |
| `_shared/auditor-base.md` | Report template, scoring system, spec/todo update protocol | Auditor agents (05, 06, 07, 15-frontend/02, 15-frontend/03, 15-frontend/04, 32) |
| `_shared/stack-detection.md` | Stack detection commands and output format | Agents doing project analysis (01, 05, 06, 07) |
| `_shared/context-protocol.md` | Inter-agent context passing protocol | Orchestrators (18, 25, 27) |
| `_shared/update-protocol.md` | Incremental document update rules | All agents modifying spec.md/todo.md |
| `_shared/agent-teams.md` | Agent Teams patterns and coordination rules | Orchestrators (18, 25), godspeed (00) |
| `_shared/claude-code-mastery.md` | Boris Cherny tips, productivity patterns | All agents (optional) |

### Context Protocol (Token Optimization)

Orchestrators transmit a `CONTEXTE PROJET:` block to sub-agents, allowing them to skip reconnaissance:

```
CONTEXTE PROJET:
- Stack: Nuxt 3 + Nitro
- Langages: TypeScript, Vue 3 SFC
- DB: PostgreSQL via Prisma
- Fichiers source: 142
- Structure: src/{components,pages,server,composables}
```

**When present in prompt:** Sub-agents skip Phase 1 (reconnaissance) → **saves 3-10K tokens per agent**.

### Orchestrator Parallelism

Orchestrators now use hybrid execution:

```
SÉQUENTIEL: spec-writer (01) → produces context
PARALLÈLE:  code-auditor (05) + perf-auditor (07) + a11y-auditor (06)
SÉQUENTIEL: todo-generator (02) → consolidates findings
```

**Gains:** -40% wall-clock time, -30% tokens via context reuse.

### Agent Teams (Experimental)

> Official docs: https://code.claude.com/docs/en/agent-teams

Orchestrators can use **Agent Teams** as an alternative to subagents for parallel work.
Agent Teams are independent Claude Code sessions that communicate with each other
directly via a mailbox system, with a shared task list for coordination.

**Key differences from subagents:**

|                   | Subagents                                        | Agent Teams                                         |
|:------------------|:-------------------------------------------------|:----------------------------------------------------|
| **Context**       | Own context window; results return to the caller | Own context window; fully independent               |
| **Communication** | Report results back to the main agent only       | Teammates message each other directly               |
| **Coordination**  | Main agent manages all work                      | Shared task list with self-coordination             |
| **Best for**      | Focused tasks where only the result matters      | Complex work requiring discussion and collaboration |
| **Token cost**    | Lower: results summarized back to main context   | Higher: each teammate is a separate Claude instance |

**When to use:**
- Audit with multiple perspectives that should share findings
- Debug with competing hypotheses (adversarial investigation)
- Multi-layer features (frontend + backend + tests in parallel)
- Code review from multiple angles (security, perf, tests)

**Activation:** Requires `CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS=1` in settings.json or environment.

**Display modes:**
- **auto** (default): split panes if tmux detected, otherwise in-process
- **in-process**: all teammates in main terminal (`Shift+Up/Down` to navigate)
- **split panes**: each teammate in its own panel (requires tmux or iTerm2)
- Configure via `"teammateMode"` in settings.json or `claude --teammate-mode`

**Control modes:**
- **Delegate mode** (`shift+tab`): lead coordinates only, doesn't implement
- **Plan approval**: teammates plan first, lead approves before implementation

**Critical rules:**
1. Two teammates must NEVER modify the same file
2. Lead consolidates shared files (spec.md, todo.md) after teammates finish
3. Include task-specific context in spawn prompts (lead's conversation history does NOT transfer)
4. Maximum 5 teammates per team
5. Lead shuts down teammates gracefully, then cleans up team resources
6. Tell lead to wait for teammates if it starts implementing itself

**Known limitations:**
- `/resume` does not restore in-process teammates
- One team per session (cleanup before creating a new one)
- No nested teams (teammates cannot spawn their own teams)
- Split panes require tmux or iTerm2

See `_shared/agent-teams.md` for complete documentation, patterns, and anti-patterns.

### Incremental Updates

Agents follow `update-protocol.md` to avoid file conflicts:
- Each agent owns specific sections in spec.md (identified by emoji headers)
- Todo.md updates check for duplicates before adding tasks
- Orchestrators consolidate writes to shared files (single write point)
- Hash-based change detection avoids unnecessary rewrites

## Agent Workflow Patterns

### Entry Point (Start Here)
```
"Where should I start?" → godspeed (00)
"What should I do?" → godspeed (00)
  → Scans project, detects state, suggests best next action
  → Proposes relevant agents based on context
```

### Setup New Project
```
"Generate a spec" → spec-writer (01)
"Generate todo from spec" → todo-generator (02)
"Sync local documentation" → sync-local (03)
"Generate context snapshot" → context-generator (09)
```

### Development Session
```
"What's the next task?" → task-runner (04) - status check
"Continue" → task-runner (04) - resume in-progress task
"Report progress" → task-runner (04) - summary
```

### Error Fixing & Debugging
```
"Fix this error: [error message]" → robocop (11) - diagnose and fix
"Fix GitHub issue #42" → robocop (11) - read, fix, verify, close
"Tests are failing" → robocop (11) - investigate and resolve
```

### Orchestrators (Combined Workflows)
```
"Audit complet" → blackemperor mode=audit (18)
  → Runs: spec-writer → [code-auditor + perf-auditor + a11y-auditor] (parallel) → todo-generator
  → Generates: consolidated report + action plan

"Legacy revival" → blackemperor mode=legacy (18)
  → Runs: spec-writer → code-auditor → [code-simplifier + perf-auditor] (parallel) → robocop → sync-local
  → Generates: before/after metrics + modernization roadmap

"Pre-release check" → blackemperor mode=release (18)
  → Runs: [code-auditor + perf-auditor + a11y-auditor] (parallel) → robocop → tests
  → Generates: GO/NO-GO decision + quality gates report

"Ship it" → blackemperor mode=ship (18)
  → Runs: code-simplifier → sync-local → context-generator → release
  → Generates: clean code + updated docs + release

"J'ai une idée de projet" → bruce (25)
  → Discovery: comprend l'idée, pose des questions
  → Runs: spec-writer → todo-generator → task-runner → audits
  → Accompanies: from idea to implementation with checkpoints

"Documente ce projet à partir du code" → strange (16)
  → Scans: code source, tests, configs, entry points
  → Compares: code reality vs existing documentation
  → Generates: docs/rewrite/ (6 documents: cahier des charges, doc technique, doc utilisateur, user stories, glossaire, architecture)

"Combien coûtera l'hébergement ?" → picsou (26)
  → Scans: stack, DB, storage, external services
  → Questions: traffic, budget, constraints, geography
  → Compares: Vercel, Railway, Hetzner, OVH, Supabase, etc.
  → Generates: docs/reports/estimation-couts-YYYYMMDD.md

"API mobile pour ce projet" → steve (27)
  → Audits: web project structure, features, existing API
  → Designs: complete API architecture for mobile connectivity
  → Documents: endpoints, schemas, auth flows, parity matrix
  → Generates: docs/api/ + SwiftUI starter kit
```

### Pre-Release Quality Checks (Manual)
```
"Audit code" → code-auditor (05)
"Audit accessibility" → a11y-auditor (06)
"Audit performance" → perf-auditor (07)
```

### Notion Import
```
"Import from Notion" → notion-importer (21)
  → Reads master page + all linked pages recursively
  → Generates: docs/spec_notion.md + docs/todo_notion.md

"Import + sync to Linear" → notion-importer (21) → brigitte (24)
  → Import from Notion first, then sync to Linear via brigitte
```

### Documentation Maintenance
```
"Update local documentation" → sync-local (03)
"Generate context snapshot" → context-generator (09)
"Sync with Notion and Linear" → brigitte (24)
"Where are we?" → task-runner (04) - status
```

## Stack Detection & Adaptation

The **spec-writer** agent includes comprehensive pattern detection for:

- **Swift/iOS/macOS**: `.xcodeproj`, `Package.swift`, SwiftUI/UIKit detection
- **JavaScript/TypeScript**: `package.json`, Node/Bun/pnpm detection, framework identification
- **Nuxt**: `nuxt.config.ts`, `.nuxt/`, `app.vue`, `server/api/`
- **Python**: `pyproject.toml`, `requirements.txt`, Django/Flask/FastAPI
- **PHP/Laravel**: `composer.json`, `artisan`, `routes/web.php`
- **WordPress**: `wp-config.php`, `wp-content/`, theme/plugin detection
- **SPIP**: `spip.php`, `ecrire/`, `squelettes/`
- **Go**: `go.mod`, `go.sum`
- **Rust**: `Cargo.toml`
- **Java/Kotlin**: `pom.xml`, `build.gradle`
- **.NET**: `*.csproj`, `*.sln`
- **Flutter**: `pubspec.yaml`, `lib/main.dart`
- **Infrastructure**: Docker, Kubernetes, Terraform, serverless configs

Agents adapt their analysis, questions, and output format based on detected stack.

## Key Agent Capabilities

### spec-writer
- Reads all config files, documentation, and entry points
- Asks stack-specific questions via `AskUserQuestionTool`
- Generates comprehensive spec.md with architecture, scope, data models, roadmap
- Supports ALL major stacks (see section above)

### todo-generator
- Parses spec.md to extract scope, architecture, roadmap
- Creates prioritized task list (P0-P3)
- Estimates complexity (XS/S/M/L/XL)
- Identifies dependencies and blocker chains

### task-runner
- Implements tasks from todo.md one by one
- Updates status in real-time (`[ ]` → `[~]` → `[x]`)
- Tracks progress and completion dates
- Generates status reports

### code-auditor
- Architecture audit (coupling, abstractions, patterns)
- Code quality (duplication, complexity, naming)
- Security scan (OWASP, auth, sensitive data)
- Performance checks (N+1, memory, bundle size)
- Test coverage analysis
- Technical debt inventory

### a11y-auditor
- WCAG 2.1/2.2 compliance check
- Automated tools (axe-core, Pa11y, Lighthouse)
- Manual criteria verification
- Component-level analysis
- Generates detailed report with severity ratings

### perf-auditor
- Frontend: Bundle analysis, Core Web Vitals, lazy loading
- Backend: N+1 queries, caching, database indexes
- API response times
- Memory leak detection
- Lighthouse/PageSpeed integration

### sync-local
- Keeps LOCAL documentation synchronized: spec.md, CLAUDE.md, README.md
- Updates spec.md with task progress
- Extracts info from spec/todo to populate CLAUDE.md and README.md
- Does NOT handle Linear/Notion (use brigitte for that)
- Run after spec-writer or todo-generator

### notion-importer
- Unidirectional import (Notion → Local only)
- Reads master Notion page + recursively follows all linked pages
- Extracts content from Notion databases (optional)
- Categorizes content (spec, tasks, notes, architecture)
- Generates `/docs/spec_notion.md` with all specifications
- Generates `/docs/todo_notion.md` with all tasks prioritized
- Tracks import metadata in `.notion-import-meta.json`
- Use cases: onboarding, backup, migration prep
- Different from brigitte: no bidirectional sync, focused on one-time import

### context-generator
- Generates docs/context.md: compact 15K character snapshot of entire project (llm.txt deprecated)
- Sources: README, CLAUDE.md, configs, git history, MCP, audits
- Purpose: Instant LLM onboarding without reading 50+ files
- Use cases: New session, collaboration, context sharing, project history
- Regenerate after significant changes or before sharing project
- Output: docs/context.md (Markdown format, @-referenceable in Claude Code)

### robocop (11)
- Detective and fixer for all error types: runtime, compilation, tests, linting, type errors
- Works in two modes: direct fix or via GitHub issues
- Minimal context gathering: starts at error location, expands only if needed
- Verification workflow: diagnose → fix → test → verify no regressions
- GitHub integration: reads issue, reproduces error, fixes, comments, closes
- Uses Task/Explore for complex multi-file errors
- Supports all stacks: JS/TS, Python, Rust, Swift, Go, etc.

### blackemperor (18) — Unified Orchestrator
- **4 modes** invocable via commands: `audit-complet`, `legacy-revival`, `pre-release`, `ship`
- Uses **hybrid execution** (sequential + parallel) with **context protocol**
- Supports **Agent Teams** for parallel phases (experimental)
- **mode=audit**: spec-writer → [code-auditor + perf-auditor + a11y-auditor] (parallel) → todo-generator
- **mode=legacy**: spec-writer → code-auditor → [code-simplifier + perf-auditor] (parallel) → robocop → sync-local
- **mode=release**: [code-auditor + perf-auditor + a11y-auditor] (parallel) → robocop → tests → GO/NO-GO
- **mode=ship**: code-simplifier → sync-local → context-generator → release
- Interactive: asks scope, depth, focus before starting
- Consolidates spec.md/todo.md writes (single write point)

### documentalist (13)
- Manages /docs folder: organizes, cleans, validates all documentation
- Enforces frontmatter standards (YAML with required fields)
- Categorizes documentation: specs, audits, guides, ADRs, reports
- Maintains index, conventions, and health metrics
- Detects and fixes: missing frontmatter, duplicates, obsolete files, naming issues
- Generates audit reports and tracks documentation health score
- Run after any agent that generates documentation (specs, audits, guides)

## Tool Usage

### Common Tools Across Agents
- **View, Read, Grep, Glob**: File system navigation and reading
- **Write, MultiEdit**: File creation and editing
- **Bash**: Running commands (tests, linters, builds, git)
- **Task**: Launching sub-agents for complex operations
- **AskUserQuestionTool**: Interactive question gathering

### MCP-Specific Tools
- **mcp__linear__***: Linear API integration (brigitte, notion-importer)
- **mcp__notion__***: Notion API integration (brigitte, notion-importer)

## Creating New Agents

When adding a new agent to this collection:

1. **Filename**: Use `NN-agent-name.md` pattern (NN = sequence number)

2. **Frontmatter**: Include all required fields
   ```yaml
   ---
   name: agent-name
   description: Clear description and when to use this agent
   tools: Tool1, Tool2, Tool3
   model: opus | sonnet
   ---
   ```

3. **Structure**: Follow the phase-based pattern
   - Phase 1: Reconnaissance/Discovery
   - Phase 2: Analysis/Questions
   - Phase 3: Execution/Generation
   - Phase 4: Output/Reporting

4. **Interactive Elements**: Use `AskUserQuestionTool` for:
   - Clarifying requirements
   - Choosing between approaches
   - Confirming destructive operations

5. **Pattern Detection**: Include stack-specific logic if applicable
   - See `01-spec-writer.md` for comprehensive examples
   - Adapt questions and output based on detected stack

6. **Output Formats**: Define clear, consistent output structures
   - Use markdown tables for data
   - Use emoji indicators for status/type
   - Include code blocks for examples

7. **Test Thoroughly**: Run agent in multiple scenarios before committing

## Configuration

### MCP Servers
The `.claude/settings.local.json` at parent directory level configures:
```json
{
  "enabledMcpjsonServers": ["shadcn"],
  "enableAllProjectMcpServers": true
}
```

For Linear/Notion sync, ensure those MCP servers are configured in your global Claude settings.

## File Outputs

Agents generate these standard files in the project root:

- **spec.md**: Project specification (from 01-spec-writer)
- **todo.md**: Prioritized task list (from 02-todo-generator)
- **CLAUDE.md**: Updated by 03-sync-local
- **README.md**: Updated by 03-sync-local
- **docs/context.md**: Context snapshot for LLM onboarding (from 09-context-generator) - 15K chars max, @-referenceable
- **audit-YYYYMMDD.md**: Audit reports (from 05/06/07-auditor agents)
- **docs/**: Organized documentation folder (managed by 13-documentalist)
  - **docs/spec_notion.md**: Notion import - specifications (from 21-notion-importer)
  - **docs/todo_notion.md**: Notion import - tasks (from 21-notion-importer)
  - **docs/.notion-import-meta.json**: Notion import metadata (from 21-notion-importer)
  - **docs/00-meta/index.md**: Documentation index (auto-generated)
  - **docs/00-meta/conventions.md**: Documentation conventions (auto-generated)
  - **docs/00-meta/audit-YYYY-MM-DD.md**: Documentation audit reports
  - **docs/reports/estimation-couts-YYYYMMDD.md**: Hosting cost estimation report (from 26-picsou)
  - **docs/api/**: Complete API documentation for mobile connectivity (from 27-steve)
  - **docs/apple-starter-kit/**: Compilable SwiftUI starter kit (from 27-steve)
  - **docs/reports/amiral-YYYYMMDD.md**: Generalizability audit report with scoring and amiral branch plan (from 41-amiral)
  - **docs/rewrite/**: Complete reverse documentation suite (from 16-strange): cahier des charges, doc technique, doc utilisateur, user stories, glossaire, architecture
  - **.claude/docs-metrics.json**: Documentation health metrics

## Separation of Responsibilities

**Critical distinction:**

### 03-sync-local (Local Documentation)
- ✅ Updates spec.md, CLAUDE.md, README.md
- ✅ Extracts info from spec/todo
- ❌ Does NOT touch Linear/Notion

### 24-brigitte (External Tools + Communications)
- ✅ Syncs with Linear/Notion bidirectionally
- ✅ Transforms commits/changelog into friendly communications
- ✅ Resolves conflicts
- ❌ Does NOT touch local documentation files

### 21-notion-importer (Notion Import Only)
- ✅ Reads Notion pages recursively (master + links)
- ✅ Generates docs/spec_notion.md + docs/todo_notion.md
- ✅ One-time import/extraction
- ❌ Does NOT sync back to Notion
- ❌ Does NOT touch spec.md, todo.md at root (uses _notion suffix in /docs)

**Use together:** `03-sync-local` → `24-brigitte` for complete workflow
**Or:** `21-notion-importer` → `24-brigitte` for Notion→Linear migration

### 27-steve (Unified Apple Orchestrator)

Steve is the complete path from web project to native Apple app:

- ✅ Audits web project (Next.js, Nuxt, Laravel, etc.)
- ✅ Maps all web features
- ✅ Designs complete API for mobile connectivity
- ✅ Generates docs/api/ (endpoints, schemas, auth, parity matrix)
- ✅ Generates SwiftUI starter kit (docs/apple-starter-kit/)
- ✅ Creates implementation guide + roadmap

**Complete Workflow:**
```
"API mobile" → steve (27) → docs/api/ + docs/apple-starter-kit/
    ↓
task-runner (04) → implement tasks
    ↓
robocop (11) → fix compilation errors
```

## Model Distribution

- **opus** (4 agents): Complex orchestration and deep reasoning where it's truly indispensable
  - 11-robocop (deep debugging, multi-file investigation, root cause analysis)
  - 16-strange (reverse documentation, deep code analysis across entire codebase)
  - 18-blackemperor (unified orchestrator, 5 modes, parallel workflow coordination)
  - 25-bruce (main entry point, project state machine, multi-agent routing)

- **sonnet** (all other agents): Structured tasks, audits, automation, checklists
  - All specialist agents (01-spec-writer, 05-code-auditor, 17-code-simplifier, etc.)
  - All frontend agents (15-frontend/*)
  - All stack analyzers (10-analyze/*), deploy agents (11-deploy/*), test agents (12-test/*)
  - All VPS agents (agents-vps/*)

## Agent Invocation

Agents are designed to be invoked via natural language:

```
"Generate a spec for this project"
"Create a todo from the spec"
"What's the next task?"
"Audit performance"
"Sync with Notion"
```

The main Claude instance will use the Task tool to launch the appropriate agent based on the request.

## Notes

- **Model Choice**: See Model Distribution section above for full breakdown
- **Phases**: All agents follow clear phase announcements for transparency
- **Autonomy**: Agents should gather information before generating output
- **Adaptability**: Stack detection drives agent behavior and output format
- **Separation**: Local sync (03) and external sync (brigitte 24) are SEPARATE with clear boundaries
- **Context Snapshot**: context-generator (09) creates docs/context.md - instant project understanding for any LLM (@-referenceable)
- **Orchestrator**: blackemperor (18) is the unified orchestrator with 4 modes (audit, legacy, release, ship)
- **Status Tracking**: task-runner (04) updates files in place, maintaining history
