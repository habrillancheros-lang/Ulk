---
title: "Documentation technique reconstitue - ulk"
type: guide
category: rewrite
date: 2026-03-25
status: active
author: strange
tags:
  - architecture
  - technique
  - reverse-documentation
  - ai-toolkit
source: code-analysis
updated: 2026-03-25
---

# Documentation technique reconstitue — ulk

> Document genere par l'agent Strange (16) par analyse inverse du code source.
> Chaque affirmation est tracable a un fichier source.

---

## 1. Architecture

### 1.1 Vue d'ensemble

ulk est un monorepo leger organise autour de fichiers Markdown enrichis de frontmatter YAML. Il n'y a aucun bundler, aucun framework, aucune dependance npm. L'architecture repose entierement sur le systeme de fichiers et les conventions de nommage.

**Principes architecturaux** :

1. **Convention over configuration** — la structure des dossiers definit le comportement
2. **CLI over MCP** — privilegier les outils ligne de commande pour economiser le contexte LLM (`CLAUDE.md:47-60`)
3. **Zero dependency** — aucun `package.json` dans la racine (`CLAUDE.md:167`)
4. **Agents as code** — chaque agent est un fichier Markdown auto-descriptif
5. **Context frugality** — chaque token compte, protocoles d'economie integres

### 1.2 Structure du monorepo

```
ulk/
|-- agents/                         # Definitions des 62 agents
|   |-- _shared/                    # 8 protocoles partages
|   |   |-- base-rules.md           # Regles de base communes
|   |   |-- context-protocol.md     # Economie de contexte (-30%)
|   |   |-- update-protocol.md      # Protocole de mise a jour
|   |   |-- auditor-base.md         # Base pour agents d'audit
|   |   |-- stack-detection.md      # Detection automatique de stack
|   |   |-- agent-teams.md          # Multi-instance (experimental)
|   |   |-- cli-tools-protocol.md   # Priorite CLI > MCP
|   |   +-- claude-code-mastery.md  # Bonnes pratiques avancees
|   |-- 00-godspeed.md              # Diagnostic projet
|   |-- 01-shuri.md                 # Pipeline doc (spec -> todo -> sync)
|   |-- 04-task-runner.md           # Execution et suivi de taches
|   |-- 05-vision.md                # Audit code + simplification
|   |-- 08-2b3.md                   # Checkpoint fin de session
|   |-- 09-friday.md                # Generateur de contexte
|   |-- 11-robocop.md               # Detection et correction erreurs
|   |-- 16-strange.md               # Reverse documentation
|   |-- 18-blackemperor.md          # Orchestrateur 5 modes
|   |-- 21-bifrost.md               # Pont Notion (import/export)
|   |-- 25-bruce.md                 # Orchestrateur principal (PM)
|   |-- 34-gandalf.md               # Gardien de sante contexte
|   |-- 15-frontend/                # Agents frontend specialises
|   |-- 10-analyze/                 # Analyseurs de stack
|   |-- 11-deploy/                  # Agents de deploiement
|   |-- 12-test/                    # Agents de test
|   +-- agents-vps/                 # Agents VPS (optionnels)
|       +-- Readme.md
|
|-- commands/                       # Miroir installable des agents
|   +-- agents/                     # Contenu identique a agents/
|
|-- skills/                         # 12 skills CLI custom
|   |-- ulk-deploy-vercel/SKILL.md
|   |-- ulk-github/SKILL.md
|   |-- ulk-neon/SKILL.md
|   |-- ulk-docker/SKILL.md
|   |-- ulk-figma/SKILL.md
|   |-- ulk-shadcn/SKILL.md
|   |-- ulk-pgcli/SKILL.md
|   |-- ulk-pandoc/SKILL.md
|   |-- ulk-spip/SKILL.md
|   |-- ulk-asc/SKILL.md
|   |-- ulk-productivity/SKILL.md
|   +-- ulk-find-skill/SKILL.md
|
|-- schemas/                        # 10 JSON schemas
|   |-- todo.schema.json
|   |-- spec.schema.json
|   |-- project.schema.json
|   |-- dashboard.schema.json
|   |-- recettage.schema.json
|   |-- cli-registry.schema.json
|   |-- skills-registry.schema.json
|   +-- figma-design-system-rules.schema.json
|
|-- .claude/
|   |-- agents/                     # 8 subagents persistants
|   |   |-- ulk-bruce.md
|   |   |-- ulk-godspeed.md
|   |   |-- ulk-gandalf.md
|   |   |-- ulk-task-runner.md
|   |   |-- ulk-2b3.md
|   |   |-- ulk-strange.md
|   |   +-- ulk-steve.md
|   |-- rules/                      # 6 regles path-specific
|   |   |-- agents-authoring.md     # Conventions creation agents
|   |   |-- frontend-agents.md      # Regles agents frontend
|   |   |-- cheatheet.md            # Regles generateur docs
|   |   |-- packages.md             # Commandes build/test packages
|   |   |-- native-features.md      # /batch, auto memory, /schedule
|   |   +-- session-practices.md    # Hygiene de session LLM
|   +-- settings.local.json         # Config locale (Agent Teams)
|
|-- site/                           # GitHub Pages
|   |-- index.html
|   +-- data/commands.json          # 66 commandes referencees
|
|-- clients/app-apple/              # App macOS SwiftUI
|   +-- (34 fichiers Swift)         # Layout 3 colonnes
|
|-- tools/
|   |-- cli-registry.json           # 33 outils CLI references
|   |-- skills-registry.json        # Registre des skills
|   +-- check-tools.sh              # Diagnostic complet
|
|-- cheatheet/
|   |-- generate-unified-docs.js    # Generateur Node.js
|   +-- serve.sh                    # Serveur local de test
|
|-- docs/
|   |-- spec.md                     # Specification projet (generee)
|   +-- todo.md                     # Liste de taches (Kanban Monoboard)
|
|-- install.sh                      # Installation locale
|-- install-remote.sh               # Installation distante (one-liner)
|-- uninstall.sh                    # Desinstallation propre
|-- CLAUDE.md                       # Instructions projet
+-- .nojekyll                       # Desactive Jekyll sur GitHub Pages
```

