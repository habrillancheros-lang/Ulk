---
name: legacy-revival
description: |
  Blueprint workflow for modernizing a legacy codebase: reverse-document,
  audit, fix, optionally migrate stack, then regenerate spec and checkpoint.
  Invoke when taking over old code or resuming a stalled project.
type: blueprint
id: ULK-028
agents-used:
  - ulk:strange
  - ulk:blackemperor
  - ulk:vision
  - ulk:robocop
  - ulk:tony   # mode=audit — plan de migration (absorbe l'ex-ranma)
  - ulk:shuri
  - ulk:2b3
---

# Blueprint: Legacy Revival (ULK-028)

This blueprint guides a full legacy codebase modernization: Strange reverse-documents
everything from source, Blackemperor runs a dedicated legacy audit and applies automated
fixes, the Backend bundle (Vision + Robocop) handles code quality, Tony (mode=audit) produces a
migration plan if a stack change is needed, Shuri regenerates spec.md and todo.md to
reflect the current state, and 2b3 closes the session with a clean checkpoint.

## When to use

- No existing `docs/spec.md` or severely outdated documentation
- Codebase inherited without handover notes
- Mix of dead code, undocumented modules, or unclear entry points
- Dependency versions years behind (e.g. Node 14, Vue 2, PHP 7)
- High volume of linting errors, failing tests, or unresolved TODOs
- Planning a stack migration but unsure of the scope

> **Warning:** Back up your codebase (or ensure a clean git state) before running this
> blueprint. Blackemperor legacy mode and Robocop will modify files automatically.

## Step-by-step workflow

### 1. Reverse documentation — `/ulk:strange`

Scans the entire source tree and generates `docs/rewrite/` (6 documents: spec,
technical doc, user doc, user stories, glossary, architecture). Run this first so every
subsequent agent works from a written understanding of what the code actually does.

### 2. Legacy audit + automated fixes — `/ulk:blackemperor mode=legacy`

Runs: `shuri spec` → `vision audit` → `[vision simplify + sargeras (perf)]` (parallel) →
`robocop` → `shuri sync`. Produces a before/after metrics report and a modernization
roadmap in `docs/`.

### 3. Code quality pass — Bundle Backend (`/ulk:vision` + `/ulk:robocop`)

If Blackemperor did not fully resolve all issues, run Vision (8-dimension audit) then
Robocop (targeted error fixing) for a second pass. Useful for codebases with deep
technical debt that benefit from iterating.

### 4. Migration plan (optional) — `/ulk:tony` mode=audit

Only needed when a stack change is on the table (e.g. CRA → Vite, Vue 2 → Vue 3,
PHP monolith → API + SPA). Tony analyzes the source stack and produces a phased
migration plan with effort estimates.

### 5. Regenerate spec + todo — `/ulk:shuri`

Run `shuri mode=full` to produce a fresh `docs/spec.md` and `docs/todo.md` that
accurately reflect the modernized (or in-progress) state of the project.

### 6. Session checkpoint — `/ulk:2b3`

Verifies the diff, checks CLAUDE.md conformity, updates docs, and commits — leaving
the repo in a clean, documented state.

## Expected outcome

- `docs/rewrite/` — complete reverse documentation suite (6 files)
- `docs/spec.md` — regenerated from current code reality
- `docs/todo.md` — prioritized modernization backlog (P0–P3)
- `docs/` — audit and migration reports from Blackemperor and Tony
- Clean git commit with all changes tracked
