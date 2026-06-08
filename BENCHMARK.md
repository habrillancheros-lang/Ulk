# BENCHMARK — Optimisations token ulk

> Mesuré le 2026-06-08 · ulk v6.0.1 · 0 appel API
> Méthode : approximation `len(text) / 4` (cohérente avec evaluate/reports/summary.md)

## Résultats

| # | Optimisation | Baseline | Optimisé | Gain mesuré | Gain annoncé |
|---|-------------|----------|----------|-------------|--------------|
| T1 | Découverte catalogue — registry 📐 | 374,575 tok | 26,462 tok | −93% | — |
| T2 | Navigation fichier TS — symbols 📐 | 5,475 tok | 487 tok | −91% | 40-74% |
| T3 | Rapport agent — Caveman mode 📐 | 1,400 tok | 156 tok | −89% | 79% |
| T4 | Commande verbose — RTK 🟢 | (voir top commandes) | (voir top commandes) | −7% | 60-90% (cas optimal) |
| T5 | Session lock — cache hits (théorique) 📐 | $0.1819/tour | $0.0353/tour | −81% | ~92% coût input (cache hit = 0.10×) |
| T6 | CLAUDE.md self-optimization (dogfooding) 🟢 | 4,005 tok | 3,015 tok | −25% | −46% annoncé (caveman-compress) |

🟢 = mesuré en live · 📐 = statique/théorique

## Détail par optimisation

### T1 — Découverte catalogue — registry

**Description** : Lire les 107 fichiers .md agents vs charger registry.json pour découvrir le catalogue

> ⚠️ Honnêteté : registry.json inclut tous les champs frontmatter — il est dense mais navigable par un agent ; le gain est réel seulement si la tâche est de découvrir (pas de lire le corps)

### T2 — Navigation fichier TS — symbols

**Description** : Lire un fichier entier vs utiliser l'index de symboles pour trouver une fonction

| Fichier | Lignes | Full (tok) | Symbols (tok) | Gain |
|---------|--------|------------|---------------|------|
| `framework/packages/core/src/parsers/todo-parser.ts` | 266 | 1,661 | 143 | −91% |
| `framework/packages/core/src/parsers/spec-parser.ts` | 232 | 1,380 | 168 | −88% |
| `framework/packages/core/src/types/index.ts` | 225 | 1,310 | 142 | −89% |
| `framework/packages/core/src/github/client.ts` | 209 | 1,124 | 34 | −97% |

> ⚠️ Honnêteté : L'index regex ne contient pas les types inline ni les overloads ; savings réels dépendent de la tâche

### T3 — Rapport agent — Caveman mode

**Description** : Rapport 2b3 checkpoint verbose vs mode caveman (format télégraphique)

> ⚠️ Honnêteté : Le gain varie selon le type de rapport : 2b3 > sargeras > godspeed ; −79% est le cas optimal

### T4 — Commande verbose — RTK

**Description** : Gain mesuré sur 46245 commandes réelles (source: rtk gain)

**Top commandes (gain moyen)** :

| Commande | Invocations | Gain moyen |
|----------|-------------|------------|
| `rtk grep` | 5677 | −15.1% |
| `rtk read` | 4662 | −20.9% |
| `rtk:toml ps aux` | 42 | −97.8% |
| `rtk git diff HEAD -U0` | 127 | −15.5% |
| `rtk git commit` | 256 | −92% |

> ⚠️ Honnêteté : Le gain global (~7%) est bas car RTK couvre aussi les commandes déjà courtes. Sur les commandes réellement verbeuses : 60-99%.

### T5 — Session lock — cache hits (théorique)

**Description** : Coût tokens estimé avec vs sans session lock, sur ~50K tokens input/tour

**Hypothèses** :
- `session_tokens` = 50000
- `cache_fraction` = 0.85
- `input_price_per_mtok` = 3
- `cache_write_multiplier` = 1.25
- `cache_hit_multiplier` = 0.1

> ⚠️ Honnêteté : Le gain réel dépend du ratio tours/session et du taux de hit effectif. Cache TTL = 5 min.

### T6 — CLAUDE.md self-optimization (dogfooding)

**Description** : ulk applique ses propres outils d'optimisation à son propre CLAUDE.md — le fichier le plus lu de l'écosystème

**Progression par passe** :

| Passe | Tokens | Gain vs baseline |
|-------|--------|-----------------|
| Passe 1 — déduplication sûre | 3,736 tok | −7% |
| Passe 2 — Knowledge Vault externalisé | 3,398 tok | −15% |
| Actuel (mesuré live) | 3,015 tok | −25% |

> ⚠️ Honnêteté : Le gain compte la mise en pointeurs et l'externalisation de sections. Les infos restent accessibles via @-imports et .claude/rules/ ; elles ne sont plus chargées à chaque session.

## Cas où ulk n'apporte rien ou coûte plus

| Cas | Impact | Pourquoi |
|-----|--------|---------|
| Cache write (1er tour session) | +25% coût input | Écrire le cache coûte 1.25× vs lire |
| Session < 3 tours | Amortissement nul | Cache write 1er tour jamais remboursé |
| Commande courte (<50 tok) | RTK sans effet | Rien à compresser |
| Agent de build (brique, task-runner) | Symbols inutile | Tâche = écriture, pas lecture |
| registry.json sur 1er chargement | Overhead parse | JSON parsing légèrement plus lent que Markdown |

## Méthodologie

- Approximation tokens : `Math.ceil(len(text) / 4)` — cohérente avec `evaluate/reports/summary.md`
- Symbols : extraction regex (minorante — `typescript-language-server` est plus compact)
- Caveman : fixture construite manuellement depuis un checkpoint de session réel
- Cache hits : non mesurables sans appel API — valeurs de référence Anthropic pricing 2026-06
- RTK : mesuré en live si `rtk` installé, sinon valeurs de référence

Pour rejouer : `node evaluate/benchmark-ulk.cjs`
