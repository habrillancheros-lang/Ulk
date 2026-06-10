# Plugins Protocol — Official Anthropic Plugins

> Référence complète des plugins officiels Anthropic disponibles dans ulk.
> Principe : **ne pas réinventer** — déléguer aux plugins quand ils couvrent le besoin.
> Prérequis : plugins installés via le marketplace Claude Code.

---

## Table de mapping — Plugins × Agents ulk

| Plugin | Skill / Commande | Ce que ça fait | Agent ulk qui l'invoque |
|--------|-----------------|----------------|------------------------|
| `feature-dev` | `/feature-dev` | Workflow 7 phases : Discovery → Exploration → Questions → Architecture → Implémentation → Review → Summary | task-runner (04) |
| `code-review` | `/code-review` | 5 agents parallèles auditent un PR (CLAUDE.md, bugs, git history) — filtre 80+ confiance | vision (05), robocop (11) |
| `code-simplifier` | `/simplify` | Simplifie le code récemment modifié (3 agents parallèles : reuse, quality, efficiency) | vision (05) mode=simplify, 2b3 (08) Phase 4 |
| `commit-commands` | `/commit` | Génère et commit automatiquement avec message adapté au style du repo | 2b3 (08) Phase 5 |
| `commit-commands` | `/commit-push-pr` | Commit + push + crée PR avec description et test plan | blackemperor (18) mode=ship, 2b3 (08) |
| `commit-commands` | `/clean_gone` | Nettoie les branches supprimées du remote | 2b3 (08) post-commit |
| `pr-review-toolkit` | `/pr-review-toolkit:review-pr` | 6 agents spécialisés : comments, tests, silent failures, types, conventions, simplification | 2b3 (08) Phase 4.5, blackemperor (18) mode=release |
| `frontend-design` | `/frontend-design` | Génère UI production-grade avec esthétique distinctive — évite les "AI slop aesthetics" | brique (01-frontend), frontend-orchestrateur (00-frontend) |
| `claude-md-management` | `/claude-md-improver` | Audit CLAUDE.md — scoring A-F sur 100 pts (Commands, Architecture, Non-obvious, Conciseness, Currency, Actionability) | gandalf (34), shuri (01) mode=sync |
| `claude-md-management` | `/claude-md-management:revise-claude-md` | Met à jour CLAUDE.md avec les learnings post-session | shuri (01) mode=sync, 2b3 (08) Phase 2 |
| `claude-code-setup` | `/claude-automation-recommender` | Analyse le codebase et recommande MCP, Skills, Hooks, Subagents, Plugins | tony (50) mode=from-scratch |

---

## Règles d'invocation

### Quand invoquer un plugin plutôt que faire soi-même

```
Plugin disponible + couvre le besoin exactement → toujours déléguer au plugin
Plugin disponible + couvre partiellement → invoquer + compléter
Pas de plugin + besoin couvert par une skill communautaire → vérifier swift-*/flutter-*/ulk-*
Aucun des deux → implémenter directement
```

### Format d'invocation (depuis un agent ulk)

```
/plugin-name                    # plugin avec un seul skill
/plugin-name:skill-name         # plugin avec plusieurs skills
/plugin-name:skill-name [args]  # avec arguments
```

### Vérifier la disponibilité (avant d'invoquer)

Certains plugins nécessitent une configuration préalable (MCP serveurs, auth). Avant d'invoquer :

```bash
# Vérifier si le plugin est installé
ls ~/.claude/plugins/cache/claude-plugins-official/<plugin-name> 2>/dev/null && echo "OK" || echo "ABSENT"
```

Si absent → expliquer à l'utilisateur comment l'installer via le marketplace Claude Code.

---

## Détail des plugins clés

### `/feature-dev` — Workflow de développement de features

**7 phases** (workflow interactif, pas non-interactif) :
1. Discovery — comprendre ce qui doit être construit
2. Codebase Exploration — 2-3 code-explorer agents en parallèle
3. Clarifying Questions — CRITIQUE — ne jamais sauter
4. Architecture Design — 2-3 code-architect agents (minimal / clean / pragmatic)
5. Implementation — **attendre l'approbation utilisateur**
6. Quality Review — 3 code-reviewer agents en parallèle
7. Summary — documenter ce qui a été fait

**Intégration task-runner** : task-runner invoque `/feature-dev` pour les tâches complexes (P0/P1 avec effort L/XL). Pour les tâches simples (XS/S), task-runner implémente directement.

---

