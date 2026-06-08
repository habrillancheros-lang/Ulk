---
title: Coordonner consolidation interne + détachement externe sous « maturité v7 »
type: task
status: todo
assigned: bruce
description: Un chantier de désengagement GitHub/cloud est déjà en vol (5 cards OPS du 2026-05-31, job de cutkiller 51). Il poursuit le même objectif que l'epic consolidation — réduire surface et dépendances. Les chapeauter pour éviter deux initiatives de cleanup parallèles qui dérivent.
created: 2026-06-01
edited: 2026-06-01
links:
  - "[[2026-06-01-milestone-consolidation-maturite]]"
priority: medium
effort: S
tags: [ulk, governance, coordination, maturity, detachment, cutkiller]
---

# Coordonner consolidation interne + détachement externe sous « maturité v7 »

**CONSOLIDATION-7** · [P1] · 🟠 warning

Chantier de l'epic [[2026-06-01-milestone-consolidation-maturite]].

## Pourquoi

Le backlog révèle 5 cards OPS du **2026-05-31**, toutes dans la même direction —
un désengagement délibéré de GitHub/cloud (le rôle de cutkiller 51) :

```
OPS-REMOVE-GH-WORKFLOWS · OPS-SELF-HOST-BINARIES · OPS-MIGRATE-SITE-COOLIFY
OPS-RELEASE-LOCAL · OPS-GITHUB-DEP-REDUCTION-AUDIT
```

L'epic « consolidation » (interne : moins d'agents, moins de surface) et ce
thread « détachement » (externe : moins de dépendances) poursuivent **le même
objectif de fond**. Risque concret : deux initiatives de nettoyage parallèles,
ouvertes à un jour d'intervalle, qui dérivent l'une de l'autre et se
contredisent (ex : une routine CI ajoutée par l'une, supprimée par l'autre).

## Quoi faire

- Établir une bannière commune « **maturité v7** » : axe interne (consolidation
  agents) + axe externe (détachement dépendances).
- Cross-linker les 5 cards OPS du 31/05 avec l'epic consolidation.
- Définir l'ordre : le détachement CI (`OPS-REMOVE-GH-WORKFLOWS`) impacte
  directement les chantiers CI de l'epic (#2 golden test, #3 benchmark, #6
  dogfooding) — décider quelle infra CI subsiste **avant** d'y câbler des jobs.
- Arbitrage Bruce : un seul plan, deux axes, pas deux backlogs.

## Critères d'acceptation

- [ ] Les 5 cards OPS du 31/05 liées à l'epic maturité v7
- [ ] Ordre établi : décision d'infra CI tranchée avant câblage des nouveaux jobs
- [ ] Aucun chantier CI de l'epic ne câble un job sur une infra en cours de suppression
- [ ] Note de coordination dans le milestone

## Notes

Effort S : c'est de la coordination, pas du code. Mais à faire **tôt** — sinon
#2/#3/#6 vont câbler des jobs GitHub Actions que `OPS-REMOVE-GH-WORKFLOWS` est
en train de retirer.
