---
title: Feedback loop — agent meta-analyse patterns d'échec
type: task
status: done
completed: 2026-05-23
assigned: task-runner
description: Agent qui détecte les patterns d'échec récurrents (commits revertés, robocop après agent, Edit→Edit en boucle) et propose des PR de patch sur les prompts agents
created: 2026-05-18
edited: 2026-05-18
links: []
priority: low
effort: XL
tags: [ulk, agents, ai, accountability]
---

# Feedback loop — agent meta-analyse patterns d'échec

**ULK-245** · [P3]

Agent meta-analyse qui détecte les patterns d'échec récurrents et propose des PR de patch sur les prompts agents concernés.

## Comportement attendu

- Consomme `accountability.jsonl` (livré PR #104)
- Détecte :
  - Commits revertés
  - Robocop appelé après tel agent (signal de défaillance)
  - `Edit→Edit` sur même fichier en boucle (accountability journal)
- Propose des PR de patch sur les prompts agents concernés

## Critères de done

- [ ] Agent créé avec spec claire (numéro à confirmer, probablement 65+)
- [ ] Connecté à `accountability.jsonl` comme source de données
- [ ] Détection d'au moins 3 patterns d'échec
- [ ] Génération de PR de patch testée sur un cas réel
- [ ] Intégration dans le cycle 2b3 (checkpoint mensuel ?)
