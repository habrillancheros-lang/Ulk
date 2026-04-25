<!--
Adapted from addyosmani/agent-skills (MIT) — skills/code-simplification/SKILL.md — 2026-04-09
Source: https://github.com/addyosmani/agent-skills/blob/main/skills/code-simplification/SKILL.md
Author: Addy Osmani
Import context: ulk ULK-048 phase 3 PR#3 (adaptation: condensed, re-focused on ulk workflow)
See: agents/_shared/checklists/README.md and docs/analysis/addyosmani-skills-eval-2026-04.md
Modifications: condensation (~70% original), ulk-specific wiring (vision/2b3/simplify built-in),
              ulk annotations marked [ulk].
-->

# Simplify Principles — Protocol partagé

> Protocole de référence pour tout agent ulk qui invoque le skill natif `/simplify`
> (built-in Claude Code, spawn 3 sous-agents parallèles : reuse, quality, efficiency).
> **Agents concernés** : vision (05), 2b3 (08), vision mode=simplify, blackemperor (18) mode=legacy.

## Pourquoi ce fichier

Le skill natif `/simplify` est puissant mais générique. Sans direction claire, il peut :
- Sur-simplifier (inline excessif, perte de nommage explicite)
- Introduire des changements hors scope (drive-by refactor)
- Casser des conventions de projet silencieusement
- Toucher du code perf-critical manuellement tuné

Ce document donne aux agents ulk la **grille de décision** à appliquer **avant** et **pendant** l'invocation de `/simplify`, pour éviter ces écueils.

---

## Les 5 principes (à lire avant d'invoquer /simplify)

### 1. Preserve Behavior Exactly

Ne change jamais ce que le code fait — uniquement comment il s'exprime. Inputs, outputs, side effects, error behavior, edge cases **identiques**.

```
AVANT CHAQUE CHANGEMENT, DEMANDER :
→ Même output pour chaque input ?
→ Même comportement d'erreur ?
→ Mêmes side effects et ordering ?
→ Tous les tests existants passent sans modification ?
```

Si doute, ne pas simplifier.

### 2. Follow Project Conventions

Simplifier = rendre le code **plus cohérent avec le codebase**, pas imposer des préférences externes. Avant d'agir :

1. Lire `CLAUDE.md` et `_shared/base-rules.md`
2. Étudier comment le code voisin gère des patterns similaires
3. Matcher le style projet pour : imports, déclarations, naming, error handling, types

**Simplification qui casse la cohérence = churn, pas simplification.**

### 3. Prefer Clarity Over Cleverness

Code explicite > code compact si le compact demande une pause mentale pour parser.

```typescript
// ❌ Dense ternary chain
const label = isNew ? 'New' : isUpdated ? 'Updated' : isArchived ? 'Archived' : 'Active';

// ✅ Readable mapping
function getStatusLabel(item: Item): string {
  if (item.isNew) return 'New';
  if (item.isUpdated) return 'Updated';
  if (item.isArchived) return 'Archived';
  return 'Active';
}
```

**Moins de lignes n'est PAS le but. La vitesse de compréhension, oui.**

### 4. Maintain Balance (Éviter l'over-simplification)

Traps à surveiller :

- **Inlining trop agressif** — retirer un helper qui donnait un nom à un concept rend le call site plus dur à lire
- **Fusion de logiques non liées** — deux fonctions simples fusionnées en une complexe ≠ simpler
- **Retrait d'abstractions "inutiles"** — certaines existent pour l'extensibilité/testabilité, pas la complexité
- **Optimisation pour le line count** — moins de lignes n'est pas le but

### 5. Scope to What Changed

Par défaut, simplifier uniquement le code **récemment modifié**. Pas de drive-by refactor sur du code non lié sauf demande explicite. Les simplifications hors scope créent du bruit dans les diffs et des régressions.

---

## Processus d'invocation

### Étape 1 : Comprendre avant de toucher (Chesterton's Fence)

Avant de changer ou retirer quoi que ce soit, comprendre **pourquoi** ça existe.

```
AVANT DE SIMPLIFIER, RÉPONDRE :
- Quelle est la responsabilité de ce code ?
- Qui l'appelle ? Qu'appelle-t-il ?
- Quels sont les edge cases et error paths ?
- Des tests définissent-ils le comportement attendu ?
- Raison historique ? (perf, contrainte plateforme, bug fix)
- Git blame : quel était le contexte original ?
```

Si tu ne peux pas répondre : **lire plus de contexte d'abord**, ne pas invoquer `/simplify`.

### Étape 2 : Identifier les opportunités

Patterns concrets à chercher (pas des vagues "code smells") :

**Complexité structurelle :**

| Pattern | Signal | Simplification |
|---|---|---|
| Deep nesting (3+ niveaux) | Contrôle de flux dur à suivre | Guard clauses / helpers |
| Long functions (50+ lignes) | Multi-responsabilité | Split en fonctions focalisées |
| Nested ternaries | Mental stack requis | if/else ou lookup objects |
| Boolean param flags | `doThing(true, false, true)` | Options objects ou fonctions séparées |
| Repeated conditionals | Même `if` à plusieurs endroits | Predicate nommé |

**Naming / readability :**

| Pattern | Signal | Fix |
|---|---|---|
| Generic names | `data`, `result`, `temp`, `val`, `item` | Rename descriptif |
| Abbreviations | `usr`, `cfg`, `btn`, `evt` | Full words (sauf `id`, `url`, `api`) |
| Misleading names | `get` qui mute state | Rename au comportement réel |
| Commentaires "what" | `// increment counter` | Supprimer |
| Commentaires "why" | `// Retry because API flaky` | **Garder** |

**Redondance :**

