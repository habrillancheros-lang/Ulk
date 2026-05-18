---
title: Évaluation agent-browser vercel-labs (ULK-214)
id: ULK-214
status: done
date: 2026-04-30
tags: [browser, automation, cli, spike]
verdict: ADOPT-CONDITIONAL — CLI Rust CDP, pas MCP, compatible anti-Playwright
---

# ULK-214 — vercel-labs/agent-browser

## Résumé

| Métrique | Valeur |
|----------|--------|
| Verdict | ⚠️ **ADOPT-CONDITIONAL** |
| Technologie | Rust daemon via CDP (Chrome DevTools Protocol) |
| Interface | Accessibility tree (snapshots textuels + screenshots optionnels) |
| Intégration | CLI Bash (pas un MCP server) |
| Compatible anti-Playwright | ✅ Oui |

## Fonctionnement

CLI Rust qui expose une accessibility tree interactive avec références atomiques (`@e1`, `@e2`…).
Optimisé pour le context window LLM. Utilise CDP directement, sans Node.js ni Playwright.

## Compatibilité règles ulk

- ✅ **Pas de Playwright** : CDP Rust pur
- ✅ **Pas de claude-in-chrome** : alternatif indépendant
- ✅ Invocable via Bash (comme chrome-devtools-mcp)
- ❌ **Pas de MCP server** : CLI-only, pas de drop-in pour chrome-devtools-mcp

## Condition d'adoption

Adopter si on accepte un CLI Bash (pas MCP). Pertinent pour remplacer chrome-devtools-mcp
dans les agents de test E2E uniquement si les limitations MCP sont bloquantes.
Sinon, chrome-devtools-mcp reste le choix default (déjà intégré, autorisé).
