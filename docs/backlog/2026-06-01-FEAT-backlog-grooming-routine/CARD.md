---
title: Routine de grooming backlog — discipline de WIP
type: feature
status: todo
assigned: godspeed
description: 21 cards todo s'accumulent (la plus vieille du 30 avril, un mois). Aucune limite de WIP. Paradoxal pour un projet qui livre un Kanban (status-board) et un agent checkpoint (2b3). Routine hebdo godspeed qui force close/repriorise/tue toute card todo > 30 jours.
created: 2026-06-01
edited: 2026-06-01
links:
  - "[[2026-06-01-milestone-consolidation-maturite]]"
priority: medium
effort: S
tags: [ulk, backlog, grooming, wip, flow, godspeed, routine]
---

# Routine de grooming backlog — discipline de WIP

**CONSOLIDATION-8** · [P1] · 🟠 warning

Chantier de l'epic [[2026-06-01-milestone-consolidation-maturite]].

## Pourquoi

État du backlog au 2026-06-01 : **21 `todo`** · 49 `done` · 3 `blocked` ·
3 `backlog` · 1 `wip`. La card todo la plus ancienne date du **30 avril** — un
mois sans mouvement. Aucune limite de WIP n'est appliquée.

C'est paradoxal : ulk *livre* un Kanban (`@ulk/status-board`) et un agent
checkpoint (2b3) censés imposer la discipline de flow. Le cordonnier est mal
chaussé. Un backlog qui ne fait que grossir n'est pas un backlog, c'est un
cimetière — et il noie les vraies priorités (dont les 8 cards de cet epic).

## Quoi faire

- Routine `godspeed` hebdomadaire (déjà recommandée dans CLAUDE.md / routines) :
  toute card `todo` ou `backlog` > 30 jours est **triée** → close · repriorisée
  explicitement · ou tuée (archivée avec raison).
- Définir une **limite de WIP** soft (ex : ≤ N cards `wip`/`todo` actives à la
  fois) et la rendre visible dans le status-board.
- Rapport de grooming : delta hebdo (ouvertes / fermées / tuées) consommé par
  obiwan (métriques produit) et 2b3 (checkpoint).

## Critères d'acceptation

- [ ] Routine de grooming définie (`/schedule` godspeed weekly)
- [ ] Toute card > 30 jours est forcée à une décision (close/repriorise/tue)
- [ ] Limite de WIP soft définie et affichée dans status-board
- [ ] Premier grooming exécuté : les 21 todo actuelles triées
- [ ] Rapport de grooming hebdo (delta ouvertes/fermées/tuées)

## Notes

Premier grooming à faire dans la foulée : les cards OPS du 31/05 et les tasks
apple du 18/05 sont les candidats évidents à re-trancher.
