---
title: Roster — purge des refs archivées en doc + scoping IDs VPS
type: task
status: todo
assigned: shuri
description: Nettoyer les références aux agents archivés restant dans les docs de référence (Readme, README, blueprints, CLAUDE.md table) + namespacer les IDs VPS + câbler depcruiser-protocol (audit roster 2026-06-12).
created: 2026-06-12
edited: 2026-06-12
links: [docs/audits/roster-20260612.md]
priority: medium
effort: S
tags: [ulk, roster, docs, registry]
---

# Roster — purge refs archivées (doc) + IDs VPS + depcruiser

**ROS-followup** · [P2] (audit 2026-06-12)

Les références archivées en **instructions actives** ont été corrigées (2 🔴 + 18 🟠, commit audit). Restent les **docs de référence** (moins critiques mais trompeuses) + 2 dettes structurelles.

## Reste à faire

### Refs archivées en doc de référence
- [ ] `framework/agents/Readme.md` — lignes 34, 48, 88, 103, 367, 371-372, 418 : perf-auditor, obsidian-vault, claude-md-optimizer, backoffice-auditor
- [ ] `framework/agents/frontend/README.md:13,30,37` — backoffice-auditor présenté comme actif
- [ ] `framework/agents/CLAUDE.md:121,136` — table File Outputs + prose citent cutkiller/backoffice/shadcn
- [ ] `framework/agents/blueprints/saas.md:16` + `legacy-revival.md:49` — `ulk:perf-auditor` dans les pipelines blueprint

### Dettes structurelles (audit roster §3)
- [ ] 🟠 **10 collisions d'ID VPS** dans `registry.json` — les agents VPS (id 0-16) partagent les IDs des agents globaux. Introduire un namespace (préfixe `vps-`) dans `generate-registry.cjs`
- [ ] 🟠 **Câbler `depcruiser-protocol.md`** (créé 2026-06-12, staged) — ni `ci-guard (54)` ni `sargeras (45)` ne le chargent. Ajouter à leur `extends:` / instructions

## Critères de done

- [ ] 0 ref archivée présentée comme agent actif dans les docs
- [ ] IDs VPS namespacés, golden test `agents-golden.test.mjs` vert
- [ ] depcruiser-protocol référencé par au moins un agent actif
- [ ] `node framework/cheatheet/generate-registry.cjs` régénéré + commité
