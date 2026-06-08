---
title: ulk init — abaisser la barrière d'entrée
type: feature
status: todo
assigned: tony
description: La barrière d'entrée est le talon d'Achille d'ulk (CLAUDE.md ~300 lignes, ~40 flags d'install, 171 agents exposés d'emblée). Un `ulk init` interactif qui pose 3 questions et installe le sous-ensemble pertinent.
created: 2026-06-01
edited: 2026-06-01
links:
  - "[[2026-06-01-milestone-consolidation-maturite]]"
  - "[[2026-06-01-FEAT-agent-usage-stats]]"
  - "[[2026-05-18-milestone-tui-didactique]]"
priority: medium
effort: L
tags: [ulk, cli, onboarding, ux, wizard, adoption]
---

# ulk init — abaisser la barrière d'entrée

**CONSOLIDATION-4** · [P1] · 🟠 warning

Chantier de l'epic [[2026-06-01-milestone-consolidation-maturite]].

## Pourquoi

Le vrai talon d'Achille d'ulk vs un framework Python (`pip install`) : la courbe
d'entrée. Comprendre une `CLAUDE.md` de ~300 lignes, choisir parmi ~40 flags
`--with-*` et naviguer 171 agents avant d'avoir produit quoi que ce soit, c'est
un outil d'expert, pas un quickstart. « Mieux » suppose adoption — et l'adoption
meurt au premier `./install.sh --help`.

Ce chantier capitalise sur le travail déjà fait : le wizard interactif
(`framework/cli/tui/wizard.go`) et l'epic TUI didactique
[[2026-05-18-milestone-tui-didactique]] (chaque module explique *pourquoi*).

## Quoi faire

### 1. `ulk init` — onboarding par intention, pas par catalogue

```
ulk init
```

3 questions maximum, qui mappent vers un profil d'install :

1. **Tu fais quoi ?** web · mobile · backend/CLI · design · docs
2. **Tu veux l'optimisation tokens agressive ?** oui (RTK + caveman + session
   lock + symbols) / non
3. **Cloud ou local ?** managed agents · machine locale

→ Résout un sous-ensemble cohérent de modules/agents au lieu d'exposer tout.

### 2. Profils prédéfinis

- Définir 4-5 profils (`web`, `mobile`, `minimal`, `full`, `token-saver`) comme
  presets de flags dans le CLI Go.
- `ulk init --profile web` pour le mode non-interactif / CI.

### 3. Surface l'essentiel d'abord

- Ne présenter au premier run que les ~10 agents cœur (bruce, godspeed,
  task-runner, 2b3, shuri…), le reste en « advanced ».
- S'appuie sur la consolidation #1 : ne proposer que des agents vivants.

## Critères d'acceptation

- [ ] `ulk init` interactif livré (3 questions max → profil)
- [ ] 4-5 profils prédéfinis avec `--profile <name>` non-interactif
- [ ] Premier run n'expose que le cœur ; reste accessible via mode advanced
- [ ] Tests Go (`framework/cli/`) sur la résolution profil → modules
- [ ] README / site documentent `ulk init` comme **le** point d'entrée recommandé
- [ ] Cohérence avec la TUI didactique (chaque module garde son *pourquoi*)

## Notes

Dépend de #1 (consolidation) : inutile de bâtir un onboarding propre par-dessus
171 agents dont la moitié dort. Faire la soustraction d'abord.

> **Priorisation epic** : ce chantier passe **au-dessus** de tout nouvel agent.
> La règle d'or « un entre = un sort » s'applique.
