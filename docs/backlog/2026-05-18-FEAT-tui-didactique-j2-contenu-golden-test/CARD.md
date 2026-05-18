---
title: J2 — Contenu des 46 modules + golden test
type: task
status: done
assigned: task-runner
description: Renseigner le champ pedagogy sur les ~46 entrées de catalog.go (~138 chaînes Why/Unlocks/Without) + golden test anti-dérive pedagogy_test.go
created: 2026-05-18
edited: 2026-05-18
links:
  - "[[2026-05-18-milestone-tui-didactique]]"
  - "[[2026-05-18-FEAT-tui-didactique-j1-modele-pedagogy]]"
  - "[[2026-05-18-FEAT-tui-didactique-j3-surface-progression]]"
priority: high
effort: M
tags: [ulk, cli-go, tui, pedagogy, content, test]
---

# J2 — Contenu des 46 modules + golden test

**TUI-DIDACTIQUE-J2** · [P0]

Deuxième jalon du chantier didactique (epic
[[2026-05-18-milestone-tui-didactique]]). J1 a créé le contenant `Pedagogy`
(vide) ; ce jalon le **remplit** pour tous les modules et pose un **verrou
anti-dérive** (golden test) qui garantit qu'aucun futur module ne sera ajouté
sans pédagogie.

**Dépend de** : [[2026-05-18-FEAT-tui-didactique-j1-modele-pedagogy]] (struct `Pedagogy` doit exister).

## Pourquoi

Sans contenu, le modèle de J1 reste inerte. Et sans golden test, un module
ajouté plus tard arriverait avec une pédagogie vide → trou silencieux dans
l'UX. Le test ferme cette porte définitivement.

## Quoi faire

### 1. Renseigner `pedagogy:` sur les ~46 modules

Dans `framework/cli/internal/installer/catalog.go`, renseigner le champ
`pedagogy` sur les ~46 entrées de modules (~138 chaînes courtes au total :
Why + Unlocks + Without par module).

**Matière première** pour rédiger les phrases :

| Source | Usage |
|---|---|
| `framework/tools/cli-registry.json` (champ `note` par outil) | base du `Why` pour les modules CLI |
| `CLAUDE.md` (sections « Skills » et « Agent System ») | `Unlocks` — agents/workflows débloqués |
| Champ `description` actuel des modules dans `catalog.go` | reformulation courte pour `Why`/`Without` |

> Les phrases doivent être **courtes** : elles seront rendues sur ~80 colonnes
> en TUI. Caler la longueur exacte avec les bornes du test ci-dessous.

### 2. Créer le golden test `pedagogy_test.go`

Créer `framework/cli/internal/installer/pedagogy_test.go` :

- **Test de complétude** : itérer `installer.All` et échouer si un module a
  `Pedagogy().Why == ""`. C'est le verrou anti-dérive — tout nouveau module
  sans `Why` casse la CI.
- **Test de bornes de longueur** : vérifier que `Why`, `Unlocks` et `Without`
  ne dépassent pas une longueur max (à caler avec la largeur de rendu, viser
  ~80 colonnes — fixer la constante dans le test et l'utiliser en J3/J5).

## Fichiers concernés

| Fichier | Action |
|---|---|
| `framework/cli/internal/installer/catalog.go` | Renseigner `pedagogy:` sur ~46 modules |
| `framework/cli/internal/installer/pedagogy_test.go` | **Créer** — golden test complétude + bornes longueur |

## Critères de done

- [ ] Les ~46 modules de `catalog.go` ont un `pedagogy` non vide (`Why` renseigné partout)
- [ ] `pedagogy_test.go` créé : test de complétude (`Why != ""` sur tout `installer.All`)
- [ ] `pedagogy_test.go` : test de bornes de longueur Why/Unlocks/Without
- [ ] `go test ./...` vert (golden test inclus)
- [ ] Verrou anti-dérive en place — un module sans `Why` fait échouer la CI

## Suite

→ [[2026-05-18-FEAT-tui-didactique-j3-surface-progression]] (rendu sur progression + no-tui + fast)