### 1.3 Patterns architecturaux

#### Pattern : Agent as Markdown

Chaque agent est un fichier `.md` autonome contenant sa definition complete : identite, modele, regles, workflow. Le frontmatter YAML sert de metadonnees structurees, le corps Markdown sert de prompt systeme.

- **Source** : `.claude/rules/agents-authoring.md`

#### Pattern : Orchestrateur hybride

Les orchestrateurs (bruce, blackemperor) combinent execution sequentielle et parallele. Ils transmettent un bloc `CONTEXTE PROJET:` aux sous-agents pour eviter que chacun ne rescanne le projet.

- **Source** : `agents/_shared/context-protocol.md`
- **Economie** : -30% de tokens par agent appele

#### Pattern : Protocole partage (mixin)

Les fichiers `agents/_shared/*.md` fonctionnent comme des mixins : les agents les incluent par reference dans leur definition. Cela garantit la coherence sans duplication.

- **Source** : `agents/_shared/base-rules.md`, `agents/_shared/update-protocol.md`

#### Pattern : Memoire persistante locale

Les 8 subagents (`.claude/agents/`) utilisent `memory: local` pour persister des donnees entre sessions. Le stockage est dans `~/.claude/agent-memory-local/<agent-name>/`.

- **Source** : `.claude/agents/*.md`, `CLAUDE.md:113-128`

#### Pattern : CLI-first avec fallback MCP

Le registre `tools/cli-registry.json` definit 33 outils. La regle : si un CLI est disponible, l'utiliser (0 tokens de contexte). Sinon, fallback sur MCP. Sinon, informer l'utilisateur.

- **Source** : `CLAUDE.md:52-56`, `agents/_shared/cli-tools-protocol.md`

