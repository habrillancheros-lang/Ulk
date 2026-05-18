---
title: Token Baseline — Avril 2026
created: 2026-04-29
scope: projet ulk — /Users/izo/Documents/Claude/Projects/Ulk
source: ~/.claude/projects/-Users-izo-Documents-Claude-Projects-Ulk/*.jsonl
method: estimation (tokens × tarifs officiels Anthropic, blended par mix modèles)
tags: [tokens, baseline, killbill, INTG-017]
---

# Baseline tokens — Avril 2026

> Livrable INTG-017. Référence avant intégration des Token Optimizers (SPIKE-001..005).
> Comparer avec `docs/reports/token-progress.md` après Phase 2 (INTG-018).

## Résumé exécutif

| Métrique | Valeur |
|----------|--------|
| Période | Avril 2026 (2026-04-01 → 2026-04-29) |
| Turns (échanges avec usage) | 2 331 |
| **Tokens totaux** | **258,1 M** |
| **Coût estimé** | **~$352,90** |
| Coût/turn moyen | ~$0,15 |
| Coût/jour moyen | ~$12,17 |

## Détail tokens

| Type | Tokens | % du total | Coût estimé |
|------|--------|-----------|-------------|
| Input (directs) | 10 358 | 0,004% | $0,06 |
| Output | 1 849 898 | 0,7% | $56,03 |
| Cache read | 235 944 485 | 91,4% | $142,93 |
| Cache write | 20 320 113 | 7,9% | $153,87 |
| **Total** | **258 124 854** | 100% | **$352,90** |

> **Cache efficiency : ~100%** — quasiment aucun input non-caché. Le prompt cache Claude Code est très efficace sur ulk (gros CLAUDE.md + agents injectés).

## Mix modèles (sur 2 331 turns)

| Modèle | Turns | Part |
|--------|-------|------|
| claude-sonnet-4-6 | 1 737 | 74,5% |
| claude-opus-4-7 | 356 | 15,3% |
| claude-opus-4-6 | 238 | 10,2% |

Tarifs blended utilisés pour l'estimation :
- Input : $6,06/M · Output : $30,29/M · Cache read : $0,606/M · Cache write : $7,57/M

## Distribution hebdomadaire (output tokens)

| Semaine | Output tokens | Tendance |
|---------|--------------|---------|
| W2 (8-14 avr.) | 513 839 | — |
| W3 (15-21 avr.) | 438 277 | ↓ -15% |
| W4 (22-28 avr.) | 486 133 | ↑ +11% |
| W5 (29 avr.) | 416 055 | partiel |

Volatilité faible (~±15%) — rythme de travail stable.

## Analyse par poste de coût

### Cache write ($153,87 — 44% du coût)
Le plus gros poste. Chaque nouvelle session recrée le cache depuis CLAUDE.md (~10K tokens) + agents injectés. Levier potentiel : optimiser CLAUDE.md (claude-md-optimizer) et réduire les agents chargés en contexte.

### Cache read ($142,93 — 41% du coût)
2e poste. Normal et sain — le cache est lu massivement. Ce coût baisse si on réduit la taille du cache (= le cache write). Ratio cache_read/cache_write = 11,6× (chaque bloc écrit est lu ~11 fois).

### Output ($56,03 — 16% du coût)
Agents verbeux (rapports d'audit, specs, code) génèrent beaucoup d'output. Levier : Context Mode (INTG-001) + Caveman mode (SPIKE-004).

### Input direct ($0,06 — <0,1%)
Négligeable — tout passe par le cache.

## Leviers Token Optimizers — impact estimé

| Levier | Poste impacté | Gain potentiel | Priorité |
|--------|--------------|----------------|---------|
| Context Mode (INTG-001) | Output | -20 à -30% output | SPIKE-001 requis |
| MCP cache (INTG-003) | Cache write/read | -10 à -20% cache | SPIKE-002 requis |
| Optimiser CLAUDE.md | Cache write/read | -5 à -15% cache | Actionnable maintenant |
| Caveman mode (INTG-006) | Output | -20 à -30% output | SPIKE-004 requis |
| Token Savior / CRG | Input + cache | -30 à -50% certaines sessions | SPIKE-003/005 requis |

**Économie mensuelle estimée si tous les leviers activés : -$80 à -$150/mois** (~25-45% du total).

## Limites de cette mesure

- Tarifs Anthropic approximatifs (blended par proportion de turns, pas par allocation exacte de tokens par modèle)
- Inclut les sessions de développement et d'expérimentation — pas uniquement la "prod"
- Cache write peut être survalorisé si certaines sessions partagent un contexte mis en cache entre elles
- Données extraites de `~/.claude/projects/` — coverage : sessions Claude Code CLI uniquement

## Prochaine étape

- Post Phase 2 Token Optimizers → `docs/reports/token-progress.md` (INTG-018)
- Comparer les 4 postes (input/output/cache_read/cache_write) avant/après
- Objectif cible : **<$250/mois** (~-30%)