### `/commit` et `/commit-push-pr` — Commits intelligents

`/commit` :
- Analyse `git status`, `git diff HEAD`, `git log --oneline -10`
- Génère un message de commit adapté au style du repo
- Stage et commit en une seule opération

`/commit-push-pr` :
- Crée une branche si on est sur main
- Commit + push + crée la PR via `gh pr create`
- Inclut description et test plan

**Intégration 2b3** : Phase 5 délègue à `/commit` au lieu du `git commit -m` manuel.
**Intégration blackemperor mode=ship** : Fin de cycle → `/commit-push-pr`.

---

### `/pr-review-toolkit:review-pr` — Review PR complète

**6 agents spécialisés** (parallèle ou séquentiel) :
- `comment-analyzer` — exactitude des commentaires de code
- `pr-test-analyzer` — qualité et complétude de la couverture de tests
- `silent-failure-hunter` — erreurs silencieuses et catch blocks inadéquats
- `type-design-analyzer` — conception des types et invariants (si nouveaux types)
- `code-reviewer` — conformité CLAUDE.md, bugs, qualité générale
- `code-simplifier` — simplification post-review

**Modes** :
```
/pr-review-toolkit:review-pr          # tous les agents applicables (par défaut)
/pr-review-toolkit:review-pr tests errors  # seulement tests + erreurs
/pr-review-toolkit:review-pr all parallel  # tous en parallèle
```

**Intégration 2b3 Phase 4.5** : Remplace la "Code Review natif" manuelle.
**Intégration blackemperor mode=release** : Quality gate avant GO/NO-GO.

---

### `/frontend-design` — UI production-grade distinctive

**Processus** :
1. **Design Thinking** — comprendre le contexte, choisir une direction esthétique BOLD
2. **Direction** : brutaliste, épuré, rétro-futuriste, organique, luxe, éditorial, art déco...
3. **Implémentation** — HTML/CSS/JS, React, Vue selon le contexte

**Ce qu'il évite** : Inter/Roboto/Arial, gradients violet sur blanc, layouts génériques.
**Ce qu'il vise** : typo distinctive, composition spatiale inattendue, animations ciblées.

**Intégration brique** : `/frontend-design` génère le composant, brique adapte pour shadcn/ui.
**Intégration frontend-orchestrateur** : point d'entrée pour tout composant web.

---

### `/code-review` — Code review PR (GitHub)

**5 agents parallèles Sonnet** :
- Conformité CLAUDE.md
- Bugs évidents (lecture des changements uniquement)
- Contexte git (git blame + history)
- PR précédentes sur les mêmes fichiers
- Commentaires de code dans les fichiers modifiés

**Filtre** : seules les issues avec confiance ≥ 80 sont reportées.
**Output** : commentaire directement sur la PR GitHub via `gh`.

**Distinction avec `/pr-review-toolkit:review-pr`** :
- `/code-review` → PR GitHub existante, output = commentaire GitHub
- `/pr-review-toolkit:review-pr` → diff local, output = rapport texte pour l'agent

**Intégration robocop** : après correction d'un bug, vérification via `/code-review`.

---

## Plugins disponibles mais non encore intégrés dans ulk

| Plugin | Description | Intégration future possible |
|--------|-------------|---------------------------|
| `security-guidance` | Guidance sécurité (hook-based, pas de skill invocable) | sargeras (45), vision (05) |
| `skill-creator` | Créer/améliorer des skills via workflow draft→test→eval | pour créer de nouveaux agents ulk |
| `ralph-loop` | Boucle autonome itérative jusqu'à completion | picsou (56), task-runner mode=autonomous |
| `pr-review-toolkit` agents | `code-reviewer`, `code-simplifier`, `silent-failure-hunter`, etc. | invocables directement comme sous-agents |

---

## Prérequis — Installation des plugins

Les plugins officiels s'installent via le marketplace Claude Code. Si un plugin est absent :

```
# Dans Claude Code
/plugins install <plugin-name>

# Ou via marketplace → chercher le plugin → Installer
```

Plugins à installer pour couvrir tous les cas ulk :
- `feature-dev` ← workflow de feature
- `code-review` ← review PR GitHub
- `code-simplifier` ← `/simplify`
- `commit-commands` ← `/commit` et `/commit-push-pr`
- `pr-review-toolkit` ← review locale complète
- `frontend-design` ← UI distinctive
- `claude-md-management` ← audit CLAUDE.md
- `claude-code-setup` ← recommandations automatisations
