---
title: npm workspaces + peerDeps — conflit TypeScript silencieux
category: lesson
severity: critical
enforcement: strict
tags: [ci, npm, monorepo, typescript]
project: ulk
date: 2026-04-20
captured_from: MEMORY.md
status: active
---

# npm workspaces + peerDeps — conflit TypeScript silencieux

Dans un monorepo npm workspaces, `npm install` depuis n'importe quel sous-package déclenche la résolution de **tous** les membres du workspace. Un `typescript@^6` dans `packages/core` est entré en conflit avec le peerDep `typescript@^5` de `@astrojs/check` dans `site/` — causant 85% de failure rate CI pendant des semaines.

Fix : aligner la version TypeScript dans tout le workspace (tous les packages sur `^5.9.3`).
