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

> **Référence complète et auto-générée** : `agents/registry.md`

### Available Agents

| Agent | File | Model | Purpose |
|-------|------|-------|---------|
| **godspeed** | `00-godspeed.md` | sonnet | Entry point - analyzes project state and suggests relevant agents/actions |
| **shuri** | `01-shuri.md` | sonnet | Doc pipeline: spec.md → todo.md Kanban → sync locale (CLAUDE.md, README). Fusionne spec-writer + todo-generator + sync-local + kanban-converter |
| **task-runner** | `04-task-runner.md` | sonnet | Execute tasks from todo.md with progress tracking |
| **vision** | `05-vision.md` | sonnet | Code audit (8 dimensions, score /10) + simplification via /simplify. Fusionne code-auditor + code-simplifier |
| **a11y-auditor** | `06-a11y-auditor.md` | sonnet | WCAG 2.1/2.2 accessibility audit |
| **perf-auditor** | `07-perf-auditor.md` | sonnet | Performance audit (Core Web Vitals, bundle, backend) |
| **2b3** | `08-2b3.md` | sonnet | End-of-session checkpoint: verify code (diff only), CLAUDE.md conformity check, update docs, update todo, simplify, commit |
| **friday** | `09-friday.md` | sonnet | Docs manager: context.md snapshot (15K chars) + /docs organization, frontmatter, index, health. Fusionne context-generator + documentalist |
| **robocop** | `11-robocop.md` | opus | Detective and fixer for all error types (runtime, compilation, tests, linting) - works directly or via GitHub issues |
| **strange** | `16-strange.md` | opus | Reverse documentation (défaut) : reconstitue cahier des charges, doc technique, doc utilisateur, user stories, glossaire, architecture à partir du code source → docs/rewrite/. **mode=prompt** : reverse-engineering de prompt — reconstruit le(s) prompt(s) probable(s) depuis un output IA (réponse, agent, comportement) avec scores de confiance → docs/rewrite/prompt-reverse-YYYY-MM-DD.md |
| **agamotto** | `17-agamotto.md` | opus | Reverse design system: reconstitue tokens, composants, patterns, guidelines et brief design depuis Figma (MCP), Pencil (.pen), Penpot ou tokens locaux → docs/design-system/ |
| **blackemperor** | `18-blackemperor.md` | opus | Unified orchestrator: 4 modes (audit, legacy, release, ship) + Agent Teams support |
| **bifrost** | `21-bifrost.md` | sonnet | Notion bridge: import (Notion → local) + export (Markdown → Notion QA with User Stories). Fusionne notion-importer + beetlejuice |
| **brigitte** | `24-brigitte.md` | sonnet | Communications bienveillantes + bidirectional Notion/Linear sync |
| **bruce** | `25-bruce.md` | opus | Point d'entrée principal ulk - Product Manager orchestrator that starts, resumes, or accompanies any project via Godspeed diagnostic |
| **picsou** | `26-picsou.md` | sonnet | Hosting cost estimator - analyzes infrastructure, compares providers, generates cost reports |
| **steve** | `27-steve.md` | opus | Orchestrateur Apple natif: lit docs/api/ (Happy), génère starter kit SwiftUI compilable + déploiement App Store Connect |
| **happy** | `49-happy.md` | opus | Architecte API exhaustif: audite projet web, conçoit API REST/GraphQL complète, génère docs/api/ (OpenAPI 3.1, auth, push, offline). Prérequis pour Steve (27) et Fluke (48) |
| **fluke** | `48-fluke.md` | opus | Orchestrateur Android natif: lit docs/api/ (Happy), génère starter kit Kotlin/Compose ou Flutter compilable + déploiement Google Play Store |
| **ranma** | `31-ranma.md` | sonnet | Migration planner - analyzes source, plans migration to target stack |
| **seo-auditor** | `32-seo-auditor.md` | sonnet | SEO & GEO audit - technical, on-page, performance, AI citations |
| **gandalf** | `34-gandalf.md` | sonnet | Context guardian - session hygiene, discipline, context rot prevention |
| **sensei** | `38-sensei.md` | sonnet | Learning/explaining agent: code explanations, ASCII diagrams, HTML visualizations |
| **obsidian-vault** | `39-obsidian-vault.md` | sonnet | Transform /docs into a complete Obsidian vault: .obsidian setup, frontmatter, wikilinks, MOC, todos → Kanban boards |
| **lovecraft** | `47-lovecraft.md` | opus | Super agent documentation Obsidian: orchestrates audit, reconstruction, organization, and vault maintenance + **harmonize** (smart state detection + migration plan + execution) + **memory loop** (capture/distribute/surface). Coordinates shuri (01), strange (16), friday (09), obsidian-vault (39). Generates REQUIREMENTS.md. Mode `memory` powers the automatic knowledge vault loop — see `_shared/memory-protocol.md` |
| **astride** | `40-astride.md` | sonnet | Code review sarcastique (3 modes : review, roast, consultant McKinsey). Critique constructive emballée dans du mépris bienveillant |
| **amiral** | `41-amiral.md` | sonnet | Generalizability audit: analyzes code, secrets, couplings, deps to prepare autonomous/open-source version. Report + amiral branch prompts |
| **claude-md-optimizer** | `42-claude-md-optimizer.md` | sonnet | Audit et optimisation CLAUDE.md : score /10, taille, spécificité, conflits, extraction rules/, imports @path |
| **tools-checker** | `43-tools-checker.md` | sonnet | Environment diagnostic: checks CLI tools and Skills installation, returns ✅/❌ report with install commands |
| **sargeras** | `45-sargeras.md` | opus | Audit omniscient: 10-axis exhaustive audit with quantitative metrics, scores, violations, and production-readiness verdict → docs/audits/sargeras-YYYY-MM-DD.md |
| **ed209** | `audit/52-ed209.md` | opus | Audit de securite applicative exhaustif: 10 axes securite (secrets, injection, auth, authz, deps, config, RGPD, upload, rate limiting, logging), taint analysis, CWE/OWASP → docs/audits/ed209-YYYY-MM-DD.md |
| **rodin** | `46-rodin.md` | opus | Interlocuteur socratique anti-chambre d'écho: steelmanning, classification des affirmations, débats sociétaux profonds |
| **tony** | `50-tony.md` | opus | Ingénieur en chef: du brief au blueprint. 2 modes (from-scratch, audit). Questionnaire → stack + architecture + timing chiffré → handoff auto Shuri. Mémoire locale des préférences techniques |
| **killbill** | `specials/56-killbill.md` | opus | Cost Killer avec killswitch réel Vercel/GitHub/Neon. Audite (délègue à cutkiller 51), chiffre, propose un plan, puis exécute le kill via CLI après double confirmation (`KILL CONFIRM`). Modes: audit, plan, dry-run, kill, restore. Log d'actions horodaté + rapport post-kill |

