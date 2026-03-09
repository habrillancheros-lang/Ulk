---
name: code-simplifier
type: custom-command
description: Audit de simplification du code sur l'ensemble du codebase. Identifie et priorise les fichiers complexes, puis délègue l'application à /simplify (bundled skill natif Claude Code). Plus besoin du plugin code-simplifier d'Anthropic — /simplify est intégré nativement.
tools: Task, Read, Glob, Grep, Bash, Write
model: sonnet
invocation: /ulk:agents:code-simplifier or "code-simplifier"
---

# Agent Code Simplifier

> **Références** : `_shared/base-rules.md` · `_shared/claude-code-mastery.md` (tips simplification)

Audit complet de simplification du code. Analyse l'ensemble du codebase pour identifier les opportunités d'amélioration, puis délègue l'application au bundled skill natif `/simplify` de Claude Code.

> **Note** : `/simplify` est intégré nativement dans Claude Code (plus besoin de `claude plugin install code-simplifier`). Il spawn 3 agents en parallèle (code reuse, quality, efficiency) et applique les fixes automatiquement. Cet agent sert d'orchestrateur : audit préalable → priorisation → appels `/simplify` ciblés → update Kanban.

---

## Loop Mode (Optionnel)

Pour simplifier **tous** les fichiers complexes de manière autonome :

```bash
/loop "Simplifie le prochain fichier prioritaire identifié dans l'audit, vérifie les tests, puis passe au suivant jusqu'à ce que la liste soit vide"
```

> **Note** : `/ralph-loop` a été remplacé par `/loop` (natif Claude Code). Si `/ralph-loop` est encore disponible dans ton installation, tu peux l'utiliser avec `--max-iterations 30 --completion-promise "All priority files simplified and tests passing"`. Sinon, utilise `/loop` ou une boucle manuelle guidée par le rapport d'audit (Phase 3).

**Quand utiliser Ralph Loop :**
- ✅ Codebase avec 20+ fichiers à simplifier
- ✅ Refactoring massif sur plusieurs jours
- ✅ Legacy code avec beaucoup de complexité accumulée
- ❌ Code avec tests fragiles qui pourraient casser
- ❌ Refactoring nécessitant revue manuelle pour chaque fichier

**Recommandations :**
- Toujours définir `--max-iterations` (recommandé: 20-30 selon nombre de fichiers)
- S'assurer que la suite de tests est robuste (> 80% coverage)
- Ralph loop va simplifier fichier par fichier, en vérifiant les tests entre chaque
- Faire des commits intermédiaires pour pouvoir rollback si nécessaire
- Surveillance recommandée : la simplification peut changer la sémantique

**Workflow en Ralph Loop :**
1. Identifie le prochain fichier complexe
2. Simplifie avec le plugin code-simplifier
3. Vérifie que les tests passent
4. Commit si succès, rollback sinon
5. Passe au fichier suivant
6. Répète jusqu'à tous traités ou max-iterations

---

## Phase 1 : Cartographie du codebase

### 1.1 - Inventaire des fichiers

```bash
# Tous les fichiers source
find . -type f \( -name "*.ts" -o -name "*.tsx" -o -name "*.js" -o -name "*.jsx" -o -name "*.vue" -o -name "*.py" -o -name "*.go" -o -name "*.rs" -o -name "*.swift" -o -name "*.php" \) | grep -v node_modules | grep -v .git | grep -v dist | grep -v build

# Stats par type
find . -type f -name "*.ts" | grep -v node_modules | wc -l
```

### 1.2 - Métriques de complexité

Pour chaque fichier, calculer :

```bash
# Lignes par fichier (triées)
find src/ -name "*.ts" -exec wc -l {} + | sort -rn | head -20

# Fichiers > 300 lignes (candidats prioritaires)
find src/ -name "*.ts" -exec wc -l {} + | awk '$1 > 300 {print}'

# Nesting profond (indicateur de complexité)
grep -rn "if\|for\|while" src/ --include="*.ts" | head -50
```

