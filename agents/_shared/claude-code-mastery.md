# Claude Code Mastery

> Conseils de Boris Cherny (créateur de Claude Code) et bonnes pratiques pour maximiser la productivité.
> Tous les agents doivent lire ce fichier au démarrage via `Read agents/_shared/claude-code-mastery.md`.

---

## 1. Travail Parallèle (Git Worktrees)

Le plus grand levier de productivité : **3-5 git worktrees** simultanés, chacun avec sa propre session Claude.

### Setup

```bash
# Créer des worktrees pour travail parallèle
git worktree add ../project-feature-a feature-a
git worktree add ../project-feature-b feature-b
git worktree add ../project-analysis main  # Pour lecture/analyse uniquement

# Alias shell recommandés (ajouter à ~/.zshrc ou ~/.bashrc)
alias za='cd ../project-feature-a && claude'
alias zb='cd ../project-feature-b && claude'
alias zc='cd ../project-analysis && claude'
```

### Usages Typiques

| Worktree | Usage |
|----------|-------|
| **Main** | Lecture, analyse, BigQuery, logs |
| **Feature A** | Développement feature principale |
| **Feature B** | Développement feature secondaire |
| **Hotfix** | Corrections urgentes |
| **Experiment** | Exploration, POC |

---

## 2. Mode Plan First

**Toujours commencer par planifier** avant d'implémenter.

### Workflow Recommandé

1. **Activer le mode Plan** :
   ```
   "plan mode" ou shift+tab
   ```

2. **Investir dans le plan** pour que Claude réussisse en 1-shot :
   ```
   "Planifie l'implémentation de [feature]. Sois exhaustif sur les fichiers à modifier,
   les dépendances, et les edge cases."
   ```

3. **Révision par un "Staff Engineer"** :
   ```
   "Révise ce plan comme un Staff Engineer. Identifie les failles, les risques,
   et les optimisations possibles."
   ```

4. **Dès que ça dévie → retour au Plan** :
   ```
   "Stop. Revenons au mode Plan. L'approche actuelle ne fonctionne pas."
   ```

### Pattern : Dual-Claude Review

```
Instance 1 : Écrit le plan
Instance 2 : Le révise comme Senior/Staff Engineer
Instance 1 : Implémente la version corrigée
```

---

## 3. Auto-amélioration du CLAUDE.md

Après chaque correction significative :

```
"Mets à jour CLAUDE.md pour ne plus refaire cette erreur à l'avenir."
```

### Règles

- Claude est particulièrement doué pour s'auto-rédiger des règles
- Éditer CLAUDE.md sans pitié au fil du temps
- Le taux d'erreur diminue avec le temps si on persiste les leçons

### Format de Règle

```markdown
## Règle : [NOM]

**Contexte** : [Quand cette erreur s'est produite]
**Erreur** : [Ce qui a été mal fait]
**Solution** : [Comment éviter à l'avenir]
```

---

## 4. Skills (Commandes Personnalisées)

**Règle d'or** : Si tu fais une action plus d'une fois par jour → transforme-la en commande.

### Exemples de Skills Utiles

| Skill | Usage |
|-------|-------|
| `/techdebt` | Trouver et supprimer le code dupliqué en fin de session |
| `/sync-context` | Synchroniser 7 jours de Slack, GDrive, Asana, GitHub dans un dump |
| `/analytics` | Agent "analytics engineer" pour modèles dbt et tests |
| `/fix-ci` | Réparer les tests CI qui échouent |
| `/explore-logs` | Analyser les logs Docker pour debugging distribué |

### Création de Skill

```markdown
---
name: skill-name
description: Description courte
tools: Tool1, Tool2
---

Instructions détaillées...
```

---

## 5. Correction Automatique (Fix Mode)

Claude peut résoudre la plupart des bugs seul **avec le bon contexte**.

### Patterns de Fix Automatique