### Frontend Agents (frontend/)

| Agent | File | Model | Purpose |
|-------|------|-------|---------|
| **frontend-orchestrateur** | `frontend/00-orchestrateur.md` | sonnet | Frontend orchestrator - coordinates all frontend agents, provides unified entry point |
| **brique** | `frontend/01-brique.md` | sonnet | Figma OR HTML/Tailwind → shadcn/ui components (React/Vue) |
| **frontend-qa** | `frontend/02-frontend-qa.md` | sonnet | Unified frontend QA: 3 modes (full audit, landing page, shadcn deep audit) |
| **visual-auditor** | `frontend/03-visual-auditor.md` | sonnet | Visual audit via Chrome DevTools MCP: screenshots, DOM/CSS, visual performance |
| **backoffice-auditor** | `frontend/04-backoffice-auditor.md` | sonnet | Back Office consistency auditor: Next.js App Router + Shadcn UI, UX/UI standardization |
| **svg-analyzer** | `frontend/05-svg-analyzer.md` | sonnet | Analyzes React/Next.js projects, inventories all pages and shadcn/ui components, generates SVG mockups via Shad2SVG API |
| **pencil-generator** | `frontend/06-pencil-generator.md` | sonnet | Analyzes Next.js → generates .pen files with design tokens for Pencil |

### Stack Analyzers (analyze/)

In-depth technical analysis agents for specific stacks:

| Analyzer | File | Stack | Purpose |
|----------|------|-------|---------|
| **analyze-astro** | `analyze/astro.md` | Astro 3-5 | Islands Architecture, Content Collections, multi-framework optimization |
| **analyze-next** | `analyze/next.md` | Next.js 13-15 | App Router, Server/Client Components, shadcn/ui integration |
| **analyze-nuxt** | `analyze/nuxt.md` | Nuxt 3-4 | SSR/hydration, Nuxt UI v2/v3/v4, migration opportunities |
| **analyze-spip** | `analyze/spip.md` | SPIP 3-5 | Squelettes, boucles, CVT forms, plugin analysis |
| **analyze-swiftui** | `analyze/swiftui.md` | SwiftUI | MVVM/TCA, @Observable, SwiftData, multi-platform |

**All analyzers use sonnet model** for optimal performance on structured analysis tasks.

**See**: `analyze/README.md` for complete documentation.

### Deploy Agents (deploy/)

Automated deployment agents for various platforms:

| Agent | File | Platform | Purpose |
|-------|------|----------|---------|
| **deploy-vercel** | `deploy/vercel.md` | Vercel | Next.js, framework detection, preview/production deployments |
| **deploy-netlify** | `deploy/netlify.md` | Netlify | JAMstack, serverless functions, forms, redirects |
| **deploy-cloudflare** | `deploy/cloudflare.md` | Cloudflare | Pages (sites), Workers (edge functions), KV/D1/R2 storage |
| **deploy-docker** | `deploy/docker.md` | Docker | Multi-stage builds, docker-compose, registry push |
| **deploy-aws** | `deploy/aws.md` | AWS | S3+CloudFront, ECS Fargate, Elastic Beanstalk, Lambda |

**All deploy agents use sonnet model** for structured deployment automation.

**See**: `deploy/README.md` for complete documentation.

### Test Agents (test/)

Test automation agents for unit and E2E testing:

| Agent | File | Framework | Purpose |
|-------|------|-----------|---------|
| **test-unit** | `test/unit.md` | Jest, Vitest | Unit tests for functions, components, hooks; coverage reports |
| **test-e2e** | `test/e2e.md` | Playwright, Cypress | End-to-end testing, multi-browser, CI/CD integration |

**All test agents use sonnet model** for structured test generation and automation.

**See**: `test/README.md` for complete documentation.

### Frontend QA Checklists (frontend/checklists/)

Reference checklists for comprehensive frontend quality assurance:

| Checklist | File | Focus |
|-----------|------|-------|
| **ux-checklist** | `frontend/checklists/ux-checklist.md` | Navigation, user flows, accessibility, interactions, mobile |
| **ui-checklist** | `frontend/checklists/ui-checklist.md` | Visual consistency, typography, colors, spacing, dark mode |
| **tailwind-checklist** | `frontend/checklists/tailwind-checklist.md` | Configuration, class patterns, responsive, performance, v4 |
| **shadcn-checklist** | `frontend/checklists/shadcn-checklist.md` | Setup, component usage, theming, accessibility compliance |
| **code-checklist** | `frontend/checklists/code-checklist.md` | Architecture, components, state, naming, TypeScript, patterns |

**See**: `frontend/checklists/README.md` for complete documentation.

## Shared Architecture (_shared/)

The `_shared/` directory contains common templates and protocols used across agents to reduce token consumption and ensure consistency.

### Shared Files

