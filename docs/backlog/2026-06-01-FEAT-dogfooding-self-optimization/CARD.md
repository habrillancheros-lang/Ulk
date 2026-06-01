---
title: Dogfooding — faire tourner les outils d'ulk sur ulk
type: feature
status: todo
assigned: task-runner
description: ulk prêche l'économie de tokens mais ne l'applique pas à lui-même. CLAUDE.md = ~4005 tokens chargés à chaque session. Faire tourner caveman-compress + /context-audit sur le repo, en CI, et publier le score. Test de crédibilité ultime + meilleur argument marketing.
created: 2026-06-01
edited: 2026-06-01
links:
  - "[[2026-06-01-milestone-consolidation-maturite]]"
  - "[[2026-06-01-FEAT-token-benchmark-harness]]"
priority: high
effort: M
tags: [ulk, dogfooding, tokens, context, caveman, ci, credibility]
---

# Dogfooding — faire tourner les outils d'ulk sur ulk

**CONSOLIDATION-6** · [P0] · 🔴 critical

Chantier de l'epic [[2026-06-01-milestone-consolidation-maturite]]. Le plus
rentable, et le meilleur coup de com.

## Pourquoi

**L'ironie la plus forte du repo : ulk prêche l'économie de tokens mais ne
l'applique pas à lui-même.** Mesures réelles (2026-06-01) :

- `CLAUDE.md` = **16 020 chars / 256 lignes ≈ 4 005 tokens**, chargé à *chaque*
  session, dans *chaque* projet ulk. C'est le fichier le plus lu de tout
  l'écosystème.
- Sections les plus lourdes : `Agent System` (2 273 c), `Performance & Token
  Economy` (1 821 c — l'ironie maximale), `Skills (opt-in)` (1 662 c),
  `Knowledge Vault` (1 615 c, auto-généré), `CLI Tools` (1 321 c).
- **19 renvois de protocole** (`_shared/`, `.claude/rules/`, `@.`) déjà
  externalisables — du contenu qui pourrait vivre hors du fichier toujours-chargé.

ulk *livre* les outils pour corriger ça mais ne les pointe pas vers l'intérieur :
- `caveman-compress` annonce **−46% sur CLAUDE.md** — jamais appliqué au sien.
- `/context-audit` (score 0-100, détecte le CLAUDE.md bloaté) — pas en CI sur sa
  propre config.

> Si ulk ne peut pas optimiser son propre CLAUDE.md, pourquoi un utilisateur le
> croirait sur le sien ? À l'inverse : « ulk a réduit son propre contexte de X%,
> voici comment » est le meilleur argument marketing possible.

## Quoi faire

### 1. Mesurer la baseline (fait — à committer)

- Snapshot : 4 005 tokens, ventilation par section ci-dessus.

### 2. Dégraisser CLAUDE.md

- Externaliser les sections détaillées vers `.claude/rules/` / `_shared/`
  (chargés à la demande, pas à chaque session) : candidats prioritaires =
  `Skills (opt-in)` (déjà partiellement dans `install-reference.md`),
  détails CLI, Multi-LLM.
- Garder dans CLAUDE.md le strict essentiel + pointeurs.
- Cible : **réduction significative et mesurée** des ~4 005 tokens.

### 3. CI auto-dogfooding

- Job CI qui exécute `/context-audit` (ou son équivalent scriptable) sur le repo
  et **publie le score** (badge / commentaire PR).
- `caveman-compress --dry-run` sur CLAUDE.md → rapporte le gain potentiel.
- Optionnel : seuil bloquant si CLAUDE.md dépasse un budget de tokens défini.

## Critères d'acceptation

- [ ] Baseline tokens committée (4 005 + ventilation)
- [ ] CLAUDE.md dégraissé, réduction mesurée et chiffrée
- [ ] Aucune perte d'info critique (les renvois externalisés restent accessibles)
- [ ] CI publie le score context-audit du repo à chaque PR
- [ ] Le chiffre de réduction est exploité (README / site / CHANGELOG)

## Notes

Garde-fou : externaliser ≠ perdre. Tout ce qui sort de CLAUDE.md doit rester
trouvable via un renvoi explicite. Le but est de déplacer le contenu rarement
nécessaire hors du chemin toujours-chargé, pas de l'effacer.

## Résultat — Passe 1 (2026-06-01) : déduplication sûre

Retrait de **duplication pure** (contenu déjà présent dans les fichiers
pointés), zéro perte d'information, bloc `vault:*` intact :

| | chars | ~tokens | lignes |
|---|---|---|---|
| Avant | 16 020 | 4 005 | 256 |
| Après | 14 944 | 3 736 | 249 |
| **Delta** | **−1 076** | **−269** | **−7** |

**−6%**, validé : `export.go` ne lit pas CLAUDE.md (AGENTS.md/GEMINI.md non
impactés), 7 pointeurs préservés. Coupes :
- Skills (opt-in) : 2 paragraphes design/gstack → 1 pointeur `install-reference.md`
- Effort + Dynamic Workflows : prose verbeuse → essentiel + pointeurs existants
- Multi-LLM : table d'alias modèles → pointeur `multi-provider-protocol.md`

### Passe 2 — coupes plus agressives (⏸️ arbitrage requis)

Demandent une décision humaine car elles touchent l'utilisabilité du fichier
cœur, pas juste de la dedup :

- **Agent System** (2 273 c, plus grosse section) : réduire la table de 28
  agents aux ~12 pivots, le reste via `registry.json`. Gain ~800 c mais perd le
  quick-ref de routing.
- **Knowledge Vault** (1 615 c, auto-généré) : l'externaliser hors du chemin
  toujours-chargé suppose de modifier la logique `lovecraft memory distribute`
  (écrire dans un fichier dédié + pointeur). Perd la remontée des lessons
  critiques au démarrage de session.

### Passe 3 — CI auto-dogfooding (⏸️ dépend de #7)

Ne pas câbler le job context-audit sur GitHub Actions tant que
[[2026-06-01-TASK-coordinate-detachment-maturity]] n'a pas tranché l'infra CI
qui subsiste (`OPS-REMOVE-GH-WORKFLOWS`).
