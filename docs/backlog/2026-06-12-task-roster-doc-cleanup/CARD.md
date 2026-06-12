---
title: Roster — purge des refs archivées en doc + scoping IDs VPS
type: task
status: done
completed: 2026-06-12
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

- [x] 0 ref archivée présentée comme agent actif dans les docs (sweep Readme.md, frontend/README.md, CLAUDE.md, blueprints saas/legacy-revival — refs historiques/changelogs préservées)
- [x] IDs VPS namespacés via champ `uid` (`vps-09`, `frontend-01`), `id` numérique préservé pour back-compat ; golden test `agents-golden.test.mjs` vert (+ assertion unicité `uid`)
- [x] depcruiser-protocol référencé par ci-guard (54) ET sargeras (45) dans `extends:`
- [x] `generate-registry.cjs` + `generate-commands.cjs` régénérés (registry.json/md + 13 commands en sync)

## Réalisé (2026-06-12)

- **Doc sweep** : refs `perf-auditor`→sargeras(45), `obsidian-vault`→notesmd-cli/shuri refactor, `claude-md-optimizer`→skill `/claude-md-improver`, `backoffice-auditor`→frontend-qa(02)/visual-auditor(03), `cutkiller`→picsou(56), `shadcn-migrator`/`svg-analyzer`/`pencil-generator`→archivés (retirés ou marqués). Tables descriptives marquées « (archivé 2026-06-09) » ; pipelines/instructions actionnables pointent vers le successeur.
- **IDs VPS** : `generate-registry.cjs` émet désormais un champ `uid` qualifié — catégories à numérotation locale (`frontend`, `vps`) préfixées (`vps-00`…`vps-16`, `frontend-01`…), global = id zéro-paddé. `id` numérique inchangé (golden test + status-board intacts). Invariant verrouillé par un nouveau test golden (unicité `uid` + préfixe `vps-`).
- **depcruiser** : ajouté à `extends:` de ci-guard (54, pattern *CI enforcement*) et sargeras (45, *axe architectural*) — conforme à la section « Agents concernés » du protocole.
