# Multi-Provider Protocol — ulk V6

> Référence canonique pour l'adaptation des agents ulk vers OpenAI Codex CLI, Google Gemini CLI et Mistral Vibe.
> Les agents Claude Code héritent de ce protocole via `extends: _shared/multi-provider-protocol.md`.

## Vue d'ensemble

ulk est architecturé autour du format Claude Code (frontmatter YAML + custom-commands) mais conçu pour être **compilé** vers d'autres plateformes LLM via `ulk export --target <plateforme>`.

```
┌─────────────────────────────────────────────────────┐
│  Source canonique : framework/agents/**/*.md        │
│  (frontmatter Claude Code + corps Markdown)         │
└──────────────────────┬──────────────────────────────┘
                       │ ulk export --target
         ┌─────────────┼──────────────┬──────────────┬──────────────┐
         ▼             ▼              ▼              ▼              ▼
    AGENTS.md      GEMINI.md    .gemini/agents/   .vibe/agents/  VERTEX.md
    (Codex CLI)    (Gemini)     (sous-agents)     (Mistral Vibe) (Vertex AI ADC)
```

## Fichiers de contexte par plateforme

| Plateforme | Fichier contexte projet | Agents spécifiques | Limite |
|------------|------------------------|--------------------|--------|
| OpenAI Codex CLI | `AGENTS.md` | — (skills séparés) | 32 KiB |
| Google Gemini CLI | `GEMINI.md` | `.gemini/agents/<name>.md` | illimité |
| Mistral Vibe | `AGENTS.md` + `.vibe/agents/<name>.toml` | configs TOML | — |
| Vertex AI (ADC) | `VERTEX.md` | — (mêmes agents que Gemini) | illimité |

### Discovery

- **Codex** : lit `AGENTS.md` depuis la racine git jusqu'au CWD, puis `~/.codex/AGENTS.md`
- **Gemini** : lit `GEMINI.md` (+ AGENTS.md, CONTEXT.md reconnus), puis `.gemini/agents/` pour les sous-agents
- **Mistral** : lit `AGENTS.md` à la racine + `~/.vibe/agents/*.toml` pour les configs personnalisées

## Mapping des outils Claude Code → autres CLI

### Outils de lecture/écriture fichiers

| Claude Code | Codex CLI | Gemini CLI | Mistral Vibe |
|-------------|-----------|------------|--------------|
| `Read` | `read_file` | `read_file` | `read_file` |
| `Write` | `write_file` | `write_file` | `write_file` |
| `Edit` | `edit_file` | `edit_file` | `edit_file` |
| `Glob` | `list_files` | `list_files` | `glob` |
| `Grep` | `search_files` | `grep` | `search_files` |
| `Bash` | `shell` | `run_code` | `run_command` |
| `WebSearch` | `web_search` | `google_search` | `web_search` |
| `WebFetch` | `http_fetch` | `fetch_url` | `fetch_url` |

### Outils d'orchestration

| Claude Code | Codex CLI | Gemini CLI | Mistral Vibe |
|-------------|-----------|------------|--------------|
| `Task` (sous-agent) | skills | subagents | remote agents |
| `AskUserQuestionTool` | `ask_user` | `ask_user` | `ask_user` (interactif) |
| `/rewind` | `codex --rewind` | n/a | n/a |
| `/compact` | n/a | n/a | n/a |

## Mapping des modèles

| Alias ulk | Claude Code | OpenAI Codex | Gemini CLI | Mistral Vibe |
|-----------|-------------|--------------|------------|--------------|
| `fable` | claude-fable-5 | o3 *(fallback)* | gemini-2.5-pro *(fallback)* | mistral-medium-3-5 *(fallback)* |
| `opus` | claude-opus-4-8 | o3 | gemini-2.5-pro | mistral-medium-3-5 |
| `sonnet` | claude-sonnet-4-6 | gpt-4o | gemini-2.5-flash | mistral-small-3-1 |
| `haiku` | claude-haiku-4-5 | gpt-4o-mini | gemini-2.0-flash | mistral-nemo |

