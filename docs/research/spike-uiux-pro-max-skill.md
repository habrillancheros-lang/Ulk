---
title: Évaluation nextlevelbuilder/ui-ux-pro-max-skill (ULK-252)
id: ULK-252
status: done
date: 2026-05-01
tags: [design, skills, community, frontend, ux]
verdict: "ADOPT-CONDITIONAL — contenu massif vérifié (161 palettes, 57 fonts, 99 UX guidelines), 72.8k stars, maintenance active, complémentaire à /hue ; conditions : tester l'activation auto Claude Code + documenter dépendance python3"
---

# ULK-252 — nextlevelbuilder/ui-ux-pro-max-skill

## Résumé

| Métrique | Valeur |
|----------|--------|
| Verdict | ⚠️ **ADOPT-CONDITIONAL** |
| Type | Claude Code plugin (marketplace) |
| Licence | Non précisée (repo public) |
| Popularité | ~72 800 stars · 7 500 forks · v2.5.0 (2026-03-10) |
| Prérequis | `python3` (présent par défaut macOS/Linux) |
| Source | https://github.com/nextlevelbuilder/ui-ux-pro-max-skill |
| Install | `/plugin marketplace add nextlevelbuilder/ui-ux-pro-max-skill` |

## Contenu vérifié

| Asset | Quantité |
|-------|---------|
| UI Styles | 67 (glassmorphism, brutalism, bento, AI-native…) |
| Color Palettes | 161 (industry-specific, alignées sur 161 types de produits) |
| Font Pairings | 57 (Google Fonts, curated) |
| UX Guidelines | 99 (10 priorités) |
| Chart Types | 25 |
| Stacks couverts | 15+ (React, Next.js, Vue, Nuxt, Svelte, Astro, shadcn/ui, SwiftUI, Flutter, Jetpack Compose, Angular, Laravel…) |

Les chiffres sont réels : données dans `src/ui-ux-pro-max/data/`, moteur de recherche BM25+regex (`scripts/search.py`).

## Complémentarité avec /hue

| | `/hue` | `ui-ux-pro-max` |
|--|--------|----------------|
| Mode | **Génération** from scratch (marque/URL → design-model.yaml) | **Lookup** contextuel (palettes/fonts/guidelines par industrie) |
| Output | `design-model.yaml` + tokens + composants + previews HTML | Recommandations contextualisées pendant le dev |
| Déclencheur | Brief marque ou URL | Toute requête UI/UX pendant l'implémentation |
| Persistence | Non-native | `design-system/MASTER.md` hiérarchique |

Usage idéal : `/hue` pour initier → `ui-ux-pro-max` comme référentiel de lookup pendant l'implémentation.

## Conditions (avant ADOPT ferme)

1. **Activation auto** : l'activation en "Skill Mode" Claude Code n'est pas documentée avec un trigger explicite dans `plugin.json` — à tester en conditions réelles sur une requête UI/UX
2. **Dépendance `python3 scripts/search.py`** : crée une friction en CI/cloud routines — à documenter comme limitation ; présent par défaut macOS/Linux donc non-bloquant en usage desktop

## Maintenance

- Dernier commit : 3 avril 2026 (< 1 mois au moment du spike)
- v2.5.0 publiée le 10 mars 2026
- 66 issues / 70 PRs ouverts — projet vivant, charge de maintenance visible
- Auteur : `mrgoonie` (nextlevelbuilder)

## Plan d'intégration (Effort S)

Intégration réalisée le 2026-05-01 :

| Fichier | Modification |
|---------|-------------|
| `framework/agents/frontend/58-stark.md` | Hint lookup palettes/fonts dans section Handoff |
| `framework/agents/audit/60-agathe.md` | Hint dans Handoff Matrix |
| `.claude/rules/frontend-agents.md` | Entrée dans la table des agents |
| `CLAUDE.md` | 1 ligne dans la section Community Skills / Plugins Marketplace |

Pas de flag `--with-*` dans install.sh — c'est un plugin marketplace, pas une community skill à bundler.

## Test de validation recommandé

```bash
/plugin marketplace add nextlevelbuilder/ui-ux-pro-max-skill
# puis : "Build a landing page for a fintech SaaS" → vérifier auto-activation
```

## Réouverture si NO-GO

Si l'activation automatique ne fonctionne pas en Claude Code → DEFER jusqu'à documentation d'un slash command explicite.
