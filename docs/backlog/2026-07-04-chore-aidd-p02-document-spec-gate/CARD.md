---
title: "AIDD P02 — Documenter quand activer gate: spec-required dans les nouveaux projets"
type: chore
status: todo
created: 2026-07-04
edited: 2026-07-04
description: "Gap #6 audit AIDD — le HARD-GATE spec→code est un arbitrage documenté, mais les nouveaux projets ne savent pas quand l'activer."
priority: P3
effort: XS
tags: [ulk, aidd, docs]
---

# AIDD P02 — Documenter quand activer `gate: spec-required` dans les nouveaux projets

## Contexte

Carte fille de l'audit `docs/audits/aidd-alignment-2026-07-04.md` (issue #232), gap #6 (Style).

**P02 Start from a clear spec 🟢 avec réserve** — le HARD-GATE spec→code est opt-in défaut
OFF (`faru-protocol.md:474-526`, arbitrage vitesse/rigueur documenté). Manque : le CLAUDE.md
généré pour les nouveaux projets ne dit pas *quand* l'activer.

## Tâches

- [ ] Ajouter dans le CLAUDE.md généré des nouveaux projets (bootstrap bruce/shuri) 2-3 lignes : activer `gate: spec-required` pour les projets critiques, les équipes > 1, ou quand l'édition ad-hoc hors pipeline devient fréquente

## Definition of Done

- Un nouveau projet bootstrappé voit le critère d'activation du gate dans son CLAUDE.md
