---
title: "Cahier des charges reconstitue - ulk"
type: spec
category: rewrite
date: 2026-03-25
status: active
author: strange
tags:
  - specification
  - architecture
  - reverse-documentation
  - ai-toolkit
source: code-analysis
updated: 2026-03-25
---

# Cahier des charges reconstitue — ulk

> Document genere par l'agent Strange (16) par analyse inverse du code source.
> Chaque affirmation est tracable a un fichier source.

---

## 1. Contexte et objectifs

### 1.1 Contexte

ulk est un toolkit de developpement assiste par IA, concu comme un monorepo leger sans dependances npm. Il fournit un ecosysteme d'agents specialises pour Claude Code, l'outil CLI officiel d'Anthropic.

Le nom du projet vient de **Bruce** (alias **Ulk**), un Swedish Vallhund — race de chien viking. "Ulk" signifie "loup" en vieux norrois.

- **Source** : `CLAUDE.md:5-7` (section "About the Name")

### 1.2 Objectifs

| Objectif | Description | Source |
|----------|-------------|--------|
| Automatisation AI | Fournir 62+ agents specialises pour assister le developpement | `agents/` (62 fichiers .md) |
| Zero dependance | Fonctionner sans `package.json` ni `node_modules` | `CLAUDE.md:167` |
| Installation legere | Symlinks locaux ou copie distante en une commande | `install.sh`, `install-remote.sh` |
| Orchestration intelligente | Coordination multi-agents avec economie de contexte | `agents/_shared/context-protocol.md` |
| Extensibilite | Skills CLI, schemas JSON, commandes custom | `skills/`, `schemas/`, `commands/` |
| Documentation vivante | Site GitHub Pages auto-deploye + generation de docs | `site/`, `.github/workflows/deploy.yml` |

### 1.3 Utilisateurs cibles

- **Primaire** : l'auteur (izo) — usage quotidien en developpement
- **Secondaire** : communaute Claude Code — agents reutilisables et installables

---

## 2. Perimetre fonctionnel

### 2.1 Implemente (stable)

| Fonctionnalite | Composants | Source |
|----------------|------------|--------|
| Systeme d'agents (62) | 4 opus (orchestrateurs), 58 sonnet (specialistes) | `agents/*.md` |
| Installation locale | Symlinks, flags --with-vps/--with-teams/--with-community-skills | `install.sh` |
| Installation distante | One-liner depuis GitHub (copie uniquement) | `install-remote.sh` |
| Skills CLI (12) | gh, vercel, neonctl, docker, figma, shadcn, pgcli, pandoc, etc. | `skills/*/SKILL.md` |
| Schemas JSON (10) | todo, spec, project, dashboard, recettage, cli-registry, etc. | `schemas/*.schema.json` |
| Site documentation | GitHub Pages avec index.html + data/commands.json (66 commandes) | `site/index.html`, `site/data/commands.json` |
| Protocoles partages (8) | base-rules, context-protocol, update-protocol, auditor-base, etc. | `agents/_shared/*.md` |
| Subagents persistants (8) | Memoire inter-sessions via `memory: local` | `.claude/agents/*.md` |
| Registre d'outils CLI | 33 outils references avec fallback MCP | `tools/cli-registry.json` |
| Diagnostic outils | Script de verification complet | `tools/check-tools.sh` |
| CI/CD | GitHub Pages auto-deploy (push + cron hebdomadaire) | `.github/workflows/deploy.yml` |
| Generateur de docs | cheatheet — Node.js, zero dependance | `cheatheet/generate-unified-docs.js` |
| Path-specific rules (6) | Regles chargees a la demande selon le chemin | `.claude/rules/*.md` |

### 2.2 Partiellement implemente

| Fonctionnalite | Etat | Source |
|----------------|------|--------|
| Agent Teams | Experimental, multi-instance Claude Code | `.claude/settings.local.json`, `agents/_shared/agent-teams.md` |
| App macOS SwiftUI | 34 fichiers Swift, production-ready, layout 3 colonnes | `clients/app-apple/` |
| Schemas cross-platform | JS <-> Swift prevu mais bridge non finalise | `schemas/` |

### 2.3 Prevu (roadmap)

