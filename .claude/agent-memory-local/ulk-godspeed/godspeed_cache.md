---
name: godspeed_cache
description: Session cache snapshot — project state metrics for fast re-entry
metadata:
  type: reference
---

# Godspeed Cache — 2026-06-10

**Last Updated**: 2026-06-10T00:00:00Z
**Last Commit**: 2a7ef87 (chore(board): branches stale purgées)
**Git State**: clean (no uncommitted changes)

## Project State
- **state**: ADVANCED (post-epic consolidation-maturité v7)
- **stack**: Node/Bun monorepo (TS), Go CLI, Bash + Python
- **agents**: 77 total (47 core + 30 bundles, 21 archived)
- **version**: 6.0.2

## Backlog (Faru Format)
- **total_cards**: 86 (CARD.md in docs/backlog/)
- **columns**:
  - done: 74
  - cancelled: 8
  - wip: 2 (Remédiation Sargeras 6.1→TBD, Panthéon site)
  - defer: 1 (Workflows déclaratifs — reopening condition: ≥3 feature requests)
  - blocked: 1
- **doc_mode**: faru (no legacy obsidian doc-mode)
- **no_p0_open**: 0 P0 items in wip/defer/blocked
- **p1_open**: 0 P1 items in wip/defer/blocked

## Code Quality
- **tests_all_green**: true
  - Go: 7/7 packages
  - Node: cheatheet (30/30), golden (544/544)
  - TS: @ulk/core (105/105), @ulk/status-board (17/17)
  - Biome: 42 files clean
- **gate_restored**: true (scripts/hooks/pre-push installed, executable)
- **dependencies_outdated**: 3 minor (vitest 4.1.7, @types/node 25.9.1)

## Registry & Agents
- **registry_source_of_truth**: true (reconciliation 6/6 ✓)
- **legacy_hardcoded_refs**: 3
  - site/public/mockups/pantheon-arcana.html:702 (98 agents)
  - site/public/mockups/pantheon-da.html:535 (98 agents)
  - site/src/data/credits.json:1962 (93 agents reference)
- **agents_filepath**: framework/agents/ (category subdirs: docs/, audit/, deploy/, etc.)

## Site & Deploy
- **github_pages**: deployed (2026-06-10, lot E remédiation)
- **cname**: ulk.regrets.app
- **workflow**: .github/workflows/deploy-site.yml (artifact flow)
- **pending_external_actions**: 2
  - DNS registrar: ulk.regrets.app CNAME → izo.github.io
  - Coolify VPS: stop/remove stale deployment

## Memory Vault
- **lovecraft_initialized**: true
- **files**: 9
  - 00-MOC.md (index)
  - 03-lessons/: 4 entries
  - 04-patterns/: 2 entries
  - 05-archive/: 1 entry
- **last_digest**: VAULT-DIGEST.md (auto-maintained)

## Remediation Status (Sargeras 2026-06-09)
- **pre_score**: 6.1/10 (−1.0 vs 2026-05-26)
- **definition_of_done**: Re-run sargeras → score ≥ 7/10, 0 test rouge, 0 hardcoded account divergence
- **lots_completed**: A (accounts), B (4 tests), C (gate), D (propagation), E (deploy), F partial (changelog/security/env)
- **lots_deferred**: God file refacto (model.go 1208L, install.go 864L — awaiting session)
- **post_remediation_audit**: NOT YET RUN (as of 2026-06-10)

## Next Actions (Not in Scope of Diagnostic)
1. External: DNS registrar CNAME update
2. External: Coolify stale deployment cleanup
3. Optional: Fix 3 legacy hardcoded references (non-blocking)
4. Optional: God file refacto (P1 deferred)
5. Optional: Re-run sargeras audit to confirm score ≥ 7/10
