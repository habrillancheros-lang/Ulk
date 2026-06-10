---
title: CI Guard — Enhancements v2
type: feature
priority: medium
status: done
completed: 2026-05-23
assigned: Mathieu Drouet
created: 2026-04-30
edited: 2026-04-30
description: Améliorer CI Guard (54) avec détection multi-CI, auto-fix étendu et intégration Sentinel
---

# CI Guard — Enhancements v2

## Contexte

ULK-247 : CI Guard (54) gère GitHub Actions mais des projets ulk utilisent aussi CircleCI, Netlify et Vercel CI. De plus, l'intégration avec Sentinel (243) n'est pas encore câblée — CI Guard devrait déclencher une alerte Sentinel sur échec CI en pre-deploy.

## Améliorations ciblées

1. **Multi-CI** : détection et auto-fix pour CircleCI, Netlify, Vercel CI (en plus de GitHub Actions)
2. **Sentinel hook** : CI Guard → Sentinel alerte sur `check_suite.completed` failed
3. **Auto-fix étendu** : patterns d'erreur supplémentaires (lockfile conflicts, env vars manquantes)
4. **Rapport structuré** : output JSON pour consommation par 2b3 checkpoint

## Critères d'acceptation

- [ ] `framework/agents/routines/ci-guard.md` mis à jour avec les 4 CI providers
- [ ] Hook `check_suite.completed` câblé à Sentinel via `.ulk/sentinel-cleared`
- [ ] 5 nouveaux patterns auto-fix documentés dans `ci-guard-patterns.md`
- [ ] `2b3` consomme le rapport JSON de CI Guard dans sa phase 5 (checkpoint)
- [ ] Test : simuler un échec Vercel CI → Sentinel log entry générée
