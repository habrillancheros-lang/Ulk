---
title: Audit générationnel avec Frodo
description: Évaluer l'adéquation d'un produit à 5 cohortes (Boomers → Gen Alpha) sur 5 dimensions UX, code source + expérience rendue
agent: frodo (62)
phase: review
duration: ~30-45 min
complexity: avancé
updated: 2026-04-27
---

# Audit générationnel avec Frodo

## Contexte

Vous avez un produit (web app, mobile, SaaS, site) et vous voulez savoir **pour quelle génération il est réellement conçu** — au-delà du persona déclaré dans le brief. Frodo audite 5 cohortes (Boomers, Gen X, Millennials, Gen Z, Gen Alpha) sur 5 dimensions UX (UI patterns, interaction, accessibilité, densité contenu, trust signals), combine analyse du code et de l'expérience rendue, et produit un rapport markdown + un JSON validé.

Cas typiques :

- Refonte d'un site dont la cible déclarée (« Millennials urbains ») ne correspond plus à l'audience réelle (Gen Z + Boomers numériques)
- Pitch produit auprès d'investisseurs : démontrer l'adéquation à un segment générationnel
- Repositionnement d'un produit existant (B2C → B2B2C, ou ajout d'une cohorte cible)
- Pré-launch d'une feature majeure : vérifier qu'elle ne casse pas l'usage des cohortes secondaires

## Prérequis

- Repo local accessible (idéal) ou URL déployée (utilisable seule, confiance moindre)
- Skill `docs/generational-audit/` présente dans le repo (livrée avec ulk)
- Python 3 disponible pour la validation JSON (`scripts/validate.py`)
- Marché géographique en tête (FR par défaut, sinon précisez)

## Étapes

### 1. Invocation

```bash
/ulk:frodo
```

ou en langage naturel :

```
audit générationnel
```

ou via Bruce :

```
audit gen
```

### 2. Phase 1 — Cadrage (3 questions)

Frodo demande via `AskUserQuestionTool` :

```
1. Marché géographique principal ?
   - FR (par défaut)
   - EU
   - US
   - Mondial
   - Autre

2. Public cible déclaré, s'il existe ?
   (extrait du README, landing, brief)

3. Audit Gen Alpha pertinent ?
   (uniquement si projet cible explicitement les mineurs)
```

Si vous répondez « audite ce que tu peux », Frodo procède avec les hypothèses raisonnables et les déclare dans le rapport.

### 3. Phase 2 — Chargement de la skill

Frodo lit dans l'ordre :

```
docs/generational-audit/SKILL.md
docs/generational-audit/references/{boomers,gen-x,millennials,gen-z,gen-alpha}.md
docs/generational-audit/criteria/{ui-patterns,interaction-models,accessibility,content-density,trust-signals}.md
docs/generational-audit/templates/{audit-report.md,audit-schema.json}
```

Toutes les affirmations générationnelles dans le rapport pointent vers une source de `references/` ou `criteria/`.

### 4. Phase 3-4 — Inventaire + collecte de signaux

Frodo collecte des signaux concrets via :

```bash
# UI patterns
grep -r "dark:" src/ --include="*.tsx" | wc -l
grep -r "prefers-color-scheme" src/

# Interaction
grep -rE "onTouch|onSwipe|tabIndex|onKeyDown" src/

# Accessibilité
grep -rE "aria-|role=" src/ --include="*.tsx" | wc -l
grep -rE "focus-visible|focus:" src/

# Densité contenu
grep -rE "fontSize|font-size|text-(xs|sm|base|lg|xl)" src/

# Trust signals (paiement, SSO, badges)
grep -riE "stripe|paypal|apple.pay|klarna|alma" src/
grep -riE "google|apple|magic.link|passwordless" src/
```

Si une URL est fournie, `WebFetch` charge la home + 2-3 pages clés.

### 5. Phase 5 — Scoring 5×5

Pour chaque dimension × génération, score 0-5 selon les matrices :

- **0** : bloquant
- **3** : neutre
- **5** : optimisé

Score pondéré /100 par génération (acc. 25%, ui/inter/density 20% chacun, trust 15%).

### 6. Phase 6 — Frictions + recommandations

Top 3 frictions par cohorte (avec `fichier:ligne`) + 15 recos max triées par impact/effort.

### 7. Phase 7 — Production des livrables

```bash
docs/audits/frodo-YYYY-MM-DD.md     # rapport markdown
docs/audits/frodo-YYYY-MM-DD.json   # JSON validé contre le schéma
```

## Exemple de sortie (extraits)

