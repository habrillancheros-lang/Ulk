---
title: caveman-shrink — mesure gain réel post-merge
type: task
status: todo
assigned: task-runner
description: Mesurer le delta cache write sur 7 jours après activation caveman-shrink — confirmer ou invalider l'estimation -3 à -7% budget total
created: 2026-05-18
edited: 2026-05-18
links: []
priority: high
effort: S
tags: [ulk, tokens, caveman-shrink, mcp, measure]
---

# caveman-shrink — mesure gain réel post-merge

**SPIKE-006-FOLLOWUP** · [P1]

Feature livrée (PR #160) : module installer `--with-caveman-shrink`, wrapper bash `framework/tools/caveman-shrink-wrap.sh`, protocole `_shared/caveman-shrink-protocol.md`, doc CLAUDE.md + install-reference.md.

## Reste à faire

1. **Wrap les MCP encore actifs** après application TOK-006 (Figma seul si CLIs natives `gh`/`vercel`/`notion`/`linear.sh` couvrent le reste)
2. **Mesurer le delta cache write** sur 7 jours via Killbill (56) et accountability trail (`.ulk-reports/accountability.jsonl`)
3. **Confirmer ou invalider** l'estimation −3 à −7% du budget total ($10–25/mois)
4. **Mettre à jour** `docs/09-research/spike-caveman-shrink.md` avec verdict final ADOPT / ADOPT-CONDITIONAL / NO-GO selon mesure réelle

## Critères de done

- [ ] `caveman-shrink-wrap.sh apply` exécuté sur les MCP restants
- [ ] Mesure baseline avant (Killbill + accountability)
- [ ] Mesure après 7 jours
- [ ] Spike mis à jour avec verdict final
- [ ] Si NO-GO : revert + note dans install-reference.md
