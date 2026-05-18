---
title: Bascule vers cloud routines Anthropic natives
type: task
status: todo
assigned: task-runner
description: Déprécier les triggers GitHub Actions quand Anthropic propose des routines first-class — tâche d'observation/tracker
created: 2026-05-18
edited: 2026-05-18
links: []
priority: low
effort: S
tags: [ulk, managed-agents, routines, observe, deferred]
---

# Bascule vers cloud routines Anthropic natives

**ROUT-MA-004** · [P3] · [waiting-on-anthropic] · #deferred

Si/quand Anthropic propose des routines first-class, déprécier les triggers GitHub Actions et migrer vers les routines Anthropic natives.

## Critères de done

- [ ] Tracker l'évolution de l'API Anthropic (routines cloud natives)
- [ ] Quand disponible : plan de migration des triggers existants (`cron-daily.ts`, `webhook-github.ts`)
- [ ] Rétrocompat via flag `routines.local: true`
- [ ] `routines-protocol.md` mis à jour

> Note : tâche bloquée sur une livraison Anthropic. Surveiller les release notes.
