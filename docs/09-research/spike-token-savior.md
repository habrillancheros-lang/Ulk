---
title: "SPIKE-003 — Token Savior (LSP Navigation)"
date: 2026-04-29
status: complete
verdict: ADOPT-CONDITIONAL
---

# SPIKE-003 — Token Savior : Navigation LSP vs Lecture Fichier

## Contexte

**Source** : `docs/spec-token-optimizers.md` §2.10 — Token Savior  
**Claim** : navigation symbolique via LSP → −30 à −50% tokens sur lectures de code  
**Objectif** : mesurer sur `framework/packages/core/` (917 lignes, 5 fichiers TypeScript), valider le claim, décider de INTG-010 (`/symbols` skill)

---

## Setup Expérimental

### Cible

```
framework/packages/core/src/
├── parsers/spec-parser.ts   221 L   5 725 B
├── parsers/todo-parser.ts   267 L   6 825 B
├── types/index.ts           191 L   4 534 B
├── github/client.ts         196 L   4 757 B
└── index.ts                  42 L     824 B
                             ─────   ───────
Total                        917 L  22 665 B
```

### Pré-requis LSP

```bash
npm install -g typescript-language-server typescript
```
> Non installé par défaut. Ajout nécessaire dans les environnements Managed Agents.

### Méthodologie

- **Baseline** : coût outil `Read` = `(bytes_fichier + lignes × 5) / 4` tokens  
  (les 5 bytes supplémentaires/ligne = préfixe numéro de ligne du Read tool)  
- **LSP** : mesure des réponses réelles (`documentSymbol`, `hover`, `workspaceSymbol`)  
  Estimation : chars_réponse / 4 tokens

---

## Tâche 1 — "Que retourne `parseSpecFile` ?"

### Baseline (lire spec-parser.ts entier)

```
5 725 B fichier + 221 lignes × 5 B = 6 830 B / 4 ≈ 1 708 tokens
```

### LSP (documentSymbol → hover)

**Étape 1** — `documentSymbol(spec-parser.ts)` :  
Retourne 50 entrées avec noms, types, numéros de ligne. Repérage de `parseSpecFile` → ligne 169.  
Taille réponse : ~1 770 chars / 4 ≈ **443 tokens**

**Étape 2** — `hover(spec-parser.ts:169)` :  
```typescript
function parseSpecFile(content: string, filePath?: string): SpecFile
```
> Parse a spec.md file with YAML frontmatter and hierarchical markdown sections.
> Returns a structured SpecFile with frontmatter, document title, and
> a nested tree of sections based on heading levels.

Taille réponse : ~380 chars / 4 ≈ **95 tokens**

**Total LSP : 443 + 95 = 538 tokens**

| | Tokens | Delta |
|--|--------|-------|
| Baseline | 1 708 | — |
| LSP | 538 | **−74%** |
| Économie | **1 170 tokens** | |

---

## Tâche 2 — "Quels champs a `TodoItem` ?"

### Baseline (lire types/index.ts entier)

```
4 534 B + 191 × 5 B = 5 489 B / 4 ≈ 1 372 tokens
```

### LSP (documentSymbol)

**Étape 1** — `documentSymbol(types/index.ts)` :  
Retourne 89 entrées incluant l'arbre complet de `TodoItem` avec ses 10 champs :
```
TodoItem (Interface) - Line 32
  blockedBy (Property) - Line 50
  checked (Property) - Line 42
  completionDate (Property) - Line 48
  effort (Property) - Line 46
  id (Property) - Line 34
  priority (Property) - Line 38
  raw (Property) - Line 52
  status (Property) - Line 40
  tags (Property) - Line 44
  title (Property) - Line 36
```
Taille réponse : ~3 120 chars / 4 ≈ **780 tokens**

| | Tokens | Delta |
|--|--------|-------|
| Baseline | 1 372 | — |
| LSP | 780 | **−43%** |
| Économie | **592 tokens** | |

> Note : la réponse inclut tous les autres types (Agent, GitHubIssue, etc.) — bruit non nul.  
> Si seul TodoItem est nécessaire, le signal utile est ~150/780 tokens (19%).  
> Malgré le bruit, reste 43% moins cher que lire le fichier.

---

## Tâche 3 — "Que re-exporte le package ?"

### Baseline (lire index.ts)

```
824 B + 42 × 5 B = 1 034 B / 4 ≈ 259 tokens
```

### LSP

