---
title: Managed Agents — sessions Claude Code cloud (Anthropic beta)
description: Sessions autonomes Claude Code en cloud sans machine locale, déclenchées par cron ou webhook.
updated: 2026-05-14
phase: orchestrator
agent: bruce (25)
tags: [cloud, anthropic, beta, automation, managed-agents]
status: active
related:
  - "[[CLAUDE.md]]"
  - "[[auto-dream]]"
  - "[[context-mode]]"
---

# Managed Agents — sessions Claude Code cloud

> Sessions autonomes Claude Code exécutées sur l'infrastructure Anthropic (beta), sans machine locale ni Claude Code CLI ouvert. Idéal pour audits planifiés, CI guard, capture mémoire quotidienne.
> Protocole canonique : `framework/agents/_shared/managed-agents-protocol.md`.
> Beta header requis : `anthropic-beta: managed-agents-2026-04-01`.

## TL;DR

- 5 agents ulk portés en cloud : `ed209`, `sargeras`, `2b3`, `ci-guard`, `lovecraft-memory-capture`.
- Invocation : `ulk ma <agent> "<prompt>"` — charge l'ID depuis `.ulk/managed-agents/ids.json`, streame la sortie SSE.
- Triggers : cron (`cron-daily.ts`), webhook GitHub `check_run` (`webhook-github.ts`).

## Pourquoi

Trois cas d'usage où une session locale ne suffit pas :

1. **Audit planifié** — sargeras (45) tourne tous les lundis matin, sans machine allumée.
2. **CI guard** — ci-guard (54) réagit à un `check_suite.completed` (failure) en quelques secondes, sans dépendre du dev.
3. **Capture mémoire quotidienne** — lovecraft (47) consolide `MEMORY.md` → `docs/_memory/` chaque nuit à 8 h.

Une session locale exige un dev devant son IDE. Un Managed Agent tourne sur l'infrastructure Anthropic avec son propre runtime, sandbox et output structuré dans `/mnt/session/outputs/`.

> [!NOTE]
> Beta Anthropic — l'accès est gated, la stabilité de l'API peut bouger. La bêta est testée sur **sonnet** uniquement : tout `model: opus` dans le frontmatter local est overridé par `claude-sonnet-4-6` dans le bloc `managed-agents:`.

## Architecture

```
Trigger (cron / webhook)
       │
       ▼
  Orchestrateur TS (host)
       │  ─── lit .ulk/managed-agents/ids.json
       │  ─── crée session SSE Anthropic
       ▼
  Managed Agent (sandbox Anthropic)
       │  ─── /mnt/repo/  (snapshot du repo)
       │  ─── /mnt/session/outputs/  (rapport sortie)
       │  ─── tools (bash/computer/web_fetch ou custom)
       ▼
  Custom tools host-side
       │  ─── git_commit, git_push, gh_pr_create, memory_sync_write
       │  ─── secrets côté host uniquement (GH_TOKEN, ANTHROPIC_API_KEY)
       ▼
  Output local
       │  ─── docs/audits/<agent>-YYYY-MM-DD.md (audit)
       │  ─── docs/_memory/<category>/ (capture mémoire)
       │  ─── GitHub draft PR (ci-guard)
```

**Composants :**

| Composant | Rôle |
|-----------|------|
| `framework/agents/<category>/<numero>-<name>.md` | Source — frontmatter avec bloc `managed-agents:` |
| `framework/managed-agents/<category>/<name>.agent.yaml` | YAML généré (déployé chez Anthropic) |
| `framework/managed-agents/orchestrators/<name>.ts` | Orchestrateur TypeScript (custom tools, reconnect, output) |
| `framework/managed-agents/_shared/environments/` | Sandboxes prédéfinies (`ulk-audit`, `ulk-dev`, `ulk-ci`) |
| `framework/managed-agents/_shared/orchestrator-template.ts` | Template (reconnect dedup, terminaison, custom tool) |
| `framework/managed-agents/triggers/cron-daily.ts` | Trigger Vercel/Lambda schedule |
| `framework/managed-agents/triggers/webhook-github.ts` | Trigger webhook GitHub `check_run` |
| `framework/tests/managed-agents/<name>.golden.md` | Invariants de portage (spec de non-régression) |
| `.ulk/managed-agents/ids.json` | Mapping `{ agents: { ed209: "agt_xxx", ... } }` (gitignored) |

## Activation

### Prérequis

