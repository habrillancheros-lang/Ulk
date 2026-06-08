---
title: "Formation ULK — Programme complet demi-journée"
type: formation
public: développeurs, tech leads, équipes produit
duree: 4h
date: 2026-05-23
langue: fr
niveau: intermédiaire
prerequis: Claude Code installé, compte Anthropic
---

# Formation ULK — Programme complet (4h)

ULK est un toolkit de 90 agents IA spécialisés pour Claude Code. Ce programme vous amène de l'installation à l'autonomie complète en une demi-journée.

---

## Module 0 — Avant la formation (15 min)

### Prérequis techniques

- **Claude Code** installé et fonctionnel (`claude --version`)
- **Compte Anthropic** avec accès Claude Code (Plan Pro ou Team recommandé)
- **macOS ou Linux** (Windows WSL2 supporté, non testé en formation)
- **Git** configuré (`git config --global user.name` non vide)
- CLIs de base : `node` ≥ 18, `gh` (GitHub CLI), `brew` (macOS)

Vérification rapide :
```bash
claude --version
gh auth status
node --version
```

### Objectifs pédagogiques

À l'issue de cette formation, vous serez capable de :

1. Comprendre l'architecture d'ULK (agents, registry, install, commandes)
2. Utiliser les 10 agents essentiels du quotidien
3. Conduire un audit complet sur un projet existant
4. Appliquer les 5 règles d'hygiène de contexte pour réduire vos coûts
5. Personnaliser ULK avec vos propres agents

### Ce qu'on NE fera PAS (scope)

- Pas de configuration avancée des MCP (Figma, Linear, Notion) — voir la documentation dédiée
- Pas de déploiement cloud (VPS, AWS, GCP) — voir les agents `deploy/`
- Pas de développement Swift/iOS — voir les skills `swift-*`
- Pas de création du projet ulk lui-même — on consomme le toolkit, on ne le maintient pas

---

## Module 1 — Comprendre l'écosystème (45 min)

**Objectifs** : savoir où ULK s'insère dans Claude Code, comprendre l'architecture en couches, installer et vérifier.

### 1.1 Claude Code en 5 minutes

Claude Code est un CLI Anthropic qui donne à Claude un accès direct à votre machine : lecture de fichiers, exécution de commandes Bash, appels Git, navigation web. Il fonctionne via trois mécanismes :

- **Tools natifs** : Read, Edit, Write, Bash, mcp__* — les actions que Claude peut effectuer
- **Sub-agents** : Claude peut se spawner lui-même en sous-session pour isoler le contexte (économie massive de tokens)
- **Skills** : fichiers Markdown dans `~/.claude/skills/` qui injectent des instructions spécialisées au démarrage d'une commande `/nom`
- **MCP (Model Context Protocol)** : serveurs tiers (Figma, Linear, Notion, GitHub) qui ajoutent des outils supplémentaires

Claude Code lit automatiquement `CLAUDE.md` à la racine du projet et `~/.claude/CLAUDE.md` globalement. C'est le point d'injection des instructions persistantes.

### 1.2 Le problème qu'ULK résout

Sans ULK, sur chaque nouveau projet vous répétez :
- Les diagnostics d'état (stack, tests, CI, dette)
- Les prompts d'audit (sécurité, perf, accessibilité)
- Les pipelines doc (spec → todo → README → CLAUDE.md)
- Les vérifications avant commit ou release

Ces tâches consomment du contexte, dépendent de votre mémoire, et leurs résultats varient d'une session à l'autre. ULK les formalise en 90 agents reproductibles.

### 1.3 Architecture ULK

```
Vous                →  /ulk:bruce  (commande slash)
                              ↓
                    ~/.claude/agents/ulk/bruce.md   (agent installé)
                              ↓
              framework/agents/orchestrators/25-bruce.md  (source)
                              ↓
          Bruce invoque sous-agents : godspeed, tony, shuri, sargeras...
                              ↓
                    ~/.claude/           (état persistant)
                    ├── agents/          (agents installés)
                    ├── skills/          (skills installées)
                    ├── settings.json    (config globale)
                    └── agent-memory-local/  (mémoire persistante par agent)
```

Les agents eux-mêmes sont des fichiers Markdown sans dépendance. `install.sh` (wrapper Go CLI) les copie dans `~/.claude/agents/ulk/`. Rien n'est modifié dans votre projet.

**Registry** : `framework/agents/registry.json` — source de vérité de tous les agents (numéro, nom, catégorie, modèle, phase, invocation).

### 1.4 Les 4 couches du système

**Couche 1 — L'orchestrateur** : Bruce (`/ulk:bruce`) — seul point d'entrée à mémoriser. Il comprend 9 commandes naturelles : `go`, `status`, `next`, `fix`, `audit`, `audit all`, `review`, `ship`, `sync`.

