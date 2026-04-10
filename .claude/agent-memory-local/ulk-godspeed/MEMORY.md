## godspeed_cache
- date: 2026-04-10T23:55:00Z
- last_commit: 597bdf46691802062513627e46eb2f5caccff14a
- modified_files: 4
- state: RELEASE_READY
- stack: js (Node/Bun monorepo, Bash + TypeScript)
- todo_stats:
  - total: 8
  - done: 50
  - p0_remaining: 0
  - p1_remaining: 0
  - p2_remaining: 3
  - p3_remaining: 5
  - format: kanban
  - columns: { backlog: 8, todo: 1, in_progress: 0, blocked: 2, done: 50 }

## Key Metrics
- agents: 72 active (51 core + 21 specialized)
- agents_with_phase: 74/118 agent files
- packages: 3 (@ulk/core, @ulk/status-board, @ulk/sdk)
- persistent_agents: 10 (2b3, bruce, fluke, gandalf, godspeed, steve, strange, task-runner, tony, tools-checker)
- docs: 12 markdown files in docs/
- CLAUDE.md: 102 lines (compact, optimized)
- registry: agents/registry.json (72 agents) + registry.md (auto-generated)
- gh_repo: https://github.com/izo/Ulk
- version: 4.0.1 (package.json source of truth via install.sh)

## Recent Activity (Last 10 commits)
1. 597bdf4 fix(commands): generate alias from frontmatter name: field
2. d07ec4a feat(site): use cases détaillés, modals améliorées, 72 agents, phase badges
3. 9b7460d feat(agents): add cutkiller (51) — cost optimizer for Vercel/Neon/GitHub
4. 52da660 feat(commands): auto-generate commands/ from agents/ source of truth
5. 2bbfdb2 fix(quality): CI test workflow, aria attrs, core prepare script
6. f98abcc Merge pull request #71 from izo/claude/add-accessibility-skillset-bl1pq
7. f0fa74d feat(skills): add Luxembourg accessibility skillset (RAWeb/RAAM)
8. ad11b5b refactor(install): remplacer le binaire Go par un install.sh bash pur
9. 0d2425b chore(release): merge feat/clig-compliance → main (v4.0.0)
10. ef552c7 docs(release): préparer v4.0.0 — CHANGELOG, README, site

## Modified Files (Staging)
- M .remember/tmp/save-session.pid
- D agents/orchestrators/47-obsidian-doc.md (deletion pending)
- M install.sh
- M package.json

## Issues Detected
1. Build failure: status-board and ulk-sdk missing build scripts in package.json
2. Version schizophrenia acknowledged in backlog (ULK-052)
3. todo.md enriched: 2026-04-03 (7 days stale)

## Vault Status
- docs/_memory/: NOT INITIALIZED
- MEMORY.md (project root): NOT PRESENT
- recommendation: lovecraft memory initialization available via `./install.sh --with-memory-loop`

## Next Task
- P2: ULK-052 Version alignment (package.json ↔ install.sh)
- P2: ULK-053 Extract Python from install.sh to tools/check-tools.py
- P3: ULK-054 Shell script tests (bats-core + CI coverage)