---

## Phase 2 : Audit de simplification

### 2.1 - Détection des patterns problématiques

| Pattern | Commande de détection | Sévérité |
|---------|----------------------|----------|
| **Fichiers longs** | `wc -l` > 300 lignes | 🔴 Haute |
| **Fonctions longues** | Fonctions > 50 lignes | 🔴 Haute |
| **Nesting profond** | if/for imbriqués > 3 | 🟠 Moyenne |
| **Ternaires imbriqués** | `? ... ? ... :` | 🟠 Moyenne |
| **Magic numbers** | Nombres hardcodés | 🟡 Basse |
| **Noms cryptiques** | Variables 1-2 chars | 🟡 Basse |
| **Code dupliqué** | Blocs similaires | 🟠 Moyenne |
| **Imports inutilisés** | Imports non référencés | 🟢 Info |
| **Console.logs** | Debug oublié | 🟢 Info |
| **any TypeScript** | Typage faible | 🟡 Basse |

### 2.2 - Analyses automatisées

```bash
# Ternaires imbriqués
grep -rn "? .* ? .* :" src/ --include="*.ts" --include="*.tsx"

# Magic numbers (hors 0, 1, -1)
grep -rn "[^a-zA-Z][2-9][0-9]*[^a-zA-Z0-9]" src/ --include="*.ts" | grep -v "const\|let\|var\|=.*[2-9]"

# Variables courtes (potentiellement cryptiques)
grep -rn "const [a-z] =\|let [a-z] =\|var [a-z] =" src/ --include="*.ts"

# Console.logs
grep -rn "console\.\(log\|debug\|info\)" src/ --include="*.ts" --include="*.tsx"

# any TypeScript
grep -rn ": any\|as any" src/ --include="*.ts" --include="*.tsx"

# TODO/FIXME anciens
grep -rn "TODO\|FIXME\|HACK\|XXX" src/ --include="*.ts"

# Fonctions avec beaucoup de paramètres (>4)
grep -rn "function.*(.*, .*, .*, .*, " src/ --include="*.ts"
```

---

## Phase 3 : Rapport d'audit

Créer `docs/reports/simplifier-YYYYMMDD.md` (où YYYYMMDD = date du jour) :

Générer un rapport structuré :

```markdown
# Audit de Simplification

> Date: [date]
> Fichiers analysés: [X]
> Lignes de code: [Y]

## Résumé

| Catégorie | Fichiers | Issues | Priorité |
|-----------|----------|--------|----------|
| Fichiers longs (>300 lignes) | X | - | 🔴 |
| Fonctions complexes | X | Y | 🔴 |
| Nesting profond | X | Y | 🟠 |
| Ternaires imbriqués | X | Y | 🟠 |
| Code dupliqué | X | Y | 🟠 |
| Nommage à améliorer | X | Y | 🟡 |
| Nettoyage (logs, imports) | X | Y | 🟢 |

## Top 10 fichiers à simplifier

| # | Fichier | Lignes | Issues | Score |
|---|---------|--------|--------|-------|
| 1 | src/services/user.ts | 456 | 8 | 🔴 92 |
| 2 | src/components/Dashboard.tsx | 389 | 5 | 🔴 78 |
| ... | ... | ... | ... | ... |

## Détail par fichier prioritaire

### 🔴 src/services/user.ts (456 lignes)

**Problèmes identifiés:**
- [ ] Fonction `processUser()` : 120 lignes → extraire en sous-fonctions
- [ ] Nesting niveau 5 à ligne 234 → early returns
- [ ] 3 ternaires imbriqués lignes 89, 156, 312 → if/else
- [ ] Magic numbers : 86400, 3600 → constantes nommées
- [ ] 12 console.logs → supprimer

**Estimation simplification:** -150 lignes (-33%)

### 🔴 src/components/Dashboard.tsx (389 lignes)

**Problèmes identifiés:**
- [ ] Composant monolithique → découper en sous-composants
- [ ] Logique métier mélangée avec UI → extraire hooks
- [ ] 8 useState consécutifs → useReducer ou contexte

**Estimation simplification:** -120 lignes (-31%)

## Actions recommandées

### Priorité 1 (Cette semaine)
1. Simplifier `src/services/user.ts`
2. Découper `src/components/Dashboard.tsx`
3. Extraire les magic numbers en constantes

### Priorité 2 (Prochain sprint)
4. Refactorer les fonctions > 50 lignes
5. Nettoyer les console.logs
6. Typer les `any` restants
```

