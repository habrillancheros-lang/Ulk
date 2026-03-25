---
title: Architecture — ulk
type: adr
category: rewrite
date: 2026-03-25
updated: 2026-03-25
status: active
author: strange
tags: [reverse-doc, architecture]
---

# Architecture ulk

> Document reconstitue par reverse documentation (code-first).
> Genere par l'agent Strange (16) le 2026-03-25.

---

## 1. Vue d'ensemble

ulk est un monorepo leger pour le developpement assiste par IA, organise autour de Claude Code. Il fournit 62+ agents specialises, des skills CLI, des schemas JSON et une app native macOS (en developpement).

### Diagramme d'architecture global

```
                          ┌─────────────────────────────────┐
                          │         install.sh               │
                          │  (point d'entree installation)   │
                          └────────┬──────────┬──────────┬───┘
                                   │          │          │
                          symlink  │   copy   │  symlink │
                                   ▼          ▼          ▼
                  ┌────────────────────┐ ┌─────────┐ ┌──────────────────┐
                  │ ~/.claude/commands/ │ │~/.claude│ │ ~/.claude/skills/│
                  │   ulk/             │ │/agents/ │ │   ulk-*/         │
                  │   (62+ commands)   │ │(8 sub-  │ │   (12 skills)    │
                  │                    │ │ agents) │ │                  │
                  └────────┬───────────┘ └────┬────┘ └────────┬─────────┘
                           │                  │               │
                           └──────────┬───────┘               │
                                      ▼                       │
                          ┌───────────────────────┐           │
                          │     Claude Code        │◄──────────┘
                          │  (runtime d'execution) │
                          └───────────┬────────────┘
                                      │
                     ┌────────────────┼─────────────────┐
                     ▼                ▼                  ▼
              ┌────────────┐  ┌─────────────┐   ┌──────────────┐
              │   Agents   │  │   Skills    │   │    MCP       │
              │ (Markdown) │  │(CLI wrappers│   │  (externes)  │
              │            │  │ 0 tokens)   │   │ Figma,Notion │
              └────────────┘  └─────────────┘   │ Linear       │
                                                └──────────────┘
```

### Diagramme d'orchestration

```
┌─────────────────────────────────────────────────────────────────┐
│                        BRUCE (25)                               │
│                   Orchestrateur principal                        │
│                                                                 │
│  "go" ─── detecte l'action la plus logique                     │
│  "status" ── relance godspeed                                  │
│  "next" ─── prochaine tache                                    │
│  "fix" ──── dispatche robocop                                  │
│  "ship" ─── dispatche blackemperor mode=ship                   │
└───────┬──────────┬──────────┬──────────┬───────────┬───────────┘
        │          │          │          │           │
        ▼          ▼          ▼          ▼           ▼
   ┌─────────┐┌────────┐┌─────────┐┌──────────┐┌─────────┐
   │Godspeed ││ Shuri  ││  Task   ││Blackemp. ││ Robocop │
   │  (00)   ││ (01)   ││ Runner  ││  (18)    ││  (11)   │
   │diagnostic││doc pipe││  (04)   ││4 modes   ││error fix│
   └─────────┘└────────┘└─────────┘└─────┬────┘└─────────┘
                                          │
                          ┌───────────────┼───────────────┐
                          ▼               ▼               ▼
                    ┌──────────┐   ┌──────────┐   ┌──────────┐
                    │  Vision  │   │   Perf   │   │  A11y    │
                    │  (05)    │   │  Auditor │   │ Auditor  │
                    │code audit│   │   (07)   │   │  (06)    │
                    └──────────┘   └──────────┘   └──────────┘
```

---

## 2. Arborescence du monorepo

