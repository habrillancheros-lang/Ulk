---
title: Epic — Rendre `ulk install` didactique
type: milestone
status: done
assigned: bruce
description: Rendre l'installateur ulk pédagogique — chaque module explique à quoi il sert sur les 4 surfaces (progression, no-tui, récap final, wizard) — 6 jalons séquentiels
created: 2026-05-18
edited: 2026-05-18
links:
  - "[[2026-05-18-FEAT-tui-didactique-j1-modele-pedagogy]]"
  - "[[2026-05-18-FEAT-tui-didactique-j2-contenu-golden-test]]"
  - "[[2026-05-18-FEAT-tui-didactique-j3-surface-progression]]"
  - "[[2026-05-18-FEAT-tui-didactique-j4-surface-recap-final]]"
  - "[[2026-05-18-FEAT-tui-didactique-j5-surface-wizard-drilldown]]"
  - "[[2026-05-18-FEAT-tui-didactique-j6-integration]]"
priority: high
effort: XL
tags: [ulk, cli-go, tui, ux, pedagogy, epic]
spec: tui-didactique
---

# Epic — Rendre `ulk install` didactique

> L'installateur ulk affiche actuellement *quoi* est installé, mais jamais
> *pourquoi*. Ce chantier ajoute une couche pédagogique : chaque module porte
> trois phrases courtes (à quoi ça sert / ce que ça débloque / le coût de son
> absence), rendues sur les 4 surfaces de l'installateur Go.

## Contexte

Le plan a été conçu par **Tony** (architecture) et **Agathe** (design),
arbitré par **Bruce**. Le découpage est en 6 jalons strictement séquentiels :
chaque jalon dépend du précédent.

```
J1 modèle de données  →  J2 contenu + golden test  →  J3 surfaces progression/no-tui
   →  J4 surface récap final  →  J5 surface wizard + drill-down  →  J6 intégration
```

## Les 4 surfaces de l'installateur

| Surface | Fichier principal | Jalon |
|---|---|---|
| Barre de progression (TUI) | `framework/cli/tui/progress.go` | J3 |
| Mode `--no-tui` (CI) | `framework/cli/tui/fast.go` | J3 |
| Récapitulatif final | `framework/cli/tui/screens.go` | J4 |
| Wizard interactif + drill-down | `framework/cli/tui/wizard.go` | J5 |

## Décision d'arbitrage (Bruce)

Désaccord tranché : Tony voulait un panneau de détail au **niveau SECTION**
(préserve le wizard 3-étapes plat). Agathe voulait un **drill-down au niveau
MODULE**. Bruce a tranché pour le **drill-down MODULE** car la pédagogie
« riche » validée par l'utilisateur exige le niveau module. Conséquence : J5
(wizard) porte une checklist de non-régression des 233 tests Go.

## Modèle pédagogique (3 champs)

Chaque module porte une struct `Pedagogy` :

- **Why** — à quoi ça sert (1 phrase courte)
- **Unlocks** — quel agent / workflow ça débloque
- **Without** — le coût de l'absence

## Jalons

- [x] J1 — Modèle de données `Pedagogy` · [[2026-05-18-FEAT-tui-didactique-j1-modele-pedagogy]]
- [x] J2 — Contenu des 46 modules + golden test · [[2026-05-18-FEAT-tui-didactique-j2-contenu-golden-test]]
- [x] J3 — Surfaces progression + `--no-tui` + `--fast` · [[2026-05-18-FEAT-tui-didactique-j3-surface-progression]]
- [x] J4 — Surface récap final · [[2026-05-18-FEAT-tui-didactique-j4-surface-recap-final]]
- [x] J5 — Surface wizard + drill-down module · [[2026-05-18-FEAT-tui-didactique-j5-surface-wizard-drilldown]]
- [x] J6 — Intégration + clôture · [[2026-05-18-FEAT-tui-didactique-j6-integration]]

## Note design (clôture)

`docs/design.md` n'a actuellement pas de section TUI/CLI. À la fin du chantier
(J6), ouvrir une carte `docs/design-wireframe/tui-install/CARD.md` consignant
la grille à 4 bandes du wizard + le mapping couleur Catppuccin Mocha, et logger
une entrée `## Changelog` dans `docs/design.md`.

## Priorités

| Jalon | Priorité |
|---|---|
| J1, J2, J3 | P0 (fondations + verrous) |
| J4, J5, J6 | P1 (surfaces + intégration) |

## Critères de done (epic)

- [ ] Les 6 cartes jalons en `status: done`
- [ ] Pédagogie rendue sur les 4 surfaces (progression, no-tui, récap, wizard)
- [ ] 233 tests Go + nouveaux tests verts
- [ ] `go vet` + lint propres
- [ ] Carte design `docs/design-wireframe/tui-install/CARD.md` créée + changelog `docs/design.md`
