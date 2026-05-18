---
title: Spec Token Optimizers
status: draft
created: 2026-04-29
phase: spike
tags: [tokens, optimization, spec]
---

# Spec — Token Optimizers

> Objectif : réduire la consommation de tokens Claude sans dégrader la qualité des agents ulk.

## Contexte

Analyse du 2026-04-26. Budget actuel non mesuré (baseline à capturer — INTG-017).

Leviers identifiés (par ordre de priorité) :

| # | Outil | Gain annoncé | Effort intégration |
|---|-------|-------------|---------------------|
| 2.4 | Context Mode (Claude Code natif) | ~60-80% sur outputs verbeux | M |
| 2.7 | Token Optimizer MCP (cache) | ~40-70% sur appels MCP répétés | L |
| 2.10 | Token Savior (LSP navigation) | ~30-50% sur lecture de code | M |
| 2.1 | Caveman Claude (system prompt) | ~20-30% sur output tokens | S |
| 2.3 | Code Review Graph (Tree-sitter) | ~49× claim non vérifié | L |
| 2.5 | Claude Token Optimizer | À benchmarker | S |

## Décisions ouvertes

> **Bloquées par les spikes prérequis** — trancher après SPIKE-001..005.

| Décision | Dépend de | Statut |
|----------|-----------|--------|
| TOK-001 — Token Savior vs Code Review Graph | SPIKE-003 + SPIKE-005 | Bloqué |
| TOK-002 — TTL par défaut cache MCP | SPIKE-002 | Bloqué |
| TOK-003 — Caveman mode (frontmatter vs skill vs les deux) | SPIKE-004 | Ouvert |
| TOK-005 — Politique licences (exclure AGPL) | — | Ouvert |

## Phases

### Phase 0 — Baseline

| Tâche | Livrable |
|-------|----------|
| INTG-017 — Baseline tokens | `docs/reports/token-baseline-2026-04.md` |

### Phase 1 — Spikes de validation

| Tâche | Outil | Livrable |
|-------|-------|----------|
| SPIKE-001 (P0) | Context Mode | `docs/research/spike-context-mode.md` |
| SPIKE-002 (P0) | Token Optimizer MCP | `docs/research/spike-mcp-cache.md` |
| SPIKE-003 (P1) | Token Savior | `docs/research/spike-token-savior.md` |
| SPIKE-004 (P1) | Caveman Claude | `docs/research/spike-caveman.md` |
| SPIKE-005 (P2) | Code Review Graph | `docs/research/spike-code-review-graph.md` |

### Phase 2 — Intégrations P0 (après décisions)

| Tâche | Description |
|-------|-------------|
| INTG-001 | Hook Context Mode (PostToolUse) |
| INTG-002 | Skill `/context-mode` |
| INTG-003 | Wrapper MCP cache (`framework/tools/mcp-cache/`) |
| INTG-004 | `token-optimizers-protocol.md` (référence canonique) |
| INTG-005 | Update gandalf (34) — Phase 6 health check |

### Phase 3 — Intégrations P1

Caveman mode · `/symbols` skill · hints agents code-heavy · guides utilisateur.

## Règle d'intégration

> Ne jamais dégrader la qualité des rapports d'audit. Toujours mesurer avant/après.

## Références

- Spec tâches : `docs/todo.md` § Epic Token Optimizers
- Protocole (à créer) : `framework/agents/_shared/token-optimizers-protocol.md`
- Baseline : `docs/reports/token-baseline-2026-04.md` (à créer via INTG-017)
