---
title: J3 — Surfaces progression + no-tui + fast
type: task
status: done
assigned: task-runner
description: Câbler la pédagogie sur la barre de progression TUI, le mode --no-tui et le mode --fast (flag --explain à créer) — inclut l'audit du matching StepMsg.Step ↔ clé module
created: 2026-05-18
edited: 2026-05-18
links:
  - "[[2026-05-18-milestone-tui-didactique]]"
  - "[[2026-05-18-FEAT-tui-didactique-j2-contenu-golden-test]]"
  - "[[2026-05-18-FEAT-tui-didactique-j4-surface-recap-final]]"
priority: high
effort: M
tags: [ulk, cli-go, tui, pedagogy, progress]
---

# J3 — Surfaces progression + no-tui + fast

**TUI-DIDACTIQUE-J3** · [P0]

Troisième jalon du chantier didactique (epic
[[2026-05-18-milestone-tui-didactique]]). Première surface visible :
pendant l'installation, chaque module en cours affiche son `Why`.

**Dépend de** : [[2026-05-18-FEAT-tui-didactique-j2-contenu-golden-test]] (le contenu `pedagogy` doit être renseigné).

## Pourquoi

L'installation est le premier moment où l'utilisateur voit défiler les
modules. Afficher le `Why` du module en cours transforme une barre de
progression muette en mini-cours.

## RISQUE #1 — à lever EN PREMIER dans cette carte

Avant d'écrire le moindre rendu : **auditer tous les `ctx.progress(...)`** dans
`framework/cli/internal/installer/*.go` pour vérifier que le `StepMsg.Step`
émis matche bien une `key` de module.

- Si **oui** → le lookup `pedagogy[step]` fonctionnera directement.
- Si **non** → deux options : (a) normaliser l'émission sur `m.Key()`, ou
  (b) passer la pédagogie via un champ `Why` ajouté à `StepMsg`.

Ne pas avancer sur le rendu tant que ce point n'est pas tranché.

## Quoi faire

### 1. Barre de progression TUI — `framework/cli/tui/progress.go`

- Changer la signature : `NewProgressModel(total)` → `NewProgressModel(total, pedagogy map[string]Pedagogy)`.
- À la réception d'un `StepMsg`, faire un lookup `pedagogy[step]` et afficher
  le `Why` du module en cours.

### 2. Mode `--no-tui` — `framework/cli/tui/fast.go`

- `ProgressPrinter` : `NewProgressPrinter(total)` → `NewProgressPrinter(total, pedagogy)`.
- La méthode `Step` imprime une **ligne pédagogique compacte** (une ligne par module).

### 3. Câblage — `framework/cli/cmd/install.go`

- Ajouter un helper `buildPedagogyMap()` qui construit la `map[string]Pedagogy`
  depuis `installer.All`.
- Passer cette map à `RunInstallProgress` (TUI) et `NewProgressPrinter` (no-tui).

### 4. Mode `--fast` + flag `--explain`

- Créer le flag `--explain` (n'existe pas encore).
- Dégradé de densité d'affichage :
  - **TUI** = rendu riche (Why du module courant)
  - **`--no-tui`** = une ligne pédagogique par module
  - **`--fast`** = muet, **sauf** si `--explain` est passé

### Contrainte UX (Agathe)

Plancher d'affichage **≥ 1,2 s par micro-explication** en mode TUI — sinon les
explications clignotent et deviennent illisibles sur une install rapide.

## Fichiers concernés

| Fichier | Action |
|---|---|
| `framework/cli/internal/installer/*.go` | Audit `ctx.progress(...)` — RISQUE #1 |
| `framework/cli/tui/progress.go` | `NewProgressModel` + lookup `pedagogy` + rendu `Why` |
| `framework/cli/tui/fast.go` | `NewProgressPrinter(total, pedagogy)` + ligne compacte |
| `framework/cli/cmd/install.go` | `buildPedagogyMap()` + câblage + flag `--explain` |
| `framework/cli/tui/progress_test.go` | Étendre — StepMsg clé connue → `View()` contient le `Why` |

## Critères de done

- [ ] RISQUE #1 levé : `StepMsg.Step` matche les clés modules (ou normalisation/champ `Why` appliquée)
- [ ] `NewProgressModel` accepte `pedagogy map[string]Pedagogy` et affiche le `Why`
- [ ] `ProgressPrinter` (mode `--no-tui`) imprime une ligne pédagogique par module
- [ ] `buildPedagogyMap()` dans `install.go`, passé aux deux surfaces
- [ ] Flag `--explain` créé ; `--fast` muet sauf `--explain`
- [ ] Plancher d'affichage ≥ 1,2 s par micro-explication en TUI
- [ ] `progress_test.go` étendu : StepMsg clé connue → `View()` contient le `Why`
- [ ] `go test ./...` vert

## Suite

→ [[2026-05-18-FEAT-tui-didactique-j4-surface-recap-final]] (récapitulatif final)
