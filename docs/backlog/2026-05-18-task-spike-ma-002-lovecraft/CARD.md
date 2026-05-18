---
title: POC lovecraft memory capture en Managed Agents
type: task
status: blocked
assigned: task-runner
description: Infra validée, YAML généré, custom tools Pattern 9 documentés — blocage : ANTHROPIC_API_KEY + provisioning beta MA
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

Rapport : `docs/11-audits/spike-ma-002-lovecraft.md`

## Blocages actuels

1. **ANTHROPIC_API_KEY** — clé nécessaire pour le beta Managed Agents
2. **Provisioning beta MA** — `./install.sh --with-managed-agents` doit être exécuté avec accès au beta

## Prochaines étapes (next: provisioning)

- [ ] Obtenir l'accès beta Managed Agents Anthropic (même que SPIKE-MA-001)
- [ ] Combler les 3 gaps frontmatter identifiés (custom_tools, trigger, task_budget)
- [ ] Lancer `ulk ma lovecraft "memory capture"` et vérifier la capture
- [ ] Valider que `memory_sync_write` écrit correctement dans `docs/_memory/`
- [ ] Mettre à jour `docs/11-audits/spike-ma-002-lovecraft.md` avec résultat complet