#### Pattern : Miroir commands/agents

Le dossier `commands/` est un miroir exact de `agents/`. L'installeur (`install.sh`) cree des symlinks (local) ou des copies (distant) vers `commands/`. Cela permet l'invocation via `/ulk:agents:nom`.

- **Source** : `install.sh`

---

## 2. Stack technique

| Composant | Technologie | Version | Notes | Source |
|-----------|-------------|---------|-------|--------|
| Runtime agents | Claude Code CLI | - | Outil CLI Anthropic | `CLAUDE.md:3` |
| Modele orchestrateurs | Claude Opus | - | bruce, blackemperor, robocop, + 1 | 4 agents `.md` |
| Modele specialistes | Claude Sonnet | - | 58 agents | 58 agents `.md` |
| Format agents | Markdown + YAML frontmatter | - | Standard Claude Code | `agents/*.md` |
| Generateur docs | Node.js | - | Zero dependance | `cheatheet/generate-unified-docs.js` |
| Site statique | HTML/CSS | - | Pas de framework | `site/index.html` |
| App native | Swift / SwiftUI | - | macOS, 3-column layout | `clients/app-apple/` |
| Schemas | JSON Schema | Draft-07+ | 10 schemas | `schemas/` |
| CI/CD | GitHub Actions | - | Deploy Pages | `.github/workflows/deploy.yml` |
| Hebergement docs | GitHub Pages | - | Auto-deploy + cron | `.github/workflows/deploy.yml` |
| VCS | Git + GitHub | - | `gh` CLI recommande | `tools/cli-registry.json` |

---

## 3. Modules et composants

### 3.1 Agents (`agents/`)

**62 agents** organises en categories :

| Categorie | Plage | Nombre | Exemples | Source |
|-----------|-------|--------|----------|--------|
| Principaux | 00-09 | ~8 | godspeed, shuri, task-runner, vision, 2b3, friday | `agents/0*.md` |
| Specialises | 11-42 | ~30 | robocop, strange, blackemperor, bifrost, bruce, gandalf | `agents/1*.md` a `agents/4*.md` |
| Frontend | 15-frontend/ | variable | Agents UI/design specialises | `agents/15-frontend/` |
| Analyzers | 10-analyze/ | variable | Analyseurs de stack projet | `agents/10-analyze/` |
| Deploy | 11-deploy/ | variable | Agents de deploiement | `agents/11-deploy/` |
| Test | 12-test/ | variable | Agents de test | `agents/12-test/` |
| VPS | agents-vps/ | variable | Agents serveur (optionnels, flag --with-vps) | `agents-vps/` |

**Hierarchie de modeles** :

| Modele | Agents | Role |
|--------|--------|------|
| `opus` | bruce (25), blackemperor (18), robocop (11), + 1 | Orchestration, decisions complexes |
| `sonnet` | 58 autres | Specialisation, execution rapide |

**Agents cles et leurs missions** :

| Agent | ID | Skill | Mission |
|-------|----|-------|---------|
| Bruce | 25 | `ulk:agents:bruce` | Orchestrateur principal, PM, auto-detecte l'etat via Godspeed |
| Godspeed | 00 | `ulk:agents:godspeed` | Diagnostic projet (cache expire au nouveau commit) |
| Shuri | 01 | `ulk:agents:shuri` | Pipeline doc unifie : spec -> todo -> sync |
| Task Runner | 04 | `ulk:agents:task-runner` | Execution et suivi de taches avec metriques velocite |
| Vision | 05 | `ulk:agents:vision` | Audit code et simplification |
| 2b3 | 08 | `ulk:agents:2b3` | Checkpoint de fin de session |
| Friday | 09 | `ulk:agents:friday` | Generateur de contexte et gestionnaire docs |
| Robocop | 11 | `ulk:agents:robocop` | Detection et correction automatique d'erreurs |
| Strange | 16 | `ulk:agents:strange` | Reverse documentation depuis le code |
| Blackemperor | 18 | `ulk:agents:blackemperor` | Orchestrateur 5 modes (audit/legacy/release/review/ship) |
| Bifrost | 21 | `ulk:agents:bifrost` | Pont Notion (import + export QA) |
| Gandalf | 34 | `ulk:agents:gandalf` | Gardien de sante du contexte LLM |