**Couche 2 — Le diagnostic** : Godspeed (00) — scan projet en 30 secondes (stack, état, fichiers clés, CLI disponibles). Cache 30 min.

**Couche 3 — Les agents de travail** : documentation (Shuri, Strange, Friday), exécution (Task Runner, Robocop), qualité (Sargeras, ED-209, Perf Auditor, A11y Auditor).

**Couche 4 — Les spécialistes** : frontend (8 agents), mobile (Isaac, Andreide, Happy), déploiement (5), tests (2), VPS (16+), intégrations (Bifrost, Brigitte pour Notion/Linear).

### 1.5 Installation

```bash
git clone https://github.com/izo/ulk
cd ulk
./install.sh
```

L'installateur :
1. Compile la CLI Go (`framework/cli/`)
2. Copie les agents dans `~/.claude/agents/ulk/`
3. Installe les skills bundlées (Figma, Swift, Obsidian, architecture-diagram, symbols, context-audit)
4. Génère les commandes `/ulk:*` disponibles dans Claude Code

Vérifier l'installation :
```bash
./framework/tools/check-tools.sh
```

Mise à jour :
```bash
git pull && ./install.sh
```

### Exercice 1.1 — Premier diagnostic (10 min)

Dans Claude Code, ouvrir un projet existant (le vôtre ou un repo de test) et taper :

```
/ulk:godspeed
```

Observer le rapport : stack détectée, état (greenfield / en cours / abandonné / prod), fichiers clés présents/absents, prochaines actions recommandées.

Questions d'analyse :
- Godspeed a-t-il détecté la bonne stack ?
- Quels fichiers manquent selon lui ?
- Quelle est la prochaine action recommandée ?

---

## Module 2 — Les agents essentiels (60 min)

**Objectifs** : maîtriser les 6 agents du workflow quotidien, enchaîner un workflow complet sur un nouveau projet.

### 2.1 Bruce (25) — L'orchestrateur

Bruce est l'agent à appeler quand vous ne savez pas quel agent appeler. C'est le seul que vous devez mémoriser pour démarrer.

**Ce qu'il fait** :
1. Détecte l'état du projet (spec existante ? todo ? tests ? CI ?)
2. Appelle Godspeed pour le diagnostic technique
3. Route vers les agents adaptés selon l'état
4. Passe un bloc `CONTEXTE PROJET:` aux sous-agents (économie : 3 000 à 10 000 tokens par appel)

**Invocations** :
```
/ulk:bruce
/ulk:bruce go        ← action la plus logique selon l'état
/ulk:bruce status    ← diagnostic complet
/ulk:bruce next      ← prend et exécute la prochaine tâche
/ulk:bruce fix       ← cherche et corrige les erreurs
/ulk:bruce audit     ← audit qualité
/ulk:bruce audit all ← 4 audits en parallèle (code, perf, a11y, SEO)
/ulk:bruce ship      ← vérifications pré-release
```

**Quand l'utiliser** : toujours. C'est le point d'entrée par défaut.

**Mémoire persistante** : Bruce se souvient du projet, de la stack, des préférences entre sessions.

### 2.2 Godspeed (00) — Le diagnostic

Sous-agent de diagnostic. Modèle Haiku (le moins cher), résultat en 30 secondes.

**Ce qu'il détecte** :
- Stack (langages, frameworks, package manager)
- État (greenfield, en cours, abandonné, prod)
- Présence de tests, CI, doc
- Fichiers clés (`spec.md`, `todo.md`, `CLAUDE.md`, `package.json`, `.env.example`)
- CLIs disponibles (`gh`, `vercel`, `node`, `ollama`)

**Sortie type** : rapport structuré Markdown avec scores et recommandations.

```
/ulk:godspeed
```

**Quand l'utiliser** : avant toute décision architecture ou refacto. En début de session sur projet existant.

Phase 1.5 (automatique via Bruce) : Godspeed surface automatiquement la mémoire vault des sessions précédentes.

### 2.3 Tony (50) — Engineer-in-chief

Tony analyse un brief ou une intention et propose stack, architecture et timing. Modèle Opus.

**Deux modes** :
- `from-scratch` : nouveau projet — questionnaire court, recommandation stack complète
- `audit stack existante` : recommander des évolutions sur un projet en cours

**Ce qu'il produit** :
- Stack recommandée (avec justification)
- Architecture (monorepo, micro-services, monolithe modulaire)
- Timing (estimation de phases)
- Handoff automatique vers Shuri pour la doc

**Invocations** :
```
/ulk:tony
"tony"
"architect"
"recommend stack"
```

**Exemple de sortie** :
```
Stack : Astro 5 SSG + TypeScript strict + Tailwind v4
Archi : monorepo Turborepo (site + api + shared)
Timing : 4 phases × 0.5 jour = 2 jours dev solo
Handoff : Shuri génère spec + todo
```

### 2.4 Shuri (01) — Pipeline doc

