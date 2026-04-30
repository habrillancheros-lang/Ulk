---
title: Managed Agents — Guide de démarrage
type: guide
tags: [managed-agents, guide, cloud]
created: 2026-04-30
updated: 2026-04-30
status: active
---

# Managed Agents — Guide de démarrage

> Cloud sessions ulk sans machine locale. Déclenchables par webhook, cron, ou CLI.

---

## Prérequis

| Prérequis | Version / Commande |
|-----------|-------------------|
| `ANTHROPIC_API_KEY` | Clé API Anthropic (first-party uniquement — pas Bedrock/Vertex) |
| `ant` CLI | `./install.sh --with-managed-agents` (provisionné automatiquement) |
| Node.js | 18+ (orchestrateurs TypeScript) |
| `jq` | Lecture de `.ulk/managed-agents/ids.json` |

> [!NOTE]
> Le beta header `managed-agents-2026-04-01` est auto-injecté par le SDK — aucune configuration manuelle.

---

## Installation

```bash
# 1. Activer le support Managed Agents
./install.sh --with-managed-agents

# 2. Générer les YAML depuis les frontmatter agents
node framework/cheatheet/generate-managed-agents.cjs

# 3. Déployer les agents via ant CLI (provisionne les IDs)
#    → .ulk/managed-agents/ids.json (gitignored)

# 4. Vérifier les IDs provisionnés
cat .ulk/managed-agents/ids.json

# Audit sans écrire dans ~/.claude (dry-run)
ulk install --audit-only --with-managed-agents
# → .ulk-reports/ma-audit-<ts>.json
```

---

## Agents disponibles

5 agents portés en priorité. Tous tournent sur `claude-sonnet-4-6` en cloud (le bloc `managed-agents:` override toujours le modèle local).

| Agent | Numéro | Environnement | Trigger recommandé | Custom tools |
|-------|--------|---------------|--------------------|--------------|
| `sargeras` | 45 | `ulk-audit` | cron weekly lundi | — |
| `ed209` | 52 | `ulk-audit` | cron mensuel / manuel | — |
| `lovecraft` | 47 | `ulk-dev` | cron daily 8h | `memory_sync_write` |
| `2b3` | 08 | `ulk-dev` | cron daily 18h | `git_commit`, `git_push` |
| `ci-guard` | 54 | `ulk-ci` | `check_suite.completed` (failure) | `gh_pr_create` |

**Environnements :**

| Environnement | File access | Bash | Réseau |
|---------------|-------------|------|--------|
| `ulk-audit` | `/mnt/repo/**` read-only | grep, find, cat, git log/diff | web_fetch + web_search |
| `ulk-dev` | `/mnt/repo/**` + `/mnt/session/outputs/**` read-write | + git add/commit, npm, npx tsc | désactivé |
| `ulk-ci` | `/mnt/repo/**` read-only | grep, find, cat, git log | désactivé |

---

## Premier run

```bash
# Audit 10 axes du repo courant
ulk ma sargeras "Audit le repo ulk — 10 axes, rapport dans docs/audits/"

# Audit sécurité OWASP
ulk ma ed209 "Audit sécurité framework/agents/ — OWASP top 10"

# Checkpoint quotidien avec commit
ulk ma 2b3 "Checkpoint session — commite les changements en cours"
```

La commande `ulk ma` :
1. Charge l'`agent_id` depuis `.ulk/managed-agents/ids.json`
2. Envoie un `POST /v1/agents/{id}/sessions` vers l'API Anthropic
3. Stream les événements SSE vers stdout
4. Termine proprement sur `agent.stop`

Pour les agents avec custom tools (`2b3`, `lovecraft`, `ci-guard`), utiliser les orchestrateurs TypeScript dédiés :

```bash
ANTHROPIC_API_KEY=sk-... node -r ts-node/register framework/managed-agents/orchestrators/2b3.ts
ANTHROPIC_API_KEY=sk-... node -r ts-node/register framework/managed-agents/orchestrators/ed209.ts
```

---

## Triggers

Deux handlers prêts à déployer dans `framework/managed-agents/triggers/` :

### `cron-daily.ts` — Vercel Cron / AWS Lambda

Déclenche automatiquement les agents sur un schedule. À déployer comme fonction serverless :

```bash
# Vercel : ajouter dans vercel.json → crons[]
# Lambda : configurer EventBridge Rule (rate: daily)
# GET /api/routines/cron-daily → déclenche lovecraft (8h) + 2b3 (18h)
```

**Variables d'environnement requises :**

| Variable | Usage |
|----------|-------|
| `ANTHROPIC_API_KEY` | Clé API Anthropic |
| `ULK_IDS_JSON` | Contenu de `.ulk/managed-agents/ids.json` (JSON ou base64) |

