---
title: Spike alekspetrov/navigator — portage skills + patterns
type: task
status: done
completed: 2026-05-23
assigned: task-runner
description: Porter 5/29 skills + 2 patterns navigator vers ulk — ratio doc loadable/lue, confidence scoring, drift detection
created: 2026-05-18
edited: 2026-05-18
links: []
priority: medium
effort: M
tags: [ulk, skills, community, context-engineering, memory]
---

# Spike alekspetrov/navigator — portage skills + patterns

**ULK-280**

Verdict spike préalable : **ADOPT-PARTIAL** — 5/29 skills + 2 patterns à porter. Claims marketing "92% token savings" non reproductibles (strawman lazy vs eager load). Spike : `docs/research/spike-navigator-skills.md`.

## Phases de portage

### Phase 1 — Quick wins

- [ ] Ratio doc loadable/lue dans accountability (`.ulk-reports/read-coverage.jsonl`) — inspiré nav-stats
- [ ] Doc auto-invoke NL Bruce (détection intention → chargement doc pertinente)

### Phase 2 — Memory

- [ ] Confidence scoring sur lovecraft : decay 1%/sem, boost +5%/usage, cap +25%
- [ ] Drift detection dans gandalf : ≥2 corrections même sujet → flag

### Phase 3 — Session

- [ ] Markers intra-session
- [ ] Stagnation detection dans task-runner
- [ ] Auto-learn préférences user

## Critères de done

- [ ] Phase 1 implémentée + testée
- [ ] Phase 2 implémentée dans lovecraft + gandalf
- [ ] Phase 3 définie (peut rester backlog si effort > prévu)
- [ ] `docs/research/spike-navigator-skills.md` mis à jour avec résultats réels
