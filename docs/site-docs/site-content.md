---
title: "ulk — Site Content Strategy & Copy"
type: content-strategy
lang: en
date: 2026-05-23
author: Mathieu Drouet
status: draft
pages:
  - index (landing)
  - /install
  - /agents
  - /docs
  - /use-cases
  - /blog
  - /about
---

# ulk — Site Content & Copy

Complete copy and content strategy for ulk.regrets.app.

---

## 1. Landing Page (`/`)

### Hero

**H1:**
```
From first spark
to production.
```

**Lede:**
```
90 specialized agents for Claude Code.
Every phase covered — no lock-in, no runtime deps.
```

**Buttons:**
- Primary: `Install →` → /install
- Secondary: `GitHub` → github.com/izo/ulk

**Platform note:**
```
Claude Code 2.1+ · macOS · Linux · Windows
```

---

### Section: THE PROBLEM

**Label:** `THE PROBLEM`

**Headline:**
```
Claude Code is powerful. But generic.
```

**Body:**
On a real project, you repeat the same diagnostics, the same audit prompts, the same doc pipelines, the same pre-commit checks. Without structure, every session starts from scratch, consumes context, and depends on your memory — not the machine's.

**3 bullets:**
- Context wasted on recurring setup work
- Audit results vary session to session
- No shared vocabulary across the team

---

### Section: THE PIPELINE

**Label:** `THE PIPELINE`

**Subhead:**
```
Each agent covers one phase. Bruce auto-routes between them.
```

Pipeline phases (keep as-is, update agent count references):
- DEFINE → Tony, Stark, Mathieu
- PLAN → Shuri, Decomposer, Routine
- BUILD → Task Runner, Brique, Steve
- VERIFY → Visual, CI Guard, Verify
- REVIEW → Sargeras, Robocop, ED-209, Frodo
- SHIP → 2b3, Killbill, Bifrost

**Orchestrator strip:**
```
ORCHESTRATED BY  Bruce · Blackemperor · Godspeed  — auto-detect, route, remember
```

---

### Section: QUICK START

**Label:** `QUICK START`

**Subhead:**
```
Install once. Invoke anywhere in Claude Code.
```

**Install card title:** `INSTALL`
**Install card body:**
```
Grab the repo and run the installer. That's it.
No daemon. No config file. Agents land in ~/.claude/.
```

**Invoke card title:** `INVOKE`
**Invoke card body:**
```
Every agent is a slash command.
Bruce handles routing — you rarely need to know which agent does what.
```

**Note:**
```
All agents are plain Markdown — no runtime deps, MIT licensed.
Built for Claude Code 2.1+ (skills hot-reload, native binary, /loop, /branch).
```

---

### Section: USE CASES

**Label:** `USE CASES`

**Subhead:**
```
Common workflows, each a single slash command away.
```

4 use cases (updated from current):

| Label | Command | Description |
|---|---|---|
| START A PROJECT | `/ulk:bruce` | Auto-detects your stack, proposes an architecture, writes the spec, bootstraps the repo. |
| AUDIT A CODEBASE | `/ulk:sargeras audit` | 10-axis parallel audit — code quality, perf, a11y, SEO, security, visual. Honest scores. |
| DESIGN A SYSTEM | `/ulk:stark` | Brief or URL → complete design system: tokens, SKILL.md, 4 HTML previews, handoff to code. |
| SHIP SAFELY | `/ulk:2b3` | End-of-session checkpoint: verifies, simplifies, reviews, commits. Zero missed step. |

**CTA links:**
- `All use cases →` → /use-cases
- `Agent registry` → /agents
- `Docs` → /docs

---

### Section: BY THE NUMBERS (NEW — add this section)

**Label:** `BY THE NUMBERS`

```
90       specialized agents
6        pipeline phases (DEFINE → SHIP)
0        runtime dependencies
0        data leaves your machine
1        command to orchestrate everything (/ulk:bruce)
MIT      licensed
```

---

### Section: WHO IT'S FOR (NEW — add this section)

**Label:** `WHO IT'S FOR`

Three profiles:

**Solo developer**
You repeat the same prompts every session. ulk packages them into reproducible agents. One command replaces an hour of setup.