```
ulk/
├── agents/                    # Source des agents (62+ fichiers .md)
│   ├── NN-nom.md              # Agents principaux (00-43)
│   ├── 10-analyze/            # Analyseurs de stack (astro, next, nuxt, spip, swiftui)
│   ├── 11-deploy/             # Deploiement (aws, cloudflare, docker, netlify, vercel)
│   ├── 12-test/               # Tests (e2e, unit)
│   ├── 15-frontend/           # Suite frontend (8 agents + checklists + design-system)
│   ├── agents-vps/            # Suite VPS (17 agents)
│   └── _shared/               # Protocoles partages (8 fichiers)
├── commands/                  # Version installable (symlinks vers agents/)
│   ├── agents/                # Commandes agents
│   ├── analyze/               # Commandes analyze
│   ├── deploy/                # Commandes deploy
│   ├── frontend/              # Commandes frontend
│   ├── test/                  # Commandes test
│   └── vps/                   # Commandes VPS
├── skills/                    # Skills CLI (12 fichiers SKILL.md)
├── schemas/                   # JSON Schemas (11 fichiers)
├── clients/
│   └── app-apple/             # App macOS SwiftUI (34 fichiers Swift)
├── site/                      # Site GitHub Pages (statique)
├── tools/                     # Outils (cli-registry.json, skills-registry.json, check-tools.sh)
├── docs/                      # Documentation generee
│   ├── rewrite/               # Documents de reverse documentation
│   ├── boris-bible/           # Boris Bible (guide Claude Code avance)
│   └── *.md                   # Divers documents generes
├── .claude/
│   ├── agents/                # Subagents avec memoire persistante (8 fichiers)
│   └── rules/                 # Regles path-specific (6 fichiers)
├── .github/workflows/         # CI/CD (deploy.yml)
├── install.sh                 # Installeur principal
├── uninstall.sh               # Desinstalleur
├── CLAUDE.md                  # Instructions projet pour Claude Code
└── README.md                  # Documentation publique
```

---

## 3. Decisions architecturales (ADR)

### ADR-001 : Zero dependances npm

- **Statut** : Adopte
- **Contexte** : Le projet est un toolkit d'agents pour Claude Code, pas une application Node.js. Les agents sont des fichiers Markdown.
- **Decision** : Aucune dependance npm. Pas de `package.json`. Les scripts utilitaires (generation de docs) sont en Node.js vanilla.
- **Consequence** : Distribution simplifiee, pas de `node_modules`, installation par curl ou clone+symlink. La surface d'attaque est reduite a zero cote supply-chain npm.

### ADR-002 : Agents comme fichiers Markdown

- **Statut** : Adopte
- **Contexte** : Les agents doivent etre portables, lisibles, editables sans IDE, et versionnes avec git.
- **Decision** : Chaque agent est un fichier `.md` avec frontmatter YAML (name, type, model, tools, invocation) suivi d'instructions en Markdown.
- **Consequence** : Portabilite maximale, pas de runtime, diff lisible, contribution facilitee. Le frontmatter sert de metadata machine-readable.

### ADR-003 : Symlinks pour dev local

- **Statut** : Adopte
- **Contexte** : Pendant le developpement, les modifications dans `agents/` doivent etre immediatement disponibles dans Claude Code sans re-installation.
- **Decision** : `install.sh` cree des symlinks de `agents/` vers `~/.claude/commands/ulk/` et de `skills/` vers `~/.claude/skills/ulk-*/`.
- **Consequence** : Synchronisation automatique. Toute modification dans le repo est instantanement effective. Risque : si le repo est deplace ou supprime, les symlinks cassent.

### ADR-004 : Separation agents/ vs commands/

- **Statut** : Adopte
- **Contexte** : Les agents sources contiennent parfois des fichiers supplementaires (README, shared, checklists) qui ne doivent pas etre installes comme commandes.
- **Decision** : `agents/` est la source de verite. `commands/` est la version installable (structure aplatie pour Claude Code). L'installeur symlink depuis `commands/`.
- **Consequence** : Separation claire entre source et distribution. Les sous-dossiers de `agents/` (ex: `15-frontend/checklists/`) ne polluent pas les commandes installees.

### ADR-005 : Subagents avec memoire persistante

- **Statut** : Adopte
- **Contexte** : Certains agents beneficient de persistence inter-sessions (etat du projet, metriques, alertes).
- **Decision** : 8 agents definis dans `.claude/agents/` avec `memory: local`. Memoire stockee dans `~/.claude/agent-memory-local/<nom>/`.
- **Agents concernes** : bruce, godspeed, gandalf, task-runner, 2b3, steve, strange, tools-checker.
- **Consequence** : Ces agents conservent leur etat entre sessions. L'installeur copie (pas symlink) ces fichiers dans `~/.claude/agents/`.