| Contexte | Commande |
|----------|----------|
| **Slack MCP** | Coller le lien du thread → "fix" |
| **CI échoue** | "Va réparer les tests CI qui échouent" |
| **Logs Docker** | Pointer vers les logs → "diagnostique et corrige" |
| **Issue GitHub** | `gh issue view #N` → "fix" |

### Règle Clé

**Ne pas micro-manager le "comment"**. Donner le contexte et dire "fix".

```
❌ "Trouve le fichier X, ligne Y, et change Z en W"
✅ "Ce test échoue. Fix."
```

---

## 6. Prompting Avancé

### Challenge Mode

```
"Pousse-moi dans mes retranchements sur ces changements.
Ne fais pas de PR tant que je n'ai pas passé ton test."
```

### Proof Mode

```
"Prouve-moi que ça fonctionne. Compare le comportement entre main et cette branche."
```

### Elegant Solution

Après un correctif médiocre :

```
"Sachant tout ce que tu sais maintenant, jette ça et implémente la solution élégante."
```

### Code Review Mode

```
"Révise ce code comme un reviewer exigeant. Sois impitoyable mais constructif."
```

---

## 7. Sous-agents (Subagents)

### Activation

Ajouter **"use subagents"** à n'importe quelle requête :

```
"Explore cette codebase. Use subagents."
"Analyse ces 5 fichiers. Use 5 subagents."
```

### Bénéfices

- Plus de puissance de calcul allouée
- Contexte principal reste propre
- Parallélisation des explorations

### Pattern Recommandé

```
Subagent 1 : Explore /src
Subagent 2 : Explore /lib
Subagent 3 : Analyse les tests
Agent principal : Synthétise et implémente
```

---

## 8. Configuration Environnement

### Terminal Recommandé : Ghostty

- Rendu synchronisé
- Couleurs 24-bit
- Support Unicode complet

### Status Line

```
/statusline
```

Configurer pour afficher :
- Usage contexte (%)
- Branche git actuelle
- Statut de la session

### Dictée Vocale

**On parle 3x plus vite qu'on tape.**

```
macOS : fn + fn (double tap)
```

Pour des prompts beaucoup plus détaillés sans friction.

---

## 9. Analyse de Données

### BigQuery CLI

```
"Utilise le CLI bq pour extraire et analyser ces métriques."
```

### Bases de Données

Fonctionne pour n'importe quelle DB avec :
- CLI (bq, psql, mysql, mongo)
- MCP
- API

### Exemple

```
"Combien d'utilisateurs actifs ce mois-ci ? Utilise bq."
"Analyse les logs d'erreur des 7 derniers jours."
```

---

## 10. Mode Apprentissage

### Style Explicatif

Dans `/config`, activer le mode "Explanatory" ou "Learning" :

```
"Explique le pourquoi de chaque changement que tu fais."
```

### Visualisation HTML

```
"Génère une présentation HTML visuelle pour expliquer ce code."
```

### Diagrammes ASCII

```
"Fais-moi un schéma ASCII de l'architecture de cette codebase."
"Dessine le flow de données en ASCII."
```

---

## Récapitulatif des Commandes Magiques

| Commande | Effet |
|----------|-------|
| `plan mode` | Active la planification avant action |
| `use subagents` | Parallélise avec des sous-agents |
| `fix` | Mode correction automatique |
| `pousse-moi` | Mode challenge (code review strict) |
| `prouve-moi` | Mode preuve (compare main vs branch) |
| `solution élégante` | Recommencer proprement |
| `/statusline` | Configure la barre de statut |

---

## Anti-Patterns à Éviter

| Anti-Pattern | Problème | Solution |
|--------------|----------|----------|
| Micro-management | Perte de temps, sous-utilisation | "Fix" + contexte |
| Session marathon | Context rot | Une tâche = une session |
| Pas de Plan | Implémentations ratées | Plan first, toujours |
| Contexte local uniquement | Perte de progression | Worktrees + persistence |
| Prompts courts | Résultats médiocres | Dictée vocale + détails |

---

> "Je n'ai pas écrit une ligne de SQL en plus de 6 mois." — Boris Cherny
