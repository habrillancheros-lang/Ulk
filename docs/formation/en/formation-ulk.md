---
title: "ULK Training — Full Half-Day Program"
type: training
public: developers, tech leads, product teams
duration: 4h
date: 2026-05-23
language: en
level: intermediate
prerequisites: Claude Code installed, Anthropic account
---

# ULK Training — Full Program (4h)

ULK is a toolkit of 90 specialized AI agents for Claude Code. This program takes you from installation to full autonomy in half a day.

---

## Module 0 — Before the Training (15 min)

### Technical Prerequisites

- **Claude Code** installed and working (`claude --version`)
- **Anthropic account** with Claude Code access (Pro or Team plan recommended)
- **macOS or Linux** (Windows WSL2 supported, not tested in training)
- **Git** configured (`git config --global user.name` is not empty)
- Base CLIs: `node` ≥ 18, `gh` (GitHub CLI), `brew` (macOS)

Quick verification:
```bash
claude --version
gh auth status
node --version
```

### Learning Objectives

By the end of this training, you will be able to:

1. Understand ULK's architecture (agents, registry, install, commands)
2. Use the 10 essential everyday agents
3. Conduct a complete audit on an existing project
4. Apply the 5 context hygiene rules to reduce your costs
5. Customize ULK with your own agents

### What We Will NOT Cover (scope)

- No advanced MCP configuration (Figma, Linear, Notion) — see dedicated documentation
- No cloud deployment (VPS, AWS, GCP) — see `deploy/` agents
- No Swift/iOS development — see `swift-*` skills
- No development of ulk itself — we consume the toolkit, not maintain it

---

## Module 1 — Understanding the Ecosystem (45 min)

**Objectives**: understand where ULK fits within Claude Code, understand the layered architecture, install and verify.

### 1.1 Claude Code in 5 Minutes

Claude Code is an Anthropic CLI that gives Claude direct access to your machine: file reading, Bash command execution, Git calls, web navigation. It operates through three mechanisms:

- **Native tools**: Read, Edit, Write, Bash, mcp__* — actions Claude can perform
- **Sub-agents**: Claude can spawn itself into a sub-session to isolate context (massive token savings)
- **Skills**: Markdown files in `~/.claude/skills/` that inject specialized instructions at the start of a `/name` command
- **MCP (Model Context Protocol)**: third-party servers (Figma, Linear, Notion, GitHub) that add additional tools

Claude Code automatically reads `CLAUDE.md` at the project root and `~/.claude/CLAUDE.md` globally. This is the injection point for persistent instructions.

### 1.2 The Problem ULK Solves

Without ULK, on every new project you repeat:
- The same status diagnostics (stack, tests, CI, debt)
- The same audit prompts (security, performance, accessibility)
- The same doc pipelines (spec → todo → README → CLAUDE.md)
- The same pre-commit or pre-release checks

These tasks consume context, depend on your memory, and their results vary session to session. ULK formalizes them into 90 reproducible agents.

### 1.3 ULK Architecture

```
You                 →  /ulk:bruce  (slash command)
                              ↓
                    ~/.claude/agents/ulk/bruce.md   (installed agent)
                              ↓
              framework/agents/orchestrators/25-bruce.md  (source)
                              ↓
          Bruce invokes sub-agents: godspeed, tony, shuri, sargeras...
                              ↓
                    ~/.claude/           (persistent state)
                    ├── agents/          (installed agents)
                    ├── skills/          (installed skills)
                    ├── settings.json    (global config)
                    └── agent-memory-local/  (per-agent persistent memory)
```

Agents themselves are dependency-free Markdown files. `install.sh` (Go CLI wrapper) copies them to `~/.claude/agents/ulk/`. Nothing is modified in your project.

**Registry**: `framework/agents/registry.json` — source of truth for all agents (number, name, category, model, phase, invocation).

### 1.4 The 4 System Layers

**Layer 1 — The orchestrator**: Bruce (`/ulk:bruce`) — the only entry point you need to memorize. It understands 9 natural commands: `go`, `status`, `next`, `fix`, `audit`, `audit all`, `review`, `ship`, `sync`.

**Layer 2 — Diagnostics**: Godspeed (00) — project scan in 30 seconds (stack, status, key files, available CLIs). 30-minute cache.

