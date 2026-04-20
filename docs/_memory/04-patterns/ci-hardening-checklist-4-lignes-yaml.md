---
title: CI hardening checklist — 4 lignes YAML à fort impact
category: pattern
tags: [ci, github-actions, cost, quality]
project: ulk
date: 2026-04-20
captured_from: MEMORY.md
status: active
---

# CI hardening checklist — 4 lignes YAML à fort impact

Quatre ajouts minimalistes qui éliminent ~30% des runs inutiles et bloquent les jobs runaway :

1. `cache: 'npm'` dans `actions/setup-node` — évite la réinstallation à chaque run
2. `concurrency: { group: workflow-ref, cancel-in-progress: true }` — annule les runs redondants sur pushes rapides
3. `timeout-minutes: 15` par job — bloque les jobs bloqués (sinon 6h = 2,16 $/incident)
4. `paths:` filters sur les triggers — déclenche CI seulement sur les changements pertinents (pas sur modifs `.md` si le code ne change pas)
