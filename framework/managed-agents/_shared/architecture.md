---
title: Managed Agents — Architecture
tags: [managed-agents, architecture, diagram]
created: 2026-04-30
---

# Managed Agents ulk — Architecture

Deux plans distincts : le **control plane** (setup, exécuté une fois par l'humain) et le **data plane** (runtime, exécuté à chaque session cloud).

---

## Diagramme

```mermaid
flowchart TD
    subgraph CP["⚙️ Control Plane — Setup (exécuté une fois)"]
        direction TB
        A1["Agent source\nframework/agents/&lt;cat&gt;/&lt;name&gt;.md\n(frontmatter managed-agents: block)"]
        A2["generate-managed-agents.cjs\n(node framework/cheatheet/generate-managed-agents.cjs)"]
        A3["agent.yaml\nframework/managed-agents/&lt;cat&gt;/&lt;name&gt;.agent.yaml\n(name · model · system · tools · environment)"]
        A4["Anthropic API\nant upload agent.yaml\n(beta: managed-agents-2026-04-01)"]
        A5[".ulk/managed-agents/ids.json\n{ agents: { sargeras: 'agt_xxx', ... } }"]

        A1 -->|"parseFrontmatter()\n+ parseManagedAgentsOverrides()"| A2
        A2 -->|"toYaml() → writeFileSync()"| A3
        A3 -->|"ant CLI\n(Anthropic beta)"| A4
        A4 -->|"agent_id provisioned"| A5
    end

    subgraph DP["🚀 Data Plane — Runtime (à chaque session)"]
        direction TB
        B1["Trigger"]
        B2["Orchestrateur\nulk ma / trigger handler / orchestrator-template.ts"]
        B3["Anthropic API\nPOST /v1/agents/{id}/sessions\n{ input: prompt }"]
        B4["SSE Stream\ntext/event-stream"]
        B5["Event loop\nsession.created → text_delta → agent.stop"]
        B6["stdout / output\nterminal · rapport · fichier"]

        B1 -->|"loadAgentId(name)\n→ ids.json"| B2
        B2 -->|"HTTP POST\nx-api-key + anthropic-beta"| B3
        B3 -->|"200 OK\nAccept: text/event-stream"| B4
        B4 -->|"data: {type, text, ...}"| B5
        B5 -->|"text_delta → write\nagent.stop → return"| B6
    end

    subgraph CT["🔒 Custom Tools — Host-side (sécurité)"]
        direction TB
        C1["agent.custom_tool_use event\n{ id, name, input }"]
        C2["CUSTOM_TOOL_HANDLERS\ngit_push · gh_pr_create\nmemory_sync_write"]
        C3["execFileSync(cmd, [args])\n(tableau — pas d'injection shell)"]
        C4["submitToolResult()\n{ tool_use_id, output: JSON }"]

        C1 --> C2
        C2 -->|"GH_TOKEN côté host\njamais dans le sandbox"| C3
        C3 --> C4
    end

    B5 -->|"agent.custom_tool_use\n→ onCustomTool()"| C1
    C4 -->|"résultat → reprise SSE"| B5

    subgraph TR["🕐 Triggers"]
        T1["ulk ma &lt;agent&gt; &lt;prompt&gt;\n(CLI Go — ma.go)"]
        T2["cron-daily.ts\nVercel Cron / AWS Lambda\n(GET /api/routines/cron-daily)"]
        T3["webhook-github.ts\ncheck_suite.completed\n(HMAC validation)"]
    end

    T1 --> B1
    T2 --> B1
    T3 --> B1

    A5 -.->|"runtime: loadAgentId()"| B2
```

---

## Légende — 3 couches

| Couche | Couleur | Quand | Acteur |
|--------|---------|-------|--------|
| **Control plane** (CLI + YAML) | Setup | Une seule fois, lors du déploiement | Humain + `install.sh` |
| **Data plane** (API + SSE) | Runtime | À chaque session agent | Trigger automatique ou `ulk ma` |
| **Custom tools** (host-side) | Sécurité | Pendant une session, si l'agent invoque un outil custom | Orchestrateur TypeScript local |

### Control plane — détails

Le control plane transforme les agents Markdown en agents cloud :

1. `generate-managed-agents.cjs` parse le bloc `managed-agents:` dans le frontmatter de chaque agent source.
2. Il produit un `.agent.yaml` dans `framework/managed-agents/<category>/`.
3. La CLI `ant` pousse ce YAML vers l'API Anthropic et retourne un `agent_id`.
4. L'ID est stocké dans `.ulk/managed-agents/ids.json` (gitignored).

### Data plane — détails

À chaque invocation :

1. L'orchestrateur charge l'`agent_id` depuis `ids.json`.
2. Il envoie un `POST /v1/agents/{id}/sessions` avec le prompt.
3. L'API retourne un flux SSE (`text/event-stream`).
4. Les events `text_delta` sont streamés vers stdout ; `agent.stop` termine la session.

### Custom tools — détails

Les custom tools permettent à l'agent cloud d'agir sur la machine hôte sans exposer de secrets :

- Les secrets (`GH_TOKEN`, `ANTHROPIC_API_KEY`) restent côté host et ne transitent jamais dans le sandbox.
- Chaque outil utilise `execFileSync(cmd, [args])` — tableau d'arguments, pas d'interpolation shell.
- La validation anti-traversal bloque les chemins en dehors des répertoires autorisés.

---

## Flux de session type — 5 étapes

```
1. INIT       ulk ma sargeras "Audit le repo"
              → loadAgentId("sargeras") dans .ulk/managed-agents/ids.json
              → agentId = "agt_xxx"

2. CONNECT    POST https://api.anthropic.com/v1/agents/agt_xxx/sessions
              Headers: x-api-key · anthropic-beta: managed-agents-2026-04-01
              Body:    { "input": "Audit le repo" }
              → 200 OK + SSE stream ouvert

3. STREAM     event: session.created → sessionId capturé
              event: text_delta      → stdout.write(text) [boucle]
              event: agent.custom_tool_use → onCustomTool() → submitToolResult()
              event: agent.stop      → return (fin propre)

4. RECONNECT  (si coupure réseau)
              → beta.agents.sessions.stream(agentId, sessionId, { last_event_id })
              → reprise sans duplication (Pattern 1 — backoff exponentiel, max 3)

5. OUTPUT     Rapport final dans stdout · fichier local · /mnt/session/outputs/
```

---

## Agents portés (mapping)

| Agent | Numéro | Environnement | Trigger | Custom tools |
|-------|--------|---------------|---------|--------------|
| `2b3` | 08 | `ulk-dev` | cron daily 18h | `git_commit`, `git_push` |
| `sargeras` | 45 | `ulk-audit` | cron weekly Monday | — |
| `ed209` | 52 | `ulk-audit` | cron monthly / manuel | — |
| `ci-guard` | 54 | `ulk-ci` | `check_suite.completed` (failure) | `gh_pr_create` |
| `lovecraft` | 47 | `ulk-dev` | cron daily 8h | `memory_sync_write` |

---

## Fichiers clés

| Fichier | Rôle |
|---------|------|
| `framework/agents/<cat>/<name>.md` | Agent source (bloc `managed-agents:` en frontmatter) |
| `framework/cheatheet/generate-managed-agents.cjs` | Générateur YAML (control plane) |
| `framework/managed-agents/<cat>/<name>.agent.yaml` | Définition agent générée |
| `framework/managed-agents/_shared/orchestrator-template.ts` | Template orchestrateur TS (Patterns 1+5+9) |
| `framework/managed-agents/orchestrators/<name>.ts` | Orchestrateur dédié par agent (custom tools) |
| `framework/managed-agents/triggers/cron-daily.ts` | Trigger cron Vercel/Lambda |
| `framework/managed-agents/triggers/webhook-github.ts` | Trigger webhook GitHub |
| `framework/cli/cmd/ma.go` | CLI `ulk ma` (Go — charge ids.json, stream SSE) |
| `.ulk/managed-agents/ids.json` | IDs agents provisionnés (gitignored) |
| `framework/managed-agents/_shared/environments/` | Environments prédéfinis (ulk-audit / ulk-dev / ulk-ci) |
