---
title: Évaluation outils de monitoring Claude (ULK-215/223)
id: ULK-215
status: done
date: 2026-04-30
tags: [monitoring, tokens, cost, spike]
verdict: Gronsten NO-GO (lourd/redondant) · phuryn ADOPT (analytics complémentaire)
---

# ULK-215/223 — Claude usage monitoring

## Comparatif

| Outil | Verdict | Raison |
|-------|---------|--------|
| `Gronsten/claude-usage-monitor` | ❌ **NO-GO** | VS Code extension, Puppeteer headless, redondant avec Killbill |
| `phuryn/claude-usage` | ✅ **ADOPT** | Python stdlib, analytics historiques, complémentaire à Killbill |

## phuryn/claude-usage — Détail

- Scanne les JSONL locaux `~/.claude/projects/`
- Dashboard web (localhost:8080) : session/jour/semaine/all-time
- Cost estimates (pricing Anthropic 2026)
- CLI : `scan`, `today`, `week`, `stats`, `dashboard`
- Zéro dépendances Python (stdlib only), incrémental

## Synergie avec Killbill (56)

| Killbill api-budget | phuryn/claude-usage |
|--------------------|---------------------|
| Cap real-time (fenêtre 5h) | Analytics historiques |
| Tokens actifs + alerts | Tendances par modèle |
| Gouvernance immédiate | Rétrospective + ROI |

## Prochaine étape

Référencer `phuryn/claude-usage` dans le protocole Killbill (56) comme outil de reporting.
Lien : `framework/agents/audit/56-killbill.md` § api-budget mode.