| File | Purpose | Used By |
|------|---------|---------|
| `_shared/base-rules.md` | Common rules, formats, conventions, scoring | All agents |
| `_shared/auditor-base.md` | Report template, scoring system, spec/todo update protocol | Auditor agents (vision, 06, 07, frontend/02, frontend/03, frontend/04, 32) |
| `_shared/stack-detection.md` | Stack detection commands and output format | Agents doing project analysis (shuri, vision, 06, 07) |
| `_shared/context-protocol.md` | Inter-agent context passing protocol | Orchestrators (18, 25, 27) |
| `_shared/update-protocol.md` | Incremental document update rules | All agents modifying spec.md/todo.md |
| `_shared/agent-teams.md` | Agent Teams patterns and coordination rules | Orchestrators (18, 25), godspeed (00) |
| `_shared/claude-code-mastery.md` | Boris Cherny tips, productivity patterns | All agents (optional) |
| `_shared/memory-protocol.md` | MEMORY.md format, vault structure (`docs/_memory/`), distribute rules, knowledge vault loop | lovecraft (47), 2b3 (08), godspeed (00), gandalf (34), obsidian-vault (39), shuri (01) |
| `_shared/checklists/` | 4 checklists tactiques importées de addyosmani/agent-skills (MIT) : accessibility, performance, security, testing-patterns | 06-a11y-auditor, 07-perf-auditor, 45-sargeras, 52-ed209, frontend/02-frontend-qa, test/unit, test/e2e |
| `_shared/simplify-principles.md` | 5 principes de simplification + process 4 étapes + red flags. Adapté de addyosmani/agent-skills (MIT). Grille de décision avant `/simplify`. | vision (05), 2b3 (08), blackemperor (18) mode=legacy |
| `_shared/phase-grid.md` | Grille 6 phases (define/plan/build/verify/review/ship) + orchestrator. Cartographie des 71 agents. Converge ULK-044. Adapté de addyosmani/agent-skills (MIT). | Tous les agents (champ `phase:` frontmatter), bruce (25), blackemperor (18) |
| `_shared/discovery-protocol.md` | Spec frontmatter étendu (triggers/inputs/outputs/stack/cost) + pattern d'invocation générique + guide mise à jour registre. ULK-044. | bruce (25), blackemperor (18), tous les orchestrateurs |
| `_shared/apfel-protocol.md` | Delegation micro-taches a Apple Intelligence via `apfel` CLI (macOS 26+). Extraction, classification, resume — gratuit, local, 0 tokens Claude. Optionnel (fallback Claude si absent). | 2b3 (08), godspeed (00), lovecraft (47), friday (09) |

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
SÉQUENTIEL: shuri mode=spec (01) → produces context
PARALLÈLE:  vision (05) + perf-auditor (07) + a11y-auditor (06)
SÉQUENTIEL: shuri mode=todo (01) → consolidates findings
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
"I have an idea" → bruce (25) → tony (50) → shuri mode=spec (01)
  → Bruce writes docs/brief.md from product questions
  → Tony runs engineering questionnaire → docs/engineering-report.md (stack + architecture + timing)
  → Shuri generates docs/spec.md from brief + engineering decisions

"Recommend a stack" → tony (50) mode=from-scratch
"Engineering audit" → tony (50) mode=audit
"Generate a spec" → shuri mode=spec (01)
"Generate todo from spec" → shuri mode=todo (01)
"Sync local documentation" → shuri mode=sync (01)
"Documentation complète" → shuri mode=full (01)
"Generate context snapshot" → friday mode=context (09)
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
  → Runs: shuri spec → [vision + perf-auditor + a11y-auditor] (parallel) → shuri todo
  → Generates: consolidated report + action plan

"Legacy revival" → blackemperor mode=legacy (18)
  → Runs: shuri spec → vision audit → [vision simplify + perf-auditor] (parallel) → robocop → shuri sync
  → Generates: before/after metrics + modernization roadmap

"Pre-release check" → blackemperor mode=release (18)
  → Runs: [vision + perf-auditor + a11y-auditor] (parallel) → robocop → tests
  → Generates: GO/NO-GO decision + quality gates report

"Ship it" → blackemperor mode=ship (18)
  → Runs: vision simplify → shuri sync → friday context → release
  → Generates: clean code + updated docs + release

"J'ai une idée de projet" → bruce (25)
  → Discovery: comprend l'idée, pose des questions
  → Runs: shuri full → task-runner → audits
  → Accompanies: from idea to implementation with checkpoints

"Documente ce projet à partir du code" → strange (16)
  → Scans: code source, tests, configs, entry points
  → Compares: code reality vs existing documentation
  → Generates: docs/rewrite/ (6 documents: cahier des charges, doc technique, doc utilisateur, user stories, glossaire, architecture)