> `fable` (tier frontier au-dessus d'opus, session-only par défaut — voir `model-policy.md` § fable) n'a pas d'équivalent chez les autres providers : `ulk export` retombe sur le top tier de chaque plateforme.

## Format des sous-agents Gemini (`.gemini/agents/<name>.md`)

```markdown
---
name: agent-name
description: "Verbe quoi — description 80-200 chars. Use for X. Not for Y."
model: gemini-2.5-pro
tools:
  - read_file
  - write_file
  - run_code
  - google_search
context_budget: 16000
---

# Agent Name

## Rôle
[Description du rôle]

## Workflow
[Étapes d'exécution]

## Conventions
- Langue : français
- Format output : [...]
```

## Format des configs agents Mistral (`.vibe/agents/<name>.toml`)

```toml
[agent]
name = "agent-name"
description = "Description courte"
model = "mistral-medium-3-5"

[agent.system]
prompt = """
[Rôle et instructions de l'agent]
"""

[agent.tools]
enabled = ["read_file", "write_file", "run_command", "web_search"]
disabled = []

[agent.context]
budget = 16000
```

## Invariants à préserver lors du portage

Ces règles de `base-rules.md` s'appliquent à toutes les plateformes :

1. **Exhaustif** — couvrir l'intégralité du périmètre
2. **Factuel** — chaque finding avec fichier:ligne
3. **Actionnable** — chaque issue = une recommandation concrète
4. **Priorisé** — Sécurité > Performance > Qualité > Style
5. **Non destructif** — ne pas supprimer sans archiver
6. **Reproductible** — documenter les commandes utilisées
7. **Idempotent** — relancer produit le même résultat
8. **Incrémental** — mettre à jour les sections existantes
9. **Jamais auto-sélectionner sur ambiguïté** — toujours demander à l'utilisateur
10. **Dégradation gracieuse** — section absente = skip (jamais erreur fatale)

## Limitations connues par plateforme

### Codex CLI
- Pas de `Task` tool natif (sous-agents) — compenser via skills
- `AskUserQuestionTool` → interactions via `--interactive` flag
- Limite 32 KiB pour `AGENTS.md` (Codex ignore au-delà)
- Worktree isolation non supportée

### Gemini CLI
- Sous-agents parallèles disponibles mais syntaxe différente
- `AskUserQuestionTool` → `ask_user()` dans le contexte gemini
- MCP servers supportés (Linear, Notion, Figma — même config)
- Mémoire persistante via `.gemini/memory.md`

### Mistral Vibe
- Remote agents disponibles (Mistral Medium 3.5, cloud)
- `AskUserQuestionTool` → mode interactif Textual TUI
- `Task` → remote agent dispatch (via ACP — Agent Client Protocol)
- Isolation worktree non native (émuler via scripts)

## Vertex AI ADC

Vertex AI utilise les mêmes model IDs Gemini mais une authentification cloud-native sans clé API.

### Auth (une fois par machine)

```bash
brew install --cask google-cloud-sdk
gcloud auth application-default login
gcloud config set project <your-project-id>
```

### Fichier généré : `VERTEX.md`

`ulk export --target vertex` génère `VERTEX.md` à la racine du projet — fichier de contexte
qui documente l'auth ADC pour les agents qui en ont besoin. Il ne remplace pas `GEMINI.md`
(maintenu manuellement) mais le complète pour les environnements cloud (CI, GCP, VPC-SC).

### Mapping Vertex AI (identique Gemini CLI)

| Alias ulk | Vertex AI model |
|-----------|----------------|
| opus | gemini-2.5-pro |
| sonnet | gemini-2.5-flash |
| haiku | gemini-2.0-flash |

### Quand choisir Vertex AI vs Gemini CLI

| Critère | Gemini CLI (GEMINI_API_KEY) | Vertex AI (ADC) |
|---------|----------------------------|-----------------|
| Setup | `export GEMINI_API_KEY=...` | `gcloud auth application-default login` |
| Billing | Compte Google personnel | Projet GCP (facturation entreprise) |
| Quotas | Partagés API | Isolés par projet |
| CI/CD | Envar secret | Workload Identity (sans secret) |
| Conformité | Usage personnel | Enterprise (IAM, CMEK, VPC-SC) |

## Régénération

```bash
ulk export --target codex    # → skip AGENTS.md (maintenu main) — log informatif
ulk export --target gemini   # → skip GEMINI.md (maintenu main) + copie .gemini/agents/
ulk export --target mistral  # → copie .vibe/agents/
ulk export --target vertex   # → génère VERTEX.md (auth ADC)
ulk export --target all      # → tous les formats
ulk export --target all --dry-run  # simuler
```

**Périmètre `ulk export` (Option B, v6.0.1+vertex)** :

| Fichier | Géré par | Comportement |
|---------|----------|-------------|
| `AGENTS.md` | Manuel | Skippé par `ulk export --target codex` — éditer directement |
| `GEMINI.md` | Manuel | Skippé par `ulk export --target gemini` — éditer directement |
| `.gemini/agents/*.md` | `ulk export` | Copié depuis `.gemini/agents/` du repo source |
| `.vibe/agents/*.toml` | `ulk export` | Copié depuis `.vibe/agents/` du repo source |
| `VERTEX.md` | `ulk export` | Généré depuis registry.json — documente auth ADC |

Invariant d'idempotence (`Principe 7`) : relancer `ulk export` ne détruit aucun contenu enrichi.

## Developer Knowledge MCP (anti-hallucination GCP)

> Source : `developers.google.com/knowledge/mcp`

Pour les projets ciblant les APIs Google (Cloud, Firebase, Android, Maps, SecOps),
le Developer Knowledge MCP ancre les agents sur la documentation officielle à jour.
Élimine les hallucinations sur les noms d'API, paramètres obsolètes et quotas.

```json
{
  "mcpServers": {
    "google-developer-knowledge": {
      "command": "npx",
      "args": ["-y", "@google/mcp-developer-knowledge"]
    }
  }
}
```

Protocole complet : `_shared/gcp-protocol.md` § Developer Knowledge MCP.

## Agents portés en priorité

Ordre de priorité pour le portage multi-plateforme (impact × universalité) :

| # | Agent | Raison |
|---|-------|--------|
| 1 | **bruce** | Orchestrateur principal — point d'entrée universel |
| 2 | **godspeed** | Diagnostic projet — utile dès la première session |
| 3 | **sargeras** | Audit 10 axes — valeur immédiate pour tout projet |
| 4 | **2b3** | Checkpoint session — discipline de base |
| 5 | **task-runner** | Exécution tâches todo — workflow quotidien |
| 6 | **verify** | Conformité spec ↔ code — gate qualité |
| 7 | **robocop** | Fix erreurs — réflexe debug universel |
| 8 | **shuri** | Documentation — applicable partout |