| Fonctionnalite | Notes | Source |
|----------------|-------|--------|
| packages/core | Bibliotheque TypeScript partagee (parser, types, GitHub client) | `CLAUDE.md:14` |
| packages/status-board | Dashboard unifie de suivi projet | `CLAUDE.md:15` |
| packages/apple | App macOS SwiftUI (version package) | `CLAUDE.md:16` |
| Optimisation ulk.png | Image 1.8MB a compresser | `CLAUDE.md:168` |

---

## 3. Architecture technique

### 3.1 Stack

| Couche | Technologie | Source |
|--------|-------------|--------|
| Runtime agents | Claude Code CLI (Anthropic) | `CLAUDE.md:3` |
| Langage agents | Markdown avec frontmatter YAML | `agents/*.md` |
| Generateur docs | Node.js (sans dependances) | `cheatheet/generate-unified-docs.js` |
| Site web | HTML/CSS statique, GitHub Pages | `site/index.html` |
| App native | Swift / SwiftUI (macOS) | `clients/app-apple/` |
| Schemas | JSON Schema | `schemas/*.schema.json` |
| CI/CD | GitHub Actions | `.github/workflows/deploy.yml` |
| Gestion de source | Git + GitHub | `.git/`, `gh` CLI |

### 3.2 Schema d'architecture

```
ulk (monorepo)
|
|-- agents/                    # 62 agents AI (.md avec frontmatter)
|   |-- _shared/               # 8 protocoles partages
|   |-- 15-frontend/           # Agents frontend
|   |-- 10-analyze/            # Analyseurs de stack
|   |-- 11-deploy/             # Agents de deploiement
|   |-- 12-test/               # Agents de test
|   +-- agents-vps/            # Agents VPS
|
|-- commands/                  # Miroir des agents (installable)
|   +-- agents/                # Symlinkes via install.sh
|
|-- skills/                    # 12 skills CLI custom
|   +-- */SKILL.md             # Documentation structuree par skill
|
|-- schemas/                   # 10 JSON schemas
|
|-- .claude/
|   |-- agents/                # 8 subagents avec memoire persistante
|   +-- rules/                 # 6 regles path-specific
|
|-- site/                      # GitHub Pages
|   |-- index.html
|   +-- data/commands.json     # 66 commandes
|
|-- clients/app-apple/         # App macOS SwiftUI (34 fichiers Swift)
|
|-- tools/                     # Registres et diagnostics
|   |-- cli-registry.json      # 33 outils CLI
|   |-- skills-registry.json
|   +-- check-tools.sh
|
|-- cheatheet/                 # Generateur de documentation
|   +-- generate-unified-docs.js
|
|-- install.sh                 # Installation locale
|-- install-remote.sh          # Installation distante
+-- uninstall.sh               # Desinstallation
```

### 3.3 Modele de donnees

Les agents sont definis par des fichiers Markdown avec frontmatter YAML standardise :

| Champ frontmatter | Description | Obligatoire |
|-------------------|-------------|-------------|
| `name` | Nom de l'agent | Oui |
| `id` | Numero unique (NN) | Oui |
| `model` | `sonnet` ou `opus` | Oui |
| `skill` | Identifiant d'invocation (`ulk:agents:nom`) | Oui |
| `category` | Classification fonctionnelle | Non |
| `tags` | Mots-cles | Non |

- **Source** : conventions dans `agents/CLAUDE.md`, `.claude/rules/agents-authoring.md`

Les subagents ajoutent le champ `memory: local` pour la persistance inter-sessions :

- **Stockage** : `~/.claude/agent-memory-local/<agent-name>/`
- **Source** : `.claude/agents/*.md`, `CLAUDE.md:113-128`

---

## 4. Contraintes techniques

| Contrainte | Description | Source |
|------------|-------------|--------|
| Zero dependance npm | Pas de `package.json`, pas de `node_modules` | `CLAUDE.md:167` |
| CLI > MCP | Privilegier les outils CLI aux MCP pour reduire la consommation de contexte | `CLAUDE.md:47-60` |
| Noms de fichiers | Les dossiers avec espaces necessitent l'echappement en CLI | `CLAUDE.md:168` |
| Modeles agents | `sonnet` pour specialistes, `opus` pour orchestrateurs uniquement | Memoire projet, conventions agents |
| Protocole de contexte | Bloc `CONTEXTE PROJET:` transmis entre orchestrateurs et sous-agents (-30% tokens) | `agents/_shared/context-protocol.md` |
| Regle des 50% | Ne jamais depasser 50% du contexte LLM en session | `.claude/rules/session-practices.md:3-7` |
| Fichier .nojekyll | Empeche le traitement Jekyll sur GitHub Pages | `CLAUDE.md:166` |