- **Source** : `CLAUDE.md:90-106`, `agents/Readme.md`

### 3.2 Commandes (`commands/`)

Miroir des agents, installe via `install.sh`. Permet l'invocation par slash-command dans Claude Code :

```
/ulk:agents:bruce       # Orchestrateur principal
/ulk:agents:godspeed    # Diagnostic
/ulk:agents:robocop     # Correction erreurs
```

- **Source** : `commands/agents/`, `install.sh`

### 3.3 Skills (`skills/`)

12 skills CLI custom, chacun documente par un `SKILL.md` qui decrit :
- L'outil CLI sous-jacent
- Les commandes disponibles
- Les workflows types
- Les prerequis

| Skill | CLI sous-jacent | Remplace | Source |
|-------|-----------------|----------|--------|
| `ulk-deploy-vercel` | `vercel` | Vercel MCP | `skills/ulk-deploy-vercel/SKILL.md` |
| `ulk-github` | `gh` | GitHub MCP | `skills/ulk-github/SKILL.md` |
| `ulk-neon` | `neonctl` | Neon MCP | `skills/ulk-neon/SKILL.md` |
| `ulk-docker` | `docker` | — | `skills/ulk-docker/SKILL.md` |
| `ulk-figma` | Figma MCP (partiel) | Figma MCP | `skills/ulk-figma/SKILL.md` |
| `ulk-shadcn` | `shadcn` | — | `skills/ulk-shadcn/SKILL.md` |
| `ulk-pgcli` | `pgcli` | Neon MCP (complementaire) | `skills/ulk-pgcli/SKILL.md` |
| `ulk-pandoc` | `pandoc` | — | `skills/ulk-pandoc/SKILL.md` |
| `ulk-spip` | SPIP CLI | — | `skills/ulk-spip/SKILL.md` |
| `ulk-asc` | App Store Connect | — | `skills/ulk-asc/SKILL.md` |
| `ulk-productivity` | `gws` | Google Calendar MCP (partiel) | `skills/ulk-productivity/SKILL.md` |
| `ulk-find-skill` | — | — | `skills/ulk-find-skill/SKILL.md` |

Installation des skills : `install.sh` les copie dans `~/.claude/skills/ulk-*/`.

- **Source** : `CLAUDE.md:69-84`

### 3.4 Schemas (`schemas/`)

10 JSON schemas pour la validation et l'echange de donnees cross-platform :

| Schema | Usage | Source |
|--------|-------|--------|
| `todo.schema.json` | Structure des listes de taches (Kanban Monoboard) | `schemas/todo.schema.json` |
| `spec.schema.json` | Specifications projet | `schemas/spec.schema.json` |
| `project.schema.json` | Metadonnees projet | `schemas/project.schema.json` |
| `dashboard.schema.json` | Tableau de bord unifie | `schemas/dashboard.schema.json` |
| `recettage.schema.json` | Tests de recette | `schemas/recettage.schema.json` |
| `cli-registry.schema.json` | Registre d'outils CLI | `schemas/cli-registry.schema.json` |
| `skills-registry.schema.json` | Registre des skills | `schemas/skills-registry.schema.json` |
| `figma-design-system-rules.schema.json` | Regles design system Figma | `schemas/figma-design-system-rules.schema.json` |

### 3.5 Site (`site/`)

Site statique GitHub Pages :

- `index.html` — page unique, pas de framework
- `data/commands.json` — catalogue de 66 commandes exploitable par l'app Swift
- Deploy automatique via GitHub Actions (push sur `main` + cron hebdomadaire dimanche minuit UTC)

- **Source** : `site/`, `.github/workflows/deploy.yml`, `CLAUDE.md:172-175`