**Dev team**
Share a vocabulary. `/ulk:bruce`, `/ulk:sargeras`, `/ulk:2b3` mean the same thing to everyone on the team. No more "what prompt did you use for that audit?"

**Tech lead**
Run recurring audits on schedule. Monitor cloud costs with Killbill. Enforce context hygiene across sessions. Onboard new devs with a single `./install.sh`.

---

### Footer

**Tagline:**
```
ulk — build with agents, not against them.
```

**Links:**
- GitHub
- /install
- /agents
- /docs
- /credits

---

## 2. Install Page (`/install`)

### Header

**H1:** `install`

**Subhead:**
```
ulk is a collection of Markdown agents for Claude Code.
No runtime, no dependencies — just a folder of files copied into ~/.claude/.
```

**Badges:** MIT · v5.x · macOS · Linux · WSL

---

### Section: QUICK INSTALL

3 steps, copy-ready:

```bash
# 1. Clone
git clone https://github.com/izo/ulk
cd ulk

# 2. Install
./install.sh

# 3. Verify
# In Claude Code, type:
/ulk:godspeed
```

**Note after step 3:**
```
Godspeed runs a project diagnostic. If it responds with a structured report,
ulk is installed correctly.
```

---

### Section: WHAT GETS INSTALLED

```
~/.claude/
├── agents/          ← 90 agent definitions
├── skills/          ← bundled community skills
├── commands/        ← slash commands
└── settings.json    ← (only if you opt-in to hooks)
```

Nothing is installed globally. ulk lives in your Claude Code user config.
Uninstall at any time with `./uninstall.sh`.

---

### Section: OPTIONAL FLAGS

Group flags by category:

**Skills**
```bash
--with-figma-mcp            # Figma MCP server (design ↔ code)
--with-hue-skill             # Hue design language generator
--with-kami-skill            # Pro documents (One-Pager, Slides, Letter)
--with-caveman-output-skill  # -79% tokens on agent reports
--with-session-defaults      # Token economy env vars
--with-web-design-skill      # UI code review vs Vercel guidelines
```

**Hooks & modes**
```bash
--with-memory-loop           # Knowledge Vault across sessions
--with-accountability        # Audit trail: every mutation logged
--with-context-mode          # Context compression ($8-24/month saved)
--with-statusline            # Status bar: model · ctx% · P0 task · git hash
--with-auto-dream            # REM-style memory consolidation (daily)
```

**Agents**
```bash
--with-vps                   # VPS management agents
--with-teams                 # Agent Teams (experimental)
--with-managed-agents        # Cloud sessions (Anthropic beta)
```

**CLIs (require external install)**
```bash
--with-obscura               # Headless browser (Rust, JS scraping)
--with-mini-browser          # mb — stateful browser sessions
--with-curl-md               # URL → Markdown (default, recommended)
```

---

### Section: VERIFY INSTALLATION

```bash
/ulk:godspeed       # Project diagnostic
/ulk:bruce          # Orchestrate current project
/ulk:2b3            # End-of-session checkpoint
```

**Troubleshooting:**

| Issue | Fix |
|---|---|
| Agent not found | Run `./install.sh` again, restart Claude Code |
| Skill not loading | Check `~/.claude/skills/` — SKILL.md must be present |
| Permission denied | `chmod +x install.sh && ./install.sh` |
| Wrong project context | Run `/ulk:xavier` — checks account + project identity |

---

## 3. Agents Page (`/agents`)

### Header

**H1:** `agents`

**Subhead:**
```
90 specialized agents. One orchestrator.
Each agent is a plain Markdown file — invokable as a slash command.
```

---

### Filter UI copy

```
Filter by phase:   ALL  DEFINE  PLAN  BUILD  VERIFY  REVIEW  SHIP
Filter by type:    ALL  orchestrator  audit  docs  session  mobile  deploy
```

---

### Section: ORCHESTRATORS

**Description:**
```
Entry points that route to other agents.
Start here — Bruce handles everything else.
```

