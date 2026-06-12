---
title: Évaluation dependency-cruiser — analyse et drift architectural
id: ULK-spike-depcruiser
status: done
date: 2026-06-12
tags: [architecture, deps, cli, spike, scheduled-review]
verdict: ADOPT — CLI déterministe, intégration CI + drift schedulé
---

# dependency-cruiser — analyse et détection de drift architectural

## Résumé

| Métrique | Valeur |
|----------|--------|
| Verdict | ✅ **ADOPT** |
| Source | github.com/sverweij/dependency-cruiser (MIT) |
| Langages | JS, TS, CoffeeScript, Vue |
| Intégration | CLI pur, 0 API externe, 0 token |
| Prérequis | Node.js + graphviz (pour rendu SVG) |
| Complémentaire | code-review-graph (query-driven), sargeras (audit 10 axes) |

## Fonctionnement

Analyse statique des `import`/`require` d'un projet. Produit :
- Un **graphe de dépendances** (dot/SVG/JSON/archi)
- Un **rapport de violations** contre des règles déclaratives
- Un **format JSON diffable** pour comparer deux états dans le temps

Deux usages distincts :
1. **Enforcement** — casser le build si une règle est violée (CI-first)
2. **Drift review** — diff JSON periodique + revue IA pour catcher le drift graduel

## Installation

```bash
npm i --save-dev dependency-cruiser
# graphviz pour rendu SVG
brew install graphviz       # macOS
apt install graphviz        # Linux
```

## Commandes clés

```bash
# Init — génère .dependency-cruiser.js adapté au projet (TypeScript, ESM, CJS…)
npx depcruise --init

# Graphe visuel complet
npx depcruise src --output-type dot | dot -T svg > deps.svg

# Vue "archi" — collapse les sous-dossiers, plus lisible
npx depcruise src --output-type archi | dot -T svg > archi.svg

# Focus sur un domaine + voisins directs
npx depcruise src --focus "src/billing" --output-type dot | dot -T svg > billing.svg

# Validation des règles (sortie erreurs seulement) — exit 1 si violation
npx depcruise src --validate --exit-code

# JSON brut — format stable pour diff programmatique
npx depcruise src --output-type json > deps.json

# Collapse à profondeur 2 (vue macro)
npx depcruise src --collapse 2 --output-type dot | dot -T svg > macro.svg
```

## Exemple de règles `.dependency-cruiser.js`

```js
module.exports = {
  forbidden: [
    {
      name: "no-cross-domain",
      severity: "error",
      from: { path: "^src/billing" },
      to:   { path: "^src/auth" },
    },
    {
      name: "no-infra-to-domain",
      severity: "warn",
      from: { path: "^src/infrastructure" },
      to:   { path: "^src/domain" },
    },
    {
      name: "no-circular",
      severity: "error",
      from: {},
      to: { circular: true },
    },
  ],
}
```

## Intégration dans ulk — trois patterns

### Pattern 1 — CI enforcement (ci-guard)
```bash
npx depcruise src --validate --exit-code
```
`ci-guard` appelle cette commande, lit les violations, les traduit en findings.
Zéro état à maintenir. Bloquant par défaut si `severity: error`.

### Pattern 2 — Drift review schedulé (agent dédié ou routine 53)
```bash
# Snapshot quotidien / hebdo
npx depcruise src --output-type json > docs/snapshots/deps-$(date +%Y%m%d).json
```
L'agent lit les deux derniers snapshots, diff les edges (nouveaux, supprimés, modules
devenus hub nodes), envoie le diff + le contexte design (`docs/design.md`, ADRs) à
l'IA pour review. Produit un rapport `docs/audits/arch-drift-YYYY-MM-DD.md`.

Charge recommandée : charger `docs/design.md` + `.dependency-cruiser.js` comme
contexte d'intention pour que le LLM juge par rapport aux *décisions intentionnelles*.

### Pattern 3 — Axe sargeras (audit 10 axes)
Axe *Architectural integrity* dans `sargeras` (45) : appeler dep-cruiser, intégrer
les violations et métriques (hub nodes, circulaires, violations cross-domain) dans
le scoring global.

## Comparaison avec code-review-graph

| Critère | dep-cruiser | code-review-graph |
|---------|-------------|-------------------|
| Mode | Validation + snapshot | Query-driven |
| Proactivité | Scheduled / CI | À la demande |
| Diffable | ✅ JSON stable | ❌ |
| Règles déclaratives | ✅ | ❌ |
| Détection drift graduel | ✅ (pattern 2) | ❌ |
| Token savings | N/A (0 token) | −8.2× moyen |
| Prérequis | Node.js | Python 3.10+ |

Les deux sont **complémentaires** : dep-cruiser détecte le drift dans le temps,
code-graph optimise le contexte à la volée.

## Verdict

**ADOPT** — CLI mature (MIT, 6k+ stars), 0 dépendance runtime, JSON stable pour diff.
Le pattern 2 (drift schedulé) est la valeur ajoutée principale dans un contexte de
workflows agentiques : les agents produisent du code vite, dep-cruiser surveille la
cohérence architecturale entre les sessions.

Protocole agent : `framework/agents/_shared/depcruiser-protocol.md`