Pipeline documentaire unifié. Génère et synchronise toute la documentation projet.

**Modes disponibles** :
- `analyze` — analyse projet pour reverse doc
- `spec` — génère/met à jour `docs/spec.md` (ou `docs/backlog/` en mode Faru)
- `todo` — génère/met à jour `docs/todo.md` (Kanban Obsidian)
- `sync` — propage spec/todo dans `CLAUDE.md` et `README.md`
- `full` — pipeline complet (analyse + spec + todo + sync)

**Format Kanban** (`docs/todo.md`) :
```markdown
---
kanban-plugin: board
---

## Backlog
- [ ] Tâche à planifier

## Todo
- [ ] Prochaine tâche

## In Progress
- [ ] Tâche en cours

## Done
- [x] Tâche terminée
```

**Invocations** :
```
/ulk:shuri
/ulk:shuri mode=spec
/ulk:shuri mode=full
```

### 2.5 Task Runner (04) — Exécution des tâches

Prend les tâches de `docs/todo.md` et les exécute une par une. Suit la vélocité et affine ses estimations.

**Ce qu'il fait** :
1. Lit la première tâche `Todo` dans `docs/todo.md`
2. L'exécute (code, tests, config)
3. La déplace dans `In Progress` puis `Done`
4. Propose la tâche suivante

**Invocations** :
```
/ulk:task-runner
/ulk:bruce next    ← raccourci via Bruce
```

**Gate pre-done** (depuis 2026-05-19) : avant de marquer `Done`, Task Runner vérifie la conformité spec ↔ code via Verify (65). Bloquant si CRITICAL, overridable avec motif.

### 2.6 2b3 (08) — Checkpoint fin de session

L'agent rituel de fin de session. Exécute 6 étapes fixes dans l'ordre.

**Pipeline 2b3** :
1. `typecheck` → vérifie les types (TypeScript, Swift)
2. `lint` → lint et formatage
3. `tests` → lance les tests
4. `secrets` → scan des secrets exposés
5. `todo` → met à jour `docs/todo.md` (tâches → Done)
6. `commit` → propose un message de commit (peut déléguer à `ollama` local — 0 token Claude)

**Ce qu'il ne fait pas** : il ne commit pas sans votre validation. Il propose, vous confirmez.

**Intégration mémoire** : 2b3 capture automatiquement `MEMORY.md` vers `docs/_memory/` (phase 5.7) si le memory loop est activé.

**Invocations** :
```
/ulk:2b3
"checkpoint"
"fin de session"
```

**Règle d'or** : toujours lancer 2b3 avant un `/clear`.

### Exercice 2.1 — Workflow nouveau projet (25 min)

Ouvrir un répertoire vide dans Claude Code et exécuter le workflow complet :

```bash
mkdir mon-projet && cd mon-projet && git init
```

Puis dans Claude Code :

```
/ulk:bruce go
```

Observer :
1. Bruce → Godspeed (diagnostic : repo vide)
2. Bruce → Tony (questionnaire stack — répondre honnêtement)
3. Tony → Shuri (génération spec + todo)
4. Shuri produit `docs/spec.md` + `docs/todo.md`

Ensuite :
```
/ulk:bruce next
```

Observer Task Runner prendre la première tâche.

En fin d'exercice :
```
/ulk:2b3
```

Observer le pipeline de checkpoint.

**Checkpoint de l'exercice** : à l'issue, vous devez avoir `docs/spec.md`, `docs/todo.md`, et un commit propre dans `git log`.

---

## Module 3 — Agents d'audit (45 min)

**Objectifs** : conduire un audit complet sur un projet existant, identifier les violations critiques, planifier les corrections.

### 3.1 Sargeras (45) — Audit omniscient 10 axes

L'agent d'audit le plus complet du toolkit. Modèle Opus. Produit un rapport exhaustif avec scores 0-100 par axe.

**Les 10 axes** :
1. Sécurité (secrets exposés, dépendances vulnérables)
2. Performance (bundle, requêtes, temps de réponse)
3. Architecture (couplage, cohésion, conventions)
4. Tests (couverture, qualité, types de tests)
5. Documentation (à jour, complète, navigable)
6. Code quality (duplication, complexité cyclomatique)
7. CI/CD (pipelines, déploiement, environnements)
8. Accessibilité (WCAG 2.1/2.2, ARIA, contraste)
9. Coûts cloud (délégation à Killbill 56)
10. Conformité sécurité (délégation à ED-209 52)

**Sortie type** :
```
Sécurité      : 92/100 — 2 dépendances mineures à patcher
Performance   : 78/100 — bundle 340KB (cible < 200KB)
Architecture  : 85/100 — couplage fort entre auth et user modules
Tests         : 62/100 — couverture 54% (cible 80%)
```

**Invocations** :
```
/ulk:sargeras
"audit omniscient"
"etat des lieux"
```