**Layer 3 — Working agents**: documentation (Shuri, Strange, Friday), execution (Task Runner, Robocop), quality (Sargeras, ED-209, Perf Auditor, A11y Auditor).

**Layer 4 — Specialists**: frontend (8 agents), mobile (Isaac, Andreide, Happy), deployment (5), tests (2), VPS (16+), integrations (Bifrost, Brigitte for Notion/Linear).

### 1.5 Installation

```bash
git clone https://github.com/izo/ulk
cd ulk
./install.sh
```

The installer:
1. Compiles the Go CLI (`framework/cli/`)
2. Copies agents to `~/.claude/agents/ulk/`
3. Installs bundled skills (Figma, Swift, Obsidian, architecture-diagram, symbols, context-audit)
4. Generates `/ulk:*` commands available in Claude Code

Verify installation:
```bash
./framework/tools/check-tools.sh
```

Update:
```bash
git pull && ./install.sh
```

### Exercise 1.1 — First Diagnostic (10 min)

In Claude Code, open an existing project (your own or a test repo) and type:

```
/ulk:godspeed
```

Observe the report: detected stack, state (greenfield / in progress / abandoned / prod), key files present/absent, recommended next actions.

Analysis questions:
- Did Godspeed detect the correct stack?
- Which files are missing according to the report?
- What is the recommended next action?

---

## Module 2 — The Essential Agents (60 min)

**Objectives**: master the 6 everyday workflow agents, chain a complete workflow on a new project.

### 2.1 Bruce (25) — The Orchestrator

Bruce is the agent to call when you don't know which agent to call. It's the only one you need to memorize to get started.

**What it does**:
1. Detects project state (existing spec? todo? tests? CI?)
2. Calls Godspeed for the technical diagnostic
3. Routes to the appropriate agents based on state
4. Passes a `PROJECT CONTEXT:` block to sub-agents (savings: 3,000 to 10,000 tokens per call)

**Invocations**:
```
/ulk:bruce
/ulk:bruce go        ← most logical action given current state
/ulk:bruce status    ← full diagnostic
/ulk:bruce next      ← take and execute the next task
/ulk:bruce fix       ← find and fix errors
/ulk:bruce audit     ← quality audit
/ulk:bruce audit all ← 4 parallel audits (code, perf, a11y, SEO)
/ulk:bruce ship      ← pre-release checks
```

**When to use it**: always. It's the default entry point.

**Persistent memory**: Bruce remembers the project, stack, and preferences between sessions.

### 2.2 Godspeed (00) — Diagnostics

Diagnostic sub-agent. Haiku model (cheapest), result in 30 seconds.

**What it detects**:
- Stack (languages, frameworks, package manager)
- State (greenfield, in progress, abandoned, prod)
- Presence of tests, CI, documentation
- Key files (`spec.md`, `todo.md`, `CLAUDE.md`, `package.json`, `.env.example`)
- Available CLIs (`gh`, `vercel`, `node`, `ollama`)

**Sample output**: structured Markdown report with scores and recommendations.

```
/ulk:godspeed
```

**When to use it**: before any architecture or refactoring decision. At the start of a session on an existing project.

Phase 1.5 (automatic via Bruce): Godspeed automatically surfaces vault memory from previous sessions.

### 2.3 Tony (50) — Engineer-in-Chief

Tony analyzes a brief or intent and proposes stack, architecture, and timing. Opus model.

**Two modes**:
- `from-scratch`: new project — short questionnaire, full stack recommendation
- `existing stack audit`: recommend evolutions on a running project

**What it produces**:
- Recommended stack (with justification)
- Architecture (monorepo, micro-services, modular monolith)
- Timing (phase estimates)
- Automatic handoff to Shuri for documentation

**Invocations**:
```
/ulk:tony
"tony"
"architect"
"recommend stack"
```

**Example output**:
```
Stack  : Astro 5 SSG + TypeScript strict + Tailwind v4
Archi  : Turborepo monorepo (site + api + shared)
Timing : 4 phases × 0.5 day = 2 solo dev days
Handoff: Shuri generates spec + todo
```

### 2.4 Shuri (01) — Doc Pipeline

Unified documentation pipeline. Generates and synchronizes all project documentation.