---

## 5. Contraintes non-fonctionnelles

| Contrainte | Exigence | Source |
|------------|----------|--------|
| Performance contexte | Economie de tokens via context-protocol (-30%) | `agents/_shared/context-protocol.md` |
| Portabilite | Installation locale (symlinks) ou distante (copie) | `install.sh`, `install-remote.sh` |
| Maintenabilite | Agents auto-documentes (Markdown), protocoles partages | `agents/_shared/` |
| Idempotence | `install.sh` re-executable sans effets de bord | `install.sh` |
| Extensibilite | Ajout d'agents par simple creation de fichier .md | `.claude/rules/agents-authoring.md` |
| Hygiene de session | Un task = une session, checkpoint avant `/clear` | `.claude/rules/session-practices.md` |

---

## 6. Environnements

| Environnement | Description | Source |
|---------------|-------------|--------|
| Local (dev) | macOS, Claude Code CLI, agents symlinkes | `install.sh` |
| Distant | Installation par copie depuis GitHub | `install-remote.sh` |
| GitHub Pages | Site de documentation, auto-deploye | `.github/workflows/deploy.yml` |
| VPS (optionnel) | Agents VPS actives via `--with-vps` | `install.sh`, `agents-vps/` |

---

## 7. Dependances externes

| Dependance | Usage | Type | Source |
|------------|-------|------|--------|
| Claude Code CLI | Runtime d'execution des agents | Obligatoire | `CLAUDE.md:3` |
| GitHub (`gh` CLI) | Gestion VCS, issues, PRs | Recommande | `tools/cli-registry.json` |
| Vercel CLI | Deploiement | Optionnel | `skills/ulk-deploy-vercel/` |
| Neon CLI (`neonctl`) | Base de donnees PostgreSQL | Optionnel | `skills/ulk-neon/` |
| Docker CLI | Conteneurisation | Optionnel | `skills/ulk-docker/` |
| Node.js | Generateur de documentation (cheatheet) | Requis pour docs | `cheatheet/generate-unified-docs.js` |
| Xcode / Swift | App macOS native | Optionnel | `clients/app-apple/` |
| Figma MCP | Design tokens (pas de CLI viable) | Optionnel | `skills/ulk-figma/` |
| Notion MCP | API structuree (pas de CLI viable) | Optionnel | agents Bifrost (21) |
| Linear MCP | GraphQL (pas de CLI viable) | Optionnel | `CLAUDE.md:65` |

---

## 8. Risques identifies

| Risque | Impact | Probabilite | Mitigation | Source |
|--------|--------|-------------|------------|--------|
| Depassement de contexte LLM | Degradation qualite des reponses | Moyenne | Regle des 50%, agent Gandalf (34), context-protocol | `.claude/rules/session-practices.md` |
| Fragmentation des agents | Difficulte de maintenance avec 62+ agents | Moyenne | Protocoles partages, conventions strictes, agent Friday (09) | `agents/_shared/`, `.claude/rules/agents-authoring.md` |
| Dependance Claude Code | Verrouillage sur un seul fournisseur | Haute | Agents en Markdown standard, portabilite theorique | `agents/*.md` |
| Derives de synchronisation commands/agents | Desynchronisation entre source et miroir installe | Faible | `install.sh` re-executable, uninstall propre | `install.sh`, `uninstall.sh` |
| Image non optimisee | 1.8MB pour ulk.png, impact performances Pages | Faible | A traiter en roadmap | `CLAUDE.md:168` |
| Espaces dans noms de dossiers | Erreurs CLI potentielles | Faible | Documentation, echappement systematique | `CLAUDE.md:168` |
| Agent Teams experimental | Instabilite potentielle en multi-instance | Moyenne | Flag optionnel, non actif par defaut | `.claude/settings.local.json` |
| Packages roadmap non demarre | packages/core et status-board non implementes | Basse | Roadmap documentee, pas de bloqueur fonctionnel | `CLAUDE.md:14-15` |
