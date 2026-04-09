---
paths:
  - "agents/**/*.md"
  - "commands/**/*.md"
  - ".claude/agents/*.md"
---

# Agent Authoring Rules

## Frontmatter obligatoire

```yaml
---
name: agent-name                    # Identifiant court (pas d'espaces)
type: custom-command                # Toujours custom-command pour les agents/
description: |                      # Description complète — utilisée par Claude Code
  Ce que fait l'agent, quand l'invoquer,
  mots-clés de détection.
tools: Read, Glob, Grep, Bash, Write, Task, AskUserQuestionTool
model: opus                         # opus = orchestrateurs/analyse complexe, sonnet = tâches focalisées
phase: review                       # define | plan | build | verify | review | ship | orchestrator
invocation: /ulk:name or "name" or "trigger phrase"
---
```

**Champs optionnels :**
- `memory: local` — uniquement pour les subagents `.claude/agents/` (persistent memory)
- `isolation: worktree` — si l'agent doit travailler en worktree isolé

## Phase (champ obligatoire)

Indique dans quelle phase du cycle de développement l'agent opère. Référence : `agents/_shared/phase-grid.md`.

| Phase | Usage |
|-------|-------|
| `define` | Ideation, spec, cadrage (tony, rodin, shuri mode=spec) |
| `plan` | Décomposition, roadmap (shuri mode=todo, ranma, decomposer) |
| `build` | Implémentation, génération (task-runner, brique, happy, steve, fluke) |
| `verify` | Tests, validation visuelle (test-unit, test-e2e, visual-auditor) |
| `review` | Audits, qualité, diagnostic (sargeras, vision, godspeed, a11y/perf/seo) |
| `ship` | Déploiement, communication, checkpoint (2b3, deploy-*, brigitte) |
| `orchestrator` | Multi-phase (bruce, blackemperor, lovecraft, frontend-orchestrateur) |

**Multi-phase** : `phase: define, plan` (max 3, première = primaire). Au-delà → `orchestrator`.

## Conventions

- **Numérotation** : séquence `agents/NN-nom.md`. Prochain disponible : **51**.
  Trous individuels (historiques, ne pas réutiliser) : 02-03, 13-14, 19-20, 22-23, 28-30, 33, 37.
  > Note : 12 n'est PAS un trou — `agents/12-test/` existe (agents de test).
- **Sous-dossiers collections** (préfixes de groupe, namespace distinct des fichiers racine) :
  `agents/10-analyze/` (analyseurs stack), `agents/11-deploy/` (déploiement),
  `agents/12-test/` (tests), `agents/15-frontend/` (frontend)
  > ⚠️ Collision documentée : `11-robocop.md` (fichier individuel) coexiste avec `11-deploy/` (dossier collection).
  > Les dossiers collections utilisent leur propre namespace — robocop reste à 11, deploy reste en 11-deploy/.
- **Phases** : annoncer clairement ("Phase 1 : Exploration", "Phase 2 : Questions", etc.)
- **Ne jamais générer** de contenu sans collecte d'information suffisante
- **Pattern detection** (Swift, Nuxt, Next.js, SPIP…) doit driver le comportement
- **AskUserQuestionTool** pour la collecte interactive

## Modèle à choisir

| `model: opus` | `model: sonnet` |
|---------------|----------------|
| Orchestrateurs (bruce, blackemperor) | Tâches focalisées (2b3, godspeed) |
| Analyse complexe multi-fichiers | Checkpoint, diagnostic rapide |
| Génération de specs/plans | Lint, type-check, commit |

## Agents avec mémoire persistante (`.claude/agents/`)

8 agents utilisent `memory: local` — état inter-sessions dans `~/.claude/agent-memory-local/<agent>/` :

| Agent | Clé mémoire | Persiste |
|-------|-------------|---------|
| **bruce** | `bruce_project_state` | État projet, stack, dernière/prochaine tâche, préférences |
| **godspeed** | `godspeed_cache` | Cache diagnostic (expire au prochain commit) |
| **gandalf** | `gandalf_last_check` | Contexte %, alertes, zone, recommandations |
| **task-runner** | `taskrunner_metrics` | Vélocité, ajustements catégorie, blocages récurrents |
| **2b3** | `checkpoint_patterns` | Issues récurrentes, taux succès simplification |
| **steve** | `steve_project_state` | Décisions API, plateformes cibles, signing, phases |
| **fluke** | `fluke_project_state` | Stack web, source API, flutter vs kotlin, form factors Android, phases |
| **tony** | `tony_user_preferences` + `tony_project_history` | Stacks préférées, tech évitées, niveau d'expérience, historique projets conseillés |

## Protocoles partagés (`agents/_shared/`)

- `base-rules.md` — conventions de base, formats, scoring
- `update-protocol.md` — mises à jour incrémentales (jamais de réécriture complète)
- `context-protocol.md` — passage de contexte inter-agents (économise 3-10K tokens)
- `agent-teams.md` — coordination parallèle
- `cli-tools-protocol.md` — priorité CLI > MCP

## Format todo.md (Monoboard Kanban)

```markdown
---
kanban-plugin: board
project: Nom du Projet
---

## Backlog
- [ ] #PREFIX-NNN [P1] Description #tag #effort-S

## Todo
## In Progress
## Blocked
## Done

%% kanban:settings
{"kanban-plugin": "board", "monoboard-background-gradient": "retroFuture"}
%%
```

Priorités : P0 (critique), P1 (élevée), P2 (moyenne), P3 (faible).
Efforts : XS (<30min), S (1-2h), M (2-4h), L (4-8h), XL (1-2j), XXL (3-5j).
