---
title: "Spécification — Intégration Managed Agents (Anthropic API)"
type: spec
version: "0.1.0"
date: 2026-04-27
updated: 2026-04-27
status: draft
author: shuri
tags:
  - specification
  - managed-agents
  - anthropic-api
  - cloud
  - routines
  - ulk
spec-parent: docs/spec.md
---

# Spécification — Intégration Managed Agents (Anthropic API)

> Document de cadrage : intégrer **Managed Agents** (offre cloud Anthropic, beta `managed-agents-2026-04-01`) dans **ulk** sans réinventer ce que Claude Code fait déjà bien. Objectif : porter les agents qui ont une vraie valeur en mode cloud (routines longues, déclenchement sur événement, audits sans machine locale) — laisser les autres en mode Claude Code.

---

## 1. Contexte et objectifs

### 1.1 Qu'est-ce que Managed Agents ?

Une troisième surface de l'API Anthropic (à côté de `messages.create()` et de la boucle agentique custom) :

- On crée un **Agent** persistant et versionné (`POST /v1/agents`) : `model`, `system`, `tools`, `mcp_servers`, `skills`.
- On lance des **Sessions** (`POST /v1/sessions`) qui référencent l'agent par ID + un **Environment** (template de container).
- Anthropic héberge la boucle agentique et provisionne un container par session pour l'exécution des outils (bash, file ops, code).
- La session expose un flux d'événements SSE ; on envoie des messages utilisateurs et des résultats de tools custom en retour.

**Statut** : public beta, header `managed-agents-2026-04-01` (auto-injecté par les SDK). **Non disponible** sur Amazon Bedrock, Google Vertex AI, Microsoft Foundry — first-party Anthropic uniquement.

### 1.2 Pourquoi pour ulk ?

**ulk** vit aujourd'hui dans Claude Code (CLI local). Limitations connues :

| Limite Claude Code | Conséquence pour ulk |
|---|---|
| Nécessite une machine ouverte | Routines (agent 53) dépendent de cron/launchd local |
| Pas d'API standard pour invoquer un agent | Impossible de déclencher un agent depuis un webhook GitHub/Linear |
| Une seule session = un seul utilisateur | Pas de concurrence pour audits batch |
| État local (`.claude/agent-memory-local/`) | Mémoire non partagée entre machines/équipes |

**Managed Agents apporte** : sessions persistées, déclenchables par API, sandbox cloud isolée, mémoire cross-sessions (`memory_stores`), versioning natif.

### 1.3 Objectif de cette spec

1. Identifier les agents ulk qui gagnent à passer en Managed Agents (vs ceux qui restent purs Claude Code).
2. Définir l'**architecture de portage** : un même cœur de prompt → deux surfaces (Claude Code + Managed Agents) sans duplication.
3. Cadrer le pipeline d'installation (`./install.sh --with-managed-agents`), le mapping outils, la gestion secrets.
4. Produire un plan d'intégration phasé (voir `docs/todo-managed-agents.md`).

### 1.4 Hors scope