### ADR-006 : CLI > MCP (economie de tokens)

- **Statut** : Adopte
- **Contexte** : Les appels MCP consomment des tokens de contexte (requete + reponse dans la fenetre). Les CLI s'executent hors contexte.
- **Decision** : Quand un CLI equivalent existe (gh, vercel, neonctl), l'utiliser au lieu du MCP. Les skills CLI documentent l'usage des outils.
- **Consequence** : Economie significative de tokens. Registre dans `tools/cli-registry.json`. MCP reserves aux outils sans CLI viable (Figma, Notion, Linear).

### ADR-007 : Orchestration hybride (sequentiel + parallele)

- **Statut** : Adopte
- **Contexte** : Certaines taches d'audit sont independantes (code, perf, a11y) mais d'autres ont des dependances (diagnostic avant audit).
- **Decision** : Les orchestrateurs (bruce, blackemperor) executent sequentiellement les taches dependantes et en parallele les taches independantes. Avec Agent Teams, le parallelisme est reel (multi-instance).
- **Consequence** : Performance optimale. Le Context Protocol transmet le bloc `CONTEXTE PROJET:` pour eviter les re-scans.

### ADR-008 : Schemas JSON pour echange cross-platform

- **Statut** : Adopte
- **Contexte** : L'app macOS SwiftUI (`clients/app-apple/`) doit consommer les memes donnees que les agents JavaScript/Markdown.
- **Decision** : 11 JSON Schemas dans `schemas/` definissent les structures de donnees partagees (project, todo, spec, dashboard, cli-registry, skills-registry, etc.).
- **Consequence** : Validation automatique cote JS et Swift. Contrat d'interface explicite entre les deux ecosystemes.

### ADR-009 : Site statique GitHub Pages

- **Statut** : Adopte
- **Contexte** : La documentation publique doit etre accessible sans infrastructure.
- **Decision** : Site statique dans `site/` deploye via GitHub Pages. Workflow GitHub Actions sur push a `main` + cron hebdomadaire (dimanche minuit UTC). Fichier `.nojekyll` pour desactiver le traitement Jekyll.
- **Consequence** : Zero cout d'hebergement, deploiement automatique, pas de backend. URL : `https://izo.github.io/ulk/`.

### ADR-010 : Numerotation des agents

- **Statut** : Adopte
- **Contexte** : Les agents doivent etre identifies de maniere unique et ordonnee.
- **Decision** : Format `NN-nom.md` avec NN a deux chiffres. Les gaps dans la numerotation indiquent des agents supprimes ou fusionnes (ex: pas de 02, 03, 13, 14, etc.).
- **Consequence** : Historique implicite. Les numeros ne sont jamais reutilises. Les sous-familles (10-analyze, 11-deploy, 12-test, 15-frontend) utilisent le numero comme prefixe de repertoire.

---

## 4. Composants et responsabilites

### 4.1 Coeur (agents/)