**Available modes**:
- `analyze` — analyze project for reverse doc
- `spec` — generate/update `docs/spec.md` (or `docs/backlog/` in Faru mode)
- `todo` — generate/update `docs/todo.md` (Obsidian Kanban)
- `sync` — propagate spec/todo into `CLAUDE.md` and `README.md`
- `full` — complete pipeline (analyze + spec + todo + sync)

**Kanban format** (`docs/todo.md`):
```markdown
---
kanban-plugin: board
---

## Backlog
- [ ] Task to plan

## Todo
- [ ] Next task

## In Progress
- [ ] Current task

## Done
- [x] Completed task
```

**Invocations**:
```
/ulk:shuri
/ulk:shuri mode=spec
/ulk:shuri mode=full
```

### 2.5 Task Runner (04) — Task Execution

Takes tasks from `docs/todo.md` and executes them one by one. Tracks velocity and refines estimates.

**What it does**:
1. Reads the first `Todo` task in `docs/todo.md`
2. Executes it (code, tests, config)
3. Moves it to `In Progress` then `Done`
4. Proposes the next task

**Invocations**:
```
/ulk:task-runner
/ulk:bruce next    ← shortcut via Bruce
```

**Pre-done gate** (since 2026-05-19): before marking `Done`, Task Runner checks spec ↔ code conformance via Verify (65). Blocking on CRITICAL, overridable with a justification.

### 2.6 2b3 (08) — End-of-Session Checkpoint

The ritual end-of-session agent. Executes 6 fixed steps in order.

**2b3 pipeline**:
1. `typecheck` → type checking (TypeScript, Swift)
2. `lint` → lint and formatting
3. `tests` → run tests
4. `secrets` → scan for exposed secrets
5. `todo` → update `docs/todo.md` (tasks → Done)
6. `commit` → propose a commit message (can delegate to local `ollama` — 0 Claude tokens)

**What it does NOT do**: it does not commit without your validation. It proposes, you confirm.

**Memory integration**: 2b3 automatically captures `MEMORY.md` to `docs/_memory/` (phase 5.7) if the memory loop is enabled.

**Invocations**:
```
/ulk:2b3
"checkpoint"
"end of session"
```

**Golden rule**: always run 2b3 before `/clear`.

### Exercise 2.1 — New Project Workflow (25 min)

Open an empty directory in Claude Code and run the complete workflow:

```bash
mkdir my-project && cd my-project && git init
```

Then in Claude Code:

```
/ulk:bruce go
```

Observe:
1. Bruce → Godspeed (diagnostic: empty repo)
2. Bruce → Tony (stack questionnaire — answer honestly)
3. Tony → Shuri (spec + todo generation)
4. Shuri produces `docs/spec.md` + `docs/todo.md`

Then:
```
/ulk:bruce next
```

Observe Task Runner pick up the first task.

At the end of the exercise:
```
/ulk:2b3
```

Observe the checkpoint pipeline.

**Exercise checkpoint**: at the end, you should have `docs/spec.md`, `docs/todo.md`, and a clean commit in `git log`.

---

## Module 3 — Audit Agents (45 min)

**Objectives**: conduct a complete audit on an existing project, identify critical violations, plan corrections.

### 3.1 Sargeras (45) — Omniscient 10-Axis Audit

The most comprehensive audit agent in the toolkit. Opus model. Produces an exhaustive report with 0-100 scores per axis.

**The 10 axes**:
1. Security (exposed secrets, vulnerable dependencies)
2. Performance (bundle, requests, response times)
3. Architecture (coupling, cohesion, conventions)
4. Tests (coverage, quality, test types)
5. Documentation (up to date, complete, navigable)
6. Code quality (duplication, cyclomatic complexity)
7. CI/CD (pipelines, deployment, environments)
8. Accessibility (WCAG 2.1/2.2, ARIA, contrast)
9. Cloud costs (delegated to Killbill 56)
10. Security compliance (delegated to ED-209 52)

**Sample output**:
```
Security      : 92/100 — 2 minor dependencies to patch
Performance   : 78/100 — bundle 340KB (target < 200KB)
Architecture  : 85/100 — strong coupling between auth and user modules
Tests         : 62/100 — 54% coverage (target 80%)
```