"Quel est le prompt derrière ce système ?" / "reverse prompt [output]" → strange mode=prompt (16)
  → Accepts: text output, AI response, agent file, behavior description
  → Analyzes: 8 forensic dimensions (persona, format, scope, refusals, role, RAG, compliance, meta)
  → Generates: docs/rewrite/prompt-reverse-YYYY-MM-DD.md (prompt reconstitué + scores de confiance)

"Combien coûtera l'hébergement ?" → picsou (26)
  → Scans: stack, DB, storage, external services
  → Questions: traffic, budget, constraints, geography
  → Compares: Vercel, Railway, Hetzner, OVH, Supabase, etc.
  → Generates: docs/reports/estimation-couts-YYYYMMDD.md

"API mobile pour ce projet" → happy (49) → steve (27) + fluke (48)
  → Happy: audits web project, designs complete API, generates docs/api/
  → Steve: reads docs/api/, generates SwiftUI starter kit (iOS/macOS/watchOS/tvOS/visionOS)
  → Fluke: reads docs/api/, generates Kotlin/Compose or Flutter starter kit (Android)

"Audit omniscient" → sargeras (45)
  → Detects: stack, structure, conventions automatically
  → Measures: quantitative metrics (files, lines, god files, tests, debt markers)
  → Audits: 10 axes (architecture, quality, security, performance, design, UX, coherence, infra, docs, debt)
  → Generates: docs/audits/sargeras-YYYY-MM-DD.md with scores, violations, top 20 actions, verdict

"Audit securite" → ed209 (52)
  → Detects: stack, auth mechanism, ORM, deploy config
  → Scans: 10 security axes (secrets, injection, auth, authz, deps, config, RGPD, upload, rate limiting, logging)
  → Analyzes: taint analysis, git history secrets, OWASP Top 10, CWE references
  → Generates: docs/audits/ed209-YYYY-MM-DD.md with findings, criticality, proofs, remediation
```

### Pre-Release Quality Checks (Manual)
```
"Audit code" → vision mode=audit (05)
"Simplifier le code" → vision mode=simplify (05)
"Audit accessibility" → a11y-auditor (06)
"Audit performance" → perf-auditor (07)
```

### Notion Bridge
```
"Import from Notion" → bifrost mode=import (21)
  → Reads master page + all linked pages recursively
  → Generates: docs/imports/spec_notion.md + todo_notion.md

"Export to Notion (QA)" → bifrost mode=export (21)
  → Transforms Markdown → Notion database with User Stories

"Import + sync to Linear" → bifrost import (21) → brigitte (24)
```

### Documentation Maintenance
```
"Update local documentation" → shuri mode=sync (01)
"Generate context snapshot" → friday mode=context (09)
"Organiser /docs" → friday mode=organize (09)
"Sync with Notion and Linear" → brigitte (24)
"Where are we?" → task-runner (04) - status
```

### Documentation Harmonize — Smart Migration

When you don't know the state of a project's documentation (legacy, partial, drifted, or empty),
use lovecraft's `harmonize` mode. It detects the state, builds an explicit migration plan,
asks for confirmation, then applies with backup.

```
"Harmonize the docs"               → lovecraft harmonize (47)
  → Phase 1: full diagnostic (frontmatter, naming, links, duplicates)
  → Phase 2: state detection (EMPTY | PARTIAL | DRIFTED | HEALTHY | OBSIDIAN_READY)
  → Phase 3: build action plan (move, rename, generate, fix-links, merge, archive, obsidianize)
  → Phase 4: ask user to confirm (interactive)
  → Phase 5: backup to docs/_archive-YYYY-MM-DD-HHMM/
  → Phase 6: execute (delegates to friday/shuri/strange/obsidian-vault)
  → Phase 7: validate, compute new score, list failures
  → Phase 8: report

"Just show me the plan"            → lovecraft harmonize --dry-run
  → Phases 1-3 only
  → Writes plan to docs/_meta/migration-plan-YYYY-MM-DD-HHMM.md

"Apply without asking"             → lovecraft harmonize --auto
  → Same as full mode but non-interactive (merges become archives)

"Just tell me the state"           → lovecraft harmonize --state
  → Phases 1+2 only, no plan