| Prérequis | Vérification |
|-----------|--------------|
| `ANTHROPIC_API_KEY` | Clé API first-party (pas Bedrock/Vertex) |
| `ant` CLI | Provisionné par `./install.sh --with-managed-agents` |
| Node.js 18+ | `node --version` |
| `jq` | `command -v jq` (lecture `.ulk/managed-agents/ids.json`) |

### Install

```bash
./install.sh --with-managed-agents
```

Cette commande :

1. Installe la CLI `ant` (beta Anthropic)
2. Lance `node framework/cheatheet/generate-managed-agents.cjs` (parse frontmatter → YAMLs)
3. Copie les templates d'environment et d'orchestrateur
4. Crée `.ulk/managed-agents/ids.json` (vide — provisionné lors du premier déploiement)

### Vérifications

```bash
ant --version
ls framework/managed-agents/audit/ed209.agent.yaml
ls framework/managed-agents/orchestrators/sargeras.ts
cat .ulk/managed-agents/ids.json
```

### Audit pré-install

```bash
ulk install --audit-only --with-managed-agents   # → .ulk-reports/ma-audit-<ts>.json
```

## Configuration

### Frontmatter `managed-agents:` (dans l'agent source)

```yaml
managed-agents:
  model: claude-sonnet-4-6          # toujours sonnet en MA
  environment: ulk-audit            # ulk-audit | ulk-dev | ulk-ci
  tools: [bash, computer, web_fetch]
  custom_tools: [git_commit, git_push]  # dev/write uniquement
  trigger: cron-daily-18h           # ou webhook-check_suite.completed
  task_budget: 200000               # tokens max (max 200 000 en beta)
  output_path: /mnt/session/outputs/<agent>-{ts}.md
```

### Environnements

| Environnement | Agents | Filesystem | Bash | Réseau | Custom tools |
|---------------|--------|------------|------|--------|--------------|
| `ulk-audit` | ed209, sargeras | `/mnt/repo/**` read-only | grep, find, cat, git log/diff/show | web_fetch + web_search | aucun |
| `ulk-dev` | 2b3, lovecraft | `/mnt/repo/**` + `/mnt/session/outputs/**` rw | + git add/commit, npm, npx tsc | désactivé | git_push, gh_pr_create, memory_sync_write |
| `ulk-ci` | ci-guard | `/mnt/repo/**` read-only | grep, find, cat, git log/diff | désactivé | gh_pr_create |

### Variables d'environnement runtime

Passées par l'orchestrateur, **jamais** dans le sandbox :

| Variable | Requis | Description |
|----------|--------|-------------|
| `ANTHROPIC_API_KEY` | Toujours | Clé API Anthropic |
| `ULK_IDS_JSON` | Triggers Vercel/Lambda | Contenu de `.ulk/managed-agents/ids.json` (JSON ou base64) |
| `GITHUB_WEBHOOK_SECRET` | webhook-github.ts | Secret HMAC validation signature GitHub |
| `GH_TOKEN` | gh_pr_create | Token GitHub — host uniquement |
| `MEMORY_STORE_ID` | lovecraft-memory-capture | ID du memory store Anthropic |
| `RUN_URL` | ci-guard standalone | URL du run CI échoué |

## Usage

### Invocation CLI (one-shot)

```bash
ulk ma sargeras "Audit le repo ulk — 10 axes, rapport dans docs/audits/"
ulk ma ed209 "Audit sécurité framework/agents/ — OWASP top 10"
ulk ma 2b3 "Checkpoint quotidien — todo, commit, état session"
ulk ma lovecraft "Capture la mémoire de la session — MEMORY.md → docs/_memory/"
```

La CLI :

1. Charge l'ID depuis `.ulk/managed-agents/ids.json`
2. Envoie `POST /v1/agents/{id}/sessions` vers l'API Anthropic
3. Streame les événements SSE vers stdout
4. Termine proprement sur `agent.stop`

### Invocation via orchestrateur TypeScript

```bash
ANTHROPIC_API_KEY=sk-... node -r ts-node/register \
  framework/managed-agents/orchestrators/ed209.ts

ANTHROPIC_API_KEY=sk-... node -r ts-node/register \
  framework/managed-agents/orchestrators/2b3.ts
```

Utiliser un orchestrateur dédié si : custom tools requis, lecture de fichier local avant kickoff, output post-execution, webhook avec validation de signature.

### Génération des YAMLs

```bash
node framework/cheatheet/generate-managed-agents.cjs                  # tous les agents
node framework/cheatheet/generate-managed-agents.cjs --agent ed209 --dry-run
```

### Mapping rapide des agents portés

