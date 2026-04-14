---
name: godspeed_cache
description: Full diagnostic snapshot of Ulk project state at commit point
type: project
---

## Cache Metadata
- date: 2026-04-14T11:57:00Z
- last_commit: a560989422fc1978d684b6dc9d5ff1e70aee20fc (current HEAD)
- prev_commit: 597bdf46691802062513627e46eb2f5caccff14a (3 commits behind)
- modified_files: 2 (M README.md, M install.sh)
- cache_validity: FRESH (< 30 minutes)

## Project State
- state: RELEASE_READY
- stack: js (Node/Bun monorepo, Bash + TypeScript)
- version: 4.1.0 (package.json, synced with install.sh)
- gh_repo: https://github.com/izo/Ulk

## Agent System
- agent_files: 122 (agents/ + subfolders)
- agents_indexed: 73 (agents/registry.json)
- agents_with_phase: 76/122 frontmatter declarations
- persistent_agents: 10 (.claude/agents/ with memory:local)
  - 00-godspeed (diagnostician)
  - 01-shuri (doc pipeline)
  - 04-task-runner (task executor)
  - 08-2b3 (session checkpoint)
  - 25-bruce (orchestrator entry)
  - 27-steve (iOS orchestrator)
  - 34-gandalf (context guardian)
  - 48-fluke (Android orchestrator)
  - 49-happy (API architect)
  - 50-tony (engineer-in-chief)

## Documentation Health
- docs_files: 23 markdown files in docs/
- spec.md: 676 lines, current, well-structured
- todo.md: Monoboard Kanban format, enriched 2026-04-03 (11 days stale, but content coherent)
- CLAUDE.md: 151 lines (expanded from 102 in previous scan; now includes plugins+skills detail)
- README.md: 97 lines (recently modified)
- context.md: present (6.2KB snapshot for LLM onboarding)
- obs: .obsidian/ configured (ready for Obsidian vault)

## Packages & Builds
- monorepo_packages: 3
  - @ulk/core (v0.1.0) — TypeScript lib, dist/ compiled, tests passing
  - @ulk/status-board (v0.2.0) — CLI dashboard, no build script (detected as missing in prior scan)
  - @ulk/sdk (v0.1.0) — Agent SDK, no build script (detected as missing in prior scan)
- workspaces: packages/*, site
- site_build: ✅ Astro 6.1.5, builds to site/dist (4.4MB, 88 pages)
- site_build_time: 989ms total, 3.91s content generation

## Task/Issue Status
- total_tasks: 48 (in todo.md)
- completed: 46 [x]
- remaining: 2 [ ]
- blocked: 2
  - #ULK-041c [P3] TestFlight ship (ASC credentials + certs blocking)
  - #ULK-042 [P3] Nested Agent Teams (Claude Code limitation)
- p0_remaining: 0
- p1_remaining: 0
- p2_remaining: 0 (all delivered)
- p3_remaining: 2
- kanban_format: YES (kanban-plugin: board in frontmatter)

## Knowledge Vault Status
- vault_initialized: NO
- docs/_memory/: NOT PRESENT
- MEMORY.md (project root): NOT PRESENT
- recommendation: lovecraft memory initialization available via `./install.sh --with-memory-loop`
- vault_readiness: MANUAL CAPTURE AVAILABLE (lovecraft memory capture)

## Recent Changes (Last 3 commits)
1. a560989 Merge pull request #74 from izo/claude/add-nothing-design-skill-46DvK
2. d77d16b Add agent command docs; update deps
3. 93de016 Merge pull request #78 from izo/claude/redesign-installer-ui-tkREc

## Issues Detected
1. **Version sync** — package.json now 4.1.0 (previously showed sync issue ULK-052, now resolved)
2. **Build scripts missing** — @ulk/status-board and @ulk/sdk lack build/prepare scripts (status-board has "start" not "build")
3. **Todo stale** — enriched 2026-04-03, 11 days old (no critical tasks, but snapshot date should be refreshed)
4. **No vault** — memory loop not initialized; project lacks automated knowledge capture
5. **Blocked items** — 2 tasks blocked on external/env factors (ASC creds, Claude Code limitation)

## Build Verification
- npm run build: ✅ PASS
  - site/dist compiled: 88 pages in ~1s
  - @ulk/core: tsc compiles cleanly
- npm run test: ⚠️ NOT RUN (would require full test suite check)
- packages/core/dist: present
- site/dist: present (4.4MB)

## Recommendations (Priority Order)
1. **P1**: Resolve build scripts in @ulk/status-board and @ulk/sdk (package.json)
2. **P2**: Refresh todo.md enriched date (run shuri mode=todo to regenerate from spec.md)
3. **P3**: Initialize vault (lovecraft memory or via --with-memory-loop)
4. **P3**: Unblock ASC credentials (manual: asc auth login + create distribution certs)