```

**State branching:**
- **EMPTY** → invokes shuri (01) mode=full + strange (16) if code present
- **PARTIAL** → fills missing essentials (spec.md, todo.md, context.md)
- **DRIFTED** → migrates files (move/rename/add-frontmatter/fix-links)
- **HEALTHY** → just obsidianizes (.obsidian/, MOC, wikilinks)
- **OBSIDIAN_READY** → sync only (refresh dates, MOC)

**Distinct from other lovecraft modes:**
- `audit` — read-only, doesn't act
- `init` — only for empty projects
- `full` — rebuilds, doesn't migrate existing files
- `harmonize` — handles ALL states with explicit plan-first approach

### Knowledge Vault — Memory Loop

The memory loop is the **automatic knowledge capture/distribute system** that turns
session learnings into a persistent Obsidian vault and surfaces them in future sessions.

```
"Capture session learnings"        → lovecraft memory capture (47)
  → reads MEMORY.md at project root
  → delegates to obsidian-vault (39) to create entries in docs/_memory/<category>/
  → archives MEMORY.md to .claude/memory-archive/

"Distribute vault to CLAUDE.md"    → lovecraft memory distribute (47)
  → reads docs/_memory/, filters by project relevance
  → delegates to shuri (01) mode=sync to inject <!-- vault:begin -->...<!-- vault:end --> block
  → max 20 entries, idempotent

"Surface vault summary"            → lovecraft memory surface (47)
  → read-only, returns text summary for godspeed/bruce/gandalf

"Memory loop full pipeline"        → lovecraft memory (47)
  → capture + distribute + surface in one shot