**Invocations**:
```
/ulk:sargeras
"omniscient audit"
"status check"
```

**Output**: Markdown report in `docs/audits/sargeras-YYYY-MM-DD.md`.

**Recommended frequency**: monthly on production projects, before each major release, in a weekly cloud routine on Monday.

### 3.2 ED-209 (52) — OWASP Security Audit

Dedicated security audit. More focused and stricter than Sargeras's security axis. Opus model.

**What it audits**:
- Exposed secrets (tokens, API keys in code)
- Dependencies with known CVEs
- Attack surface (unprotected endpoints)
- HTTP headers (HSTS, CSP, X-Frame-Options)
- CORS (wildcards, allowed origins)
- Auth and session management
- Injections (SQL, XSS, CSRF)

**Invocations**:
```
/ulk:ed209
"security audit"
"owasp"
```

**Output**: OWASP report in `docs/audits/ed209-YYYY-MM-DD.md`.

**Recommended frequency**: monthly, or before any production deployment of an auth/payment feature.

### 3.3 Robocop (11) — Error Fixer

Detective and error corrector. Invoked when something is broken.

**What it covers**:
- Runtime errors (stack traces, exceptions)
- Compilation errors (TypeScript, Swift, Go)
- Test failures (red → green)
- Lint violations
- CI errors (can read directly via `gh run view`)

**Robocop workflow**:
1. Read console or CI log
2. Identify root cause
3. Propose and apply fix
4. Rerun tests to validate

**Invocations**:
```
/ulk:robocop
"robocop"
"fix"
```

**Cloud routine**: trigger `check_suite.completed (failed)` — Robocop automatically attempts a fix on red CI.

### 3.4 Xavier (57) — Context Verifier

Verifies that you are on the right project, the right accounts, the right machine. Reads and writes `.claude/xavier.md`.

**What it checks**:
- Current repo vs expected repo
- GitHub account (correct profile?)
- Vercel / npm account (personal or professional?)
- Meta Graph token, API keys (correct scope?)
- Last session (what happened?)

**Opt-in hook** (`--with-xavier-hook`): at session start, Xavier automatically displays a context card + mini-diff without consuming Claude tokens.

**Invocations**:
```
/ulk:xavier
"xavier"
"context check"
```

**When to use it**: start of session on a multi-account project, before any production deployment.

### 3.5 Audit Orchestration: Blackemperor (18)

When you want to run multiple audits in parallel and get a consolidated report:

```
/ulk:blackemperor
```

`audit` mode: aggregates Sargeras + ED-209 + Killbill + Context Audit into a single prioritized report.

### Exercise 3.1 — Auditing an Existing Project (20 min)

Open an existing project (your own or a known open-source repo) in Claude Code.

Step 1 — Mapping:
```
/ulk:bruce status
```

Step 2 — Full audit:
```
/ulk:sargeras
```

Wait for the report to complete (Sargeras is the slowest agent — Opus, 10 axes).

Step 3 — Security audit:
```
/ulk:ed209
```

Step 4 — Analyze results:
- Which axes are below 70/100?
- Are there CRITICAL violations?
- What is the fix priority?

Step 5 — Push to todo:
```
/ulk:shuri mode=todo
```

Shuri takes the audit recommendations and adds them to `docs/todo.md` with prioritization.

---

## Module 4 — Token Economy (30 min)

**Objectives**: understand the cost of Claude Code sessions, apply the 5 hygiene rules, measure and reduce consumption.

### 4.1 The Real Cost of Sessions

Claude Code charges by usage: input tokens (reading files, instructions) + output tokens (Claude responses). On an active project, without optimization, costs can reach several hundred dollars per month.

Baseline measured on the ULK project itself: **~$353/month** (April 2026) before optimization.

**Where tokens go**:
- Repeated reading of the same files (CLAUDE.md, spec.md, source files)
- Verbose bash command outputs (`git log`, `gh pr list`, `npm test`)
- Context drift (generic responses = Claude reads more to compensate)
- MCP tool descriptions (loaded at every session)

### 4.2 The 5 Context Hygiene Rules

These 5 rules are the mandatory foundation. Without them, no compression tool can compensate.

**Rule 1 — `/rewind` instead of correcting**