| Pattern | Signal | Fix |
|---|---|---|
| Logique dupliquée | 5+ lignes identiques à N endroits | Extract shared function |
| Dead code | Branches inatteignables, unused vars, commented blocks | Supprimer (après confirmation) |
| Wrappers sans valeur | `function foo(x) { return bar(x); }` | Inline |
| Over-engineered patterns | Factory-of-factory, strategy-with-one-strategy | Direct approach |
| Redundant type assertions | Cast vers type déjà inféré | Supprimer |

### Étape 3 : Appliquer incrémentalement

**Une simplification à la fois. Tests après chaque change.**

```
POUR CHAQUE SIMPLIFICATION :
1. Make the change
2. Run test suite
3. Tests pass → commit (ou continue)
4. Tests fail → revert et reconsider
```

**Règle des 500 [ulk] :** si un refactor touche > 500 lignes, investir dans l'automation (codemods, sed scripts, AST) au lieu d'édits manuels. Pour ulk, utiliser `/batch` (voir `.claude/rules/native-features.md`).

**Séparer refactor et feature/bugfix.** Un PR qui refactor ET ajoute une feature = deux PRs.

### Étape 4 : Vérifier le résultat

Après toutes les simplifications, step back :

```
COMPARE AVANT / APRÈS :
- Le code simplifié est-il GENUINEMENT plus facile à comprendre ?
- Ai-je introduit des patterns incohérents avec le codebase ?
- Le diff est-il clean et reviewable ?
- Un teammate approuverait-il ce change ?
```

Si la version "simplifiée" est plus dure à comprendre → revert. Toutes les tentatives ne réussissent pas.

---

## Red Flags (STOP si tu vois ça)

- Simplification qui requiert de modifier les tests pour passer → tu as changé le comportement
- Code "simplifié" plus long et plus dur à suivre que l'original
- Renommage qui matche tes préférences au lieu des conventions projet
- Retrait de error handling parce que "ça fait plus clean"
- Simplification de code que tu ne comprends pas complètement
- Batching de plusieurs simplifications dans un gros commit non reviewable
- Refactor de code hors scope de la tâche courante sans demande explicite

---

## Common Rationalizations (et leur réalité)

| Rationalisation | Réalité |
|---|---|
| "Ça marche, inutile de toucher" | Code qui marche mais est dur à lire sera dur à fixer quand il casse. Simplifier maintenant fait gagner du temps sur chaque change futur. |
| "Moins de lignes = toujours plus simple" | Un ternaire imbriqué sur 1 ligne n'est pas plus simple qu'un if/else sur 5 lignes. Simplicité = vitesse de compréhension, pas line count. |
| "Je simplifie ce code non lié en passant" | Les simplifications hors scope créent des diffs bruyants et des régressions. Reste focalisé. |
| "Les types sont auto-documentants" | Les types documentent la structure, pas l'intent. Une fonction bien nommée explique le *pourquoi* mieux qu'une signature le *quoi*. |
| "Cette abstraction pourrait servir plus tard" | Ne pas préserver des abstractions spéculatives. Pas utilisée maintenant = complexité sans valeur. Remove + re-add if needed. |
| "L'auteur original devait avoir une raison" | Peut-être. Check git blame (Chesterton's Fence). Mais la complexité accumulée n'a souvent aucune raison — juste le résidu de l'itération sous pression. |
| "Je refactor pendant que j'ajoute cette feature" | Séparer refactor et feature work. Mixed changes = harder to review/revert. |

---

## Verification Checklist (après un pass de simplification)

- [ ] Tous les tests existants passent sans modification
- [ ] Build OK sans nouveaux warnings
- [ ] Linter/formatter OK (pas de régression style)
- [ ] Chaque simplification est un commit reviewable incrémental
- [ ] Diff clean — pas de changes non liés mélangés
- [ ] Code simplifié suit les conventions projet (check CLAUDE.md)
- [ ] Aucun error handling retiré ou affaibli
- [ ] Pas de dead code laissé (unused imports, branches inatteignables)
- [ ] Un teammate approuverait comme une net improvement

---

## Usage depuis un agent ulk

```markdown
## Phase S4 : Application via /simplify

**Avant d'invoquer `/simplify`, lire `_shared/simplify-principles.md`**
pour la grille de décision (5 principes, process 4 étapes, red flags).

Pour chaque fichier prioritaire :
```
/simplify focus on [issues identifiées]
```
```

## Protection par `simplify-ignore` (hook optionnel)

Pour protéger du code perf-critical ou manuellement tuné contre l'over-simplification,
ulk fournit le hook `simplify-ignore` en opt-in :

```bash
./install.sh --with-simplify-hook
```

Voir `.claude/hooks-examples/simplify-ignore.json` pour la config, et
`.claude/hooks-examples/README.md` pour l'annotation syntax et les caveats.

**Exemple d'annotation :**

```js
/* simplify-ignore-start: perf-critical */
// manually unrolled XOR — 3x faster than a loop
result[0] = buf[0] ^ key[0];
result[1] = buf[1] ^ key[1];
result[2] = buf[2] ^ key[2];
result[3] = buf[3] ^ key[3];
/* simplify-ignore-end */
```

Le hook remplace le bloc par `BLOCK_<hash>: perf-critical` pendant que le model opère, puis restaure l'original au Stop event.

---

## Références

- Source upstream : [addyosmani/agent-skills `code-simplification`](https://github.com/addyosmani/agent-skills/blob/main/skills/code-simplification/SKILL.md) (MIT)
- ulk eval : `docs/analysis/addyosmani-skills-eval-2026-04.md`
- ulk checklists shared : `_shared/checklists/`
- Native Claude Code skill : `/simplify` (spawns 3 parallel agents — reuse, quality, efficiency)
- Wiring agents : `05-vision.md` (Phase S4), `08-2b3.md` (light simplify step)
