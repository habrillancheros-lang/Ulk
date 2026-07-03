---
title: Astride — conformité frontmatter (description 384 chars, phase define, context_budget)
type: improve
status: done
assigned: Mathieu Drouet
created: 2026-07-03
edited: 2026-07-03
description: Compresser la description hors budget ULK-FDESC, justifier ou corriger phase define, ajouter le manifest context_budget
---

# Astride — conformité frontmatter

## Contexte

Trois écarts aux règles d'authoring (`.claude/rules/agents-authoring.md`) relevés lors de l'analyse de l'agent 40 :

### 1. Description à 384 caractères — hors plage ULK-FDESC

Cible 80–200 chars (2 pts), 201–350 = 1 pt, **> 350 = 0 pt**. Ses pairs de la catégorie audit sont à ~212 (frodo, sargeras). La description actuelle coche tous les autres critères (verbe d'action, ≥ 5 déclencheurs, synonymes ` / `, « Not for ») — la compression ne doit rien perdre de ces acquis, seulement resserrer l'énumération centrale (bus factor, governance, gender lens, exclusion, UX friction, churn, misalignment).

### 2. `phase: define` atypique pour la catégorie `audit`

Tous les autres auditeurs sont en `review` (sargeras, ed209, frodo) ou `review, build` (vision). Deux issues possibles :
- le choix est intentionnel (lecture organisationnelle en amont du cadrage) → le **documenter** dans le fichier agent (§ Notes)
- sinon → passer à `review` ou `define, review` (multi-phase, première = primaire)

### 3. Pas de `context_budget` (protocole ULK-CM1)

L'agent charge une skill (`loads_skills: avoid-ai-writing`) ; le manifest permet à bruce de calculer la somme avant routing.

## Critères d'acceptation

- [x] Description ≤ 200 caractères, conservant : verbe d'action initial, ≥ 5 déclencheurs distincts, synonymes ` / `, exclusion « Not for … (sargeras) / (vision) »
- [x] `python3 framework/tools/description-audit.py` → score astride ≥ 7/10
- [x] `phase:` corrigée OU justification du `define` ajoutée dans § Notes
- [x] `context_budget` ajouté au frontmatter (voir `_shared/context-manifest-protocol.md`)
- [x] `node framework/cheatheet/generate-registry.cjs` relancé, registry.json/registry.md à jour
- [x] `node --test framework/tests/agents-golden.test.mjs` passe

## Références

- `framework/agents/audit/40-astride.md` (frontmatter)
- `.claude/rules/agents-authoring.md` § Critères de qualité de la description + § Phase
- `framework/agents/_shared/context-manifest-protocol.md`
- `framework/agents/_shared/discovery-protocol.md` § Critères ULK-FDESC