- Migration **forcée** de tous les agents ulk vers Managed Agents (la majorité reste mieux en Claude Code).
- Réécriture du système de mémoire local (`agent-memory-local/`) — Managed Agents l'**augmente**, ne le remplace pas.
- Support Bedrock/Vertex (Managed Agents n'y est pas dispo).
- Wrapping de l'API Anthropic dans un SDK ulk maison — on utilise les SDK officiels (`@anthropic-ai/sdk`, `anthropic`).

---

## 2. Problème à résoudre

### 2.1 Cas d'usage cibles

| # | Cas d'usage | Agent ulk concerné | Pourquoi Managed Agents |
|---|---|---|---|
| U1 | Routine quotidienne (8h, 18h) sans machine locale | 2b3 (08), lovecraft (47), godspeed (00) | Cloud, déclenchable par cron Anthropic ou webhook |
| U2 | Audit sécurité/qualité long (>10 min, isolé) | sargeras (45), ed209 (52) | Container dédié, pas de pollution machine locale |
| U3 | PR review automatique sur événement GitHub | blackemperor (18) en mode review | Webhook → API call → session, pas de daemon local |
| U4 | Mémoire partagée multi-machines / multi-développeurs | lovecraft (47) Knowledge Vault | `memory_stores` FUSE-mount cross-sessions |
| U5 | CI/CD auto-fix sur build failure | ci-guard (54), robocop (11) | Trigger `check_suite.completed` → session cloud |
| U6 | Rapports/dashboards générés (artefacts non-locaux) | killbill (56), context-audit | Artefacts dans `/mnt/session/outputs/`, downloadables via Files API |

### 2.2 Cas d'usage **explicitement non cibles** (restent Claude Code)

| Agent | Raison |
|---|---|
| Bruce (25), task-runner (04) | Orchestrent l'IDE local, dépendent de `/clear`, `/rewind`, sub-agents Claude Code |
| Tony (50), Stark (58), Agathe (60), mdr (61) | Conversationnels long-cours, intéractifs, valeur dans la latence faible et le `AskUserQuestion` |
| Shuri (01) mode interactif | Édite `docs/spec.md` ↔ `docs/todo.md` du repo local, plus simple en Claude Code |
| Xavier (57), Gandalf (34) | Vérifient le contexte de session Claude Code lui-même (méta) |

> Règle : **un agent passe en Managed Agents si (a) il s'exécute sans intervention humaine OU (b) il bénéficie d'une isolation cloud, ET (c) son output est consommable hors-IDE (rapport, fichier, commit, message).**

---

## 3. Architecture cible

### 3.1 Principe : un cœur, deux surfaces

Aujourd'hui, un agent ulk = un fichier `framework/agents/<category>/<name>.md` avec frontmatter + prompt. Pour porter un agent en Managed Agents sans duplication :

```
framework/agents/<category>/<name>.md             # source unique
├── frontmatter (name, description, phase, memory…)
├── core prompt (instructions métier, portable)   ← partagé
├── claude-code-specifics (sub-agents, skills…)   ← Claude Code only
└── managed-agents-specifics (vault refs, …)      ← MA only (optionnel)
```

Un **générateur** (`framework/cheatheet/generate-managed-agents.cjs`, à créer) lit ces sources et produit :

```
framework/managed-agents/
├── <name>.agent.yaml          # spec Anthropic (compatible ant CLI)
├── <name>.environment.yaml    # template d'environnement
└── README.md                  # ID stockés après `ant beta:agents create`
```

### 3.2 Mapping conceptuel

| Concept ulk | Concept Managed Agents | Notes |
|---|---|---|
| Agent Markdown (frontmatter + prompt) | `agents.create({name, system, model, tools, …})` | `system` = corps du prompt, frontmatter `name`/`description` mappés directement |
| Bash + CLIs (`gh`, `vercel`, `neonctl`) dans le prompt | `tools: [{type: "agent_toolset_20260401"}]` (bash inclus) + secrets via custom tool (cf. §3.5) | CLIs installables via packages d'env, secrets via host-side custom tool |
| `.claude/skills/figma-*/`, `swift-*/`, `hue/` | `skills: [{type: "custom", skill_id, version}]` après upload via `/v1/skills` | Skills officielles Anthropic (`xlsx`, `docx`, `pptx`, `pdf`) ajoutables aussi |
| MCP Figma/Linear/Notion (`./install.sh --with-figma-mcp`) | `mcp_servers: [{type: "url", name, url}]` + `vault_ids` sur la session | Auth OAuth via vaults Anthropic (auto-refresh) |
| `agent-memory-local/<agent>/` | Pas de mapping direct ; **complémentaire** | Local pour Claude Code, ne migre pas |
| Knowledge Vault (lovecraft, `docs/_memory/`) | `memory_stores` (FUSE mount `/mnt/memory/<store>/`) | Cross-sessions, versioné, auditable |
| Artefacts générés (rapports `.ulk-reports/…`) | `/mnt/session/outputs/` + `files.list({scope_id})` | Téléchargement post-session via Files API |
| GitHub repo cloné dans `/workspace/` | `resources: [{type: "github_repository", url, authorization_token}]` | Multi-repo possible, PAT via Anthropic git proxy (jamais dans la sandbox) |
| `ulk install --with-vps` | Pas applicable | VPS ulk reste Claude Code-only (fork de session local) |

### 3.3 Modèle d'invocation : Agent (once) → Session (every run)

C'est la règle non-négociable de Managed Agents.

```
                                                    ┌─────── webhook GitHub ────────┐
┌─ Setup (CI / install.sh / manuel) ─┐              │                                │
│ ant beta:agents create < x.yaml    │              ▼                                │
│   → AGENT_ID stocké dans           │   ┌─ Runtime (par invocation) ──┐             │
│     .ulk/managed-agents/ids.json   │ ─▶│ sessions.create({           │             │
│                                    │   │   agent: AGENT_ID,          │             │
│ ant beta:environments create < … │   │   environment_id: ENV_ID,   │             │
└────────────────────────────────────┘   │   resources: [...]          │             │
                                         │ })                          │             │
                                         │ → stream events             │             │
                                         └─────────────────────────────┘             │
```

**Setup** = via `ant` CLI (recommandé Anthropic, YAML versionné). **Runtime** = via SDK (`@anthropic-ai/sdk` ou `anthropic` Python).

### 3.4 Distribution

```
ulk/
├── framework/
│   ├── agents/                              # source unique (Markdown, inchangé)
│   ├── managed-agents/                      # NOUVEAU
│   │   ├── _shared/
│   │   │   ├── environments/                # 2-3 environnements types (dev, audit, ci)
│   │   │   └── orchestrator-template.ts     # squelette client SSE (TS) + variant Python
│   │   ├── sargeras.agent.yaml              # généré
│   │   ├── ed209.agent.yaml                 # généré
│   │   ├── lovecraft.agent.yaml             # généré
│   │   └── …
│   └── cheatheet/
│       └── generate-managed-agents.cjs      # NOUVEAU générateur
├── install.sh
│   └── --with-managed-agents                # NOUVEAU flag : installe ant CLI + applique les YAMLs
└── .ulk/                                    # gitignored
    └── managed-agents/
        └── ids.json                         # AGENT_ID + ENV_ID après création
```

### 3.5 Gestion des secrets

Trois cas distincts :

| Type de secret | Mécanisme Managed Agents | Mapping ulk |
|---|---|---|
| **OAuth MCP** (Figma, Linear, Notion, GitHub MCP) | Vaults Anthropic (`vaults.credentials.create`) avec auto-refresh | Migration des credentials MCP locaux vers vault au moment de `ant beta:vaults create` |
| **Token GitHub pour clone repo** | Champ `authorization_token` sur `resources[].github_repository` | Réutilise `GITHUB_TOKEN` (env var côté orchestrateur) |
| **CLIs avec secret** (`gh`, `vercel`, `neonctl`, `apfel`) | **Pas de variables d'environnement dans le container** + vaults limités au MCP | → **custom tool host-side** : l'agent émet `agent.custom_tool_use`, l'orchestrateur (qui détient le secret) exécute la commande et renvoie `user.custom_tool_result`. Pattern documenté `shared/managed-agents-client-patterns.md` §9. |

**Implication** : dans une session Managed Agents, on **ne peut pas faire** `bash: gh pr create` directement (token absent du container). On doit soit (a) passer par le serveur MCP GitHub officiel + vault, soit (b) déclarer un custom tool `gh_pr_create` géré par l'orchestrateur. Le mapping ulk doit le rendre transparent dans le générateur.

### 3.6 Mémoire : 3 niveaux complémentaires

```
┌─ Niveau 1 : agent-memory-local (Claude Code) ────┐
│ ~/.claude/agent-memory-local/<agent>/             │
│ Local, par dev, persisté entre sessions CC         │
└────────────────────────────────────────────────────┘
                    +
┌─ Niveau 2 : Knowledge Vault (lovecraft 47) ──────┐
│ docs/_memory/ + CLAUDE.md vault block              │
│ Versionné dans le repo, partagé via git            │
└────────────────────────────────────────────────────┘
                    +  ← NOUVEAU avec MA
┌─ Niveau 3 : memory_stores (Managed Agents) ──────┐
│ memstore_… dans Anthropic, FUSE mount             │
│ Cross-sessions cloud, versioné côté Anthropic     │
│ Audit + redact natifs                              │
└────────────────────────────────────────────────────┘
```

**Pont 2 ↔ 3** : `lovecraft memory sync` pousse `docs/_memory/` vers un memory store Anthropic et vice-versa. Permet une mémoire commune entre sessions Claude Code locales et sessions Managed Agents cloud.

---

## 4. Périmètre de portage (Phase 1)

Sur les 83 agents, **5 candidats prioritaires** pour la Phase 1 (cf. `docs/todo-managed-agents.md`) :

| # | Agent | Cas d'usage MA | Trigger | Outputs |
|---|---|---|---|---|
| 1 | **ed209 (52)** — security audit | U2, U6 | Manuel + cron mensuel | Rapport `.ulk-reports/ed209-<ts>.md` |
| 2 | **sargeras (45)** — 10-axis audit | U2, U6 | Manuel + cron hebdo | Rapport `.ulk-reports/sargeras-<ts>.md` |
| 3 | **lovecraft (47)** — memory capture | U1, U4 | Cron 8h + post-2b3 | Mise à jour `docs/_memory/` + memory_store |
| 4 | **ci-guard (54)** — CI auto-fix | U5 | Webhook `check_suite.completed` | PR avec correctif |
| 5 | **2b3 (08)** — daily checkpoint | U1 | Cron 18h | Commit + update `docs/todo.md` |

**Critères de sélection** :

- ✅ Boucle fermée (pas besoin de `AskUserQuestion`)
- ✅ Output fichier/commit/PR consommable hors-IDE
- ✅ Tools standards (bash, read, write, edit, web_fetch) — pas de skill UI Figma
- ✅ Durée raisonnable (1-15 min) — sinon `task_budget` à régler

---

## 5. Plan d'intégration (résumé)

Détail complet : `docs/todo-managed-agents.md`.

| Phase | Livrable | Effort estimé |
|---|---|---|
| **0 — Spike** | POC `ed209` en Managed Agents (manuel, sans pipeline) | 1 jour |
| **1 — Tooling** | Générateur YAML + `--with-managed-agents` + ant CLI install | 3-4 jours |
| **2 — Phase 1 agents** | 5 agents portés (ed209, sargeras, lovecraft, ci-guard, 2b3) | 5-7 jours |
| **3 — Routines (53)** | Agent 53 émet sessions Managed Agents au lieu de cron local | 2-3 jours |
| **4 — Memory bridge** | `lovecraft memory sync` ↔ memory_store Anthropic | 2 jours |
| **5 — Skills upload** | Pipeline upload `~/.claude/skills/` → `/v1/skills` (figma, hue, swift…) | 3 jours |
| **6 — Distribution & docs** | Doc utilisateur, exemples, onboarding | 2 jours |
| **TOTAL** | ~20 jours | |

---

## 6. Risques et arbitrages

| Risque | Probabilité | Impact | Mitigation |
|---|---|---|---|
| API Managed Agents en beta — breaking changes | Moyenne | Élevé | Pin du beta header (`managed-agents-2026-04-01`), tests d'intégration en CI |
| Coût tokens cloud > Claude Code local (Opus 4.7 in 1M ctx) | Moyenne | Moyen | Sélection stricte des agents portés, `effort: medium` par défaut, `task_budget` configuré, monitoring via killbill (56) |
| Secrets CLI non-supportés en sandbox | Élevée | Élevé | Pattern custom tool host-side (§3.5), documenté et templaté |
| Divergence prompt Claude Code ↔ Managed Agents | Moyenne | Moyen | Source unique Markdown + générateur, golden tests pour les 5 agents portés |
| Anthropic CLI (`ant`) instable / install macOS-only | Faible | Moyen | Fallback SDK direct (`agents.create()`) si `ant` absent ; doc install pour Linux |
| Vaults MCP : credentials inaccessibles aux CLIs locaux | Élevée | Faible | Vaults sont MCP-only par design, on ne migre pas les CLIs (cf. §3.5) |
| Latence session creation (provision container) | Faible | Faible | OK pour routines (asynchrone), problématique pour interactif → on n'y porte pas les agents interactifs |

---

## 7. Critères de succès (Phase 1)

- [ ] 5 agents portés tournent en Managed Agents avec parité fonctionnelle vs Claude Code (golden tests verts)
- [ ] `./install.sh --with-managed-agents` configure `ant` CLI + crée agents/environments en <5min
- [ ] Une routine `2b3 daily 18h` s'exécute en cloud sans machine locale, produit un commit + push
- [ ] Coût d'une session `ed209` documenté (mesuré via `span.model_request_end` → `model_usage`)
- [ ] Doc utilisateur à jour : `docs/guides/managed-agents.md` + section dans `docs/spec.md`
- [ ] `killbill api-budget` consolide coûts Claude Code + Managed Agents

---

## 8. Décisions ouvertes

À trancher avant Phase 2 :

1. **CLI vs SDK pour le runtime** : générer du TypeScript (`@anthropic-ai/sdk`) ou du Python (`anthropic`) pour les orchestrateurs ? → Proposition : **TypeScript** (cohérent avec `framework/packages/core`).
2. **Modèle par défaut** : `claude-opus-4-7` (qualité) ou `claude-sonnet-4-6` (coût) pour les agents portés ? → Proposition : **Sonnet 4.6 par défaut**, Opus 4.7 opt-in dans le frontmatter (`managed-agents.model:`).
3. **Taille du memory_store partagé lovecraft** : un store global ou un par projet ? → Proposition : **un par workspace ulk** (= un par repo), créé à `./install.sh --with-managed-agents`.
4. **Versioning des agents** : `agents.update()` à chaque pull/install ou versioning manuel ? → Proposition : **update auto** sur `install.sh`, `version` capturée dans `.ulk/managed-agents/ids.json`.
5. **Hébergement de l'orchestrateur SSE** (pour les triggers webhook) : Vercel function, GitHub Actions, ou cloud routine Anthropic native quand dispo ? → Proposition : **GitHub Actions** Phase 2, **routine Anthropic** dès qu'elle remplace cron-based.

---

## 9. Références

- `shared/managed-agents-overview.md` (skill claude-api) — reading guide canonique
- `shared/managed-agents-core.md` — architecture Agent/Session/Environment
- `shared/managed-agents-tools.md` — toolsets, MCP, vaults, skills
- `shared/managed-agents-client-patterns.md` — 9 patterns dont host-side custom tool (§9)
- `shared/managed-agents-memory.md` — memory_stores, FUSE mount, versioning
- `shared/anthropic-cli.md` — CLI `ant` pour le control plane
- `framework/agents/_shared/routines-protocol.md` (ulk) — routines actuelles (à compléter)
- `framework/agents/_shared/memory-protocol.md` (ulk) — protocole mémoire actuel
- `docs/spec.md` (ulk) — spec parente
- `docs/todo-managed-agents.md` — backlog opérationnel