### 3.6 Clients (`clients/app-apple/`)

Application macOS native en SwiftUI :

- 34 fichiers Swift
- Layout 3 colonnes (sidebar / liste / detail)
- Production-ready
- Consomme potentiellement `data/commands.json` du site

- **Source** : `clients/app-apple/`

### 3.7 Outils (`tools/`)

| Fichier | Contenu | Source |
|---------|---------|--------|
| `cli-registry.json` | 33 outils CLI references (nom, commande, categorie, priorite) | `tools/cli-registry.json` |
| `skills-registry.json` | Registre centralise des skills | `tools/skills-registry.json` |
| `check-tools.sh` | Script de diagnostic : verifie la presence de chaque CLI et skill | `tools/check-tools.sh` |

### 3.8 Configuration Claude (`.claude/`)

| Repertoire | Contenu | Source |
|------------|---------|--------|
| `.claude/agents/` | 8 subagents avec `memory: local` (prefixes `ulk-*`) | `.claude/agents/*.md` |
| `.claude/rules/` | 6 regles path-specific chargees automatiquement | `.claude/rules/*.md` |
| `.claude/settings.local.json` | Configuration locale (Agent Teams experimental) | `.claude/settings.local.json` |

---

## 4. Flux de donnees

### 4.1 Flux d'installation locale

```
install.sh
  |
  |-- Detecte l'OS et le mode (symlink vs copie)
  |-- Cree ~/.claude/commands/agents/ (symlinks vers commands/agents/)
  |-- Copie skills/ vers ~/.claude/skills/ulk-*/
  |-- Copie .claude/agents/ vers ~/.claude/agents/ (subagents)
  |-- [--with-vps] Ajoute agents-vps/
  |-- [--with-teams] Configure settings.local.json
  |-- [--with-community-skills] Installe skills communautaires (npx)
  +-- [--check-tools] Execute check-tools.sh
```

- **Source** : `install.sh`

### 4.2 Flux d'installation distante

```
install-remote.sh (one-liner depuis GitHub)
  |
  |-- Telecharge le repo (archive ou git clone)
  |-- Copie (pas de symlinks) les agents et skills
  +-- Configure les subagents
```

- **Source** : `install-remote.sh`

### 4.3 Flux d'orchestration agents

```
Utilisateur
  |
  v
Bruce (25) — Orchestrateur principal
  |
  |-- Appelle Godspeed (00) : diagnostic projet
  |-- Construit le bloc CONTEXTE PROJET:
  |-- Selectionne le sous-agent adapte
  |-- Transmet le contexte (economie -30% tokens)
  |
  v
Sous-agent specialise (ex: Robocop, Vision, Shuri...)
  |
  |-- Recoit CONTEXTE PROJET: (pas de rescan)
  |-- Execute sa mission
  |-- Retourne le resultat
  |
  v
Bruce — Consolide et rapporte
```

**Raccourcis Bruce** (`CLAUDE.md:90-100`) :

| Commande | Action declenchee |
|----------|-------------------|
| `go` | Action la plus logique |
| `status` | Re-diagnostic Godspeed |
| `next` | Tache suivante |
| `fix` | Robocop |
| `audit` | Vision |
| `review` / `ship` | Blackemperor |
| `sync` | Bifrost (Notion/Linear) |

### 4.4 Flux du context protocol

```
Orchestrateur (bruce/blackemperor)
  |
  |-- Godspeed analyse le projet (stack, etat, erreurs)
  |-- Resultat mis en cache (expire au prochain commit)
  |-- Construit CONTEXTE PROJET: {
  |     stack, fichiers cles, tache en cours,
  |     contraintes, historique recent
  |   }
  |
  |-- Appel sous-agent avec contexte inline
  |   (le sous-agent saute la phase de reconnaissance)
  |
  +-- Economie : 3-10K tokens par sous-agent
```

- **Source** : `agents/_shared/context-protocol.md`, `CLAUDE.md:135-136`

