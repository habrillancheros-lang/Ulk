---
title: W5 — Handoff sous-agents par fichiers
type: task
status: done
assigned: tony
description: Créer _shared/subagent-handoff-protocol.md + scripts shell (brief/diff/report hors-contexte) calqués sur le SDD de Superpowers — briefs de tâche, diffs et rapports transitent par fichiers et n'entrent jamais dans le contexte du contrôleur. Gain token direct.
created: 2026-06-21
edited: 2026-06-21
links:
  - "[[2026-06-21-milestone-superpowers-import]]"
  - "[[2026-06-21-FEAT-superpowers-w6-dispatch-model-required]]"
priority: high
effort: M
tags: [ulk, agents, subagents, token-economy, dynamic-workflows]
---

# W5 — Handoff sous-agents par fichiers

**SUPERPOWERS-W5** · [P1] · Tier 2

La pépite d'ingénierie de Superpowers, **alignée avec l'obsession token d'ulk** : les
briefs de tâche, diffs et rapports transitent par des fichiers (`.superpowers/sdd/`,
scripts `task-brief` / `review-package` / `sdd-workspace`) qui **n'entrent jamais dans le
contexte du contrôleur**. ulk dispatche des sous-agents (Dynamic Workflows, Agent Teams)
mais ne documente aucun pattern d'échange brief/diff/rapport hors-contexte.

## Pourquoi

Le diff complet va au reviewer via un fichier, pas via le chat → moins de tokens
contrôleur. Gain direct sur la cible token d'ulk.

## Quoi faire

### 1. `framework/agents/_shared/subagent-handoff-protocol.md`

Documenter le pattern :

- **Workspace** : un dossier dédié dans l'arbre de travail (PAS sous `.git/` — Claude Code
  protège ce chemin et refuse l'écriture des sous-agents). Self-ignoring `.gitignore`
  (`printf '*\n' > dir/.gitignore`) pour ne pas polluer `git status`.
  Réutiliser/cohabiter avec `worktree-protocol.md`.
- **Brief de tâche** : extrait du plan/CARD écrit dans un fichier que le sous-agent lit en
  un appel — le texte de tâche ne traverse pas le contrôleur.
- **Review package** : commit list + stat + diff complet à contexte étendu, dans un fichier
  unique par range (re-review après fix = fichier distinct).
- **Rapport** : le sous-agent écrit son rapport détaillé dans un fichier ; il ne renvoie au
  contrôleur que ≤ 15 lignes (status + SHAs + résumé tests 1 ligne + concerns + chemin).

### 2. Scripts shell

Adapter les 3 scripts de Superpowers (`sdd-workspace`, `task-brief`, `review-package`)
sous `framework/tools/` ou un dossier scripts d'agent, en pur bash.

### 3. Câblage

Référencer le protocole depuis `dynamic-workflows-protocol.md` et `agent-teams.md` ;
hint dans task-runner (04) quand il dispatche.

## Fichiers concernés

| Fichier | Action |
|---|---|
| `framework/agents/_shared/subagent-handoff-protocol.md` | **Créer** |
| `framework/tools/subagent-handoff/*.sh` | **Créer** 3 scripts (workspace/brief/review-package) |
| `framework/agents/_shared/dynamic-workflows-protocol.md` | Renvoi |
| `framework/agents/_shared/agent-teams.md` | Renvoi |
| `framework/agents/session/04-task-runner.md` | Hint d'usage au dispatch |

## Critères de done

- [x] Protocole créé (workspace hors `.git/`, brief, review-package, rapport ≤ 15 lignes)
- [x] 3 scripts shell fonctionnels + testés (test mjs `subagent-handoff.test.mjs`, TDD RED→GREEN)
- [x] Workspace self-ignoring (n'apparaît pas dans `git status` — asserté par le test)
- [x] Renvois depuis dynamic-workflows + agent-teams (+ hint task-runner)
- [x] Mesure indicative du gain token documentée (~3-5k → ~150-300 tok sur diff 400 lignes)

## Suite

→ Cohérent avec [[2026-06-21-FEAT-superpowers-w6-dispatch-model-required]].