**Sortie** : rapport Markdown dans `docs/audits/sargeras-YYYY-MM-DD.md`.

**Fréquence recommandée** : mensuel sur projet en prod, avant chaque release majeure, en routine cloud hebdomadaire le lundi.

### 3.2 ED-209 (52) — Audit sécurité OWASP

Audit sécurité dédié. Plus ciblé et plus sévère que l'axe sécurité de Sargeras. Modèle Opus.

**Ce qu'il audite** :
- Secrets exposés (tokens, clés API dans le code)
- Dépendances avec CVE connues
- Surface d'attaque (endpoints non protégés)
- Headers HTTP (HSTS, CSP, X-Frame-Options)
- CORS (wildcards, origines autorisées)
- Auth et gestion de session
- Injections (SQL, XSS, CSRF)

**Invocations** :
```
/ulk:ed209
"audit securite"
"owasp"
```

**Sortie** : rapport OWASP dans `docs/audits/ed209-YYYY-MM-DD.md`.

**Fréquence recommandée** : mensuel, ou avant tout déploiement en production d'une fonctionnalité auth/paiement.

### 3.3 Robocop (11) — Fix erreurs

Détective et correcteur d'erreurs. Invoqué quand quelque chose est cassé.

**Ce qu'il couvre** :
- Runtime errors (stack traces, exceptions)
- Compilation errors (TypeScript, Swift, Go)
- Test failures (rouge → vert)
- Lint violations
- Erreurs CI (peut lire directement via `gh run view`)

**Workflow Robocop** :
1. Lit la console ou le log CI
2. Identifie la cause racine
3. Propose et applique le fix
4. Relance les tests pour valider

**Invocations** :
```
/ulk:robocop
"robocop"
"fix"
```

**Cloud routine** : trigger `check_suite.completed (failed)` — Robocop tente un fix automatique sur CI rouge.

### 3.4 Xavier (57) — Vérificateur de contexte

Vérifie que vous êtes sur le bon projet, les bons comptes, la bonne machine. Lit et écrit `.claude/xavier.md`.