| Agent | Numéro | MA ID | Env | Trigger | Custom tools |
|-------|--------|-------|-----|---------|--------------|
| `2b3` | 08 | `agents.2b3` | ulk-dev | cron daily 18 h | `git_commit`, `git_push` |
| `sargeras` | 45 | `agents.sargeras` | ulk-audit | cron weekly Monday | — |
| `ed209` | 52 | `agents.ed209` | ulk-audit | cron monthly / manuel | — |
| `ci-guard` | 54 | `agents.ci-guard` | ulk-ci | `check_suite.completed` (failure) | `gh_pr_create` |
| `lovecraft` | 47 | `agents.lovecraft` | ulk-dev | cron daily 8 h | `memory_sync_write` |

### Modèle de coût (indicatif)

Tous les agents Managed Agents tournent sur **Sonnet 4.6**. Opus reste réservé aux sessions locales interactives.

| Agent | Fréquence | Coût / run | Coût mensuel |
|-------|-----------|------------|--------------|
| `sargeras` | weekly | ~$0,30–0,50 | ~$1,20–2,00 |
| `ed209` | monthly | ~$0,20–0,40 | ~$0,20–0,40 |
| `lovecraft` | daily | ~$0,05–0,10 | ~$1,50–3,00 |
| `2b3` | daily | ~$0,05–0,10 | ~$1,50–3,00 |
| `ci-guard` | per failure | ~$0,10–0,20 | variable |

> Valeurs à affiner via SPIKE-MA-004 (`docs/research/spike-managed-agents-models.md`). Le coût réel dépend de la taille du repo et de la profondeur d'analyse.

`sargeras` utilise `task_budget: 200000` (limite beta). Sans ce champ, aucune limite de tokens côté API.

## Garde-fous et pièges

> [!CAUTION]
> **Anti-patterns à connaître** (cf. protocole § 4) :
>
> - **`model: opus` dans le YAML généré** — la beta n'est testée que sur sonnet. Vérifier : `grep "model:" framework/managed-agents/audit/ed209.agent.yaml` doit retourner `claude-sonnet-4-6`.
> - **Secrets dans le prompt ou le rapport** — `GH_TOKEN`, `ANTHROPIC_API_KEY` ne doivent jamais apparaître dans `kickoffPrompt` ni dans le rapport. Les custom tools les utilisent côté host.
> - **Interpolation shell dans les custom tools** — toujours `execFileSync("git", ["commit", "-m", message])` avec tableau d'args. Jamais de concaténation de chaînes.
> - **`git push` direct dans le sandbox** — toujours via le custom tool `git_push` (host-side), seul détenteur du token.
> - **Écriture hors paths autorisés** — `/mnt/session/outputs/` et `/mnt/repo/**` (ulk-dev) uniquement. Tout write vers `/mnt/memory/` passe par `memory_sync_write` avec validation anti-traversal.

### Critères pour porter un nouvel agent

Toutes ces conditions doivent être réunies :

- **Stateless** — pas de mémoire locale entre sessions (ou externalisable via custom tool).
- **Déclenchable sans humain** — cron ou webhook.
- **Pas de filesystem local requis** — pas de `~/.claude/`, pas de paths host.
- **Phase longue > 10 min** — sinon une session locale ou un script suffit.
- **Output persistable** — `/mnt/session/outputs/` ou custom tool host-side.

Agents **non portables** sans refactoring : interactifs (`AskUserQuestionTool`), mémoire locale non externalisable, lecture de `~/.claude/`.

### Reconnect & golden tests

- **Reconnect** : l'orchestrateur-template implémente le Pattern 1 (reconnect avec dedup via `last_event_id`, max 3 tentatives, backoff exponentiel). Les sessions `ulk ma` simples ne reconnectent pas — relancer la commande.
- **Golden tests** : chaque agent porté a un golden test dans `framework/tests/managed-agents/<name>.golden.md` qui documente les invariants frontmatter, du générateur, de l'orchestrateur `.ts` et les patterns interdits. Non exécutés automatiquement à ce stade, mais relus lors des PRs qui modifient le générateur.

## Référence

- Protocole : `framework/agents/_shared/managed-agents-protocol.md`
- Générateur : `framework/cheatheet/generate-managed-agents.cjs`
- Template orchestrateur : `framework/managed-agents/_shared/orchestrator-template.ts`
- Environnements : `framework/managed-agents/_shared/environments/`
- Triggers : `framework/managed-agents/triggers/cron-daily.ts` · `webhook-github.ts`
- Golden tests : `framework/tests/managed-agents/<name>.golden.md`
- IDs runtime : `.ulk/managed-agents/ids.json` (gitignored)
- Beta header : `anthropic-beta: managed-agents-2026-04-01`
