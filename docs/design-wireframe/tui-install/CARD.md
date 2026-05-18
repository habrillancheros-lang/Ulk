---
title: TUI installateur — grille 4 bandes du wizard
type: wireframe
assigned: task-runner
description: Anatomie du wizard `ulk install` — grille à 4 bandes (contexte / corps / révélation / touches) + mapping couleur Catppuccin Mocha
created: 2026-05-18
edited: 2026-05-18
links:
  - "[[2026-05-18-FEAT-tui-didactique-j6-integration]]"
tags: [ulk, design, tui, cli, wireframe, pedagogy]
---

# TUI installateur — grille 4 bandes du wizard

Carte wireframe du chantier *« rendre `ulk install` didactique »* (jalons
J1→J6). Consigne l'anatomie de l'écran wizard tel que rendu par `tui/wizard.go`
et le mapping couleur partagé par les quatre surfaces pédagogiques de
l'installateur (progression TUI, `--no-tui`, récap final, wizard).

## Surface concernée

`ulk install` — wizard interactif (`framework/cli/tui/wizard.go`,
`tui/progress.go`, `tui/screens.go`, `tui/detail.go`). Largeur cible ~80–110
colonnes ; toutes les largeurs sont dérivées de `m.width` au moment du rendu,
jamais codées en dur.

## Grille à 4 bandes

L'écran wizard se lit toujours de haut en bas en quatre bandes de hauteur
stable. Le panneau RÉVÉLATION (bande 3) ne surgit jamais et ne se déplace
jamais — seul son contenu change selon le curseur.

```
┌──────────────────────────────────────────────────────────────┐
│ Bande 1 — CONTEXTE                                            │
│   ulk  /  Modules                          ← titre + section  │
│   Sections  ›  Modules  ›  Confirmation     ← fil d'ariane     │
│   ●  ─  ─                                   ← jauge 3 points   │
│   ────────────────────────────────────────  ← divider         │
├──────────────────────────────────────────────────────────────┤
│ Bande 2 — CORPS (liste scrollable)                            │
│   ▸ ●  swift-skills                                           │
│     ◐  context-audit                                          │
│     ○  obscura                                                │
│         ⋯ 4 module(s) de plus — ↓          ← overflow         │
├──────────────────────────────────────────────────────────────┤
│ Bande 3 — RÉVÉLATION (panneau fixe, bordé)                    │
│   ╭────────────────────────────────────────────────────────╮ │
│   │ RÉVÉLATION   swift-skills                               │ │
│   │ À quoi ça sert  Sept skills d'expertise Swift…          │ │
│   │ Débloque        Agent steve : architecture Apple native │ │
│   │ Sans lui        Steve génère du code sans guidage…      │ │
│   ╰────────────────────────────────────────────────────────╯ │
├──────────────────────────────────────────────────────────────┤
│ Bande 4 — TOUCHES                                             │
│   ↑↓ naviguer   space toggle   → détailler   enter confirmer  │
└──────────────────────────────────────────────────────────────┘
```

### Bande 1 — contexte

Titre `ulk  /  <étape>`, fil d'ariane des étapes Avancé (`Sections ›
Modules › Confirmation`), jauge à 3 points (`● ─ ─`) où le point plein marque
l'étape courante, puis un divider pleine largeur. Hauteur fixe.

### Bande 2 — corps

Liste scrollable (sections en étape 2a, modules en étape 2b). Chaque ligne :
curseur `▸` + coche d'état + label. Un indicateur d'overflow
(`⋯ N module(s) de plus — ↓`) apparaît quand la liste dépasse le viewport.

### Bande 3 — RÉVÉLATION

Panneau **fixe** en bas, **toujours rendu** (même quand la pédagogie est vide :
un `—` atténué tient la place). Une ligne de titre `RÉVÉLATION <élément>` puis
trois étiquettes alignées sur `revealTagWidth` (16 colonnes) :

| Étiquette | Champ `installer.Pedagogy` |
|---|---|
| À quoi ça sert | `Why` |
| Débloque | `Unlocks` (noms d'agents mis en valeur) |
| Sans lui | `Without` |

Hauteur constante : cadre + 1 ligne de titre + 3 lignes d'étiquettes. Le
contenu est tronqué à la largeur utile (`truncateRunes`, jamais en milieu de
rune accentuée).

### Bande 4 — touches

Barre d'aide contextuelle : raccourcis clavier de l'étape courante, rendus en
pastilles (`renderHelpBar`).

## Mapping couleur — Catppuccin Mocha

Palette définie dans `tui/wizard.go` (constantes `c*`). Rôles :

| Élément | Token | Hex | Notes |
|---|---|---|---|
| Label / valeur de panneau | `cText` | `#DADDE2` | texte primaire |
| Étiquettes (« À quoi ça sert »…) | `cSubtext0` | `#ACB2BE` | texte secondaire |
| Valeurs pédagogiques | `cText` | `#DADDE2` | corps de la révélation |
| Agents cités (dans « Débloque ») | `cMauve` | `#74ADE8` | accent de marque |
| Bordure du panneau | `cSurface2` | `#A9AFBC` | cadre `RoundedBorder` |
| Curseur `▸` | `cMauve` | `#74ADE8` | gras |
| Coche pleine `●` | `cGreen` | `#A1C181` | section/module activé |
| Coche partielle `◐` | `cYellow` | `#DEC184` | section partiellement activée |
| Coche vide `○` | `cOverlay0` | `#A9AFBC` | inactif / atténué |
| Échecs (« À noter ») | `cPeach` | — | récap final, jamais masqué |

Règle : la couleur ne porte jamais seule l'information — chaque coche combine
glyphe (`●`/`◐`/`○`) et couleur, conformément à la section *Do's and Don'ts*
de [[DESIGN]].

## Surfaces sœurs (même mapping couleur)

La grille 4 bandes est propre au wizard, mais le mapping couleur et le triptyque
pédagogique (`Why` / `Unlocks` / `Without`) sont partagés par :

- **progression TUI** (`progressModel`) — `Why` rendu en ligne sous le module
  courant (`cSubtext0` italique), avec un plancher d'affichage de 1,2 s ;
- **`--no-tui`** (`ProgressPrinter`) — `Why` imprimé en ligne `↳` atténuée ;
- **récap final** (`PrintDone`) — section « Ce que vous venez de débloquer »
  groupée en 3 familles, échecs en `cPeach`.

## Anti-régression

Le test d'intégration `tui/pedagogy_integration_test.go`
(`TestPedagogyRenderedOnAllFourSurfaces`) vérifie que la pédagogie est rendue
sur les quatre surfaces sans panique. Toute régression de l'une des bandes ou
d'une surface sœur fait échouer ce test.

## Hors scope (backlog)

- Flag `--quiet` pour couper la pédagogie en CI.
- Découpage de `catalog.go` par catégorie si le fichier devient trop volumineux.
