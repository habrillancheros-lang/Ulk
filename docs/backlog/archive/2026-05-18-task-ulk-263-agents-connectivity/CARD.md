---
title: Audit interconnexions agents — aucun agent isolé
type: task
status: done
assigned: task-runner
completed: 2026-05-23
description: Vérifier que chaque agent non-orchestrateur invoque et est invoqué de manière cohérente — rapport tableau agents × connexions
created: 2026-05-18
edited: 2026-05-23
links: []
priority: medium
effort: S
tags: [ulk, agents, audit, connectivity]
---

# Audit interconnexions agents — aucun agent isolé

**ULK-263** · [P2]

> ⚠️ Partiellement résolu par ULK-258 (2026-05-04) : Bruce route désormais les 85/85 agents (était 64/85 = 75%). Reste à vérifier les connexions entre agents non-orchestrateurs.

## Scope restant

1. Chaque agent non-orchestrateur invoque-t-il d'autres agents de manière cohérente avec son rôle ?
2. Existe-t-il pour chaque agent une mention ou un hint d'invocation dans `CLAUDE.md` ?

## Livrables

- Rapport `docs/audits/agents-connectivity-audit.md` avec :
  - Tableau agents × (invoqué_par, invoque, mentionné_CLAUDE)
  - Liste des agents isolés (0 connexion entrante restantes)
  - Recommandations de câblage entre agents non-orchestrateurs

## Outils

- `grep` sur `framework/agents/**/*.md` + `registry.json`
- Complémentaire à Sargeras (45) audit stratégique

## Critères de done

- [x] Script grep réalisé sur tous les agents (62 analysés)
- [x] Tableau connexions construit (hubs majeurs : Bruce 39, Minitel 9, Frodo 8, Blackemperor 7)
- [x] Agents isolés identifiés (5 : svg-analyzer, shadcn-migrator, backoffice-auditor, context-audit, routine)
- [x] Rapport `docs/audits/agents-connectivity-audit.md` livré
- [x] 5 recommandations de câblage — 2 appliquées (svg-analyzer→visual-auditor, backoffice-auditor→minitel), 1 déjà câblé (project-decomposer→bruce), 2 ticketés (context-audit/gandalf, shadcn-migrator/minitel)
