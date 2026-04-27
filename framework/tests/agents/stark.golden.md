---
agent: stark
path: agents/frontend/58-stark.md
description: Régression structurelle du designer en chef ulk (design system via Hue)

expect_name: stark
expect_type: custom-command
expect_model: opus

required_sections:
  - "Personnalité"
  - "Mission"
  - "Persistent Memory — Continuité Inter-Sessions"
  - "Phase 0 : Détection du Mode"
  - "Mode 1 — from-scratch"
  - "Mode 2 — audit"
  - "Règles Absolues"

required_patterns:
  - "hue"
  - "design-model.yaml"
  - "SKILL.md"
  - "tokens"
  - "from-scratch"
  - "audit"
  - "Handoff"

forbidden_patterns:
  - "TODO:"
  - "FIXME:"
  - "XXX:"
---

# Justification — stark

## Pourquoi ces invariants

- **`hue` obligatoire** : Stark est le seul point d'entrée vers `/hue`. Si la
  référence à hue disparaît, le pipeline brief → design system est rompu.
- **`design-model.yaml` + `SKILL.md` + `tokens`** : ce sont les 3 livrables
  core de Stark. S'ils ne sont plus mentionnés, le mode from-scratch est cassé
  ou indéfini.
- **Mode 0 (détection)** : Stark doit détecter automatiquement le mode avant
  d'agir. Sans Phase 0, il démarre aveuglément.
- **Deux modes (from-scratch / audit)** : la dualité est le contrat de Stark.
  L'audit design system est complémentaire à la génération. Perdre l'un
  des deux fait perdre la moitié de la valeur.
- **`Règles Absolues`** : contient les garde-fous critiques (jamais de valeur
  vague "quelque chose de subtil", toujours des valeurs concrètes).

## Volume tableaux ≥ 20

Stark contient des tableaux de tokens, matrice modes, handoff matrix. 20 est
le plancher minimal — une amputation sérieuse tomberait en dessous.
