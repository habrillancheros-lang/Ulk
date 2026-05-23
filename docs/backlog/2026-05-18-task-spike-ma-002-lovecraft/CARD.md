---
title: POC lovecraft memory capture en Managed Agents
type: task
status: blocked
assigned: task-runner
description: Pré-work 100% complété (3 gaps frontmatter comblés, orchestrateur étendu, golden test mis à jour, YAML mis à jour) — blocage externe : ANTHROPIC_API_KEY + provisioning beta MA
created: 2026-05-18
edited: 2026-05-18
links: []
priority: critical
effort: M
tags: [ulk, managed-agents, spike, memory, lovecraft]
---

# POC lovecraft memory capture en Managed Agents

**SPIKE-MA-002** · [P0] · Bloqué depuis 2026-05-05

Infra validée, YAML généré, custom tools Pattern 9 documentés (`memory_sync_write` implémenté dans `lovecraft-memory-capture.ts`). 3 gaps frontmatter identifiés (custom_tools, trigger, task_budget).

Rapport : `docs/audits/spike-ma-002-lovecraft.md`

## Blocages actuels

1. **ANTHROPIC_API_KEY** — clé nécessaire pour le beta Managed Agents
2. **Provisioning beta MA** — `./install.sh --with-managed-agents` doit être exécuté avec accès au beta

## Pré-work complété (2026-05-23)

- [x] Combler les 3 gaps frontmatter : `custom_tools` (3 tools), `trigger: cron-daily-8h`, `task_budget: 150000`
- [x] Étendre `lovecraft-memory-capture.ts` : `list_memory_dir` + `memory_archive_read` + dispatch par mode + `MEMORY_STORE_ID` obligatoire
- [x] Mettre à jour `lovecraft-memory-capture.golden.md` (invariants custom_tools + modes curate/audit)
- [x] Ajouter `trigger` + `custom_tools` dans `lovecraft.agent.yaml`

## Prochaines étapes (next: provisioning — bloqué externe)

- [ ] Obtenir l'accès beta Managed Agents Anthropic (même que SPIKE-MA-001)
- [ ] `./install.sh --with-managed-agents`
- [ ] `ANTHROPIC_API_KEY=sk-... MEMORY_STORE_ID=ms_xxx MEMORY_MODE=capture node -r ts-node/register framework/managed-agents/orchestrators/lovecraft-memory-capture.ts`
- [ ] Valider que `memory_sync_write` écrit correctement dans `docs/_memory/`
- [ ] Mettre à jour `docs/audits/spike-ma-002-lovecraft.md` avec résultat complet