| Composant | Fichiers | Responsabilite |
|-----------|----------|----------------|
| Orchestrateurs | bruce, blackemperor, steve | Coordination multi-agents, dispatch, context protocol |
| Pipeline doc | shuri, friday, strange | Generation et maintenance de la documentation |
| Audit | vision, a11y-auditor, perf-auditor, seo-auditor | Evaluation qualite code, accessibilite, performance, SEO |
| Execution | task-runner, robocop | Implementation des taches, correction d'erreurs |
| Session | 2b3, gandalf | Hygiene de session, checkpoint, surveillance contexte |
| Integration | bifrost, brigitte | Ponts vers Notion, Linear |
| Frontend | 15-frontend/* (8 agents) | UI/UX, composants, design system, Pencil, shadcn |
| Infrastructure | agents-vps/* (17 agents) | Gestion serveurs, securite, deploiement, monitoring |
| Analyse | 10-analyze/* (5 agents) | Detection et analyse de stacks specifiques |
| Deploiement | 11-deploy/* (5 agents) | Deploiement multi-providers |
| Utilitaires | picsou, ranma, sensei, obsidian-vault, astride, amiral, claude-md-optimizer, tools-checker, project-decomposer, marketing-maestro | Agents specialistes divers |

### 4.2 Protocoles partages (_shared/)

| Fichier | Role |
|---------|------|
| `base-rules.md` | Regles communes a tous les agents (format, conventions, langue) |
| `auditor-base.md` | Template de rapport d'audit, scoring, protocole de mise a jour |
| `stack-detection.md` | Algorithme de detection de stack et format de sortie |
| `context-protocol.md` | Specification du bloc CONTEXTE PROJET inter-agents |
| `update-protocol.md` | Protocole de mise a jour incrementale des documents |
| `agent-teams.md` | Protocole Agent Teams (multi-instance, communication) |
| `claude-code-mastery.md` | Tips avances Claude Code (Boris Cherny) |
| `cli-tools-protocol.md` | Protocole de priorite CLI > MCP |

### 4.3 Infrastructure (tools/, schemas/, .claude/)

| Composant | Responsabilite |
|-----------|----------------|
| `tools/cli-registry.json` | Registre de 10+ CLI avec commandes de verification, installation, exemples |
| `tools/skills-registry.json` | Registre de 12 skills custom avec chemins et dependances |
| `tools/check-tools.sh` | Script de diagnostic (verification CLI + skills) |
| `schemas/*.schema.json` | 11 schemas JSON pour validation cross-platform |
| `.claude/agents/*.md` | 8 subagents avec memoire persistante |
| `.claude/rules/*.md` | 6 fichiers de regles path-specific (charges a la demande) |

### 4.4 Clients

| Composant | Responsabilite |
|-----------|----------------|
| `clients/app-apple/` | App macOS SwiftUI — 34 fichiers Swift. Models (Agent, ChatMessage, ProjectData, AgentTeam), ViewModels (Sidebar, Chat, Project, Editor), Views, Services, Parsers. Tests unitaires inclus. |

---

## 5. Flux de donnees critiques

### 5.1 Flux d'installation

```
Utilisateur
    │
    ├── curl (installation distante)
    │   └── telecharge install.sh → execute
    │
    └── ./install.sh (installation locale)
            │
            ├── 1. Symlink agents/ → ~/.claude/commands/ulk/
            │      (62+ commandes disponibles dans Claude Code)
            │
            ├── 2. Copy .claude/agents/ → ~/.claude/agents/ulk-*.md
            │      (8 subagents avec memoire persistante)
            │
            ├── 3. Symlink skills/ → ~/.claude/skills/ulk-*/
            │      (12 skills CLI disponibles automatiquement)
            │
            ├── 4. (optionnel) --with-vps : active agents VPS
            │
            ├── 5. (optionnel) --with-teams : active Agent Teams
            │
            └── 6. (optionnel) --check-tools : diagnostic CLI + skills
```

### 5.2 Flux d'orchestration (bruce)

```
Utilisateur: "go"
    │
    ▼
Bruce (25)
    │
    ├── 1. Dispatch Godspeed (00) → diagnostic projet
    │      ← Resultat : stack, etat, fichiers cles
    │
    ├── 2. Construit bloc CONTEXTE PROJET (Context Protocol)
    │
    ├── 3. Decide l'action selon l'etat :
    │      ├── Nouveau projet → Shuri mode=spec → mode=todo
    │      ├── En cours → Task Runner (04)
    │      ├── Erreurs → Robocop (11)
    │      ├── Pre-release → Blackemperor mode=release
    │      └── Ship → Blackemperor mode=ship
    │
    └── 4. Transmet CONTEXTE PROJET au sous-agent
           (economie 3-10K tokens par agent)
```

### 5.3 Flux Context Protocol

```
Orchestrateur
    │
    ├── Godspeed scan (une seule fois)
    │      └── Resultat : {stack, framework, etat, fichiers}
    │
    ├── Construit CONTEXTE PROJET:
    │   │   nom: mon-projet
    │   │   stack: Next.js 14, TypeScript, Tailwind
    │   │   etat: en_cours
    │   │   fichiers_cles: [src/, package.json, ...]
    │   │   dernier_audit: 2026-03-20
    │   └── ...
    │
    └── Transmet a chaque sous-agent
        ├── Agent A ← recoit CONTEXTE (skip scan) → execute
        ├── Agent B ← recoit CONTEXTE (skip scan) → execute
        └── Agent C ← recoit CONTEXTE (skip scan) → execute

    Sans Context Protocol : 4 scans × 10K = 40K tokens
    Avec Context Protocol : 1 scan + 3 × 1K = 13K tokens
    Economie : ~27K tokens (67%)
