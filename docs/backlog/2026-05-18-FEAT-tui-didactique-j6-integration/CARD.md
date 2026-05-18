---
title: J6 — Intégration + clôture
type: task
status: done
assigned: task-runner
description: Test d'intégration des 4 surfaces pédagogiques sans panique, go vet + lint + suite complète verte, carte design TUI + changelog docs/design.md
created: 2026-05-18
edited: 2026-05-18
links:
  - "[[2026-05-18-milestone-tui-didactique]]"
  - "[[2026-05-18-FEAT-tui-didactique-j5-surface-wizard-drilldown]]"
priority: medium
effort: S
tags: [ulk, cli-go, tui, pedagogy, integration]
---

# J6 — Intégration + clôture

**TUI-DIDACTIQUE-J6** · [P1]

Dernier jalon du chantier didactique (epic
[[2026-05-18-milestone-tui-didactique]]). Vérifie que la pédagogie est rendue
de bout en bout sur les 4 surfaces, verrouille la qualité, et clôture par la
mise à jour de la mémoire design.

**Dépend de** : [[2026-05-18-FEAT-tui-didactique-j5-surface-wizard-drilldown]] (les 4 surfaces doivent être implémentées).

## Pourquoi

Les 5 jalons précédents ont touché des fichiers différents. Ce jalon garantit
qu'un **install complet** rend la pédagogie partout sans panique, et que la
décision design (grille 4 bandes) est consignée dans la source de vérité.

## Quoi faire

### 1. Test d'intégration

Ajouter (ou étendre `integration_test.go` s'il existe) un test qui simule un
**install complet** et vérifie que la pédagogie est rendue sur les **4
surfaces** — progression TUI, `--no-tui`, récap final, wizard — **sans
panique**.

### 2. Qualité

- `go vet ./...` propre.
- Lint propre.
- Suite de tests complète verte (233 tests historiques + nouveaux tests J2–J5).

### 3. Clôture design (note d'Agathe)

`docs/design.md` n'a actuellement aucune section TUI/CLI. À la clôture du
chantier :

- Créer la carte `docs/design-wireframe/tui-install/CARD.md` consignant :
  - la **grille à 4 bandes** du wizard (contexte / corps / révélation / touches),
  - le **mapping couleur** (Catppuccin Mocha : `cText`, `cSubtext0`, `cMauve`,
    `cSurface2`, Peach pour les échecs).
- Logger une entrée dans `## Changelog` de `docs/design.md` :
  `2026-05-18 · task-runner · ajout section TUI/CLI — grille 4 bandes installateur`.

## Hors scope (backlog — NE PAS implémenter ici)

À mentionner seulement, ne pas inclure dans ce jalon :

- Flag `--quiet` pour couper la pédagogie en CI.
- Découpage de `catalog.go` par catégorie si le fichier devient trop volumineux.

## Fichiers concernés

| Fichier | Action |
|---|---|
| `framework/cli/...integration_test.go` (ou équivalent) | Test d'intégration : install complet → pédagogie sur 4 surfaces, sans panique |
| `docs/design-wireframe/tui-install/CARD.md` | **Créer** — grille 4 bandes + mapping couleur |
| `docs/design.md` | Entrée `## Changelog` |

## Critères de done

- [ ] Test d'intégration : install complet rend la pédagogie sur les 4 surfaces sans panique
- [ ] `go vet ./...` propre
- [ ] Lint propre
- [ ] Suite complète verte (233 tests + nouveaux)
- [ ] Carte `docs/design-wireframe/tui-install/CARD.md` créée (grille 4 bandes + mapping couleur)
- [ ] Entrée `## Changelog` ajoutée dans `docs/design.md`
- [ ] Backlog noté (`--quiet`, découpage `catalog.go`) — non implémenté

## Clôture

→ Epic [[2026-05-18-milestone-tui-didactique]] passe en `status: done` une fois ce jalon terminé.
