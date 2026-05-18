---
title: SPIKE-MA-004 — Bench Sonnet 4.6 vs Opus 4.7 sur sargeras
category: research
status: methodology-ready
tags: [managed-agents, spike, cost, models]
date: 2026-04-30
---

# SPIKE-MA-004 — Bench coût Sonnet 4.6 vs Opus 4.7

## Objectif

Décider le modèle par défaut pour les agents portés en Managed Agents. Trade-off : Opus = meilleure qualité, Sonnet = moins cher (ratio à mesurer).

## Méthodologie

### 1. Setup

```bash
# Prérequis
export ANTHROPIC_API_KEY="sk-ant-..."
ulk ma sargeras --model claude-sonnet-4-6 "<prompt>"
ulk ma sargeras --model claude-opus-4-7 "<prompt>"
```

Agent `sargeras` déployé via `./install.sh --with-managed-agents` (ids dans `.ulk/managed-agents/ids.json`).

### 2. Prompt de test

Même prompt pour les 2 modèles — audit complet du monorepo ulk (10 axes), durée estimée ~10-15 min par run :

```
Audit complet du monorepo ulk — 10 axes (architecture, sécurité, performance, qualité, maintenabilité,
tests, documentation, dépendances, CI/CD, gouvernance). Rapport structuré dans docs/audits/sargeras-bench-<model>.md.
```

Contrainte : lancer les 2 runs dans la même journée sur le même état du repo (même commit HEAD).

### 3. Métriques à collecter

À extraire des events SSE (`usage` block de chaque event `message_delta` ou `message_stop`) :

- `input_tokens` — tokens cumulés en entrée
- `output_tokens` — tokens cumulés en sortie
- `cache_creation_input_tokens` — tokens écrits en cache (si prompt caching actif)
- `cache_read_input_tokens` — tokens lus depuis cache
- Durée wall-clock (timestamp premier event → dernier event)
- Qualité rapport : score subjectif 1-5 sur couverture + profondeur + actionnabilité

```bash
# Collecter les events SSE dans un fichier
ulk ma sargeras "..." 2>&1 | tee .ulk-reports/bench-sonnet-events.jsonl
ulk ma sargeras "..." 2>&1 | tee .ulk-reports/bench-opus-events.jsonl

# Extraire les tokens
jq 'select(.type=="message_delta") | .usage' .ulk-reports/bench-sonnet-events.jsonl | tail -1
```

### 4. Critères de décision

| Critère | Poids | Sonnet 4.6 | Opus 4.7 |
|---------|-------|-----------|---------|
| Coût/run | 40% | | |
| Qualité rapport | 40% | | |
| Latence | 20% | | |

Seuil de bascule vers Opus : qualité Sonnet < 3.5/5 OU delta coût < 2× (pas assez d'économie pour justifier la dégradation).

### 5. Résultats

> À remplir lors de l'exécution du spike.

| Métrique | Sonnet 4.6 | Opus 4.7 | Delta |
|----------|-----------|---------|-------|
| Tokens input | | | |
| Tokens output | | | |
| Cache read tokens | | | |
| Coût estimé ($) | | | |
| Durée (min) | | | |
| Score qualité /5 | | | |

### 6. Calcul coût estimé

Référence tarifs (2026-04-30) :

| Modèle | Input (/MTok) | Output (/MTok) | Cache write (/MTok) | Cache read (/MTok) |
|--------|--------------|----------------|--------------------|--------------------|
| Sonnet 4.6 | $3.00 | $15.00 | $3.75 | $0.30 |
| Opus 4.7 | $15.00 | $75.00 | $18.75 | $1.50 |

Formule : `coût = (input × $input/MTok + output × $output/MTok) / 1_000_000`

## Verdict

> À remplir. Options : Sonnet par défaut / Opus par défaut / configurable par agent.

Recommandation attendue : Sonnet par défaut pour les agents d'audit réguliers (sargeras weekly, ed209 monthly) ;
Opus opt-in via `model: claude-opus-4-7` dans le frontmatter `managed-agents:` pour les audits ponctuels
de haute criticité.

## Référence

- Pricing actuel : https://anthropic.com/pricing
- Spike custom tools : `docs/research/spike-managed-agents-custom-tool.md`
- Agent sargeras porté : `framework/managed-agents/orchestrators/sargeras.ts`
- Frontmatter modèle : `managed-agents: {model: sonnet-4-6}` dans `framework/agents/audit/45-sargeras.md`
