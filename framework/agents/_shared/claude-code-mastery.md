# Claude Code Mastery

> Conseils de Boris Cherny (créateur de Claude Code) et bonnes pratiques pour maximiser la productivité.
> Tous les agents doivent lire ce fichier au démarrage via `Read agents/_shared/claude-code-mastery.md`.

---

## 1. Travail Parallèle (Git Worktrees)

Le plus grand levier de productivité : **3-5 git worktrees** simultanés, chacun avec sa propre session Claude.

> **Raccourci ulk (#228)** : `ulk wt new <slug> [--launch]` crée le worktree + la branche
> `wt/<slug>` et lance claude dedans · `ulk wt done <slug>` nettoie (refuse si travail non
> committé). Règle : sur un repo multi-sessions, **1 session = 1 worktree**.
> Voir `_shared/worktree-protocol.md` § Sessions interactives.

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

## 7b. Agent Teams (expérimental)

> Voir `_shared/agent-teams.md` pour la documentation complète.
> Doc officielle : https://code.claude.com/docs/en/agent-teams
> Nécessite `CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS=1`.

Alternative aux subagents quand les workers doivent **communiquer entre eux**.

### Subagents vs Agent Teams

| | Subagents | Agent Teams |
|---|---|---|
| **Contexte** | Propre fenêtre, résultat retourné au parent | Propre fenêtre, complètement indépendant |
| **Communication** | Rapport au parent uniquement | Teammates communiquent entre eux directement |
| **Coordination** | L'agent principal gère tout | Liste de tâches partagée + auto-coordination |
| **Meilleur pour** | Tâches ciblées, résultat seul | Travail complexe, discussion, collaboration |
| **Coût tokens** | Plus bas | Plus élevé (chaque teammate = instance Claude séparée) |

### Quand utiliser

```
Agent Teams :
- Audit parallèle où les reviewers doivent partager des findings
- Debug avec hypothèses concurrentes (débat scientifique adversarial)
- Feature multi-layer : frontend + backend + tests en parallèle
- Code review avec perspectives multiples (sécu, perf, tests)

Rester sur Subagents :
- Explorations de code (résultat seul compte)
- Tâches séquentielles
- Modifications sur les mêmes fichiers
- Budget tokens limité
```

### Activation

```json
{
  "env": {
    "CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS": "1"
  }
}
```

```
"Crée une équipe d'agents pour [tâche]"
"Spawne 3 teammates pour [travail parallèle]"
"Mode Agent Team pour les audits"
```

### Modes d'affichage

| Mode | Description | Config |
|------|-------------|--------|
| **auto** (défaut) | Split si tmux détecté, sinon in-process | — |
| **in-process** | Tous dans le même terminal | `"teammateMode": "in-process"` |
| **split panes** | Chaque teammate dans son panneau (tmux/iTerm2) | `"teammateMode": "tmux"` |

CLI : `claude --teammate-mode in-process`

### Contrôle de l'équipe

| Mode | Usage |
|------|-------|
| **Delegate** | Lead coordonne uniquement, ne code pas (`shift+tab`) |
| **Plan Approval** | Teammates planifient d'abord, lead approuve avant implémentation |

**Navigation in-process :**
- `Shift+Up/Down` : sélectionner un teammate
- `Enter` : voir la session du teammate
- `Escape` : interrompre le tour actuel
- `Ctrl+T` : basculer la liste de tâches

### Pattern : Audit Collaboratif

```
Créer une équipe pour auditer ce repo.
Spawner 3 reviewers :
- Un focalisé sur la sécurité
- Un sur la performance
- Un sur la couverture de tests
Qu'ils partagent leurs findings et se challengent.
```

### Pattern : Debug Adversarial

```
Spawner 5 teammates pour investiguer ce bug.
Chacun explore une hypothèse différente.
Qu'ils discutent entre eux pour invalider les théories,
comme un débat scientifique.
Le consensus gagne.
```

### Règles Clés

1. **Jamais** deux teammates sur le même fichier
2. **Toujours** inclure le contexte dans le prompt de spawn (les teammates ne reçoivent pas l'historique du lead)
3. **Max 5** teammates (au-delà = coordination trop complexe)
4. **Lead consolide** : spec.md et todo.md écrits par le lead seul
5. **Cleanup** : le lead nettoie l'équipe à la fin (vérifier 0 teammates actifs avant)
6. **Attendre** : dire au lead d'attendre les teammates s'il commence à implémenter lui-même

---

## 7c. Dynamic Workflows

> Voir `_shared/dynamic-workflows-protocol.md` pour la documentation complète.
> Annonce officielle : https://claude.com/blog/introducing-dynamic-workflows-in-claude-code
> Sorti avec **Opus 4.8** (2026-05-28) · prérequis **Claude Code ≥ 2.1.154**.

Troisième palier de parallélisme, au-dessus des subagents et des Agent Teams.
Pour les chantiers **trop gros pour une seule passe** : Claude écrit lui-même un
script qui découpe le travail et lance des **dizaines→centaines** de sous-agents
en parallèle, **hors de la conversation** (le plan ne dérive pas), avec
**vérification adversariale jusqu'à convergence** et **reprise sur interruption**.

Garde-fous : **16 agents en parallèle**, **1000 au total** par run.

### Activation

```
"Crée un workflow pour faire X"   → explicite (confirmation au 1er run)
/effort → ultracode                → automatique (raisonnement xhigh, Claude décide)
```

Plans : Pro (activer dans `/config`) · Max/Team/Enterprise (d'office).

### Subagents vs Agent Teams vs Dynamic Workflows

| | Subagents | Agent Teams | Dynamic Workflows |
|---|---|---|---|
| **Échelle** | quelques-uns | poignée | dizaines→centaines |
| **Coordination** | parent | liste partagée | script hors conversation |
| **Vérification** | rapport parent | discussion pairs | adversariale → convergence |
| **Coût** | bas | élevé | **très élevé** |

> ⚠️ Anthropic prévient : **nettement plus de tokens** qu'une session classique.
> Démarrer sur une tâche bien cadrée avant un gros morceau. Surveiller via
> picsou (56).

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

## 11. Bundled Skills Natifs (Claude Code)

Ces commandes sont intégrées nativement dans Claude Code — **aucun plugin à installer**.

### `/simplify`

Spawne **3 agents en parallèle** sur les fichiers récemment modifiés (code reuse, code quality, efficiency) et applique les corrections automatiquement.

```
/simplify
/simplify focus on reducing nesting depth in src/services/user.ts
/simplify focus on extracting sub-components from src/components/Dashboard.tsx
```

> Ciblage : `/simplify` opère sur les fichiers récemment modifiés. Pour cibler un fichier spécifique, ajouter une modification mineure dessus (commentaire) ou utiliser la syntaxe `focus on`.

### `/batch`

Exécute **N unités de travail en parallèle** dans des git worktrees isolés, puis ouvre une PR par unité. Idéal pour les changements à grande échelle et répétitifs.

```
/batch "Add error handling to all API endpoints"
/batch "Migrate all components from class to functional"
```

**Paramètres clés :**
- Chaque unité = worktree isolé + branche + PR
- 5 à 30 unités recommandées
- Ne pas utiliser si les unités ont des dépendances entre elles

**Cas d'usage :**
- Migration de patterns (class → hooks, callback → async/await)
- Ajout de tests unitaires sur N fichiers
- Application d'une nouvelle convention sur tout le codebase
- Exécution de prompts indépendants depuis `docs/prompt/prompts.md`

### `/loop`

Exécute une commande **à intervalle fixe** (ex: toutes les 2 minutes).

```
/loop 2m "Run tests and fix any failing ones"
/loop 5m "Check for new lint errors"
```

> **⚠️ Différence avec `/ralph-loop`** : `/loop` tourne à intervalle fixe — il n'a **pas** de `--completion-promise`. Ce n'est pas un équivalent de `/ralph-loop` (qui tournait jusqu'à complétion). Pour des workflows until-done, utiliser une boucle manuelle ou des subagents.

---

## 12. Hygiène de Contexte (4 règles obligatoires)

> Détails complets : `agents/_shared/context-hygiene-protocol.md`

Le context rot est la première cause d'échec d'une session. Les 4 règles à appliquer systématiquement :

### Règle 1 — `/rewind` au lieu de corriger

Quand Claude part dans la mauvaise direction, **n'essayez pas de le corriger avec un message de plus**. La mauvaise tentative reste dans le contexte et pollue tout ce qui suit. Reculez avec `/rewind` et reformulez.

```
❌ "Non, plutôt comme ça..." (ajoute du bruit)
✅ /rewind + nouvelle formulation (contexte propre)
```

### Règle 2 — `/clear` quand vous changez de tâche

Nouvelle tâche = nouvelle session. Le contexte d'un debug frontend n'a rien à faire dans la session d'implémentation d'une nouvelle feature. **Avant `/clear`** : commit, todo.md à jour, état externe synchronisé.

### Règle 3 — Les sub-agents ont leur propre contexte

Un sub-agent démarre avec un contexte propre. Une fois sa tâche accomplie, il retourne **uniquement la synthèse** à l'agent principal. Pour toute exploration lourde (grep multi-fichiers, lecture de gros fichiers, recherches web), **déléguer dès le départ**.

### Règle 4 — `/compact` proactif à 50-60%

Le compact automatique se déclenche au-delà de **80%** — c'est déjà trop tard, Claude est souvent déjà en dérive. Forcez `/compact` vous-même à 50-60%, **avec une instruction claire** sur ce qui doit être préservé :

```
/compact Préserve : décision archi (option B), fichiers en édition
(src/auth.ts), bug en cours (#A042). Oublie les pistes abandonnées.
```

| Zone contexte | Action |
|---------------|--------|
| < 30% | Vert — continuer |
| 30-50% | Orange — surveiller |
| **50-60%** | **`/compact` proactif** (zone d'or) |
| 60-80% | `/compact` urgent ou `/clear` |
| > 80% | `/clear` immédiat |

---

## Récapitulatif des Commandes Magiques

| Commande | Effet |
|----------|-------|
| `plan mode` | Active la planification avant action |
| `use subagents` | Parallélise avec des sous-agents |
| `/rewind` | Recule au dernier checkpoint propre (au lieu de corriger) |
| `/clear` | Nouvelle session quand on change de tâche |
| `/compact` | Compacter proactivement à 50-60% (avec instruction de préservation) |
| `/simplify` | Simplification auto via 3 agents parallèles (bundled natif) |
| `/batch` | Exécution parallèle de N unités dans des worktrees isolés (bundled natif) |
| `/loop Xm` | Répétition à intervalle fixe (bundled natif) |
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
| Session marathon | Context rot | Une tâche = une session (Règle 2 : `/clear`) |
| Corriger au lieu de rewind | Pollution durable du contexte | `/rewind` + reformuler (Règle 1) |
| Exploration lourde en main | Contexte saturé inutilement | Sub-agents (Règle 3) |
| Attendre le compact auto à 80% | Déjà en dérive | `/compact` proactif à 50-60% (Règle 4) |
| Pas de Plan | Implémentations ratées | Plan first, toujours |
| Contexte local uniquement | Perte de progression | Worktrees + persistence |
| Prompts courts | Résultats médiocres | Dictée vocale + détails |

---

> "Je n'ai pas écrit une ligne de SQL en plus de 6 mois." — Boris Cherny
