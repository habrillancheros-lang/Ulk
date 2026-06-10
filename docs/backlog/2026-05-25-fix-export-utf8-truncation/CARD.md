---
title: "fix(export): troncature UTF-8 rune-safe dans buildAgentsMD"
type: fix
status: done
completed: 2026-05-25
priority: critical
created: 2026-05-25
edited: 2026-06-04
source: docs/reports/audit-summary-20260525.md (C1)
---

# fix(export): troncature UTF-8 rune-safe

## Problème

`framework/cli/cmd/export.go:170,173` tronque `desc[:87]` et `inv[:37]` au **byte**, pas au **rune**. Sur l'agent `frodo` (invocation contenant « générationnel »), la coupe tombe au milieu d'un `é` (`0xC3 0xA9`) → `U+FFFD` dans `AGENTS.md`. Les tests passent car aucun n'inspecte le contenu tronqué.

## Tasks

- [x] Remplacer la troncature byte par une troncature rune-safe (`[]rune(s)[:n]`) dans `buildAgentsMD`
- [x] Ajouter un test qui vérifie que la sortie est de l'UTF-8 valide (`utf8.ValidString`) sur un agent à description accentuée (frodo)
- [x] Régénérer `AGENTS.md` et vérifier l'absence de `�`

## Requirements

- Aucune description/invocation tronquée ne doit produire d'UTF-8 invalide
- La limite de longueur visuelle reste ~90 / ~40 caractères
