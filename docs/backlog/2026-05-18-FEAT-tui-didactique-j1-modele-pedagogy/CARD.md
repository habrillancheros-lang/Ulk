---
title: J1 — Modèle de données Pedagogy
type: task
status: done
assigned: task-runner
description: Étendre la struct base de l'installateur Go avec un champ Pedagogy (Why/Unlocks/Without) + accesseur + interface Installable — fondation du chantier didactique
created: 2026-05-18
edited: 2026-05-18
links:
  - "[[2026-05-18-milestone-tui-didactique]]"
  - "[[2026-05-18-FEAT-tui-didactique-j2-contenu-golden-test]]"
priority: high
effort: S
tags: [ulk, cli-go, tui, pedagogy, model]
---

# J1 — Modèle de données Pedagogy

**TUI-DIDACTIQUE-J1** · [P0]

Premier jalon du chantier « rendre `ulk install` didactique » (epic
[[2026-05-18-milestone-tui-didactique]]). Pose le **modèle de données** sur
lequel reposent les 5 jalons suivants. Aucune surface n'est encore modifiée —
ce jalon est purement structurel et ne doit produire **aucune régression**.

## Pourquoi

L'installateur ulk affiche *quoi* est installé mais jamais *pourquoi*. Pour
rendre chaque module pédagogique, il faut d'abord lui attacher trois phrases
courtes. Ce jalon crée le contenant (vide) ; J2 le remplit.

## Quoi faire

### 1. Définir la struct `Pedagogy`

Dans `framework/cli/internal/installer/base.go`, ajouter :

```go
type Pedagogy struct {
    Why     string // à quoi ça sert — 1 phrase courte
    Unlocks string // quel agent/workflow ça débloque
    Without string // le coût de l'absence
}
```

### 2. Étendre la struct `base`

Ajouter un champ `pedagogy Pedagogy` à la struct `base`
(`framework/cli/internal/installer/base.go`).

### 3. Accesseur sur `base`

Ajouter la méthode `Pedagogy() Pedagogy` sur `base` qui retourne le champ.

### 4. Étendre l'interface `Installable`

Dans `framework/cli/internal/installer/module.go`, ajouter `Pedagogy() Pedagogy`
à l'interface `Installable`.

> **Point clé — zéro module concret à modifier** : tous les modules embarquent
> `base`. L'ajout de l'accesseur sur `base` fait que chaque module hérite
> `Pedagogy()` **gratuitement** via l'embed. Ne PAS toucher aux modules
> concrets dans ce jalon.

## Fichiers concernés

| Fichier | Action |
|---|---|
| `framework/cli/internal/installer/base.go` | Ajouter struct `Pedagogy` + champ `pedagogy` + accesseur `Pedagogy()` |
| `framework/cli/internal/installer/module.go` | Ajouter `Pedagogy() Pedagogy` à l'interface `Installable` |

## Critères de done

- [ ] Struct `Pedagogy{Why, Unlocks, Without string}` définie dans `base.go`
- [ ] Champ `pedagogy Pedagogy` ajouté à la struct `base`
- [ ] Accesseur `Pedagogy() Pedagogy` sur `base`
- [ ] Méthode `Pedagogy() Pedagogy` ajoutée à l'interface `Installable` dans `module.go`
- [ ] Aucun module concret modifié (héritage via embed de `base`)
- [ ] `go build ./...` passe
- [ ] Les 233 tests Go passent (champs `pedagogy` vides = pas de régression)

## Suite

→ [[2026-05-18-FEAT-tui-didactique-j2-contenu-golden-test]] (renseigner le contenu + golden test)
