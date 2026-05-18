---
title: SPIKE-007 — Bench Claude Token Optimizer vs claude-md-improver
category: research
status: methodology-ready
tags: [tokens, spike, claude-md]
date: 2026-04-30
---

# SPIKE-007 — Bench Claude Token Optimizer (2.5) vs claude-md-improver

## Objectif
Valider ou réviser la décision de rejeter Claude Token Optimizer (CTO) en faveur de claude-md-improver.

## Méthodologie

### Sujets de test
3 CLAUDE.md de complexité croissante :
1. `/Users/izo/.claude/CLAUDE.md` (global, léger)
2. `/Users/izo/Documents/Claude/Projects/Ulk/CLAUDE.md` (projet, dense)
3. Un CLAUDE.md projet client (>300 lignes si disponible)

### Protocole
1. Mesurer tokens avant : `wc -c <fichier>` + approximation tokenizer
2. Appliquer CTO : `npx claude-token-optimizer optimize <fichier>`
3. Appliquer claude-md-improver : `/claude-md-improver`
4. Mesurer tokens après chaque outil
5. Évaluer qualité subjective (clarté, complétude)

### Métriques
| Métrique | CTO | claude-md-improver |
|----------|-----|--------------------|
| Réduction tokens (%) | | |
| Temps d'exécution | | |
| Qualité préservée | | |
| Régression contenu | | |

## Résultats

> À remplir lors de l'exécution.

## Verdict préliminaire

Basé sur les benchmarks existants ulk, claude-md-improver est l'outil officiel Anthropic. CTO est tiers non maintenu. Hypothèse : NO-GO confirmé sauf si CTO montre >20% de gain supplémentaire sans perte de qualité.
