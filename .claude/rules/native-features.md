---
paths:
  - "framework/agents/04-task-runner.md"
  - "framework/agents/08-2b3.md"
  - "framework/agents/05-vision.md"
  - "framework/agents/18-blackemperor.md"
  - "framework/agents/25-bruce.md"
  - "agents/34-gandalf.md"
---

# Claude Code Native Features Integration

## `/batch` — Autonomous Multi-Task Execution
Executes multiple agents sequentially. Used by: task-runner, vision, bruce, blackemperor.
Rule: Always group commits — never create one PR per task/file.

## Auto Memory — Inter-Session Persistence
8 agents use persistent memory via `.claude/agents/` with `memory: local`:
- **gandalf** — Context %, alerts, zone, recommendations
- **bruce** — Project state, stack, last/next task, user preferences
- **godspeed** — Diagnostic cache (expires on new commit)
- **task-runner** — Velocity metrics, category adjustments, recurring blockers
- **2b3** — Recurring issues (lint, console.logs), simplification success rate
- **steve** — API decisions, target Apple platforms, signing setup, phases
- **fluke** — Web stack, API source, flutter vs kotlin, Android form factors, phases
- **tony** — User stack preferences, avoided tech, experience level, project history

Memory stored in `~/.claude/projects/<project>/memory/` with MEMORY.md index + topic files.

## `/schedule` — Scheduled Tasks
```bash
/schedule "Run vision" --cron "0 9 * * 1"            # Weekly audit
/schedule "Run 2b3 checkpoint" --cron "0 18 * * *"   # Daily checkpoint
/schedule "Run gandalf status" --trigger "context_threshold:30%"
```

## Code Review (Native) — 3 Complementary Levels
| Tool | Scope | Focus |
|------|-------|-------|
| Code Review natif | PR / diff | Bugs, regressions, security |
| vision (05) | Full codebase | Architecture, debt, tests |
| blackemperor review | Code vs spec | Completeness matrix |

## `/simplify` — Built-in Simplification
Spawns 3 parallel agents (reuse, quality, efficiency). Integrated in vision and 2b3.
