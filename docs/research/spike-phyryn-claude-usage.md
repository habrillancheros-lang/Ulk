---
title: Évaluation phuryn/claude-usage (ULK-223)
id: ULK-223
status: done
date: 2026-04-30
tags: [monitoring, tokens, cost, analytics, spike]
verdict: ADOPT — analytics historiques Python stdlib, synergie Killbill (56), complément à ULK-215
---

# ULK-223 — phuryn/claude-usage

## Résumé

| Métrique | Valeur |
|----------|--------|
| Verdict | ✅ **ADOPT** |
| Type | CLI Python + dashboard web local |
| Licence | MIT |
| Prérequis | Python 3.8+ (stdlib only, zero pip install) |
| Source | https://github.com/phuryn/claude-usage |

## Fonctionnement

Lit les JSONL locaux écrits par Claude Code dans `~/.claude/projects/` après chaque session. Aucune API externe, aucune dépendance tierce.

### Commandes CLI

```bash
claude-usage scan        # Populate la DB depuis les JSONL
claude-usage today       # Résumé de la journée
claude-usage week        # Breakdown 7 derniers jours
claude-usage stats       # All-time statistics
claude-usage dashboard   # scan + ouvre localhost:8080
```

### Dashboard web (localhost:8080)

- Charts.js, auto-refresh toutes les 30s
- Filtrage par modèle (bookmarkable URLs)
- Coûts calculés sur pricing Anthropic 2026 (opus / sonnet / haiku)
- Plans supportés : API, Pro, Max (barre de progression pour Pro/Max)
- Non capturé : sessions Cowork (server-side)

## Complémentarité avec ULK-215

Note : `spike-claude-usage.md` (ULK-215) couvre déjà phuryn/claude-usage dans son comparatif. Ce spike apporte le détail technique.

| Killbill (56) — api-budget | phuryn/claude-usage |
|---------------------------|---------------------|
| Cap real-time (fenêtre 5h) | Analytics historiques |
| Tokens actifs + alertes gouvernance | Tendances par modèle |
| Décision d'urgence (killswitch) | Rétrospective + ROI session |
| Fenêtre courte | All-time + par semaine/jour |

**Complémentarité parfaite** : Killbill = défense temps-réel, phuryn = reporting post-mortem.

## Installation

```bash
git clone https://github.com/phuryn/claude-usage
cd claude-usage
python cli.py scan
python cli.py dashboard
```

Zéro dépendance. Pas de virtualenv requis.

## Intégration ulk recommandée

- Référencer dans `framework/agents/audit/56-killbill.md` § api-budget mode
- Mentionner dans `framework/agents/_shared/routines-protocol.md` (routine 2b3 daily → scan)
- Optionnel : cron daily `claude-usage scan` via `./install.sh --with-monitoring-clis` bundle

## Verdict

**ADOPT** — Python stdlib, zéro friction, complémentaire à Killbill. Aucune raison de ne pas l'utiliser. Pas de bundling install.sh (hors-scope ulk : outil externe, pas de skill ni hook). Recommandé à tous les utilisateurs ulk en install manuelle.

## Sources

- https://github.com/phuryn/claude-usage
- https://github.com/phuryn/claude-usage/blob/main/cli.py
- https://github.com/phuryn/claude-usage/blob/main/dashboard.py
- https://trendshift.io/repositories/25554