### 4.5 Flux de generation de documentation

```
cheatheet/generate-unified-docs.js
  |
  |-- Scanne agents/*.md (frontmatter + corps)
  |-- Scanne commands/agents/*.md
  |-- Genere ulk.md (documentation unifiee)
  +-- Servable via serve.sh (port 8000 par defaut)
```

- **Source** : `cheatheet/generate-unified-docs.js`, `cheatheet/serve.sh`

### 4.6 Flux de memoire persistante

```
Session N
  |
  |-- Subagent (ex: bruce) lit ~/.claude/agent-memory-local/bruce/
  |-- Execute sa tache
  |-- Ecrit les donnees persistees (etat projet, preferences, etc.)
  +-- Fin de session

Session N+1
  |
  |-- Meme subagent relit sa memoire locale
  +-- Reprend avec le contexte accumule
```

| Agent | Donnees persistees | Source |
|-------|--------------------|--------|
| bruce | Etat projet, stack, derniere/prochaine tache, preferences | `.claude/agents/ulk-bruce.md` |
| godspeed | Cache diagnostic (expire au nouveau commit) | `.claude/agents/ulk-godspeed.md` |
| gandalf | Contexte %, alertes, zone, recommandations | `.claude/agents/ulk-gandalf.md` |
| task-runner | Metriques velocite, ajustements categorie, bloqueurs | `.claude/agents/ulk-task-runner.md` |
| 2b3 | Problemes recurrents, taux de succes simplification | `.claude/agents/ulk-2b3.md` |
| steve | Decisions API, plateformes cibles, signing, progression | `.claude/agents/ulk-steve.md` |
| strange | Etat analyse, lacunes trouvees, documents generes, commit hash | `.claude/agents/ulk-strange.md` |

- **Source** : `CLAUDE.md:113-128`

---

## 5. Configuration

### 5.1 Variables d'environnement

Le projet ne definit pas de fichier `.env` central. Les configurations sont portees par :

| Mecanisme | Fichier | Usage | Source |
|-----------|---------|-------|--------|
| Instructions projet | `CLAUDE.md` | Regles globales pour Claude Code | `CLAUDE.md` |
| Instructions utilisateur | `~/.claude/CLAUDE.md` | Regles personnelles (ex: pas de Playwright) | `~/.claude/CLAUDE.md` |
| Path rules | `.claude/rules/*.md` | Regles contextuelles par chemin | `.claude/rules/` |
| Settings locaux | `.claude/settings.local.json` | Agent Teams (experimental) | `.claude/settings.local.json` |
| Memoire agents | `~/.claude/agent-memory-local/` | Persistance inter-sessions | `.claude/agents/*.md` |

### 5.2 Fichiers de configuration cles

| Fichier | Role | Source |
|---------|------|--------|
| `CLAUDE.md` | Point d'entree instructions projet | racine |
| `agents/CLAUDE.md` | Conventions specifiques aux agents | `agents/CLAUDE.md` |
| `tools/cli-registry.json` | Registre des 33 outils CLI (nom, commande, detection) | `tools/cli-registry.json` |
| `tools/skills-registry.json` | Registre des skills disponibles | `tools/skills-registry.json` |
| `.github/workflows/deploy.yml` | Pipeline CI/CD GitHub Pages | `.github/workflows/deploy.yml` |

---

## 6. Build et deploiement

### 6.1 Build

Il n'y a pas de build au sens classique. Le projet est constitue de fichiers statiques (Markdown, HTML, JSON, Swift). Les seules operations de "build" sont :

| Operation | Commande | Source |
|-----------|----------|--------|
| Generer la doc unifiee | `node cheatheet/generate-unified-docs.js` | `cheatheet/generate-unified-docs.js` |
| Servir la doc en local | `cd cheatheet && ./serve.sh [port]` | `cheatheet/serve.sh` |
| Build app Swift | Via Xcode (ouverture projet) | `clients/app-apple/` |

### 6.2 Deploiement

