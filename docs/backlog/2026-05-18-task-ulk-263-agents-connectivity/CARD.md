---
title: Audit interconnexions agents — aucun agent isolé
type: task
status: todo
assigned: task-runner
description: Vérifier que chaque agent non-orchestrateur invoque et est invoqué de manière cohérente — rapport tableau agents × connexions
created: 2026-05-18
edited: 2026-05-18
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

- Rapport `docs/11-audits/agents-connectivity-audit.md` avec :
  - Tableau agents × (invoqué_par, invoque, mentionné_CLAUDE)
  - Liste des agents isolés (0 connexion entrante restantes)
  - Recommandations de câblage entre agents non-orchestrateurs

## Outils

- `grep` sur `framework/agents/**/*.md` + `registry.json`
- Complémentaire à Sargeras (45) audit stratégique

## Critères de done

- [ ] Script grep réalisé sur tous les agents
- [ ] Tableau connexions construit
- [ ] Agents isolés identifiés
- [ ] Rapport `docs/11-audits/agents-connectivity-audit.md` livré
- [ ] Au moins 3 recommandations de câblage actionnables
