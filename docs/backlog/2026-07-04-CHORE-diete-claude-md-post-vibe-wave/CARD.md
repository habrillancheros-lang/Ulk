---
title: Diète CLAUDE.md < 2500 tokens — mesurer APRÈS le merge Wave Vibe
type: chore
status: todo
assigned: task-runner
description: Finding P2 du sargeras 2026-07-04 (Doc 7/10, −0.5) — CLAUDE.md ≈ 4194 tokens vs budget projet < 2500 (+68%, +989 tok depuis le 2026-06-10, en dérive). La Wave Vibe (W1–W5) retire déjà les sections Gemini/Vertex/Codex — MESURER après le merge de feat/vibe-wave avant de couper, puis déporter les catalogues résiduels vers install-reference.md.
created: 2026-07-04
edited: 2026-07-04
links:
  - "[[2026-07-04-milestone-vibe-wave]]"
priority: medium
effort: S
tags: [claude-md, tokens, doc, sargeras, vibe-wave]
---

# Diète CLAUDE.md

Source : `docs/audits/sargeras-2026-07-04.md` § 9 Documentation (P2, top action #3).

## Séquencement impératif

1. **Attendre le merge de `feat/vibe-wave`** (W1–W5) — la purge Gemini/Vertex/Codex
   allège déjà §Multi-LLM et §Skills.
2. Re-mesurer le poids réel post-merge.
3. Couper ce qui dépasse encore : déporter les catalogues (Skills, options
   d'install, tables de mapping) vers `.claude/rules/install-reference.md`.
   Outils candidats : `/claude-md-improver` (skill officielle) · `/caveman`.

## Critères de done

- [ ] Mesure post-Wave documentée dans la carte (baseline)
- [ ] CLAUDE.md < 2 500 tokens (hors @-imports)
- [ ] Aucune info supprimée sans nouveau point de chute (déport, pas perte)
- [ ] `check-doc-counts.cjs` vert après refonte
