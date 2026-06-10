---
title: Managed Agents — Memory Bridge
type: feature
priority: medium
status: cancelled
assigned: Mathieu Drouet
created: 2026-04-30
edited: 2026-06-08
description: Implémenter le Memory Bridge entre agents Claude managés et la mémoire locale ulk
---

# Managed Agents — Memory Bridge

## Contexte

Les Managed Agents (ant CLI, beta) ont besoin d'accéder à la mémoire persistante des agents ulk (`~/.claude/agent-memory-local/`). Le Memory Bridge expose cette mémoire via une interface unifiée consommable par les agents cloud.

## Références todo.md

- SPIKE-MA-003 : spike architecture memory bridge
- ROUT-MA-004 : cloud routine avec accès mémoire

## Critères d'acceptation

- [ ] Spec du protocole mémoire → `framework/managed-agents/memory-bridge-spec.md`
- [ ] Script de synchronisation `backlog ↔ ~/.claude/agent-memory-local/`
- [ ] Test d'intégration : un Managed Agent lit une entrée mémoire d'un agent local
- [ ] Documentation dans `framework/agents/_shared/memory-protocol.md`