```

**Automatic integration:**
- **2b3 (08)** Phase 5.7 — invokes `lovecraft memory capture` after the main commit if `MEMORY.md` exists
- **godspeed (00)** Phase 1.5 — invokes `lovecraft memory surface` to enrich the diagnostic with vault context
- **gandalf (34)** Phase 5 — vault health check (alerts on stale vault, MEMORY.md overflow, missing distribute)

**Hooks (opt-in via `install.sh --with-memory-loop`):**
- `SessionStart` → godspeed surfaces the vault
- `Stop` → 2b3 captures MEMORY.md into the vault
- `PostToolUse` (errors) → grep `docs/_memory/07-mistakes/` for known errors

**Folder structure (created on first capture):**
```
docs/_memory/
├── 00-MOC.md
├── 01-rules/
├── 03-lessons/
├── 04-patterns/
├── 07-mistakes/
├── 08-insights/
└── 09-research/
```

**Specification**: see `agents/_shared/memory-protocol.md` for the complete protocol
(MEMORY.md format, frontmatter schema, filtering rules, idempotence rules).

## Stack Detection & Adaptation

The **shuri** agent includes comprehensive pattern detection for:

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

### shuri (doc pipeline)
- **mode=spec** : Reads all config files, asks stack-specific questions, generates comprehensive spec.md
- **mode=todo** : Parses spec.md, creates prioritized Monoboard Kanban task list (P0-P3)
- **mode=sync** : Syncs CLAUDE.md and README.md from spec/todo
- **mode=convert** : Converts any todo format to Monoboard Kanban
- **mode=full** : Complete pipeline (spec → todo → sync)
- Supports ALL major stacks

### task-runner
- Implements tasks from todo.md one by one
- Updates status in real-time (`[ ]` → `[~]` → `[x]`)
- Tracks progress and completion dates
- Generates status reports

### vision (code audit + simplification)
- **mode=audit** : 8-dimension audit (architecture, quality, security, performance, tests, debt, a11y, docs) with score /10
- **mode=simplify** : Complexity audit + application via /simplify (3 parallel agents)
- **mode=full** : Audit then simplify based on findings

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

### friday (docs manager)
- **mode=context** : Generates docs/context.md (15K chars max) for instant LLM onboarding
- **mode=audit** : Audits /docs folder structure, frontmatter, naming
- **mode=organize** : Reorganizes /docs by categories
- **mode=clean** : Removes duplicates, obsoletes, empty files
- **mode=frontmatter** : Uniformizes YAML frontmatter
- **mode=index** : Generates/updates docs/00-meta/index.md
- **mode=health** : Documentation health score

### bifrost (Notion bridge)
- **mode=import** : Notion → Local (reads master page + linked pages recursively)
- **mode=export** : Local → Notion (transforms Markdown into enriched QA databases with User Stories)
- Generates docs/imports/spec_notion.md + todo_notion.md (import)
- Generates Notion database with emojis, audiences, user stories (export)
- Different from brigitte: focused on one-time import/export, not continuous sync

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
- **mode=audit**: shuri spec → [vision + perf-auditor + a11y-auditor] (parallel) → shuri todo
- **mode=legacy**: shuri spec → vision audit → [vision simplify + perf-auditor] (parallel) → robocop → shuri sync
- **mode=release**: [vision + perf-auditor + a11y-auditor] (parallel) → robocop → tests → GO/NO-GO
- **mode=ship**: vision simplify → shuri sync → friday context → release
- Interactive: asks scope, depth, focus before starting
- Consolidates spec.md/todo.md writes (single write point)


## Tool Usage

### Common Tools Across Agents
- **View, Read, Grep, Glob**: File system navigation and reading
- **Write, MultiEdit**: File creation and editing
- **Bash**: Running commands (tests, linters, builds, git)
- **Task**: Launching sub-agents for complex operations
- **AskUserQuestionTool**: Interactive question gathering

### MCP-Specific Tools
- **mcp__linear__***: Linear API integration (brigitte)
- **mcp__notion__***: Notion API integration (brigitte, bifrost)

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
   - See `01-shuri.md` for comprehensive examples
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

- **spec.md**: Project specification (from shuri mode=spec)
- **todo.md**: Prioritized task list (from shuri mode=todo)
- **CLAUDE.md**: Updated by shuri mode=sync
- **README.md**: Updated by shuri mode=sync
- **docs/context.md**: Context snapshot for LLM onboarding (from friday mode=context) - 15K chars max, @-referenceable
- **audit-YYYYMMDD.md**: Audit reports (from vision/06/07-auditor agents)
- **docs/**: Organized documentation folder (managed by friday)
  - **docs/imports/spec_notion.md**: Notion import - specifications (from bifrost mode=import)
  - **docs/imports/todo_notion.md**: Notion import - tasks (from bifrost mode=import)
  - **docs/imports/.notion-import-meta.json**: Notion import metadata (from bifrost)
  - **docs/00-meta/index.md**: Documentation index (auto-generated)
  - **docs/00-meta/conventions.md**: Documentation conventions (auto-generated)
  - **docs/00-meta/audit-YYYY-MM-DD.md**: Documentation audit reports
  - **docs/reports/estimation-couts-YYYYMMDD.md**: Hosting cost estimation report (from 26-picsou)
  - **docs/api/**: Complete API documentation for mobile connectivity (from 49-happy)
  - **docs/apple-starter-kit/**: Compilable SwiftUI starter kit (from 27-steve)
  - **docs/android-starter-kit/**: Compilable Kotlin/Compose or Flutter starter kit (from 48-fluke)
  - **docs/reports/amiral-YYYYMMDD.md**: Generalizability audit report with scoring and amiral branch plan (from 41-amiral)
  - **docs/rewrite/**: Complete reverse documentation suite (from 16-strange): cahier des charges, doc technique, doc utilisateur, user stories, glossaire, architecture
  - **.claude/docs-metrics.json**: Documentation health metrics

## Separation of Responsibilities

**Critical distinction:**

### shuri mode=sync (Local Documentation)
- ✅ Updates spec.md, CLAUDE.md, README.md
- ✅ Extracts info from spec/todo
- ❌ Does NOT touch Linear/Notion

### 24-brigitte (External Tools + Communications)
- ✅ Syncs with Linear/Notion bidirectionally
- ✅ Transforms commits/changelog into friendly communications
- ✅ Resolves conflicts
- ❌ Does NOT touch local documentation files

### bifrost (Notion Bridge)
- ✅ **mode=import** : Reads Notion pages recursively → docs/imports/spec_notion.md + todo_notion.md
- ✅ **mode=export** : Markdown → Notion QA database with User Stories
- ✅ One-time import/export (not continuous sync)
- ❌ Does NOT touch spec.md, todo.md at root

**Use together:** `shuri sync` → `brigitte` for complete workflow
**Or:** `bifrost import` → `brigitte` for Notion→Linear migration

### Ecosystème Mobile ulk

Three agents cover the full mobile path:

- **Happy (49)** — API architect: audits web project, designs complete API, generates `docs/api/` (OpenAPI 3.1, auth, push APNs+FCM, offline sync). **Mandatory prerequisite** for Steve and Fluke.
- **Steve (27)** — Apple orchestrator: reads `docs/api/`, generates SwiftUI starter kit for iOS/macOS/watchOS/tvOS/visionOS, deploys via App Store Connect.
- **Fluke (48)** — Android orchestrator: reads `docs/api/`, generates Kotlin/Compose (or Flutter) starter kit for phone/tablet/TV/Wear OS/Auto, deploys via Google Play Store.

**Complete Workflow:**
```
"API mobile" → happy (49) → docs/api/
    ↓                ↓