```markdown
# Frodo — Audit Générationnel : MyShop

> Date : 2026-04-27 | Commit : a1b2c3d
> Stack : TypeScript · Next.js · Vercel
> Marché : FR | Cible déclarée : « Millennials urbains 28-40 ans »
> Confiance : haute

## Résumé exécutif

**Cible la mieux servie** : Gen Z — score 78/100
**Cible la moins servie** : Boomers — score 41/100
**Décalage cible/réalité** : écart de 18 points (cible déclarée Millennials = 60/100)

Le produit performe sur les jeunes audiences (mobile-first, swipe, SSO Google/Apple)
mais échoue sur les Boomers (densité texte 12px, pas de mode contraste, navigation
sans breadcrumb). La cible déclarée « Millennials » est servie correctement mais
n'est pas le segment dominant.

## Scores par cohorte

| Génération | Score /100 | Confiance | Statut |
|------------|------------|-----------|--------|
| Boomers (1946-1964) | 41 | H | 🔴 |
| Gen X (1965-1980) | 58 | H | 🟡 |
| Millennials (1981-1996) | 60 | H | 🟡 |
| Gen Z (1997-2012) | 78 | H | 🟢 |
| Gen Alpha (2013+) | N/A | — | ⚪ |

## Frictions par génération

### Boomers — score 41/100

1. **Police corps trop petite** — `src/app/globals.css:42` — `font-size: 12px`
   sur `body` — réf : `criteria/accessibility.md` § Tailles minimales
2. **Pas de breadcrumb** — `src/components/Layout.tsx:18` — navigation par
   recherche uniquement, pas de fil d'Ariane — réf : `criteria/ui-patterns.md`
   § Patterns familiers Boomers
3. **Trust signals absents** — pas de logo carte bancaire visible avant
   checkout — réf : `references/boomers.md` § Sécurité visible

## Recommandations triées par impact/effort

| # | Cible | Zone | Action | Effort |
|---|-------|------|--------|--------|
| 1 | Boomers | Typo corps | `body { font-size: 16px }` (vs 12px) | S |
| 2 | Boomers | Trust signals | Ajouter logos CB + cadenas SSL en footer | S |
| 3 | Gen X | Navigation | Ajouter breadcrumb sur pages produit | M |
| 4 | Boomers | Onboarding | Mode « grands caractères » dans préférences | M |
| ... |
```

## Variantes

- **Variante A — URL seule** : si vous n'avez pas accès au code, donnez juste l'URL. Confiance abaissée à « moyenne », mais audit toujours possible (rendu uniquement).
- **Variante B — Comparaison avant/après** : lancez Frodo avant une refonte, puis après. Comparez les deux JSON pour mesurer l'impact générationnel.
- **Variante C — Focus cohorte** : `frodo focus=gen-z` pour ne scorer qu'une génération (utile en pré-launch d'une feature ciblée).
- **Variante D — Skip Gen Alpha** : si votre produit ne cible pas les mineurs, Frodo marque automatiquement Gen Alpha en `N/A` plutôt que de forcer un score peu pertinent.

## Agents enchaînés

| Finding Frodo | Agent suivant |
|---------------|---------------|
| Score Gen Z/Alpha bas, refonte UX nécessaire | **Stark (58)** + skill `hue` (génération design system adapté) |
| Friction accessibilité majeure (dim. < 2) | **a11y-auditor (06)** pour audit WCAG 2.2 dédié |
| Décalage cible déclarée vs cible réelle | **mdr (61)** mode=advise pour repositionnement produit |
| DA inadaptée à la cible majoritaire | **agathe (60)** mode=review |
| Recos à transformer en backlog | **shuri (01)** mode=todo |

Flux typique pour un repositionnement : `frodo (62)` → `mdr (61)` (advise) → `stark (58)` ou `agathe (60)` → `shuri (01)` (todo).

## Troubleshooting

| Symptôme | Cause probable | Résolution |
|----------|----------------|------------|
| « Skill `docs/generational-audit/` absente » | La skill n'a pas été pull depuis main | `git pull` ou cloner le repo ulk à jour |
| Niveau de confiance « basse » | < 50% des dimensions ont des signaux | Fournir l'URL en plus du repo, ou plus de pages WebFetch |
| Gen Alpha score étrange | Projet ne cible pas les mineurs mais Frodo a forcé un score | Répondre « non » à la Q3 du cadrage |
| JSON validation fail | Champ manquant ou mal typé | Frodo corrige automatiquement et re-valide ; si l'erreur persiste, vérifier `templates/audit-schema.json` |
| Sources francophones uniquement | Marché ≠ FR mais sources surtout françaises | Frodo alerte ; compléter manuellement avec sources locales |

## Voir aussi

- `framework/agents/audit/62-frodo.md` — agent complet
- `docs/generational-audit/SKILL.md` — méthodologie canonique (5 phases)
- `docs/generational-audit/references/` — données par cohorte (sourcées)
- `docs/generational-audit/criteria/` — matrices de scoring par dimension
- [18-sargeras-10-axes](/docs/guides/use-cases/18-sargeras-10-axes) — audit omniscient (complémentaire)
- [05-a11y-audit](/docs/guides/use-cases/05-a11y-audit) — audit WCAG dédié (deeper que la dim. accessibilité de Frodo)
