---
title: J5 — Surface wizard + drill-down module
type: task
status: done
assigned: task-runner
description: Wizard à 4 bandes fixes avec panneau RÉVÉLATION + drill-down 1 niveau (sections → modules) — jalon le plus risqué, porte la checklist de non-régression des 233 tests Go
created: 2026-05-18
edited: 2026-05-18
links:
  - "[[2026-05-18-milestone-tui-didactique]]"
  - "[[2026-05-18-FEAT-tui-didactique-j4-surface-recap-final]]"
  - "[[2026-05-18-FEAT-tui-didactique-j6-integration]]"
priority: medium
effort: L
tags: [ulk, cli-go, tui, pedagogy, wizard, drill-down]
---

# J5 — Surface wizard + drill-down module

**TUI-DIDACTIQUE-J5** · [P1]

Cinquième jalon du chantier didactique (epic
[[2026-05-18-milestone-tui-didactique]]) — **le plus risqué**. Refonte du
wizard interactif en grille à 4 bandes fixes avec un panneau d'explication
permanent et un drill-down à un seul niveau.

**Dépend de** : [[2026-05-18-FEAT-tui-didactique-j4-surface-recap-final]].

## Décision d'arbitrage (Bruce) — contexte de ce jalon

Désaccord tranché : **Tony** voulait un panneau de détail au **niveau SECTION**
(préserve le wizard 3-étapes plat, moins risqué). **Agathe** voulait un
**drill-down au niveau MODULE**. **Bruce a tranché pour le drill-down MODULE**,
car la pédagogie « riche » validée par l'utilisateur exige le niveau module.

> **Conséquence directe** : ce jalon porte une **checklist de non-régression
> des 233 tests Go**. Le wizard est la surface la plus testée — toute
> modification de transition de step est critique.

## Pourquoi

Le wizard est le moment de choix. Un panneau d'explication fixe qui reflète
le module sous le curseur permet de décider en connaissance de cause, sans
quitter l'écran.

## Quoi faire

### 1. Grille à 4 bandes FIXES

`framework/cli/tui/wizard.go` — réorganiser le rendu en 4 bandes :

| Bande | Contenu |
|---|---|
| **Bande 1 — contexte** | Titre de l'étape + fil d'ariane + jauge |
| **Bande 2 — corps** | Liste scrollable (sections ou modules) |
| **Bande 3 — RÉVÉLATION** | Panneau d'explication **fixe** (4 lignes) en bas, reflète le curseur. Ne **surgit JAMAIS** — toujours présent |
| **Bande 4 — touches** | Raccourcis clavier |

### 2. Drill-down — 1 SEUL niveau

- **Étape 2a — Sections** : coche des sections **entières**.
- **Étape 2b — Modules** : entrée via `→` sur une section, modules listés un
  par un, chacun avec sa `Pedagogy` dans la Bande 3.
- Le **Profil Rapide ne descend jamais en 2b** (reste au niveau section).

### 3. Bande 3 — contenu

Affiche **3 étiquettes alignées** :

- « À quoi ça sert » → `Pedagogy.Why`
- « Débloque » → `Pedagogy.Unlocks`
- « Sans lui » → `Pedagogy.Without`

### 4. Curseur vs sélection — deux glyphes, deux couleurs

| Rôle | Glyphe | Couleur |
|---|---|---|
| Curseur (position) | `▸` | `cMauve` |
| Sélection | `●` / `◐` / `○` | `cGreen` / `cYellow` / `cOverlay0` |

Deux informations distinctes → deux glyphes distincts. Ne pas les confondre.

### 5. Couleurs — palette Catppuccin Mocha existante, AUCUNE nouvelle

| Élément | Couleur |
|---|---|
| Label de module | `cText` |
| Étiquettes Bande 3 | `cSubtext0` |
| Valeur de l'explication | `cText` |
| Agents cités dans « Débloque » | `cMauve` |
| Bordure Bande 3 | `cSurface2` |

### 6. Indicateur d'overflow

Si la liste dépasse la hauteur de la Bande 2 : afficher
`⋯ N modules de plus — ↓`.

### 7. Helpers troncature/wrap (optionnel)

Si besoin, créer `framework/cli/tui/detail.go` pour les helpers de
troncature / wrap de texte.

## CHECKLIST DE NON-RÉGRESSION (obligatoire, avant de coder)

1. **Recenser** tous les tests de `wizard_test.go` à snapshot strict **avant**
   de toucher au code.
2. Identifier les **tests de transition de step** — ce sont les plus critiques
   (le drill-down ajoute une étape 2a→2b).
3. Mettre à jour les attendus **jalon par jalon**, jamais en bloc.
4. Vérifier que les 233 tests Go passent à la fin.

## Fichiers concernés

| Fichier | Action |
|---|---|
| `framework/cli/tui/wizard.go` | Grille 4 bandes, drill-down 2a/2b, glyphes curseur/sélection, couleurs, overflow |
| `framework/cli/tui/detail.go` | **Créer (optionnel)** — helpers troncature/wrap |
| `framework/cli/tui/wizard_test.go` | Recensement snapshot strict + mise à jour des attendus + tests navigation section/module |

## Critères de done

- [ ] Checklist de non-régression : tests `wizard_test.go` recensés avant codage
- [ ] Grille à 4 bandes fixes ; Bande 3 (RÉVÉLATION) toujours présente, ne surgit jamais
- [ ] Drill-down 1 niveau : étape 2a sections → étape 2b modules via `→`
- [ ] Profil Rapide ne descend jamais en 2b
- [ ] Bande 3 affiche 3 étiquettes : « À quoi ça sert » / « Débloque » / « Sans lui »
- [ ] Curseur `▸` (cMauve) distinct de la sélection `●`/`◐`/`○` (cGreen/cYellow/cOverlay0)
- [ ] Couleurs issues de la palette Catppuccin Mocha existante, aucune nouvelle
- [ ] Indicateur d'overflow `⋯ N modules de plus — ↓` quand la liste dépasse
- [ ] `wizard_test.go` étendu : navigation section/module → `View()` contient la pédagogie
- [ ] Les 233 tests Go passent

## Suite

→ [[2026-05-18-FEAT-tui-didactique-j6-integration]] (intégration finale + clôture)
