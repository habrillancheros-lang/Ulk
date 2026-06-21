---
title: Milestone — ulk v7
type: milestone
status: done
completed: 2026-06-21
assigned: bruce
description: Trois chantiers structurants — Multi-LLM v2 (Gemini natif, locaux), intégration GCP/Vertex AI, refonte architecture agents v2
created: 2026-06-14
edited: 2026-06-14
links:
  - "[[2026-06-14-FEAT-multi-llm-v2]]"
  - "[[2026-06-14-FEAT-gcp-vertex]]"
  - "[[2026-06-14-ARCH-agents-v2]]"
priority: high
effort: XL
tags: [ulk, v7, milestone, multi-llm, gcp, agents]
spec: v7
---

# Milestone — ulk v7

> Trois axes : élargir le support multi-LLM, ancrer ulk dans l'écosystème GCP/Vertex AI,
> et refondre l'architecture du roster agents pour le rendre plus durable et catégorisé.

## Chantiers

```
Multi-LLM v2  ──────────────────────────────────┐
GCP / Vertex AI  ───────────────────────────────┤  parallèles
Architecture agents v2  ────────────────────────┘
```

Les trois chantiers sont indépendants et peuvent avancer en parallèle.

## Cartes

- [ ] Multi-LLM v2 · [[2026-06-14-FEAT-multi-llm-v2]]
- [ ] GCP / Vertex AI · [[2026-06-14-FEAT-gcp-vertex]]
- [ ] Architecture agents v2 · [[2026-06-14-ARCH-agents-v2]]

## Critères de done (milestone)

- [ ] Les 3 cartes en `status: done`
- [ ] `CHANGELOG.md` v7 rédigé
- [ ] `ulk --version` retourne 7.0.0
- [ ] Tests Go + Node verts
- [ ] `registry.json` régénéré
