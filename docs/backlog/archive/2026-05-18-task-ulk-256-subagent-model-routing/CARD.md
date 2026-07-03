---
title: Sub-agent model routing + arbre de décision
type: task
status: done
assigned: task-runner
completed: 2026-05-23
description: Ajouter tableau model routing (haiku/sonnet/opus selon tâche) et arbre de décision spawn sub-agent dans context-hygiene-protocol.md
created: 2026-05-18
edited: 2026-05-23
links: []
priority: medium
effort: M
tags: [ulk, agents, protocol, cost]
---

# Sub-agent model routing + arbre de décision

**ULK-256** · [P2]

Source : elao.com/blog/ia/sub-agents-claude-code (Maxime Colin, 2026-04-24).

## Deux apports actionnables

### 1. Model routing

Modifier `framework/agents/_shared/context-hygiene-protocol.md` § Règle 3 :

| Type de tâche | Modèle recommandé | Impact coût |
|---|---|---|
| Tâche mécanique / collecte | `model: haiku` | ~10× moins cher qu'Opus |
| Analyse / décision | `model: sonnet` | Équilibre qualité/coût |
| Orchestration complexe | `model: opus` | Réservé aux cas critiques |

Propager dans Bruce (25), Task Runner (04), 2b3 (08) qui spawnen des sub-agents via `subagent_type: "general-purpose"` sans préciser de modèle.

### 2. Arbre de décision "Quand spawner un sub-agent ?"

- Sortie volumineuse → sub-agent (protège contexte principal)
- Tâche triviale + courte → rester dans l'agent principal
- Tâches indépendantes multiples → sub-agents en parallèle ("in parallel using separate subagents")
- Rôle spécialisé → sub-agent + prompt ciblé

**NB** : clarifier que `run_in_background: true` ≠ parallélisation.

## Critères de done

- [x] Tableau model routing ajouté dans `context-hygiene-protocol.md` § Règle 3
- [x] Arbre de décision ajouté dans `context-hygiene-protocol.md` § Règle 3
- [x] Bruce (25), Task Runner (04), 2b3 (08) mis à jour
- [x] Clarification `run_in_background` ajoutée (dans le protocole + 2b3)
- [x] `CLAUDE.md` § Hygiène de contexte — pas de modification nécessaire (détails dans le protocole)