| Cible | Mecanisme | Declencheur | Source |
|-------|-----------|-------------|--------|
| GitHub Pages | GitHub Actions | Push sur `main` + cron hebdomadaire (dim. 00:00 UTC) | `.github/workflows/deploy.yml` |
| Installation locale | `install.sh` | Manuel | `install.sh` |
| Installation distante | `install-remote.sh` | Manuel (one-liner) | `install-remote.sh` |

### 6.3 Mise a jour

```bash
git pull && ./install.sh    # Re-run pour obtenir subagents + skills a jour
```

- **Source** : `CLAUDE.md:162-164`

---

## 7. Tests

### 7.1 Strategie

Le projet n'a pas de suite de tests automatises au sens classique (pas de Jest, Vitest, etc.). La validation repose sur :

| Methode | Outil | Source |
|---------|-------|--------|
| Diagnostic outils | `tools/check-tools.sh` ou `install.sh --check-tools` | `tools/check-tools.sh` |
| Verification installation | `install.sh --verify` | `install.sh` |
| Audit agents | Agent Vision (05) via Bruce (`audit`) | `agents/05-vision.md` |
| Detection erreurs | Agent Robocop (11) via Bruce (`fix`) | `agents/11-robocop.md` |
| Recette manuelle | Schema `recettage.schema.json` | `schemas/recettage.schema.json` |
| Review code | Agent Blackemperor (18) mode review | `agents/18-blackemperor.md` |
| Test navigateur | `mcp__chrome-devtools__*` uniquement (pas de Playwright) | `~/.claude/CLAUDE.md` |

### 7.2 Validation continue

L'agent Gandalf (34) surveille en continu la sante du contexte LLM et alerte quand :
- Le contexte depasse 40% (alerte precoce)
- Le contexte depasse 50% (alerte critique)
- Les anti-patterns de session sont detectes

- **Source** : `.claude/rules/session-practices.md`, `agents/34-gandalf.md`

---

## 8. Dettes techniques

| Dette | Severite | Description | Source |
|-------|----------|-------------|--------|
| packages/core non implemente | Moyenne | Bibliotheque TypeScript partagee prevue mais non demarree. Parser, types et GitHub client manquants. | `CLAUDE.md:14` |
| packages/status-board non implemente | Basse | Dashboard unifie prevu mais non demarre. | `CLAUDE.md:15` |
| Image ulk.png non optimisee | Faible | 1.8MB, impact potentiel sur le chargement GitHub Pages. | `CLAUDE.md:168` |
| Pas de tests automatises | Moyenne | Aucune suite de tests (unit, integration). La validation repose entierement sur les agents AI et les scripts de diagnostic. | Absence de `test/`, `*.test.*`, `jest.config.*` |
| Synchronisation commands/agents | Faible | Le dossier `commands/` est un miroir manuel de `agents/`. Risque de desynchronisation si l'un est modifie sans l'autre. | `commands/`, `agents/` |
| Agent Teams experimental | Faible | Multi-instance Claude Code non stabilise, documentation partielle. | `.claude/settings.local.json`, `agents/_shared/agent-teams.md` |
| Schemas cross-platform incomplets | Moyenne | Les 10 schemas existent mais le bridge JS <-> Swift n'est pas implemente. L'app SwiftUI ne consomme pas encore les schemas de maniere validee. | `schemas/`, `clients/app-apple/` |
| Espaces dans noms de dossiers | Faible | Certains dossiers contiennent des espaces, source d'erreurs CLI. | `CLAUDE.md:168` |
| Documentation generee vs maintenue | Faible | `docs/spec.md` et `docs/todo.md` sont generes par agents mais leur fraicheur depend de l'execution reguliere des agents. Pas de CI pour verifier la coherence. | `docs/spec.md`, `docs/todo.md` |
| Skills sans versioning | Faible | Les 12 skills n'ont pas de numero de version. Pas de mecanisme de detection de skills obsoletes. | `skills/*/SKILL.md` |