**Tentative 1** — `documentSymbol(index.ts)` :  
```
No symbols found in document.
```
> Échec : fichier barrel (re-exports purs via `export { … } from './…'`).  
> Le LSP TS ne synthétise pas les re-exports comme symboles locaux.

**Tentative 2** — `workspaceSymbol` (pas de filtre query dans l'API) :  
Retourne **268 symboles** à travers les 5 fichiers.  
Taille réponse : ~9 380 chars / 4 ≈ **2 345 tokens**

**Décision : fallback vers Read(index.ts) → 259 tokens**

| | Tokens | Delta |
|--|--------|-------|
| Baseline | 259 | — |
| documentSymbol | ÉCHEC | — |
| workspaceSymbol | 2 345 | **+805% (régression)** |
| Fallback Read | 259 | **0% (pas de régression)** |

> Règle dérivée : si `documentSymbol` retourne 0 symboles → `Read` file immédiatement.

---

## Analyse globale

### Synthèse des 3 tâches

| Tâche | Baseline | LSP | Économie |
|-------|----------|-----|----------|
| T1 — signature de fonction | 1 708 | 538 | **−1 170 (-74%)** |
| T2 — champs d'interface | 1 372 | 780 | **−592 (-43%)** |
| T3 — exports package (barrel) | 259 | 259* | **0 (fallback)** |
| **Total** | **3 339** | **1 577** | **−1 762 (-53%)** |

\* avec fallback automatique, aucune régression

### Pattern optimal

```
1. documentSymbol(fichier)
   ├─ 0 symboles → Read(fichier)   [fallback, ~100ms]
   └─ N symboles → trouver le symbole cible → line N
       └─ hover(fichier:lineN)     [type + docstring précis]
```

Pour les analyses cross-fichiers (impact d'un changement de type) :
```
findReferences(fichier:lineN) → liste tous les appelants → cibler les reads
```
> Non mesuré dans ce spike mais logiquement 5-10× plus économique que lire chaque fichier potentiellement impacté.

---

## Contraintes identifiées

| Contrainte | Impact | Mitigation |
|------------|--------|------------|
| `typescript-language-server` non installé par défaut | Bloquant | Ajouter à `--with-managed-agents` + doc install |
| Démarrage serveur LSP ~2s (cold) | Latence première requête | Warm-up dans le kickoff prompt |
| Fichiers barrel (index.ts) : 0 symboles | Régression potentielle | Règle de fallback automatique |
| `workspaceSymbol` sans filtre query | Trop large (2 345 tokens) | Ne jamais utiliser sans fallback scope |
| Couverture : TypeScript/JavaScript uniquement | Manque d'universalité | Suffisant pour ulk (monorepo TS) |

---

## Verdict

**ADOPT — Conditionnel** ✅

Les économies sont réelles et significatives (−43% à −74% sur les fichiers > 150 lignes),  
et la règle de fallback élimine les régressions sur les cas problématiques.

**Conditions d'adoption :**
1. Ajouter `typescript-language-server` à l'env Managed Agents (`--with-managed-agents`)  
2. Implémenter la règle de fallback : `documentSymbol → 0 symboles → Read`  
3. Proscrire `workspaceSymbol` sans scope défini (trop coûteux)

**Débloque :** INTG-010 (`/symbols` skill : documentSymbol + hover + findReferences pipeline)

---

## Recommandations d'implémentation INTG-010

### Usage recommandé (skill `/symbols`)

```
# Inspecter un fichier
/symbols framework/packages/core/src/parsers/todo-parser.ts

# Obtenir le type complet d'un symbole
/symbols framework/packages/core/src/parsers/spec-parser.ts parseSpecFile

# Trouver les usages d'un type
/symbols --refs framework/packages/core/src/types/index.ts TodoItem
```

### Règles d'usage intégrées à la skill

| Situation | Action recommandée |
|-----------|-------------------|
| Fichier > 150 lignes + besoin d'un symbole spécifique | `documentSymbol` → `hover` |
| Fichier ≤ 150 lignes | `Read` directement (moins cher) |
| Fichier barrel (0 symboles) | `Read` directement |
| Impact analysis cross-fichiers | `findReferences` |
| Aperçu global d'un package | `documentSymbol` sur chaque fichier source (pas `workspaceSymbol`) |

### Relation avec TOK-001

Ce spike débloque la décision TOK-001 du côté Token Savior.  
SPIKE-005 (Code Review Graph, Tree-sitter) reste à réaliser pour comparer les deux approches sur les tâches d'audit de grande envergure (sargeras, ed209).
