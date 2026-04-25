---
title: "Shared Checklists (Addy Osmani import)"
source: addyosmani/agent-skills
upstream-license: MIT
upstream-author: Addy Osmani
upstream-url: https://github.com/addyosmani/agent-skills
imported: 2026-04-09
imported-by: ulk ULK-048 phase 3 PR#1
---

# Shared Checklists — `_shared/checklists/`

Checklists tactiques importées depuis [addyosmani/agent-skills](https://github.com/addyosmani/agent-skills) (`references/`). Utilisées par les agents d'audit ulk pour standardiser les vérifications quantitatives.

## Inventaire

| Fichier | Source upstream | Cible(s) ulk |
|---|---|---|
| `accessibility-checklist.md` | `references/accessibility-checklist.md` | `06-a11y-auditor.md`, `15-frontend/02-frontend-qa.md` |
| `performance-checklist.md` | `references/performance-checklist.md` | `07-perf-auditor.md`, `45-sargeras.md` |
| `security-checklist.md` | `references/security-checklist.md` | `45-sargeras.md`, `_shared/auditor-base.md` |
| `testing-patterns.md` | `references/testing-patterns.md` | `12-test/unit.md`, `12-test/e2e.md`, `04-task-runner.md` |

## Convention d'import

Tous les fichiers sont **verbatim** (pas de modification du contenu upstream). Chaque fichier porte un frontmatter YAML avec la provenance. Les modifications ulk futures sont annotées explicitement avec `[ulk]` en ligne.

## Usage depuis un agent

```markdown
> **Checklist de référence** : voir `agents/_shared/checklists/performance-checklist.md`
> (Source: addyosmani/agent-skills, MIT, import 2026-04-09)
```

## Licence

Upstream MIT. Crédit Addy Osmani dans `site/credits.md`. Ces fichiers sont re-distribués sous la licence ulk (MIT) avec attribution préservée dans chaque header.

## Contexte

Voir `docs/analysis/addyosmani-skills-eval-2026-04.md` pour la cartographie complète et l'évaluation qui a mené à cet import (ticket ULK-048, phase 3 PR#1).