steve (27)       fluke (48)
docs/apple-      docs/android-
starter-kit/     starter-kit/
    ↓                ↓
task-runner (04) → implement tasks
    ↓
robocop (11) → fix compilation errors
```

### 27-steve (Apple Orchestrator)

Steve reads `docs/api/` generated by Happy and builds on it:

- ✅ Reads docs/api/ (endpoints, schemas, auth, push APNs, offline sync)
- ✅ Generates SwiftUI starter kit (docs/apple-starter-kit/)
- ✅ Supports iOS, macOS, watchOS, tvOS, visionOS
- ✅ Deploys via App Store Connect (`asc` CLI)
- ✅ Creates parity matrix + implementation roadmap

### 48-fluke (Android Orchestrator)

Fluke reads `docs/api/` generated by Happy and builds on it:

- ✅ Reads docs/api/ (endpoints, schemas, auth, push FCM, offline sync)
- ✅ Generates Kotlin/Jetpack Compose or Flutter starter kit (docs/android-starter-kit/)
- ✅ Supports phone, tablet, Android TV, Wear OS, Android Auto
- ✅ Deploys via Google Play Store (`fastlane supply`)
- ✅ Creates parity matrix + implementation roadmap

## Model Distribution

- **opus** (13 agents): Complex orchestration and deep reasoning where it's truly indispensable
  - 11-robocop (deep debugging, multi-file investigation, root cause analysis)
  - 16-strange (reverse documentation, deep code analysis across entire codebase)
  - 17-agamotto (reverse design system: Figma + tokens + components, full reconstruction)
  - 18-blackemperor (unified orchestrator, 5 modes, parallel workflow coordination)
  - 25-bruce (main entry point, project state machine, multi-agent routing)
  - 27-steve (Apple orchestrator, multi-platform SwiftUI, App Store deployment)
  - 45-sargeras (omniscient audit, 10-axis exhaustive analysis with quantitative metrics)
  - 52-ed209 (dedicated security audit, 10 security axes, taint analysis, CWE/OWASP)
  - 46-rodin (Socratic interlocutor, deep intellectual sparring, anti-echo chamber)
  - 47-lovecraft (super-agent docs: vault orchestration, memory loop, harmonize)
  - 48-fluke (Android native orchestrator, Flutter/Kotlin, Google Play deployment)
  - 49-happy (API architect, exhaustive REST/GraphQL design, OpenAPI 3.1 generation)
  - 50-tony (engineer-in-chief, brief → stack + architecture + timing, from-scratch + audit modes)
  - See `_shared/model-policy.md` for full rationale and governance rules

- **sonnet** (all other agents): Structured tasks, audits, automation, checklists
  - All specialist agents (01-shuri, 05-vision, 09-friday, 21-bifrost, etc.)
  - All frontend agents (frontend/*)
  - All stack analyzers (analyze/*), deploy agents (deploy/*), test agents (test/*)
  - All VPS agents (vps/*)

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
- **Separation**: Local sync (shuri) and external sync (brigitte 24) are SEPARATE with clear boundaries
- **Context Snapshot**: friday mode=context creates docs/context.md - instant project understanding for any LLM (@-referenceable)
- **Orchestrator**: blackemperor (18) is the unified orchestrator with 4 modes (audit, legacy, release, ship)
- **Status Tracking**: task-runner (04) updates files in place, maintaining history