When Claude goes in the wrong direction, go back with `/rewind` rather than trying to correct it with another message. The bad attempt stays in context and pollutes everything that follows.

Savings: avoids 1,000 to 5,000 tokens of corrective attempts.

**Rule 2 — `/clear` when switching tasks**

New task = new session. The context of a frontend debug has no place in an auth feature implementation session.

Checklist before `/clear`:
- Changes committed (`git status` clean)
- `docs/todo.md` updated
- Next steps documented (or memory captured via 2b3)

**Rule 3 — Sub-agents for heavy explorations**

To understand a module, don't explore in the main session:
```
"Launch a sub-agent that summarizes how the auth module works"
```
The sub-agent starts with a clean context, returns only the summary. Main context intact.

**Rule 4 — Proactive `/compact` at 50-60%**

The automatic compact triggers at 80%, but at 80% Claude is often already drifting. Force `/compact` at 50-60% with a clear instruction:

```
/compact Preserve: arch decision (option B), current files
(src/auth.ts), current bug (#A042). Forget abandoned paths.
```

**Rule 5 — Session lock (freeze tools and model)**

Never add, remove an MCP, or change model mid-session. Each change invalidates the cache prefix (cache miss = 10× more expensive than a hit).

Recommended variables in `~/.claude/settings.json`:
```json
{
  "env": {
    "CLAUDE_CODE_DISABLE_1M_CONTEXT": "1",
    "CLAUDE_AUTOCOMPACT_PCT_OVERRIDE": "80"
  }
}
```

Activation: `./install.sh --with-session-defaults`

### 4.3 Compression Tools

**RTK — Command output compression (base, always active)**

RTK is a CLI proxy that compresses verbose command output.

```bash
rtk proxy git log --stat -20    # -60 to -90% tokens
rtk proxy gh pr list --json
rtk proxy npm test
rtk gain                        # cumulative statistics
rtk gain --history              # history by command
```

RTK is active by default — the `rtk-compress.sh` hook automatically suggests `rtk proxy` for commands exceeding the threshold.

**Context Mode — Storing verbose outputs (opt-in)**

Intercepts outputs > 8 KB and stores them in SQLite. Context receives a compact pointer.

```bash
./install.sh --with-context-mode

# In session:
/context-mode stats              # tokens saved
/context-mode query <id>         # retrieve a stored result
/context-mode purge --older-than 7d
```

Measured savings: **−$8 to −$24/month**.

**/caveman — Telegraphic output mode (opt-in)**

Forces terse mode on all Claude reports.

```bash
./install.sh --with-caveman-output-skill

# In session:
/caveman          # enable
/caveman off      # disable
```

Measured savings: **−79% tokens** on phase reports.

**Gandalf (34) — Context guardian**

Monitors the 5 hygiene rules and alerts above 40% context.

```
/ulk:gandalf           # full health check
gandalf status         # quick assessment (green/orange/red zone)
gandalf save           # guide to persist state before /clear
```

### 4.4 Recommended Optimal Stack

```bash
# Installation
./install.sh --with-context-mode --with-caveman-output-skill

# Prerequisites for /symbols (TypeScript LSP navigation)
npm install -g typescript-language-server typescript

# At session start
/ulk:xavier           # verify working context
/caveman              # enable terse mode
/ulk:godspeed         # retrieve project state

# Monitor consumption
gandalf status        # check context zone

# At 50-60% context
/compact Preserve: <key decisions>. Forget: <abandoned paths>.
```

Estimated combined savings: **−$40 to −$80/month** on the ULK baseline.

### Exercise 4.1 — Measure and Reduce (10 min)

1. Open a Claude Code session with an active project
2. Run `gandalf status` to see the current zone
3. Run `rtk gain` to see cumulative RTK savings
4. Run `/context-mode stats` if Context Mode is enabled
5. Identify the main cost driver in this session
6. Apply the appropriate hygiene rule (compact, clear, sub-agent)

---

## Module 5 — Customization (30 min)

**Objectives**: understand agent structure, create your first custom agent, enable advanced options.

### 5.1 Anatomy of a ULK Agent

Each agent is a Markdown file in `framework/agents/<category>/NN-name.md`. The YAML frontmatter defines behavior.

