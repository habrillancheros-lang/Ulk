---
paths:
  - "agents/**/*.md"
  - "commands/**/*.md"
---

# Agent Authoring Rules

## Frontmatter Format

```yaml
---
name: agent-name
description: Brief description of what this agent does
tools: View, Read, Grep, Glob, Bash, Write, AskUserQuestionTool
model: opus
---
```

## Agent Conventions

- Use `AskUserQuestionTool` for interactive information gathering
- Pattern detection (Swift, Nuxt, Laravel, WordPress, SPIP, etc.) should drive agent behavior
- Announce phases clearly ("Phase 1: Exploration", "Phase 2: Questions", etc.)
- Never generate content without sufficient information gathering
- Use `model: opus` for orchestrators and complex analysis, `model: sonnet` for focused tasks

## Memory-Enabled Agents

5 agents use persistent memory (`.claude/agents/` with `memory: local`):

| Agent | Memory Key | Persists |
|-------|-----------|----------|
| **bruce** | `bruce_project_state` | Project state, stack, last/next task, user preferences |
| **godspeed** | `godspeed_cache` | Diagnostic cache (expires on new commit) |
| **gandalf** | `gandalf_last_check` | Context %, alerts, zone, recommendations |
| **task-runner** | `taskrunner_metrics` | Velocity metrics, category adjustments, recurring blockers |
| **2b3** | `checkpoint_patterns` | Recurring issues (lint, console.logs), simplification success rate |

## Shared Protocols

- `agents/_shared/base-rules.md` — Core conventions, formats, scoring
- `agents/_shared/update-protocol.md` — Incremental document updates (never full rewrites)
- `agents/_shared/context-protocol.md` — Inter-agent context passing (skip reconnaissance)
- `agents/_shared/agent-teams.md` — Parallel work coordination

## Monoboard Kanban Format

All todo.md files use Monoboard Kanban format:
- Frontmatter: `kanban-plugin: board`
- Columns: Backlog, Todo, In Progress, Blocked, Done
- Task IDs: `#PREFIX-NNN` (e.g., `#A001`, `#PERF-001`)
- Inline tags: effort, zone
