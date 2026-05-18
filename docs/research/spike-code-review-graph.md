---
title: Évaluation code-review-graph (ULK-213)
id: ULK-213
status: done
date: 2026-04-30
tags: [tokens, knowledge-graph, mcp, spike]
verdict: ADOPT-CONDITIONAL — 8.2× moyen, bugs actifs, Python 3.10+ requis
---

# ULK-213 — code-review-graph (tirth8205)

## Résumé

| Métrique | Valeur |
|----------|--------|
| Verdict | ⚠️ **ADOPT-CONDITIONAL** |
| Claim | −49× tokens (monorepos, cas optimal) |
| Mesuré | −8.2× moyen (6 repos testés) |
| Intégration | MCP Server natif (22 tools + 5 prompts) |
| Prérequis | Python 3.10+, SQLite, Tree-sitter |

## Fonctionnement

Knowledge graph persistante de la codebase via Tree-sitter → SQLite. Au lieu de renvoyer tout le code,
il identifie les fichiers/fonctions affectés par un changement via BFS depth-2 et n'envoie que le contexte pertinent.

## Résultats benchmarks

| Cas | Gain |
|-----|------|
| Monorepos complexes | jusqu'à −49× (cas optimal) |
| Moyenne (6 repos) | −8.2× |
| Petits changements | 0.7× (pire que flat files) |

## Compatibilité ulk

- ✅ MCP-native : `code-review-graph install --platform claude-code`
- ✅ CLI-only, pas d'IDE plugin
- ❌ Python 3.10+ requis
- ❌ 66 issues ouvertes dont bugs critiques (crashes, type errors)

## Condition d'adoption

Évaluer sur un agent-test avec un repo ulk de taille moyenne (50-100 fichiers).
Si gain > 3×, déploiement progressif. Attendre stabilisation si bugs critiques non fermés.
