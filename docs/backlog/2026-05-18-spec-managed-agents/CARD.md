---
title: Spec — Managed Agents Anthropic (intégration cloud)
type: spec
status: wip
assigned: shuri
description: Faire tourner les agents ulk en cloud autonome via l'API Managed Agents Anthropic (beta)
created: 2026-05-18
edited: 2026-05-18
links:
  - "[[2026-05-18-spec-ulk-core]]"
  - "[[2026-04-30-FEATURE-MANAGED-AGENTS-MEMORY-BRIDGE]]"
priority: high
effort: XL
tags: [spec, managed-agents, cloud, anthropic, beta]
spec: managed-agents
---

# Spec — Managed Agents Anthropic

> Source archivée : `docs/_archive/07-spec-legacy-2026-05-18/spec-managed-agents.md` (2026-04-29, phase spike).

## Objectif

Faire tourner les agents ulk en cloud autonome (sans machine locale) via l'API Managed Agents Anthropic (beta).

## Périmètre — 5 agents prioritaires

| Agent | Modèle cible | Statut |
|-------|-------------|--------|
| ed209 (52) | sonnet-4-6 | À faire |
| sargeras (45) | sonnet-4-6 + task_budget 200k | À faire |
| lovecraft (47) | sonnet-4-6 | À faire |
| 2b3 (08) | sonnet-4-6 | À faire |
| ci-guard (54) | sonnet-4-6 | À faire |

## Contraintes de sécurité

> CLIs avec secrets (`gh`, `vercel`, `neonctl`, `apfel`) ne tournent **jamais** dans la sandbox Managed Agents — toujours via custom tool host-side (Pattern 9).

## Architecture

```
Control plane (local/CI)          Data plane (cloud Anthropic)
──────────────────────            ──────────────────────────────
ulk ma CLI / SDK TypeScript ──▶  Agent + Environment + Session
  - ids.json (.ulk/)               - Tools sandboxées
  - orchestrator-template.ts       - /mnt/session/outputs/
  - custom tools (gh, push)        - /mnt/memory/<store>/
```

## Phases

### Phase 0 — Spikes de validation

> **Statut : bloqué — `ant` CLI non installée (TOOL-MA-001 requis)**

| Spike | Livrable |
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

### Phase 2 — Portage des 5 agents

Portage des 5 agents prioritaires dans `framework/managed-agents/orchestrators/`.

### Phase 3 — Routines cloud

Remplacement progressif des routines cron locales par des triggers Managed Agents.

## Modèle de coût estimé

~$0.10-0.50/run pour un audit sonnet-4-6 (à mesurer dans SPIKE-MA-001/004).

## Invocation CLI

```bash
ulk ma sargeras "Audit le repo ulk — 10 axes, rapport dans docs/audits/"
ulk ma ed209 "Audit sécurité framework/agents/ — OWASP top 10"
```

## Références

- Protocole : `framework/agents/_shared/managed-agents-protocol.md`
- SDK : `@anthropic-ai/sdk` + beta header `managed-agents-2026-04-01`
- Patterns : Pattern 1 (reconnect dedup) · Pattern 5 (terminaison propre) · Pattern 9 (custom tool host-side)
- Trigger handlers : `framework/managed-agents/triggers/cron-daily.ts` · `webhook-github.ts`
