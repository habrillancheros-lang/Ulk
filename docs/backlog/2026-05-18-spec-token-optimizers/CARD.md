---
title: Spec — Token Optimizers (réduction consommation tokens Claude)
type: spec
status: done
assigned: shuri
description: Réduire la consommation de tokens Claude sans dégrader la qualité agents ulk — spikes, décisions, phases
created: 2026-05-18
edited: 2026-05-18
links:
  - "[[2026-05-18-spec-ulk-roadmap]]"
  - "[[2026-05-18-spec-ulk-core]]"
priority: high
effort: L
tags: [spec, tokens, optimization, caveman, context-mode, symbols]
spec: token-optimizers
---

# Spec — Token Optimizers

> Source archivée : `docs/_archive/07-spec-legacy-2026-05-18/spec-token-optimizers.md` (2026-04-29, phase spike).
> Également fusionnée dans `spec.md` §16 (archivé).

## Objectif

Réduire la consommation de tokens Claude sans dégrader la qualité des agents ulk.

## Leviers identifiés (par priorité)

| # | Outil | Gain annoncé | Effort | Statut |
|---|-------|-------------|--------|--------|
| 2.4 | Context Mode (Claude Code natif) | ~60-80% outputs verbeux | M | **Livré** — hook + skill `/context-mode` |
| 2.1 | Caveman Claude (system prompt) | ~20-30% output tokens | S | **Livré** — skill `/caveman` (-79% rapports) |
| 2.10 | Token Savior / Symbols (LSP navigation) | ~30-50% lecture code | M | **Livré** — skill `/symbols` (-40 à -74%) |
| 2.3 | Code Review Graph (Tree-sitter) | ~49× claim | L | **Livré** — `--with-code-graph` |
| 2.7 | caveman-shrink MCP proxy | ~60% cache write MCP | L | **Livré** — `--with-caveman-shrink` |
| 2.5 | Claude Token Optimizer | À benchmarker | S | Pas intégré |

## Décisions ouvertes (au 2026-04-29, à revisiter)

| Décision | Dépend de | Statut initial |
|----------|-----------|----------------|
| TOK-001 — Token Savior vs Code Review Graph | SPIKE-003 + SPIKE-005 | Résolu : les deux livrés |
| TOK-002 — TTL par défaut cache MCP | SPIKE-002 | À mesurer |
| TOK-003 — Caveman mode (frontmatter vs skill vs les deux) | SPIKE-004 | Résolu : skill + frontmatter |
| TOK-005 — Politique licences (exclure AGPL) | — | Ouvert |

## Phases

### Phase 0 — Baseline

| Tâche | Livrable | Statut |
|-------|----------|--------|
| INTG-017 — Baseline tokens | `docs/reports/token-baseline-2026-04.md` | À faire |

### Phase 1 — Spikes de validation (tous réalisés)

| Spike | Outil | Livrable |
|-------|-------|----------|
| SPIKE-001 (P0) | Context Mode | `docs/research/spike-context-mode.md` |
| SPIKE-002 (P0) | Token Optimizer MCP / caveman-shrink | `docs/research/spike-caveman-shrink.md` |
| SPIKE-003 (P1) | Token Savior / Symbols | `docs/research/spike-token-savior.md` |
| SPIKE-004 (P1) | Caveman Claude | `docs/research/spike-caveman.md` |
| SPIKE-005 (P2) | Code Review Graph | `docs/research/spike-code-review-graph.md` |

### Phase 2 — Intégrations P0 (livrées)

| Tâche | Description | Statut |
|-------|-------------|--------|
| INTG-001 | Hook Context Mode (PostToolUse) | **Done** |
| INTG-002 | Skill `/context-mode` | **Done** |
| INTG-004 | `token-optimizers-protocol.md` (référence canonique) | À créer |
| INTG-005 | Update gandalf (34) — Phase 6 health check | **Done** |

### Phase 3 — Intégrations P1 (livrées)

Caveman mode · `/symbols` skill · hints agents code-heavy · guides utilisateur — **Done**.

## Règle d'intégration

> Ne jamais dégrader la qualité des rapports d'audit. Toujours mesurer avant/après.

## Résultats mesurés

| Outil | Gain mesuré |
|-------|-------------|
| `/caveman` output mode | -79% tokens rapports agents (2b3, ci-guard) |
| `/symbols` LSP navigation | -40 à -74% tokens sur fichiers > 150 lignes |
| `caveman-shrink` MCP proxy | -60% cache write sur tools/list descriptions |
| `curl.md` vs WebFetch | Token qualité améliorée (Markdown vs HTML brut) |
| `rtk` proxy commandes | -60 à -90% output verbose commandes |

## Références

- Protocole (à créer) : `framework/agents/_shared/token-optimizers-protocol.md`
- Baseline : `docs/reports/token-baseline-2026-04.md` (à créer via INTG-017)
- Spec tâches : `docs/backlog/todo.md` § Epic Token Optimizers
