---
title: Vault Curation — Lovecraft memory loop
type: feature
priority: medium
status: done
completed: 2026-05-23
assigned: Mathieu Drouet
created: 2026-04-30
edited: 2026-04-30
description: Mettre en place la curation automatique du vault Obsidian via la boucle mémoire lovecraft
---

# Vault Curation — Lovecraft memory loop

## Contexte

ULK-244 : le vault `docs/_memory/` grossit sans consolidation. L'agent lovecraft (47) dispose d'une commande `memory capture` mais le pipeline de curation (déduplication, archivage, catégorisation) n'est pas encore automatisé.

## Objectif

Automatiser la curation du vault pour que godspeed et bruce puissent `lovecraft memory surface` avec un signal/bruit optimal.

## Critères d'acceptation

- [ ] Script de curation `framework/tools/vault-curate.sh` (déduplication + archivage > 90 jours)
- [ ] Hook post-session optionnel dans `hooks-examples/vault-curation.json`
- [ ] Catégories de mémoire alignées avec les types ulk (`agents/`, `decisions/`, `spikes/`, `ops/`)
- [ ] Spec mise à jour : `framework/agents/_shared/memory-protocol.md` § Curation
- [ ] Test : `lovecraft memory surface` retourne < 20 entrées pertinentes après curation