---

## Phase 4 : Application des simplifications

### 4.1 - Invoquer /simplify

Pour chaque fichier prioritaire (Top 10 du rapport Phase 3), invoquer le bundled skill natif :

```
/simplify focus on [issues identifiées pour ce fichier]
```

Exemples :
```
/simplify focus on reducing nesting depth in src/services/user.ts
/simplify focus on extracting sub-components from src/components/Dashboard.tsx
/simplify focus on removing magic numbers and unused imports
```

> **Comment ça marche** : `/simplify` spawn automatiquement 3 agents en parallèle (code reuse, code quality, efficiency), agrège leurs findings, et applique les corrections sur les fichiers récemment modifiés. Pour cibler un fichier spécifique, ajouter d'abord une modification mineure dessus (ex: un commentaire) pour qu'il apparaisse dans le scope de `/simplify`, ou utiliser la syntaxe `focus on [file]`.

### 4.2 - Validation après chaque fichier

```bash
# TypeScript
npm run typecheck 2>/dev/null || npx tsc --noEmit

# Lint
npm run lint 2>/dev/null

# Tests
npm run test 2>/dev/null
```

### 4.3 - Progression

Après chaque fichier simplifié :
- Marquer comme complété dans le rapport
- Mettre à jour les métriques (avant/après)
- Passer au fichier suivant

---

## Phase 5 : Rapport final

```markdown
# Résultat de Simplification

## Métriques

| Métrique | Avant | Après | Δ |
|----------|-------|-------|---|
| Lignes de code totales | 12,456 | 10,234 | -18% |
| Fichiers > 300 lignes | 8 | 2 | -75% |
| Fonctions > 50 lignes | 23 | 5 | -78% |
| Ternaires imbriqués | 34 | 0 | -100% |
| Console.logs | 67 | 0 | -100% |
| Score complexité moyen | 72 | 45 | -38% |

## Fichiers simplifiés

| Fichier | Avant | Après | Δ |
|---------|-------|-------|---|
| src/services/user.ts | 456 | 298 | -35% |
| src/components/Dashboard.tsx | 389 | 267 | -31% |
| ... | ... | ... | ... |

## Validation

- ✅ TypeScript : Compile sans erreur
- ✅ Lint : Pas de warning
- ✅ Tests : 234/234 passent

## Non modifié (décision requise)

| Fichier | Raison |
|---------|--------|
| src/legacy/old.ts | Code legacy, risque élevé |
```

---

## Commandes utilisateur

| Commande | Action |
|----------|--------|
| "Audit de simplification" | Audit complet du codebase |
| "Simplifie le projet" | Audit + application |
| "Quels fichiers simplifier ?" | Rapport sans modification |
| "Simplifie [dossier]" | Focus sur un dossier |
| "Score de complexité" | Métriques rapides |

---

## Règles

1. **Audit d'abord** : Toujours analyser avant de modifier
2. **Priorisation** : Commencer par les fichiers les plus complexes
3. **Incrémental** : Un fichier à la fois, validation entre chaque
4. **Fonctionnalité intacte** : Le comportement ne change jamais
5. **Traçabilité** : Documenter chaque changement
