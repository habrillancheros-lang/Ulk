---
title: Spec Managed Agents
status: draft
created: 2026-04-29
phase: spike
beta-header: managed-agents-2026-04-01
tags: [managed-agents, cloud, spec]
---

# Spec — Managed Agents Anthropic (intégration cloud)

> Objectif : faire tourner les agents ulk en cloud autonome (sans machine locale) via l'API Managed Agents Anthropic (beta).

## Périmètre

5 agents prioritaires à porter :
- **ed209** (52) — security audit
- **sargeras** (45) — 10-axis code audit
- **lovecraft** (47) — memory capture/distribute
- **ci-guard** (54) — CI auto-fix
- **2b3** (08) — daily checkpoint + commit

## Contraintes de sécurité

> ⚠️ CLIs avec secrets (`gh`, `vercel`, `neonctl`, `apfel`) ne tournent **jamais** dans la sandbox Managed Agents — toujours via custom tool host-side (Pattern 9).

## Architecture

```
Control plane (local/CI)          Data plane (cloud Anthropic)
──────────────────────            ──────────────────────────────
ant CLI / SDK TypeScript   ──▶   Agent + Environment + Session
  - ids.json (.ulk/)              - Tools sandboxées
  - orchestrator-template.ts      - /mnt/session/outputs/
  - custom tools (gh, push)       - /mnt/memory/<store>/
```

## Phases

### Phase 0 — Spikes de validation

> **Statut : bloqué — `ant` CLI non installée (TOOL-MA-001 requis)**

| Tâche | Livrable |
|-------|----------|
| SPIKE-MA-001 — POC ed209 | `docs/research/spike-managed-agents-ed209.md` |
| SPIKE-MA-002 — POC lovecraft + memory_store | `docs/research/spike-managed-agents-memory.md` |
| SPIKE-MA-003 — Custom tool host-side (Pattern 9) | `docs/research/spike-managed-agents-custom-tool.md` |
| SPIKE-MA-004 — Bench Sonnet 4.6 vs Opus 4.7 | `docs/research/spike-managed-agents-models.md` |

### Phase 1 — Tooling

| Tâche | Description |
|-------|-------------|
| TOOL-MA-001 | `ant` CLI dans `install.sh --with-managed-agents` |
| TOOL-MA-002 | Générateur `generate-managed-agents.cjs` → `*.agent.yaml` |
| TOOL-MA-003 | Environments templates (audit / dev / ci) |
| TOOL-MA-004 | Orchestrateur TypeScript template (SSE + custom tools) |
| TOOL-MA-005 | `install.sh --with-managed-agents` end-to-end |

### Phase 2 — Portage des 5 agents prioritaires

| Agent | Model cible | Statut |
|-------|-------------|--------|
| ed209 (52) | sonnet-4-6 | À faire |
| sargeras (45) | sonnet-4-6 + task_budget 200k | À faire |
| lovecraft (47) | sonnet-4-6 | À faire |
| 2b3 (08) | sonnet-4-6 | À faire |
| ci-guard (54) | sonnet-4-6 | À faire |

### Phase 3 — Routines cloud

Remplacement progressif des routines cron locales par des triggers Managed Agents.

## Modèle de coût estimé

> À mesurer dans SPIKE-MA-001/004. Indicatif : ~$0.10-0.50/run pour un audit sonnet-4-6.

## Références

- Spec tâches : `docs/todo.md` § Epic Managed Agents
- SDK : `@anthropic-ai/sdk` + beta header `managed-agents-2026-04-01`
- Patterns : Pattern 1 (reconnect dedup) · Pattern 5 (terminaison propre) · Pattern 9 (custom tool host-side)
