---
title: POC ed209 en Managed Agents
type: task
status: blocked
assigned: task-runner
description: Infrastructure validée, streaming CLI OK, bug générateur model corrigé — blocage : ANTHROPIC_API_KEY + provisioning beta MA
created: 2026-05-18
edited: 2026-05-18
links: []
priority: critical
effort: M
tags: [ulk, managed-agents, spike, security]
---

# POC ed209 en Managed Agents

**SPIKE-MA-001** · [P0] · Bloqué depuis 2026-05-05

Infrastructure validée, streaming CLI OK, bug générateur `model:` corrigé ✓.

Rapport : `docs/11-audits/spike-ma-001-ed209.md`

## Blocages actuels

1. **ANTHROPIC_API_KEY** — clé nécessaire pour le beta Managed Agents
2. **Provisioning beta MA** — `./install.sh --with-managed-agents` doit être exécuté avec accès au beta

## Prochaines étapes (next: provisioning)

- [ ] Obtenir l'accès beta Managed Agents Anthropic
- [ ] Exécuter `./install.sh --with-managed-agents`
- [ ] Lancer `ulk ma ed209 "Audit sécurité framework/agents/"` et vérifier le streaming
- [ ] Valider les 10 axes sécurité dans le rapport de sortie
- [ ] Mettre à jour `docs/11-audits/spike-ma-001-ed209.md` avec le résultat complet