```

### 5.4 Flux de memoire persistante

```
Session N
    │
    ├── Subagent (ex: bruce)
    │   ├── Lit memoire depuis ~/.claude/agent-memory-local/bruce/
    │   ├── Execute avec contexte accumule
    │   └── Ecrit memoire mise a jour
    │
    ▼
Session N+1
    │
    └── Subagent (ex: bruce)
        ├── Lit memoire de Session N
        ├── Reprend ou il s'etait arrete
        └── Ecrit memoire mise a jour
```

---

## 6. Points de couplage

### 6.1 Couplages forts (dependances directes)

| Source | Cible | Nature |
|--------|-------|--------|
| bruce (25) | godspeed (00) | Toujours invoque en premier pour le diagnostic |
| blackemperor (18) | vision (05), perf-auditor (07), a11y-auditor (06) | Dispatche en mode audit |
| install.sh | agents/, .claude/agents/, skills/ | Lit et installe les fichiers |
| schemas/ | clients/app-apple/ | Contrat de donnees JS <-> Swift |
| _shared/context-protocol.md | Tous les orchestrateurs | Definit le format d'echange |

### 6.2 Couplages faibles (optionnels)

| Source | Cible | Nature |
|--------|-------|--------|
| bifrost (21) | Notion API | Import/export, fonctionne sans |
| brigitte (24) | Linear API | Sync, fonctionne sans |
| skills/ulk-* | CLI externes (gh, vercel, neonctl) | Fonctionnent si CLI installe, sinon fallback MCP |
| agents-vps/* | Serveur VPS | N'operent que si un VPS est configure |

### 6.3 Couplages implicites

| Pattern | Impact |
|---------|--------|
| Numerotation NN-nom.md | Les references entre agents utilisent le nom, pas le numero |
| docs/todo.md format Monoboard | Task Runner (04) et Shuri (01) dependent du format |
| CLAUDE.md | Point de verite pour les conventions projet |
| Frontmatter YAML | Tous les agents dependent du schema de frontmatter |

---

## 7. Scalabilite et evolution

### 7.1 Points de scalabilite

| Dimension | Etat actuel | Limite anticipee |
|-----------|-------------|------------------|
| Nombre d'agents | 62+ | Pas de limite technique (fichiers Markdown) |
| Subagents memoire | 8 | Limite par l'espace disque local |
| Skills | 12 custom + community | Pas de limite |
| Schemas | 11 | Ajouter selon besoins cross-platform |
| Agent Teams | Experimental | Depend de l'evolution de Claude Code |

### 7.2 Axes d'evolution identifies

1. **App macOS (clients/app-apple/)** : 34 fichiers Swift existants, structure MVC complete (Models, ViewModels, Views, Services). En developpement actif, consomme les schemas JSON.

2. **packages/ (planifie)** : Reference dans CLAUDE.md et `.claude/rules/packages.md` mais le repertoire n'existe pas encore. Prevu : `packages/core` (parser, types, GitHub client) et `packages/status-board` (dashboard).

3. **Agent Teams** : Communication directe multi-instance. Permettrait le vrai parallelisme d'audit (code + perf + a11y simultanement). Depend de la stabilisation de la feature dans Claude Code.

4. **Distribution** : Actuellement git clone + install.sh. Evolution possible vers un package npm (malgre ADR-001) ou un homebrew tap pour simplifier l'installation.

5. **TUI (Terminal UI)** : Proposition documentee dans `docs/proposal-ratatui-tui.md` pour une interface Ratatui.

---

_Architecture reconstituee par Strange (16) — Reverse Documentation Agent_
_Source : analyse de l'arborescence, des scripts, des agents et des configurations du projet ulk_
