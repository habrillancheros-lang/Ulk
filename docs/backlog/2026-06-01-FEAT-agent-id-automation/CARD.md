---
title: Automatiser les IDs d'agents — fin de la numérotation manuelle
type: feature
status: done
assigned: task-runner
description: La numérotation manuelle des agents a dépassé sa capacité (collision harvey #73 / thor #73). Générer l'ID automatiquement et faire échouer la CI sur toute collision via un golden test.
created: 2026-06-01
edited: 2026-06-01
links:
  - "[[2026-06-01-milestone-consolidation-maturite]]"
  - "[[2026-06-01-FEAT-agent-usage-stats]]"
priority: high
effort: S
tags: [ulk, registry, agents, ci, golden-test, governance]
---

# Automatiser les IDs d'agents — fin de la numérotation manuelle

**CONSOLIDATION-2** · [P0] · 🔴 critical

Chantier de l'epic [[2026-06-01-milestone-consolidation-maturite]].

## Pourquoi

L'historique git porte la preuve que la numérotation manuelle a dépassé sa
capacité : `harvey #73` puis `thor #73`, suivis d'un commit
« renumber to resolve #73 collision ». Deux agents ont partagé un numéro et
**la CI n'a rien bloqué**. Un système qui repose sur un humain pour garantir
l'unicité d'un identifiant dans un espace de 75+ entrées est cassé par design.

## Quoi faire

Deux options à arbitrer (proposer la #A par défaut) :

### Option A (recommandée) — ID auto-attribué + invariant CI

1. `generate-registry.cjs` attribue le **prochain numéro libre** à tout nouvel
   agent sans ID, au lieu de le laisser à l'auteur.
2. Golden test (`framework/tests/agents-golden.test.mjs`) qui **échoue** si :
   - deux agents partagent un numéro,
   - un ID référencé dans `CLAUDE.md` / site / routing bruce n'existe pas,
   - un trou de numérotation non documenté apparaît.
3. La CI exécute ce test → impossible de merger une collision.

### Option B — abandonner les numéros

Identifier les agents par leur seul nom (bruce, thor…) ; les numéros
deviennent cosmétiques/historiques. Plus radical, casse les références `#NN`
existantes dans la doc et le routing.

## Critères d'acceptation

- [ ] Décision A vs B tranchée et notée dans le CARD
- [ ] (A) `generate-registry.cjs` attribue l'ID automatiquement, idempotent
- [ ] Golden test échoue sur collision de numéro — vérifié en injectant un doublon
- [ ] Golden test échoue sur référence d'ID orpheline (`#NN` cité mais inexistant)
- [ ] CI câblée pour exécuter ce test sur chaque PR
- [ ] `.claude/rules/agents-authoring.md` mis à jour : « ne jamais attribuer un
      numéro à la main »

## Notes

Petit effort, fort levier : ferme définitivement une classe entière de bugs
silencieux. À faire tôt dans l'epic — avant d'ajouter quoi que ce soit d'autre.