### `webhook-github.ts` — check_suite.completed

Se déclenche sur les runs CI échoués. À exposer via Vercel Function ou Lambda :

```bash
# Dans GitHub Settings → Webhooks :
# Payload URL : https://your-app.vercel.app/api/webhooks/github
# Content type : application/json
# Secret : valeur de GITHUB_WEBHOOK_SECRET
# Events : Check suites
```

**Variables d'environnement requises :**

| Variable | Usage |
|----------|-------|
| `ANTHROPIC_API_KEY` | Clé API Anthropic |
| `GITHUB_WEBHOOK_SECRET` | Secret HMAC pour valider la signature |
| `GH_TOKEN` | Token GitHub (host-side uniquement, jamais dans le sandbox) |
| `ULK_IDS_JSON` | IDs agents |

> [!WARNING]
> `GH_TOKEN` et tous les secrets CLI (`vercel`, `neonctl`, `apfel`) ne transitent **jamais** dans le sandbox — toujours via custom tool host-side (Pattern 9).

---

## Modèle de coût

Tous les agents Managed Agents ulk tournent sur **Sonnet 4.6** (le modèle le plus rapide et économique d'Anthropic). Opus est réservé aux sessions Claude Code locales interactives.

| Agent | Fréquence | Coût estimé / run | Coût mensuel estimé |
|-------|-----------|-------------------|---------------------|
| `sargeras` | weekly | ~$0.30–0.50 | ~$1.20–2.00 |
| `ed209` | monthly | ~$0.20–0.40 | ~$0.20–0.40 |
| `lovecraft` | daily | ~$0.05–0.10 | ~$1.50–3.00 |
| `2b3` | daily | ~$0.05–0.10 | ~$1.50–3.00 |
| `ci-guard` | per failure | ~$0.10–0.20 | variable |

> Valeurs indicatives — à affiner via SPIKE-MA-004 (`docs/research/spike-managed-agents-models.md`). Le coût réel dépend de la taille du repo et de la profondeur d'analyse.

**`task_budget`** : `sargeras` utilise `task_budget: 200000` (limite beta). Sans ce champ, aucune limite de tokens côté API.

---

## Architecture (résumé)

Deux plans distincts :

```
Control Plane (setup, une fois)         Data Plane (runtime, à chaque session)
────────────────────────────            ──────────────────────────────────────
Agent source .md (frontmatter)          Trigger (ulk ma / cron / webhook)
→ generate-managed-agents.cjs           → Orchestrateur (ulk ma / .ts)
→ .agent.yaml                           → POST /v1/agents/{id}/sessions
→ ant CLI → Anthropic API               → SSE stream → stdout / rapport
→ .ulk/managed-agents/ids.json
```

Diagramme complet : `framework/managed-agents/_shared/architecture.md`

---

## FAQ

**Q : Les agents Managed Agents remplacent-ils Claude Code ?**
Non. La majorité des agents ulk restent en Claude Code. Managed Agents cible uniquement les agents autonomes (sans humain dans la boucle), déclenchables par API, qui s'exécutent sans machine locale.

**Q : Puis-je porter n'importe quel agent en Managed Agents ?**
Non. Les agents avec `AskUserQuestionTool`, ou qui lisent `~/.claude/` sans externalisation, ne sont pas portables sans refactoring. Voir la checklist dans `framework/agents/_shared/managed-agents-protocol.md`.

**Q : Comment reconnecter si la session est interrompue ?**
L'orchestrateur-template implémente Pattern 1 (reconnect avec dedup via `last_event_id`, max 3 tentatives, backoff exponentiel). Les sessions `ulk ma` simples ne reconnectent pas automatiquement — relancer la commande.

**Q : Où sont écrits les rapports de sortie ?**
Dans `/mnt/session/outputs/<agent>-<ts>.md` côté cloud. Les orchestrateurs dédiés (`ed209.ts`, `sargeras.ts`) récupèrent le contenu et l'écrivent aussi dans `docs/audits/` localement.

**Q : Faut-il recréer les agents après une mise à jour des prompts ?**
Oui — toute modification du frontmatter `managed-agents:` ou du prompt d'un agent nécessite de relancer `node framework/cheatheet/generate-managed-agents.cjs` puis de re-déployer via `ant`.

---

## Références

- Spec détaillée : [[spec-managed-agents|Managed Agents — spec]] (`docs/spec-managed-agents.md`)
- Protocole de portage : `framework/agents/_shared/managed-agents-protocol.md`
- Diagramme architecture : `framework/managed-agents/_shared/architecture.md`
- Orchestrateurs : `framework/managed-agents/orchestrators/`
- Triggers : `framework/managed-agents/triggers/`
- IDs runtime : `.ulk/managed-agents/ids.json` (gitignored)