**Minimal frontmatter**:
```yaml
---
name: my-agent
number: 99
type: custom
phase: build
model: sonnet
description: "Short description of what the agent does"
tools:
  - Read
  - Edit
  - Bash
invocation:
  slash: /ulk:my-agent
  natural: ["my agent", "run my agent"]
---
```

**Full frontmatter (with advanced options)**:
```yaml
---
name: my-agent
number: 99
type: custom
phase: build
model: sonnet
effort: high
description: "Short description"
tools:
  - Read
  - Edit
  - Bash
  - mcp__github__*
invocation:
  slash: /ulk:my-agent
  natural: ["my agent", "run my agent"]
memory: local
context_budget: 8000
loads_files: docs/spec.md, docs/todo.md
caveman: false
---
```

**Important fields**:
- `model`: `sonnet` (default), `opus` (heavy audits/orchestrators), `haiku` (lightweight scanners)
- `effort`: `low`, `medium`, `high` (default), `xhigh`, `max` — adjusts reasoning per prompt
- `phase`: `define`, `plan`, `build`, `verify`, `review`, `ship`, `orchestrator`
- `memory: local`: persistent memory between sessions in `~/.claude/agent-memory-local/<agent>/`
- `context_budget`: declare expected token budget (Context Manifest ULK-CM1)

### 5.2 Agent Creation Rules

Full reference: `.claude/rules/agents-authoring.md`

**Numbering conventions**: the next available number is **68** (67 = minitel, the latest). Numbers are global and preserved — a retired agent does not free its number.

**Available categories**:
- `orchestrators/` — orchestrators (model: opus)
- `docs/` — doc pipeline
- `audit/` — audits (model: opus for comprehensive ones)
- `session/` — session tools
- `mobile/` — iOS/Android
- `frontend/` — frontend agents
- `deploy/` — deployment
- `test/` — tests
- `sync/` — Notion/Linear integrations
- `routines/` — cloud routines
- `analyze/` — stack analyzers

**Regenerate registry after creation**:
```bash
node framework/cheatheet/generate-registry.cjs
node framework/cheatheet/generate-commands.cjs
./install.sh    # reinstall to make the new agent available
```

### 5.3 Advanced Installation Options

**Memory Loop** — persistent memory between sessions:
```bash
./install.sh --with-memory-loop
```
Adds the `lovecraft memory capture` hook to each end of session via 2b3.

**Accountability** — modification audit trail:
```bash
./install.sh --with-accountability
```
Logs all mutations (Edit/Write/Bash) to `.ulk-reports/accountability.jsonl`. Report: `./framework/tools/accountability-report.sh`.

**Xavier Hook** — automatic context card at startup:
```bash
./install.sh --with-xavier-hook
```
Xavier displays a context card + mini-diff at each `SessionStart` without consuming Claude tokens.

**Auto Dream** — REM-style memory consolidation:
```bash
./install.sh --with-auto-dream
```
Memory vault cleanup cycle (merge duplicates, normalize timestamps, archive obsolete entries) — triggered automatically every 24 hours after 5 sessions.

### 5.4 External Skills

ULK integrates community skills via `framework/skills-sources.json`.

List available sources:
```bash
ulk skills list
```

Update/install:
```bash
ulk skills update
ulk skills update --dry-run    # simulate
```

**Notable skills**:
- `ux-writing` — UX writing / microcopy (dependency of minitel agent 67)
- `ios-design-guidelines` — Apple HIG iOS reference
- `macos-design-guidelines` — Apple HIG macOS reference
- `android-design-guidelines` — Material Design 3 reference

### Exercise 5.1 — Create a Simple Agent (15 min)

Create a code review agent that checks that functions have a reasonable cyclomatic complexity.

```bash
# Create the agent file
touch framework/agents/audit/68-complexity-checker.md
```

Minimal content to write in the file:

```markdown
---
name: complexity-checker
number: 68
type: audit
phase: review
model: sonnet
description: "Checks cyclomatic complexity of functions and reports exceedances"
tools:
  - Read
  - Bash
invocation:
  slash: /ulk:complexity-checker
  natural: ["complexity", "complexity check"]
---

# Complexity Checker

## Role

Audits cyclomatic complexity of functions in the codebase.
Reports functions exceeding a configurable threshold (default: 10).

## Protocol

1. Identify relevant source files (TypeScript, JavaScript, Python)
2. For each file > 100 lines, analyze function complexity
3. List functions whose complexity exceeds 10
4. Propose targeted refactorings for the 3 worst offenders

## Output

Table `file:line:function:complexity` + prioritized recommendations.
```

