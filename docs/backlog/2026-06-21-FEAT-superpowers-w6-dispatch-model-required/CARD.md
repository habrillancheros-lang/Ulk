---
title: W6 — Modèle obligatoire au dispatch
type: task
status: done
assigned: task-runner
description: Imposer la spécification explicite de model: à chaque dispatch de sous-agent (model-policy.md + garde/lint) — un modèle omis hérite silencieusement du plus cher de la session (constat Superpowers). Aligné focus coût ulk.
created: 2026-06-21
edited: 2026-06-21
links:
  - "[[2026-06-21-milestone-superpowers-import]]"
  - "[[2026-06-21-FEAT-superpowers-w5-subagent-handoff-files]]"
priority: high
effort: S
tags: [ulk, agents, model-policy, cost, subagents]
---

# W6 — Modèle obligatoire au dispatch

**SUPERPOWERS-W6** · [P1] · Tier 2

Superpowers met en gras dans chaque prompt de sous-agent : *« an omitted model silently
inherits the session's most expensive one »* → modèle **REQUIS**. ulk a `model-policy.md`
mais ne garde pas contre l'oubli au moment du `Task`. Vu le focus coût d'ulk (picsou,
session lock, cache), c'est un trou.

## Pourquoi

Un dispatch sans `model:` explicite peut faire tourner un sous-agent mécanique sur opus →
surcoût silencieux. Le rendre obligatoire est une économie directe.

## Quoi faire

### 1. Règle dans `model-policy.md`

`framework/agents/_shared/model-policy.md` — ajouter :

> **Dispatch de sous-agent : `model:` est OBLIGATOIRE.** Un modèle omis hérite
> silencieusement du modèle le plus coûteux de la session. Toujours choisir explicitement
> (haiku mécanique / sonnet défaut / opus orchestration-audit) selon la table de routing.

Rappeler de **ne pas** utiliser `CLAUDE_CODE_SUBAGENT_MODEL` (déjà une règle ulk).

### 2. Garde / lint

Ajouter une vérification (test mjs ou check de `ulk check`) qui signale tout exemple de
dispatch de sous-agent dans les agents/protocoles où `model:` serait absent. Au minimum :
un golden/structural test sur les protocoles de dispatch.

### 3. Hint dans les prompts de dispatch

task-runner (04) et le futur `subagent-handoff-protocol.md` (W5) : modèle explicite dans
chaque template de dispatch.

## Fichiers concernés

| Fichier | Action |
|---|---|
| `framework/agents/_shared/model-policy.md` | **Ajouter** règle modèle obligatoire |
| `framework/agents/session/04-task-runner.md` | `model:` explicite dans templates de dispatch |
| `framework/tests/*.mjs` | Garde structurelle (optionnel mais recommandé) |

## Critères de done

- [x] Règle « modèle obligatoire au dispatch » dans `model-policy.md`
- [x] Rappel anti `CLAUDE_CODE_SUBAGENT_MODEL`
- [x] Templates de dispatch de task-runner portent un `model:` explicite (renvoi model-policy)
- [ ] (Optionnel, non fait) garde/test qui détecte un dispatch sans modèle — reporté
- [x] Cohérent avec la table de routing existante (haiku/sonnet/opus)