Key agents to highlight:
- **Bruce (25)** — Primary entry. Auto-detects project state, orchestrates all agents. Banner Masterpiece mode for critical signals.
- **Blackemperor (18)** — Multi-mode orchestrator for complex parallel workflows.
- **Godspeed (00)** — Fast diagnostic. Stack detection, state classification, next action. Read-only.

---

### Section: HOW TO INVOKE

```
/ulk:bruce              ← slash command (preferred)
"bruce"                 ← natural language alias
/ulk:agents:bruce       ← fully qualified path
```

---

### Section: AGENT ANATOMY

```markdown
---
name: agent-name
description: one-line description
phase: define | plan | build | verify | review | ship | orchestrator
model: opus | sonnet | haiku
effort: xhigh | high | low
tools: [Bash, Read, Write, Edit, Glob, Grep, Agent]
context_budget: 12000
---

# Agent Name

[Protocol content — what the agent does, step by step]
```

**Note:**
```
Agents are plain Markdown. No runtime, no compilation.
Claude reads the file before executing. That's all there is to it.
```

---

## 4. Docs Index Page (`/docs`) — NEW PAGE

### Header

**H1:** `docs`

**Subhead:**
```
Everything you need to use, extend, and understand ulk.
```

---

### Navigation cards (6)

1. **Getting Started** → /docs/getting-started
   ```
   Install, verify, first command. 5 minutes to a working setup.
   ```

2. **Agents** → /docs/agents
   ```
   90 agents, 7 categories, 6 phases. How to invoke, how to chain.
   ```

3. **Workflows** → /docs/workflows
   ```
   5 complete workflows: new project, audit, daily session, release, team onboarding.
   ```

4. **Token Economy** → /docs/token-economy
   ```
   The 5 context hygiene rules. /effort, /compact, /clear, RTK, caveman.
   ```

5. **Customization** → /docs/customization
   ```
   Create your own agent. Install flags. External skills. Agent Teams.
   ```

6. **Reference** → /docs/reference
   ```
   All commands. Env vars. File paths. Models. Glossary.
   ```

---

## 5. Use Cases Page (`/use-cases`) — NEW PAGE

### Header

**H1:** `use cases`

**Subhead:**
```
Real workflows. Real commands. No fluff.
```

---

### Use Case 1: New Project From Scratch

**Title:** Start a project in 3 commands

**Scenario:**
You have a brief. No repo. No spec. No backlog.

**Commands:**
```
/ulk:bruce go
```

**What happens:**
1. Godspeed detects stack from brief
2. Tony recommends architecture + timing
3. Shuri generates `docs/spec.md` + `docs/todo.md`
4. Task Runner takes the first card and starts coding

**Result:** Structured spec, prioritized backlog, first feature in progress — in one session.

---

### Use Case 2: Audit an Existing Codebase

**Title:** Honest audit in 20 minutes

**Scenario:**
You inherit a project. No tests. Unknown tech debt. Security status unclear.

**Commands:**
```
/ulk:sargeras audit
/ulk:ed209
/ulk:robocop
```

**What happens:**
1. Sargeras runs 10-axis audit (code quality, perf, a11y, SEO, security, tests, deps, DX, CI, docs)
2. ED-209 runs OWASP Top 10 security scan
3. Robocop generates fix list sorted by severity

**Result:** `docs/audits/sargeras-<date>.md` with scores, findings, and prioritized recommendations.

---

### Use Case 3: Daily Development Session

**Title:** Structured daily session

**Scenario:**
You open Claude Code. You want to work. You want to close clean.

**Start:**
```
/ulk:bruce next
```

**During:**
```
/ulk:task-runner    ← execute cards from todo.md
```

**End:**
```
/ulk:2b3            ← lint → simplify → review → commit
```

**Result:** Clean commit, updated docs, no context rot.

---

### Use Case 4: Release / Ship

**Title:** Ship with confidence

**Scenario:**
Feature complete. You want to verify before pushing.

**Commands:**
```
/ulk:verify         ← spec ↔ code conformance
/ulk:ed209          ← security check
/ulk:2b3            ← final checkpoint + commit
```

**Result:** Every requirement verified, security cleared, clean commit with trailer.

---

### Use Case 5: Onboard a Team