Regenerate the registry:
```bash
node framework/cheatheet/generate-registry.cjs
```

---

## Module 6 — Practical Workshops (45 min)

Three parallel workshops based on each participant's context. Choose the workshop most relevant to your situation.

### Workshop A — From-scratch (zero to deployed)

**Duration**: 45 min · **Audience**: new project to start

**Situation**: you have an idea (or a vague brief). Objective: spec + code + commit in one session.

**Step 1 — Brief to Bruce**:
```
/ulk:bruce I want to build [YOUR IDEA]. Brief, architecture, code, audit.
```

Let Bruce orchestrate: Godspeed → Tony → Shuri.

**Step 2 — Validate the spec**:

Read `docs/spec.md` generated by Shuri. Adjust if necessary (natural language: *"the Requirements section is too vague, develop the usage scenarios"*).

**Step 3 — Start development**:
```
/ulk:bruce next
```

Repeat 2-3 times to progress through the todo.

**Step 4 — Checkpoint**:
```
/ulk:2b3
```

**Step 5 — Quick audit** (optional if time allows):
```
/ulk:sargeras
```

**Expected deliverable**: git repo with spec, todo, at least one implemented feature, a clean commit.

---

### Workshop B — Auditing an Existing Project

**Duration**: 45 min · **Audience**: project in progress or legacy to audit

**Situation**: an existing project. Objective: complete status review + correction plan.

**Step 1 — Mapping**:
```
/ulk:bruce status
```

**Step 2 — Reverse doc** (if documentation is missing):
```
/ulk:strange
```
Strange reconstructs `docs/spec.md` from the code.

**Step 3 — 10-axis audit**:
```
/ulk:sargeras
```

**Step 4 — Security audit**:
```
/ulk:ed209
```

**Step 5 — Cloud cost audit**:
```
/ulk:killbill
```
Dry-run mode by default. Identifies resources to cut.

**Step 6 — Synthesis and plan**:
```
/ulk:shuri mode=todo
```
Shuri pushes audit recommendations into `docs/todo.md` with prioritization.

**Expected deliverable**: Sargeras report + ED-209 report in `docs/audits/`, `docs/todo.md` with 10-20 prioritized items.

---

### Workshop C — Optimized Daily Workflow

**Duration**: 45 min · **Audience**: daily users seeking to optimize their workflow

**Situation**: ongoing project, daily work. Objective: maximize productivity and reduce costs.

**Morning routine** (5 min):

```
/ulk:xavier              ← verify working context
/ulk:lovecraft memory surface  ← retrieve decisions from previous sessions
/ulk:godspeed            ← repo state (last commit, tests, CI)
/caveman                 ← enable terse mode for the session
```

**Development** (30 min):

Rule: one task per session.

```
/ulk:bruce next          ← take the next todo task
```

If complex exploration is needed:
```
"Launch a sub-agent that analyzes how [MODULE] works"
```

If error:
```
/ulk:robocop
```

If context > 50%:
```
/compact Preserve: [key decisions]. Forget: [abandoned paths].
```

**End of session** (5 min):

```
/ulk:2b3                 ← checkpoint: lint, tests, commit, memory
/clear                   ← clean new session
```

**Enabling cloud routines** (optional):

```
/ulk:routine
```

Agent Routine (53) proposes a bundle of autonomous sessions:
- 2b3 daily 6pm — auto end-of-day checkpoint
- Godspeed weekly — weekly status
- Robocop on `check_suite.completed (failed)` — auto-fix red CI
- Sargeras weekly Monday — weekly audit

**Expected deliverable**: 1-3 tasks `Done` in `docs/todo.md`, clean commits, session < 30 min (50% rule).

---

## Resources

### Cheatsheet — Essential Commands