**Ce qu'il vérifie** :
- Repo actuel vs repo attendu
- Compte GitHub (bon profil ?)
- Compte Vercel / npm (perso ou pro ?)
- Token Meta Graph, clés API (scope correct ?)
- Dernière session (que s'est-il passé ?)

**Hook opt-in** (`--with-xavier-hook`) : au démarrage de session, Xavier affiche automatiquement une carte contexte + mini-diff sans consommer de tokens Claude.

**Invocations** :
```
/ulk:xavier
"xavier"
"context check"
```

**Quand l'utiliser** : début de session sur un projet multi-compte, avant tout déploiement en prod.

### 3.5 Orchestration d'audit : Blackemperor (18)

Quand vous voulez lancer plusieurs audits en parallèle et obtenir un rapport consolidé :

```
/ulk:blackemperor
```

Mode `audit` : agrège Sargeras + ED-209 + Killbill + Context Audit en un rapport unique avec priorités.

### Exercice 3.1 — Audit projet existant (20 min)

Ouvrir un projet existant (le vôtre ou un repo open-source connu) dans Claude Code.

Étape 1 — Cartographie :
```
/ulk:bruce status
```

Étape 2 — Audit complet :
```
/ulk:sargeras
```

Attendre la fin du rapport (Sargeras est l'agent le plus lent — Opus, 10 axes).

Étape 3 — Audit sécurité :
```
/ulk:ed209
```

Étape 4 — Analyser les résultats :
- Quels axes sont sous 70/100 ?
- Y a-t-il des violations CRITICAL ?
- Quelle est la priorité de fix ?

Étape 5 — Pousser dans le todo :
```
/ulk:shuri mode=todo
```

Shuri reprend les recommandations d'audit et les ajoute dans `docs/todo.md`.

---

## Module 4 — Token Economy (30 min)

**Objectifs** : comprendre le coût des sessions Claude Code, appliquer les 5 règles d'hygiène, mesurer et réduire sa consommation.

### 4.1 Le coût réel des sessions

Claude Code facture à l'usage : tokens d'entrée (lecture de fichiers, instructions) + tokens de sortie (réponses Claude). Sur un projet actif, sans optimisation, les coûts peuvent atteindre plusieurs centaines de dollars par mois.

Baseline mesurée sur le projet ULK lui-même : **~$353/mois** (avril 2026) avant optimisation.

**Où partent les tokens** :
- Lecture répétée des mêmes fichiers (CLAUDE.md, spec.md, fichiers sources)
- Outputs verbeux des commandes bash (`git log`, `gh pr list`, `npm test`)
- Contexte qui dérive (réponses génériques = Claude lit plus pour compenser)
- Descriptions des outils MCP (chargées à chaque session)

### 4.2 Les 5 règles d'hygiène de contexte

Ces 5 règles sont le socle obligatoire. Sans elles, aucun outil de compression ne compense.

**Règle 1 — `/rewind` au lieu de corriger**

Quand Claude part dans la mauvaise direction, reculer avec `/rewind` au lieu d'essayer de le corriger avec un message de plus. La mauvaise tentative reste dans le contexte et pollue tout ce qui suit.

Gain : évite 1 000 à 5 000 tokens de tentatives correctives.

**Règle 2 — `/clear` au changement de tâche**

Nouvelle tâche = nouvelle session. Le contexte d'un debug frontend n'a rien à faire dans la session d'implémentation d'une feature auth.

Checklist avant `/clear` :
- Changements committés (`git status` propre)
- `docs/todo.md` mis à jour
- Prochaines étapes documentées (ou mémoire capturée via 2b3)

**Règle 3 — Sub-agents pour les explorations lourdes**

Pour comprendre un module, ne pas explorer dans la session principale :
```
"Lance un sub-agent qui me résume comment fonctionne le module auth"
```
Le sub-agent démarre avec un contexte propre, retourne uniquement la synthèse. Contexte principal intact.

**Règle 4 — `/compact` proactif à 50-60%**

Le compact automatique se déclenche à 80%, mais à 80% Claude est souvent déjà en dérive. Forcer `/compact` à 50-60% avec une instruction claire :

```
/compact Préserve : décision archi (option B), fichiers en cours
(src/auth.ts), bug courant (#A042). Oublie les pistes abandonnées.
```

**Règle 5 — Session lock (geler outils et modèle)**

Ne jamais ajouter, retirer un MCP ou changer de modèle en cours de session. Chaque changement invalide le préfixe de cache (cache miss = 10× plus cher qu'un hit).

Variables recommandées dans `~/.claude/settings.json` :
```json
{
  "env": {
    "CLAUDE_CODE_DISABLE_1M_CONTEXT": "1",
    "CLAUDE_AUTOCOMPACT_PCT_OVERRIDE": "80"
  }
}
```

Activation : `./install.sh --with-session-defaults`

### 4.3 Les outils de compression

**RTK — Compression outputs commandes (base, toujours actif)**

RTK est un proxy CLI qui compresse la sortie des commandes verbose.

```bash
rtk proxy git log --stat -20    # -60 à -90% tokens
rtk proxy gh pr list --json
rtk proxy npm test
rtk gain                        # statistiques cumulées
rtk gain --history              # historique par commande
```

RTK est actif en base — le hook `rtk-compress.sh` suggère automatiquement `rtk proxy` pour les commandes dépassant le seuil.

**Context Mode — Stockage outputs verbeux (opt-in)**

Intercepte les outputs > 8 KB et les stocke en SQLite. Le contexte reçoit un pointeur compact.

```bash
./install.sh --with-context-mode

# En session :
/context-mode stats              # tokens économisés
/context-mode query <id>         # récupérer un résultat stocké
/context-mode purge --older-than 7d
```

Gain mesuré : **−$8 à −$24/mois**.

**/caveman — Mode output télégraphique (opt-in)**

Force le mode terse sur tous les rapports Claude.

```bash
./install.sh --with-caveman-output-skill

# En session :
/caveman          # activer
/caveman off      # désactiver
```

Gain mesuré : **−79% tokens** sur les rapports de phase.

**Gandalf (34) — Gardien de contexte**

Surveille les 5 règles d'hygiène et alerte au-delà de 40% de contexte.

```
/ulk:gandalf           # health check complet
gandalf status         # évaluation rapide (zone verte/orange/rouge)
gandalf save           # guide pour persister l'état avant /clear
```

### 4.4 Pile optimale recommandée

```bash
# Installation
./install.sh --with-context-mode --with-caveman-output-skill

# Prérequis /symbols (navigation LSP TypeScript)
npm install -g typescript-language-server typescript

# En début de session
/ulk:xavier           # vérifier le contexte
/caveman              # activer le mode terse
/ulk:godspeed         # récupérer l'état projet

# Surveiller la consommation
gandalf status        # vérifier la zone de contexte

# À 50-60% de contexte
/compact Préserve : <décisions clés>. Oublie : <pistes abandonnées>.
```

Gain combiné estimé : **−$40 à −$80/mois** sur la baseline ULK.

### Exercice 4.1 — Mesurer et réduire (10 min)

1. Ouvrir une session Claude Code avec un projet actif
2. Lancer `gandalf status` pour voir la zone actuelle
3. Lancer `rtk gain` pour voir les économies RTK cumulées
4. Lancer `/context-mode stats` si Context Mode est activé
5. Identifier le poste de coût principal dans cette session
6. Appliquer la règle d'hygiène appropriée (compact, clear, sub-agent)

---

## Module 5 — Personnalisation (30 min)

**Objectifs** : comprendre la structure d'un agent, créer son premier agent personnalisé, activer les options avancées.

### 5.1 Anatomie d'un agent ULK

Chaque agent est un fichier Markdown dans `framework/agents/<catégorie>/NN-nom.md`. Le frontmatter YAML définit le comportement.

**Frontmatter minimal** :
```yaml
---
name: mon-agent
number: 99
type: custom
phase: build
model: sonnet
description: "Description courte de ce que fait l'agent"
tools:
  - Read
  - Edit
  - Bash
invocation:
  slash: /ulk:mon-agent
  natural: ["mon agent", "lance mon agent"]
---
```

**Frontmatter complet (avec options avancées)** :
```yaml
---
name: mon-agent
number: 99
type: custom
phase: build
model: sonnet
effort: high
description: "Description courte"
tools:
  - Read
  - Edit
  - Bash
  - mcp__github__*
invocation:
  slash: /ulk:mon-agent
  natural: ["mon agent", "lance mon agent"]
memory: local
context_budget: 8000
loads_files: docs/spec.md, docs/todo.md
caveman: false
---
```

**Champs importants** :
- `model` : `sonnet` (défaut), `opus` (audits/orchestrateurs lourds), `haiku` (scanners légers)
- `effort` : `low`, `medium`, `high` (défaut), `xhigh`, `max` — ajuste le raisonnement par prompt
- `phase` : `define`, `plan`, `build`, `verify`, `review`, `ship`, `orchestrator`
- `memory: local` : mémoire persistante entre sessions dans `~/.claude/agent-memory-local/<agent>/`
- `context_budget` : déclaration du budget token attendu (Context Manifest ULK-CM1)

### 5.2 Règles de création d'agents

Référence complète : `.claude/rules/agents-authoring.md`

**Conventions de numérotation** : le prochain numéro disponible est **68** (67 = minitel, le dernier en date). Les numéros sont globaux et préservés — un agent retiré ne libère pas son numéro.

**Catégories disponibles** :
- `orchestrators/` — orchestrateurs (model: opus)
- `docs/` — pipeline doc
- `audit/` — audits (model: opus pour les complets)
- `session/` — outils de session
- `mobile/` — iOS/Android
- `frontend/` — agents frontend
- `deploy/` — déploiement
- `test/` — tests
- `sync/` — intégrations Notion/Linear
- `routines/` — cloud routines
- `analyze/` — analyseurs de stack

**Régénérer le registry après création** :
```bash
node framework/cheatheet/generate-registry.cjs
node framework/cheatheet/generate-commands.cjs
./install.sh    # réinstaller pour rendre le nouvel agent disponible
```

### 5.3 Options d'installation avancées

**Memory Loop** — mémoire persistante entre sessions :
```bash
./install.sh --with-memory-loop
```
Ajoute le hook `lovecraft memory capture` à chaque fin de session via 2b3.

**Accountability** — audit trail des modifications :
```bash
./install.sh --with-accountability
```
Journalise toutes les mutations (Edit/Write/Bash) dans `.ulk-reports/accountability.jsonl`. Rapport : `./framework/tools/accountability-report.sh`.

**Xavier Hook** — carte contexte automatique au démarrage :
```bash
./install.sh --with-xavier-hook
```
Xavier affiche une carte contexte + mini-diff à chaque `SessionStart` sans consommer de tokens Claude.

**Auto Dream** — consolidation mémoire REM-style :
```bash
./install.sh --with-auto-dream
```
Cycle de nettoyage du vault mémoire (merge doublons, normalise horodatages, archive obsolètes) — déclenché automatiquement toutes les 24h après 5 sessions.

### 5.4 Skills externes

ULK intègre des skills communautaires via `framework/skills-sources.json`.

Lister les sources disponibles :
```bash
ulk skills list
```

Mettre à jour/installer :
```bash
ulk skills update
ulk skills update --dry-run    # simuler
```

**Skills notables** :
- `ux-writing` — UX writing / microcopy (dépendance de l'agent minitel 67)
- `ios-design-guidelines` — référentiel Apple HIG iOS
- `macos-design-guidelines` — référentiel Apple HIG macOS
- `android-design-guidelines` — référentiel Material Design 3

### Exercice 5.1 — Créer un agent simple (15 min)

Créer un agent de revue de code qui vérifie que les fonctions ont une complexité cyclomatique raisonnable.

```bash
# Créer le fichier agent
touch framework/agents/audit/68-complexity-checker.md
```

Contenu minimal à écrire dans le fichier :

```markdown
---
name: complexity-checker
number: 68
type: audit
phase: review
model: sonnet
description: "Vérifie la complexité cyclomatique des fonctions et signale les dépassements"
tools:
  - Read
  - Bash
invocation:
  slash: /ulk:complexity-checker
  natural: ["complexité", "complexity check"]
---

# Complexity Checker

## Rôle

Audite la complexité cyclomatique des fonctions dans le codebase.
Signale les fonctions dépassant un seuil configurable (défaut : 10).

## Protocole

1. Identifier les fichiers sources pertinents (TypeScript, JavaScript, Python)
2. Pour chaque fichier > 100 lignes, analyser la complexité des fonctions
3. Lister les fonctions dont la complexité dépasse 10
4. Proposer des refactorisations ciblées pour les 3 pires

## Sortie

Tableau `fichier:ligne:fonction:complexité` + recommandations priorisées.
```

Régénérer le registry :
```bash
node framework/cheatheet/generate-registry.cjs
```

---

## Module 6 — Ateliers pratiques (45 min)

Trois ateliers en parallèle selon le contexte de chaque participant. Choisir l'atelier le plus pertinent pour votre situation.

### Atelier A — From-scratch (projet zéro → déployé)

**Durée** : 45 min · **Public** : nouveau projet à démarrer

**Situation** : vous avez une idée (ou un brief vague). Objectif : spec + code + commit en une session.

**Étape 1 — Brief à Bruce** :
```
/ulk:bruce je veux construire [VOTRE IDÉE]. Brief, archi, code, audit.
```

Laisser Bruce orchestrer : Godspeed → Tony → Shuri.

**Étape 2 — Valider la spec** :

Relire `docs/spec.md` généré par Shuri. Ajuster si nécessaire (langage naturel : *« la section Requirements est trop vague, développe les scénarios d'usage »*).

**Étape 3 — Lancer le développement** :
```
/ulk:bruce next
```

Répéter 2-3 fois pour avancer dans le todo.

**Étape 4 — Checkpoint** :
```
/ulk:2b3
```

**Étape 5 — Audit rapide** (optionnel si le temps le permet) :
```
/ulk:sargeras
```

**Livrable attendu** : repo git avec spec, todo, au moins une feature implémentée, un commit propre.

---

### Atelier B — Audit projet existant

**Durée** : 45 min · **Public** : projet en cours ou legacy à auditer

**Situation** : un projet existant. Objectif : état des lieux complet + plan de correction.

**Étape 1 — Cartographie** :
```
/ulk:bruce status
```

**Étape 2 — Doc reverse** (si la doc manque) :
```
/ulk:strange
```
Strange reconstitue `docs/spec.md` depuis le code.

**Étape 3 — Audit 10 axes** :
```
/ulk:sargeras
```

**Étape 4 — Audit sécurité** :
```
/ulk:ed209
```

**Étape 5 — Audit coûts cloud** :
```
/ulk:killbill
```
Mode dry-run par défaut. Identifie les ressources à couper.

**Étape 6 — Synthèse et plan** :
```
/ulk:shuri mode=todo
```
Shuri pousse les recommandations d'audit dans `docs/todo.md` avec priorisation.

**Livrable attendu** : rapport Sargeras + rapport ED-209 dans `docs/audits/`, `docs/todo.md` avec 10-20 items priorisés.

---

### Atelier C — Workflow quotidien optimisé

**Durée** : 45 min · **Public** : utilisateurs quotidiens cherchant à optimiser leur workflow

**Situation** : projet en cours, travail quotidien. Objectif : maximiser la productivité et réduire les coûts.

**Routine matinale** (5 min) :

```
/ulk:xavier              ← vérifier le contexte de travail
/ulk:lovecraft memory surface  ← récupérer les décisions des sessions précédentes
/ulk:godspeed            ← état du repo (dernier commit, tests, CI)
/caveman                 ← activer le mode terse pour la session
```

**Développement** (30 min) :

Règle : une seule tâche par session.

```
/ulk:bruce next          ← prendre la prochaine tâche du todo
```

Si exploration complexe nécessaire :
```
"Lance un sub-agent qui analyse comment fonctionne [MODULE]"
```

Si erreur :
```
/ulk:robocop
```

Si contexte > 50% :
```
/compact Préserve : [décisions clés]. Oublie : [pistes abandonnées].
```

**Fin de session** (5 min) :

```
/ulk:2b3                 ← checkpoint : lint, tests, commit, mémoire
/clear                   ← nouvelle session propre
```

**Activation des routines cloud** (optionnel) :

```
/ulk:routine
```

L'agent Routine (53) propose un bouquet de sessions autonomes :
- 2b3 daily 18h — auto-checkpoint fin de journée
- Godspeed weekly — bilan hebdo
- Robocop sur `check_suite.completed (failed)` — auto-fix CI rouge
- Sargeras weekly lundi — audit hebdo

**Livrable attendu** : 1-3 tâches `Done` dans `docs/todo.md`, commits propres, session < 30 min (règle des 50%).

---

## Ressources

### Cheatsheet — Commandes essentielles

```
ORCHESTRATION
/ulk:bruce             ← point d'entrée universel
/ulk:bruce go          ← action la plus logique
/ulk:bruce next        ← prochaine tâche
/ulk:bruce status      ← diagnostic complet
/ulk:bruce audit all   ← 4 audits en parallèle

DIAGNOSTIC
/ulk:godspeed          ← scan projet 30 secondes
/ulk:xavier            ← vérification contexte de travail
gandalf status         ← zone de contexte (vert/orange/rouge)

DOCUMENTATION
/ulk:shuri             ← pipeline doc complet
/ulk:shuri mode=spec   ← spec uniquement
/ulk:shuri mode=todo   ← todo uniquement
/ulk:strange           ← reverse doc depuis le code

SESSION
/ulk:2b3               ← checkpoint fin de session
/ulk:robocop           ← fix erreurs
/caveman               ← mode terse (−79% tokens rapports)
/caveman off           ← désactiver

AUDIT
/ulk:sargeras          ← audit 10 axes
/ulk:ed209             ← audit sécurité OWASP
/ulk:killbill          ← audit coûts cloud
/context-audit         ← santé du contexte (score 0-100)

MÉMOIRE
/ulk:lovecraft memory capture    ← capturer vers vault
/ulk:lovecraft memory surface    ← afficher résumé
/ulk:lovecraft memory distribute ← sync vers CLAUDE.md

TOKEN ECONOMY
rtk gain               ← statistiques économies RTK
rtk proxy <cmd>        ← compression sortie commande
/context-mode stats    ← économies Context Mode
/compact <instruction> ← compacter avec préservation
/rewind                ← reculer (pas corriger)
/clear                 ← nouvelle session

INSTALLATION
./install.sh                              ← base
./install.sh --with-context-mode          ← + stockage outputs SQLite
./install.sh --with-caveman-output-skill  ← + mode terse
./install.sh --with-memory-loop           ← + mémoire persistante
./install.sh --with-accountability        ← + audit trail
./install.sh --with-xavier-hook           ← + carte contexte auto
./install.sh --with-auto-dream            ← + consolidation mémoire REM
./install.sh --dry-run                    ← simuler sans modifier

MAINTENANCE
git pull && ./install.sh                  ← mettre à jour
ulk skills list                           ← lister skills externes
ulk skills update                         ← mettre à jour skills externes
ulk clean --dry-run                       ← lister les orphelins
ulk clean                                 ← supprimer les orphelins
node framework/cheatheet/generate-registry.cjs  ← régénérer registry
```

### Agents par situation

| Situation | Agent | Invocation |
|-----------|-------|------------|
| Je ne sais pas par où commencer | Bruce | `/ulk:bruce go` |
| Nouveau projet from-scratch | Bruce → Tony → Shuri | `/ulk:bruce go` |
| Brief vague → stack + archi | Tony | `/ulk:tony` |
| Doc à créer / synchroniser | Shuri | `/ulk:shuri mode=full` |
| Doc à reconstituer depuis le code | Strange | `/ulk:strange` |
| Mémoire entre sessions | Lovecraft | `/ulk:lovecraft memory` |
| Audit complet 10 axes | Sargeras | `/ulk:sargeras` |
| Audit sécurité OWASP | ED-209 | `/ulk:ed209` |
| Audit coûts cloud | Killbill | `/ulk:killbill` |
| Build cassé / test rouge | Robocop | `/ulk:robocop` |
| Fin de session / commit | 2b3 | `/ulk:2b3` |
| Vérification de contexte | Xavier | `/ulk:xavier` |
| Surveillance contexte session | Gandalf | `gandalf status` |
| Audit contexte/tokens | Context Audit | `/context-audit` |
| 4 audits en parallèle | Blackemperor | `/ulk:blackemperor` |
| Design system depuis brief/URL | Stark | `/ulk:stark` |
| Cloud routines autonomes | Routine | `/ulk:routine` |

### Liens

- Site documentation : https://ulk.regrets.app
- Repository : https://github.com/izo/ulk
- Registry des agents : `framework/agents/registry.json`
- Guide complet : `docs/guides/guide.md`
- Optimisation tokens : `docs/guides/token-optimization.md`
- Règles authoring agents : `.claude/rules/agents-authoring.md`
- Hygiène de contexte : `framework/agents/_shared/context-hygiene-protocol.md`

### Prochaines étapes après la formation

**Semaine 1** : adopter le workflow quotidien (Xavier + Godspeed + Bruce next + 2b3 + /clear). Une seule tâche par session.

**Semaine 2** : lancer Sargeras sur votre projet principal. Traiter les violations critiques.

**Semaine 3** : activer Context Mode et caveman. Mesurer l'économie avec `rtk gain` et `/context-mode stats`.

**Mois 1** : créer votre premier agent custom pour une tâche répétitive de votre domaine.

**Mois 2** : configurer les cloud routines (2b3 daily, Sargeras weekly, Robocop sur CI rouge).