**Title:** Share ulk with your team

**Scenario:**
You want your team to use the same agents, same vocabulary, same workflows.

**Steps:**
1. Add ulk as a git submodule or share install command
2. Commit `CLAUDE.md` to your project repo
3. Each team member runs `./install.sh` once
4. Shared commands: `/ulk:bruce`, `/ulk:sargeras`, `/ulk:2b3`

**Result:** Shared vocabulary, reproducible audits, consistent session hygiene.

---

## 6. Blog Index Page (`/blog`)

### Header

**H1:** `blog`

**Subhead:**
```
How ulk works, why it was built, and what we've learned.
```

---

### Article listing copy

**Series: Understanding ulk**

1. **ulk: 90 specialized agents for Claude Code** *(5 min read)*
   The problem, the solution, who it's for, how to start.

2. **Understanding Claude Code in 10 minutes** *(7 min read)*
   CLI, tools, sub-agents, skills, MCP — the mental model you need before using ulk.

3. **The anatomy of the ulk framework** *(8 min read)*
   Monorepo structure, agent categories, phase grid, registry.

4. **The 10 essential ulk agents** *(12 min read)*
   Bruce, Godspeed, Tony, Shuri, Task Runner, 2b3, Sargeras, ED-209, Robocop, Killbill — in depth.

5. **3 concrete use cases with ulk** *(10 min read)*
   From-scratch, audit, daily session — with real command sequences.

6. **ulk: pros, cons, and when to use it** *(6 min read)*
   Honest assessment. What ulk solves well. What it doesn't.

---

## 7. About / Credits Page (`/credits`)

### Current page — suggested additions

**Project**
ulk is an open-source toolkit built by Mathieu Drouet. It is not affiliated with Anthropic.

**What it is**
A collection of Markdown agent definitions for Claude Code. MIT licensed. No telemetry. No data leaves your machine.

**Community skills**
ulk bundles and credits open-source skills from:
- Figma Inc. (Figma Terms)
- twostraws + community (Swift skills)
- kepano / Steph Ango, MIT (Obsidian skills)
- nicobailon, MIT (visual-explainer)
- vercel-labs, MIT (web-design-guidelines)
- rogertinch, MIT (ux-movement, laws-of-ux, lang-game)
- ksimback, MIT (tech-debt-audit)
- ehmo, MIT (platform-design-skills)
- Cocoon-AI, MIT (architecture-diagram)
- tw93, MIT (kami)
- dominikmartn, MIT (hue, nothing-design)

**Contact**
GitHub Issues: github.com/izo/ulk/issues

---

## 8. SEO Meta Descriptions

| Page | Title | Description |
|---|---|---|
| `/` | ulk — AI-assisted development toolkit | 90 specialized agents for Claude Code. Every phase covered — DEFINE to SHIP. No lock-in, no runtime deps. MIT licensed. |
| `/install` | install — ulk | Install ulk in 3 commands. 90 agents land in ~/.claude/. Optional flags for skills, hooks, managed agents. |
| `/agents` | agents — ulk | Browse 90 specialized Claude Code agents. Filter by phase (DEFINE→SHIP) or category. Every agent is plain Markdown. |
| `/docs` | docs — ulk | Complete documentation for ulk: getting started, agents, workflows, token economy, customization, reference. |
| `/use-cases` | use cases — ulk | Real ulk workflows: new project, codebase audit, daily session, release, team onboarding. Real commands, no fluff. |
| `/blog` | blog — ulk | How ulk works, why it was built, and what we've learned. 6-part series on Claude Code agents. |

---

## 9. Navigation Updates

### Current nav items:
- (home)
- install
- agents
- ia
- skills
- credits

### Suggested nav items:
- (home)
- **docs** ← new
- agents
- install
- **use-cases** ← new (or keep in docs)
- **blog** ← new
- credits

Or more minimal:
- (home)
- docs
- agents
- install
- credits

---

## 10. Error Page (404)

**H1:** `404`

**Body:**
```
Agent not found.

Try /ulk:godspeed — it's pretty good at diagnosing things.
```

**Links:**
- ← Back to home
- /agents — browse all agents
- /install — installation guide