```
ORCHESTRATION
/ulk:bruce             ← universal entry point
/ulk:bruce go          ← most logical action
/ulk:bruce next        ← next task
/ulk:bruce status      ← full diagnostic
/ulk:bruce audit all   ← 4 parallel audits

DIAGNOSTICS
/ulk:godspeed          ← 30-second project scan
/ulk:xavier            ← work context verification
gandalf status         ← context zone (green/orange/red)

DOCUMENTATION
/ulk:shuri             ← full doc pipeline
/ulk:shuri mode=spec   ← spec only
/ulk:shuri mode=todo   ← todo only
/ulk:strange           ← reverse doc from code

SESSION
/ulk:2b3               ← end-of-session checkpoint
/ulk:robocop           ← error fixing
/caveman               ← terse mode (−79% report tokens)
/caveman off           ← disable

AUDIT
/ulk:sargeras          ← 10-axis audit
/ulk:ed209             ← OWASP security audit
/ulk:killbill          ← cloud cost audit
/context-audit         ← context health (score 0-100)

MEMORY
/ulk:lovecraft memory capture    ← capture to vault
/ulk:lovecraft memory surface    ← display summary
/ulk:lovecraft memory distribute ← sync to CLAUDE.md

TOKEN ECONOMY
rtk gain               ← RTK savings statistics
rtk proxy <cmd>        ← command output compression
/context-mode stats    ← Context Mode savings
/compact <instruction> ← compact with preservation
/rewind                ← go back (don't correct)
/clear                 ← new session

INSTALLATION
./install.sh                              ← base
./install.sh --with-context-mode          ← + SQLite output storage
./install.sh --with-caveman-output-skill  ← + terse mode
./install.sh --with-memory-loop           ← + persistent memory
./install.sh --with-accountability        ← + audit trail
./install.sh --with-xavier-hook           ← + auto context card
./install.sh --with-auto-dream            ← + REM memory consolidation
./install.sh --dry-run                    ← simulate without modifying

MAINTENANCE
git pull && ./install.sh                  ← update
ulk skills list                           ← list external skills
ulk skills update                         ← update external skills
ulk clean --dry-run                       ← list orphans
ulk clean                                 ← remove orphans
node framework/cheatheet/generate-registry.cjs  ← regenerate registry
```

### Agents by Situation

| Situation | Agent | Invocation |
|-----------|-------|------------|
| I don't know where to start | Bruce | `/ulk:bruce go` |
| New from-scratch project | Bruce → Tony → Shuri | `/ulk:bruce go` |
| Vague brief → stack + architecture | Tony | `/ulk:tony` |
| Doc to create / synchronize | Shuri | `/ulk:shuri mode=full` |
| Doc to reconstruct from code | Strange | `/ulk:strange` |
| Memory between sessions | Lovecraft | `/ulk:lovecraft memory` |
| Full 10-axis audit | Sargeras | `/ulk:sargeras` |
| OWASP security audit | ED-209 | `/ulk:ed209` |
| Cloud cost audit | Killbill | `/ulk:killbill` |
| Broken build / red test | Robocop | `/ulk:robocop` |
| End of session / commit | 2b3 | `/ulk:2b3` |
| Context verification | Xavier | `/ulk:xavier` |
| Session context monitoring | Gandalf | `gandalf status` |
| Context/token audit | Context Audit | `/context-audit` |
| 4 parallel audits | Blackemperor | `/ulk:blackemperor` |
| Design system from brief/URL | Stark | `/ulk:stark` |
| Autonomous cloud routines | Routine | `/ulk:routine` |

### Links

- Documentation site: https://ulk.regrets.app
- Repository: https://github.com/izo/ulk
- Agent registry: `framework/agents/registry.json`
- Full guide: `docs/guides/guide.md`
- Token optimization: `docs/guides/token-optimization.md`
- Agent authoring rules: `.claude/rules/agents-authoring.md`
- Context hygiene: `framework/agents/_shared/context-hygiene-protocol.md`

### Next Steps After Training

**Week 1**: adopt the daily workflow (Xavier + Godspeed + Bruce next + 2b3 + /clear). One task per session.

**Week 2**: run Sargeras on your main project. Address critical violations.

**Week 3**: enable Context Mode and caveman. Measure savings with `rtk gain` and `/context-mode stats`.

**Month 1**: create your first custom agent for a repetitive task in your domain.

**Month 2**: configure cloud routines (2b3 daily, Sargeras weekly, Robocop on red CI).
