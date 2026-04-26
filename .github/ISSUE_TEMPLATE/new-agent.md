---
name: New Agent
about: Propose a new ulk agent
title: 'feat(agents): NN-<name> — short description'
labels: agent, enhancement
assignees: ''
---

## Proposal

**Proposed name**: `<name>`
**Next available number**: 59 (check `framework/agents/CLAUDE.md` for reserved holes)
**Category**: `audit/` · `docs/` · `orchestrators/` · `session/` · `sync/` · `frontend/` · `mobile/` · `deploy/` · `test/` · `analyze/` · `routines/`

## What does this agent do?

<!-- 2-3 sentences describing the role and the problem it solves -->

## Invocation triggers

<!-- How does the user call it? -->
- `/ulk:<name>`
- Natural language: `"..."`

## Input / Output

**Input**: ...
**Output file**: `docs/<category>/<name>-YYYY-MM-DD.md`

## Phases (minimum 2 required)

1. **Phase 1 — Exploration**: ...
2. **Phase 2 — Generation**: ...

## Tools needed

<!-- Check framework/agents/_shared/base-rules.md for available tools -->
`Read, Glob, Grep, Bash, Write`

## Checklist (author)

- [ ] Frontmatter complete: `name`, `type`, `description`, `tools`, `model`, `phase`, `invocation`
- [ ] `extends: _shared/base-rules.md` present
- [ ] Number unique (not in holes: 02-03, 13-14, 19-20, 22-23, 28-30, 33, 37; not already used)
- [ ] Correct category folder (avoid `specials/` unless unclassifiable)
- [ ] At least 2 distinct phases
- [ ] Output documented (file path + format)
- [ ] `node framework/cheatheet/generate-registry.cjs` run and `registry.md` committed
- [ ] Model: `sonnet` (default) — `opus` only for multi-file orchestrators
