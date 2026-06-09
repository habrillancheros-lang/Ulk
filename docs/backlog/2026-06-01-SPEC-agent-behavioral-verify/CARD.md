---
title: Tests comportementaux d'agents — câbler verify (65) en CI
type: spec
status: done
assigned: shuri
completed: 2026-06-09
description: Les agents (cœur du produit) n'ont que des golden tests structurels (frontmatter). Rien ne vérifie qu'un agent fait ce que sa doc dit. verify (65) existe pour ça mais n'est pas câblé en CI sur les agents. À 171 agents, le structurel laisse passer la pourriture sémantique.
created: 2026-06-01
edited: 2026-06-01
links:
  - "[[2026-06-01-milestone-consolidation-maturite]]"
  - "[[2026-06-01-FEAT-agent-id-automation]]"
priority: low
effort: M
tags: [ulk, agents, testing, verify, ci, conformance, semantic]
spec: agent-behavioral-verify
---

# Tests comportementaux d'agents — câbler verify (65) en CI

**CONSOLIDATION-9** · [P2] · 🟡 suggestion

Chantier de l'epic [[2026-06-01-milestone-consolidation-maturite]].

## Pourquoi

Côté code, l'hygiène est saine : **276 fonctions de test Go**, cmd bien couvert
(18 fichiers de test), **2 TODO/FIXME** en tout, **zéro secret hardcodé**. La
dette n'est pas dans le code.

Mais les **agents** — le cœur du produit — n'ont que des golden tests
*structurels* (`agents-golden.test.mjs` vérifie la forme du frontmatter). **Rien
ne vérifie qu'un agent fait ce que sa doc dit.** verify (65) est exactement
l'outil pour ça (matrice Completeness × Correctness × Coherence) mais il n'est
pas câblé en CI sur les agents eux-mêmes. À 171 agents, le structurel laisse
passer la pourriture sémantique : un agent dont la doc promet un comportement
que son routing/protocole ne tient plus.

## Quoi faire (spec)

- Spécifier comment verify (65) peut s'appliquer **aux agents ulk eux-mêmes**
  (méta-conformance : la doc d'un agent ↔ son routing dans bruce ↔ ses renvois
  `_shared/`).
- Identifier les incohérences détectables automatiquement : renvoi `_shared/`
  mort, agent cité dans bruce mais absent du registry, capacité documentée sans
  câblage, numéro/nom incohérent (recoupe #2).
- Décider la forme : extension du golden test existant vs job verify dédié.
- Périmètre : commencer par les ~10 agents pivots (déjà couverts par
  `agents-golden`), étendre ensuite.

## Critères d'acceptation (de la spec)

- [ ] Méthode de méta-conformance agents spécifiée (doc ↔ routing ↔ renvois)
- [ ] Liste des incohérences auto-détectables définie
- [ ] Décision golden-test étendu vs job verify dédié, argumentée
- [ ] Périmètre chiffré (pivots d'abord) + go/no-go
- [ ] Recoupement avec #2 (IDs) documenté pour éviter le doublon

## Notes

Sévérité 🟡 : utile mais pas urgent tant que #1 (consolidation) n'a pas réduit
la surface. Vérifier 171 agents sémantiquement avant d'en avoir archivé la
moitié serait du gâchis. **Faire après #1.**
