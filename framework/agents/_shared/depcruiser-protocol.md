---
name: depcruiser-protocol
type: protocol
description: Protocole partagé dependency-cruiser — analyse statique des dépendances JS/TS, enforcement de règles architecturales, et détection de drift schedulée. Complémentaire à code-review-graph (query-driven) et sargeras (audit 10 axes).
---

# Dependency-Cruiser Protocol

> Source : https://github.com/sverweij/dependency-cruiser (MIT)
> CLI Node.js pour l'analyse statique des `import`/`require` JS/TS/CoffeeScript/Vue.
> Deux rôles dans ulk : **enforcement CI** (règles déclaratives) + **drift review schedulée** (diff JSON).

## Principe

**CLI-first, 0 token** : dep-cruiser ne consomme aucun token LLM.
Son rôle est de **matérialiser la structure** → le LLM l'interprète.

### Décision dep-cruiser vs code-review-graph

| Besoin | Outil |
|--------|-------|
| Détecter un drift graduel entre deux sessions | **dep-cruiser** (snapshot + diff) |
| Bloquer le build si une règle est violée | **dep-cruiser** (`--validate --exit-code`) |
| Visualiser l'architecture d'un domaine | **dep-cruiser** (`--output-type archi`) |
| Optimiser le contexte tokens à la volée | **code-review-graph** (Tree-sitter + SQLite) |
| Trouver quels fichiers sont impactés par un changement | **code-review-graph** (BFS) |

## Installation

```bash
npm i --save-dev dependency-cruiser
brew install graphviz   # pour rendu SVG (macOS)
```

Init du projet (génère `.dependency-cruiser.js` adapté au stack) :
```bash
npx depcruise --init
```

## Commandes agents

### Validation des règles — CI enforcement
```bash
# Exit 1 si violation severity: error — à utiliser dans ci-guard
npx depcruise src --validate --exit-code --output-type err
```

### Snapshot JSON — base du diff de drift
```bash
# Générer un snapshot daté
npx depcruise src --output-type json > docs/snapshots/deps-$(date +%Y%m%d).json
```

### Vue architecture — lecture humaine ou agent
```bash
# Vue archi (collapse sous-dossiers) → SVG
npx depcruise src --output-type archi | dot -T svg > archi.svg

# Focus sur un domaine spécifique + voisins directs
npx depcruise src --focus "src/billing" --output-type dot | dot -T svg > billing.svg

# Collapse à profondeur 2 (vue macro)
npx depcruise src --collapse 2 --output-type dot | dot -T svg > macro.svg
```

## Pattern 1 — CI enforcement (ci-guard)

Appeler en fin de pipeline CI. L'agent lit la sortie `--output-type err` et traduit
les violations en findings actionnables.

```bash
npx depcruise src --validate --exit-code
```

Règles déclaratives dans `.dependency-cruiser.js` (exemple) :
```js
forbidden: [
  { name: "no-circular",     severity: "error", from: {}, to: { circular: true } },
  { name: "no-cross-domain", severity: "error",
    from: { path: "^src/billing" }, to: { path: "^src/auth" } },
]
```

## Pattern 2 — Drift review schedulée

Workflow pour un agent de surveillance architecturale (agent dédié ou routine 53) :

```
1. npx depcruise src --output-type json > docs/snapshots/deps-YYYYMMDD.json
2. Lire le snapshot précédent (J-1, J-7, ou dernier)
3. Diff programmatique :
   - Nouveaux edges (imports apparus)
   - Edges supprimés
   - Modules avec +N entrants (candidats god-file)
   - Nouvelles violations de règles
4. Charger le contexte d'intention :
   - docs/design.md  → décisions de design intentionnelles
   - .dependency-cruiser.js → règles explicites
   - ADRs si présents
5. Envoyer le diff + contexte au LLM pour review
6. Produire docs/audits/arch-drift-YYYY-MM-DD.md
```

### Métriques de drift à surveiller

| Signal | Seuil d'alerte | Ce que ça indique |
|--------|---------------|-------------------|
| Module avec > 10 entrants (imports) | +3 depuis dernier snapshot | God-file en formation |
| Nouveau edge cross-domain | Tout edge | Violation de frontière |
| Dépendance circulaire nouvelle | Toute nouvelle | Dette structurelle |
| Direction inversée (infra → domain) | Tout edge | Violation Clean Architecture |
| Module avec 0 entrant (orphan) | Stable > 2 snapshots | Dead code |

## Pattern 3 — Axe architectural dans sargeras

Quand sargeras (45) effectue son audit 10 axes, il peut appeler dep-cruiser comme
source de vérité pour l'axe *Architecture & couplage* :

```bash
npx depcruise src --validate --output-type json | \
  jq '.summary | {violations: .violations, error: .error, warn: .warn}'
```

Intégrer les métriques de violations dans le scoring sargeras (0-10).

## Contexte à charger lors d'une review IA

Pour une interprétation pertinente du diff, l'agent doit fournir au LLM :

1. **`docs/design.md`** — source de vérité design (décisions intentionnelles)
2. **`.dependency-cruiser.js`** — règles explicites (ce qui est *interdit*)
3. **ADRs** si présents dans `docs/` — *pourquoi* les frontières sont là où elles sont

Sans ce contexte, le LLM ne peut pas distinguer un drift accidentel d'une évolution
intentionnelle de l'architecture.

## Format de rapport (`docs/audits/arch-drift-YYYY-MM-DD.md`)

```markdown
# Arch Drift Review — YYYY-MM-DD

## Résumé
- Snapshot comparé : deps-YYYYMMDD.json vs deps-YYYYMMDD.json
- Nouveaux edges : N
- Edges supprimés : N
- Violations nouvelles : N

## Findings

### 🔴 CRITICAL — [Nom du finding]
- **Fichier** : `src/billing/invoice.ts:12`
- **Edge** : `src/billing` → `src/auth`
- **Problème** : violation de frontière domain billing/auth
- **Recommandation** : extraire l'interface partagée dans `src/shared/`

### 🟠 WARNING — God-file en formation
- **Fichier** : `src/api/routes.ts`
- **Entrants** : 14 modules (était 9 il y a 7 jours)
- **Recommandation** : découper en sous-routeurs par domaine

## Tendances
[Tableau des métriques hub-nodes sur les N derniers snapshots]
```

## Agents concernés

| Agent | Usage |
|-------|-------|
| `ci-guard` | Enforcement `--validate --exit-code` en CI |
| `sargeras` (45) | Axe architectural, métriques violations |
| `routine` (53) | Drift review schedulée (cron hebdo recommandé) |
| Agent dédié futur | Snapshot + diff + review IA autonome |
