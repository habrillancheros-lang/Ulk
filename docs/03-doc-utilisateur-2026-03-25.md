---
title: "ulk - Guide utilisateur"
type: guide
category: rewrite
date: 2026-03-25
status: active
author: strange
tags:
  - documentation
  - guide
  - utilisateur
  - installation
  - agents
  - claude-code
source: code-analysis
updated: 2026-03-25
---

# ulk - Guide utilisateur

## Presentation

ulk est un toolkit de developpement assiste par IA pour Claude Code. Il fournit plus de 60 agents specialises, organisables en pipelines, qui couvrent l'ensemble du cycle de vie d'un projet : diagnostic, documentation, audit, deploiement, migration, tests et suivi.

Le projet est structure en monorepo leger :

- **agents/** : definitions des agents (fichiers Markdown avec frontmatter)
- **commands/** : version installable des agents (symlinks)
- **packages/** : bibliotheques partagees (core, status-board, apple)
- **schemas/** : schemas JSON pour l'echange de donnees
- **site/** : site de documentation (GitHub Pages)
- **tools/** : utilitaires CLI et registre d'outils

L'utilisateur principal est l'auteur (izo), mais le toolkit est concu pour etre utilisable par toute la communaute Claude Code.

---

## Installation et prise en main

### Prerequis

- **Claude Code** installe et fonctionnel (CLI `claude`)
- **Git** pour cloner le depot
- **Node.js** (pour la generation de documentation et les packages)
- **Bash/Zsh** (macOS ou Linux)
- Optionnel : `gh` (GitHub CLI), `vercel`, `neonctl`, `gws` pour les skills CLI

### Installation distante (one-liner)

```bash
curl -fsSL https://raw.githubusercontent.com/izo/ulk/main/install-remote.sh | bash
```

Cette commande telecharge et installe les agents en tant que commandes custom globales pour Claude Code.

### Installation locale

```bash
git clone https://github.com/izo/ulk.git
cd ulk
./install.sh
```

### Options d'installation

| Flag | Description |
|------|-------------|
| `--global` | Installation globale des commandes |
| `--with-vps` | Inclut les 17 agents VPS |
| `--with-teams` | Active les Agent Teams (experimental) |
| `--with-community-skills` | Installe les skills communautaires recommandes |
| `--check-tools` | Diagnostic des outils CLI disponibles |
| `--verify` | Verification complete de l'installation |

### Premier lancement

Apres installation, lancez Claude Code dans n'importe quel projet et tapez :

```
/ulk:agents:bruce
```

Ou plus simplement, dans la conversation :

```
bruce
```

Bruce est l'orchestrateur principal. Il detecte automatiquement l'etat du projet via Godspeed (diagnostic) et propose l'action la plus pertinente.

### Desinstallation

```bash
./uninstall.sh            # Desinstallation standard
./uninstall.sh --force    # Sans confirmation
./uninstall.sh --dry-run  # Simulation sans suppression
```

---

## Fonctionnalites

### Orchestration projet (Bruce - agent 25)

**Quoi** : Point d'entree unique qui detecte le contexte du projet et orchestre les agents specialises.

**Comment** : Bruce analyse l'etat du projet (via Godspeed), puis propose ou execute l'action la plus logique.

**Commandes rapides** :

| Commande | Action |
|----------|--------|
| `go` | Lance l'action la plus logique selon le contexte |
| `status` | Relance le diagnostic Godspeed |
| `next` | Passe a la tache suivante |
| `fix` | Lance Robocop pour corriger les erreurs |
| `audit` | Audit de code (Vision) |
| `audit all` | Audits paralleles sur toutes les dimensions |
| `review` | Revue de completude (Blackemperor) |
| `ship` | Mode livraison (Blackemperor) |
| `sync` | Synchronisation Notion/Linear (Brigitte) |

**Cas particuliers** : Bruce possede une memoire persistante (`~/.claude/agent-memory-local/bruce/`). Il retient l'etat du projet, le stack technique, la derniere tache et les preferences utilisateur entre les sessions.

### Diagnostic projet (Godspeed - agent 00)

**Quoi** : Analyse complete de l'etat d'un projet en quelques secondes.

**Comment** : `godspeed` ou via Bruce avec `status`.

**Ce qu'il detecte** :
- Stack technique (framework, langage, outils)
- Etat Git (branches, commits recents, fichiers modifies)
- Presence de fichiers de configuration
- Taches en cours (docs/todo.md)
- Problemes potentiels

**Cas particuliers** : Le cache diagnostic expire automatiquement a chaque nouveau commit.

### Pipeline documentation (Shuri - agent 01)

**Quoi** : Pipeline complet de documentation : specification, todo, synchronisation.

**Comment** : `/ulk:agents:shuri` ou via Bruce.

**Etapes du pipeline** :
1. Generation de `docs/spec.md` (specification du projet)
2. Generation de `docs/todo.md` (liste de taches au format Monoboard Kanban)
3. Synchronisation avec les outils externes (Notion, Linear)

**Cas particuliers** : Shuri travaille en coordination avec Friday (gestionnaire docs) et Bifrost (pont Notion).

### Audit de code (Vision - agent 05)

**Quoi** : Audit de code sur 8 dimensions qualite.

**Comment** : `/ulk:agents:vision` ou `audit` via Bruce.

**Dimensions** :
- Architecture
- Performance
- Securite
- Maintenabilite
- Accessibilite
- Tests
- Documentation
- Simplification

**Cas particuliers** : `audit all` lance des audits paralleles sur toutes les dimensions simultanement.

### Correction d'erreurs (Robocop - agent 11)

**Quoi** : Detection et correction automatique des erreurs.

**Comment** : `/ulk:agents:robocop` ou `fix` via Bruce.

**Ce qu'il traite** :
- Erreurs de compilation/build
- Erreurs de linting
- Erreurs de tests
- Erreurs runtime detectees

**Cas particuliers** : Robocop utilise le modele Opus pour une meilleure comprehension des erreurs complexes.

### Orchestration avancee (Blackemperor - agent 18)

**Quoi** : Orchestrateur a 4 modes pour les operations complexes.

**Comment** : `/ulk:agents:blackemperor` ou via Bruce (`audit`, `review`, `ship`).

**Modes** :
- **audit** : Audit approfondi multi-dimensionnel
- **legacy** : Analyse et modernisation de code existant
- **release** : Preparation de release
- **ship** : Livraison complete (tests, review, deploy)

### Reverse documentation (Strange - agent 16)

**Quoi** : Generation de documentation a partir du code existant.

**Comment** : `/ulk:agents:strange`.

**Ce qu'il produit** :
- Documentation technique inversee
- User stories extraites du code
- Guides utilisateur
- Matrices de couverture

**Cas particuliers** : Strange maintient un etat d'analyse persistant et suit les commits pour detecter les changements.

### Execution de taches (Task Runner - agent 04)

**Quoi** : Execute et suit les taches definies dans `docs/todo.md`.

**Comment** : `/ulk:agents:task-runner` ou `next` via Bruce.

**Fonctionnement** :
- Lit la prochaine tache du backlog
- L'execute avec suivi de progression
- Met a jour le statut dans todo.md
- Mesure la velocite et ajuste les estimations

### Pont Notion (Bifrost - agent 21)

**Quoi** : Import et export de donnees entre le projet et Notion.

**Comment** : `/ulk:agents:bifrost`.

**Operations** :
- Import de specs depuis Notion
- Export de documentation vers Notion
- QA de coherence entre les deux sources

### Synchronisation externe (Brigitte)

**Quoi** : Synchronisation bidirectionnelle avec Notion et Linear.

**Comment** : `sync` via Bruce.

### Checkpoint de session (2b3 - agent 08)

**Quoi** : Sauvegarde l'etat de la session en fin de travail.

**Comment** : `/ulk:agents:2b3`.

**Ce qu'il persiste** :
- Problemes recurrents detectes
- Taux de reussite des simplifications
- Etat des taches en cours

### Gardien de contexte (Gandalf - agent 34)

**Quoi** : Surveille la sante du contexte LLM et previent la degradation.

**Comment** : `gandalf` ou `/ulk:agents:gandalf`.

**Commandes** :
- `gandalf` : Check complet
- `gandalf status` : Evaluation rapide du contexte
- `gandalf save` : Guide pour persister l'etat
- `gandalf rules` : Rappel des bonnes pratiques

### Analyseurs de stack

Des agents specialises pour analyser des frameworks specifiques :

| Agent | Stack |
|-------|-------|
| analyze-astro | Astro |
| analyze-next | Next.js |
| analyze-nuxt | Nuxt |
| analyze-spip | SPIP |
| analyze-swiftui | SwiftUI |

### Agents de deploiement

| Agent | Plateforme |
|-------|-----------|
| deploy-vercel | Vercel |
| deploy-netlify | Netlify |
| deploy-cloudflare | Cloudflare |
| deploy-docker | Docker |
| deploy-aws | AWS |

### Agents frontend

| Agent | Specialite |
|-------|-----------|
| brique | Composants UI |
| qa | Assurance qualite frontend |
| visual | Tests visuels |
| backoffice | Interfaces d'administration |
| svg | Generation/optimisation SVG |
| pencil | Design avec Pencil MCP |

### Agents VPS (17 agents)

Suite complete pour la gestion de serveurs VPS, activee avec `--with-vps`.

---

## Configuration utilisateur

### Skills CLI

ulk installe des skills dans `~/.claude/skills/ulk-*/`. Ils sont charges automatiquement par Claude Code quand le contexte est pertinent.

| Skill | Remplace |
|-------|----------|
| `ulk-github` | GitHub MCP |
| `ulk-deploy-vercel` | Vercel MCP |
| `ulk-neon` | Neon MCP |
| `ulk-docker` | - |
| `ulk-spip` | - |
| `ulk-asc` | - |
| `ulk-figma` | Figma MCP (partiel) |
| `ulk-shadcn` | - |
| `ulk-pgcli` | Neon MCP (complementaire) |
| `ulk-pandoc` | - |
| `ulk-productivity` | Google Calendar MCP (partiel) |
| `ulk-find-skill` | - |

### Regle de priorite des outils

1. CLI disponible : l'utiliser (0 tokens de contexte)
2. CLI absent, MCP configure : utiliser le MCP
3. Ni l'un ni l'autre : informer l'utilisateur

### Memoire persistante

7 agents disposent d'une memoire inter-sessions stockee dans `~/.claude/agent-memory-local/` :

- bruce, godspeed, gandalf, task-runner, 2b3, steve, strange

### Fichiers de configuration cles

| Fichier | Role |
|---------|------|
| `CLAUDE.md` | Instructions projet pour Claude Code |
| `.claude/rules/*.md` | Regles specifiques par chemin |
| `.claude/agents/*.md` | Definitions de subagents avec memoire |
| `tools/cli-registry.json` | Registre des outils CLI |

---

## Cas d'usage courants

### Setup d'un nouveau projet

```
bruce go
```

Bruce lance Godspeed pour diagnostiquer le projet, puis propose la premiere action logique (souvent : generer spec.md et todo.md via Shuri).

### Session de developpement type

1. `bruce` : reprend le contexte du projet
2. `next` : prend la prochaine tache
3. Implementer la tache
4. `fix` si erreurs
5. Commit
6. `next` pour continuer ou `2b3` pour sauvegarder la session

### Audit de code complet

```
bruce audit all
```

Lance des audits paralleles sur les 8 dimensions de qualite. Le rapport consolide est fourni a la fin.

### Preparation de release

```
bruce ship
```

Blackemperor prend le relais en mode ship : tests, review de completude, preparation du changelog, deploiement.

### Reverse documentation d'un projet existant

```
/ulk:agents:strange
```

Strange analyse le code et genere la documentation technique, les user stories et les guides utilisateur.

### Migration d'un projet legacy

```
/ulk:agents:ranma
```

Ranma planifie la migration etape par etape, identifie les risques et propose un calendrier.

---

## Depannage

### Erreurs courantes

| Erreur | Cause | Solution |
|--------|-------|----------|
| Agent non reconnu | Installation incomplete | `./install.sh --verify` |
| Skill non charge | Skill absent de `~/.claude/skills/` | `./install.sh` (reinstaller) |
| CLI non trouve | Outil CLI non installe | `./tools/check-tools.sh` |
| Memoire corrompue | Fichier JSON invalide | Supprimer `~/.claude/agent-memory-local/<agent>/` |
| Contexte sature | Session trop longue | `/clear` ou `gandalf save` puis nouvelle session |
| Commande `/ulk:*` inconnue | Commandes non installees | Verifier avec `./install.sh --check-tools` |

### Diagnostic rapide

```bash
./install.sh --check-tools   # Verifie CLI + Skills
./install.sh --verify        # Diagnostic complet
./tools/check-tools.sh       # Diagnostic outils uniquement
```

### Regle du 50%

Ne jamais depasser 50% de contexte dans une session Claude Code. Utiliser `/clear` proactivement a 40%. Persister l'etat (issues, docs/todo.md) avant de vider.

---

## FAQ

**Q : Faut-il installer tous les agents ?**
Non. L'installation de base inclut les agents essentiels. Les agents VPS (`--with-vps`), les teams (`--with-teams`) et les skills communautaires (`--with-community-skills`) sont optionnels.

**Q : ulk fonctionne-t-il avec d'autres LLM que Claude ?**
Non. ulk est concu specifiquement pour Claude Code et utilise ses fonctionnalites natives (custom commands, subagents, memoire persistante).

**Q : Comment mettre a jour ulk ?**
```bash
git pull && ./install.sh
```

**Q : Les agents consomment-ils beaucoup de contexte ?**
Les agents utilisent un protocole de contexte (`CONTEXTE PROJET:`) qui economise 3-10K tokens par agent en evitant la reconnaissance redondante. Les skills CLI consomment 0 tokens.

**Q : Puis-je creer mes propres agents ?**
Oui. Suivre les conventions dans `.claude/rules/agents-authoring.md`. Les agents sont des fichiers Markdown avec frontmatter YAML.

**Q : Comment fonctionne la memoire entre sessions ?**
7 agents disposent d'une memoire locale persistante dans `~/.claude/agent-memory-local/`. Bruce retient l'etat du projet, Godspeed cache le diagnostic, etc.

**Q : ulk a-t-il des dependances ?**
Non. Le projet est volontairement sans `package.json` et sans dependances externes. Seuls Node.js et Bash sont necessaires pour les scripts utilitaires.

**Q : Puis-je utiliser ulk sur un serveur distant ?**
Les agents VPS (activables via `--with-vps`) sont concu pour la gestion de serveurs distants. L'installation elle-meme se fait en local.

**Q : Comment contribuer ?**
Le projet est open-source sur GitHub. Les contributions suivent le workflow standard (fork, branche, PR). Consulter `CLAUDE.md` pour les conventions.
