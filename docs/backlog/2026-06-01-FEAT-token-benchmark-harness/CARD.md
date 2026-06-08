---
title: Benchmark tokens reproductible — prouver la valeur par la mesure
type: feature
status: todo
assigned: task-runner
description: Les gains tokens d'ulk (−79%, −40-74%, cache hit 0.1×) sont affirmés mais pas mesurés en continu. Construire un benchmark reproductible (tâche type rejouée avec/sans ulk) qui sort un chiffre versionné dans le repo.
created: 2026-06-01
edited: 2026-06-01
links:
  - "[[2026-06-01-milestone-consolidation-maturite]]"
priority: medium
effort: M
tags: [ulk, benchmark, tokens, cost, measurement, reproducible]
---

# Benchmark tokens reproductible — prouver la valeur par la mesure

**CONSOLIDATION-3** · [P1] · 🟠 warning

Chantier de l'epic [[2026-06-01-milestone-consolidation-maturite]].

## Pourquoi

Tout le pitch ulk repose sur des chiffres d'économie : « −79% tokens rapports »,
« −40-74% sur fichiers > 150L » (symbols), « cache hit = 0.1× ». **Ce sont des
promesses, pas des mesures continues.** La couche « Cost & Workflow » est le
pilier #1 d'ulk et l'une des deux que tout le monde oublie dans le harness — il
faut donc qu'elle soit *prouvée*, pas seulement revendiquée.

Le jour où on peut dire « ulk fait cette tâche en X tokens vs Y sans, mesuré le
1er juin, rejouable », l'argument cesse d'être marketing et devient factuel.

## Quoi faire

### 1. Définir un panier de tâches type

3 à 5 tâches représentatives et déterministes, ex :
- générer un rapport d'agent (mesure l'effet caveman),
- naviguer/éditer un fichier > 150 lignes (mesure l'effet symbols),
- une session multi-tour (mesure l'effet session lock / cache hits),
- compresser une sortie verbose (mesure l'effet RTK).

### 2. Harness de mesure

- Script (`evaluate/` existe déjà à la racine — réutiliser) qui rejoue chaque
  tâche **avec** et **sans** les optimisations ulk.
- Capture : tokens input/output, cache hits/writes, coût estimé, latence.
- Sortie : tableau Markdown + JSON versionnés.

### 3. Baseline versionnée

- Committer un `BENCHMARK.md` (ou `evaluate/results/<date>.json`) à la racine.
- Idéalement : job CI hebdo (routine) qui rejoue et détecte les régressions de
  gain (un changement qui érode l'économie devient visible).

## Critères d'acceptation

- [ ] Panier de 3-5 tâches type défini et documenté
- [ ] Harness de mesure rejouable en une commande (`evaluate/`)
- [ ] Chiffres avec/sans ulk capturés (tokens + cache + coût + latence)
- [ ] `BENCHMARK.md` baseline committé avec snapshot daté
- [ ] (Stretch) routine CI hebdo de détection de régression de gain
- [ ] Les chiffres de `CLAUDE.md` (−79%, −40-74%…) pointent vers cette mesure ou
      sont corrigés pour correspondre

## Notes

Garde-fou : le benchmark doit être **honnête** — inclure les cas où ulk
n'apporte rien ou coûte plus (cache write 1.25×, overhead registry). Un
benchmark qui ne montre que des victoires n'est pas crédible.
