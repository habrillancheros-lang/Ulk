# ulk — Guide de Portabilité

> Utiliser les agents ulk avec Cursor, Aider et Codex (OpenAI)

ulk est conçu pour Claude Code, mais les agents sont de simples fichiers Markdown avec frontmatter YAML. Voici comment les adapter à d'autres outils.

---

## Matrice de compatibilité — 5 agents pivots

| Agent | Claude Code | Cursor | Aider | Codex (API) |
|-------|-------------|--------|-------|-------------|
| **godspeed** (00) — Diagnostic | `/ulk:godspeed` | `.cursorrules` inject | `--message` | system prompt |
| **shuri** (01) — Docs pipeline | `/ulk:shuri` | Composer + file | `--message` | Assistants API |
| **task-runner** (04) — Implémentation | `/ulk:task-runner` | Agent mode | aider loop | Assistants API |
| **2b3** (08) — Checkpoint | `/ulk:2b3` | Terminal script | post-hook | batch API |
| **robocop** (11) — Fix erreurs | `/ulk:robocop` | Inline fix | `--lint-cmd` | function call |

---

## Cursor

### Quick Start

Copier le contenu de l'agent dans `.cursorrules` (ou un fichier référencé dedans) :

```bash
# Exemple : injecter godspeed dans .cursorrules
cat framework/agents/session/00-godspeed.md >> .cursorrules
```

### Adaptation MDX (Cursor Rules v2)

```mdx
---
description: ulk godspeed — diagnostic de projet
globs: ["**/*"]
alwaysApply: false
---

# Godspeed — Diagnostic

[Coller ici le corps de 00-godspeed.md sans le frontmatter YAML]
```

### Conseils

- **Frontmatter** : Cursor ignore le frontmatter YAML — le retirer ou le commenter
- **`Task` tool** : remplacer par les appels "Composer" (agent mode Cursor)
- **`AskUserQuestionTool`** : remplacer par une question directe dans le prompt
- **`Write` / `Edit`** : Cursor gère ces opérations nativement — conserver tels quels

---

## Aider

### Quick Start

```bash
# Injecter le contenu d'un agent comme message système
aider --model claude-opus-4-7 \
      --message "$(cat framework/agents/session/00-godspeed.md)" \
      --yes
```

### Configuration YAML (`~/.aider.conf.yml`)

```yaml
model: claude-opus-4-7
system_prompt: |
  Tu es un assistant de développement ulk.
  Agents disponibles : godspeed, shuri, task-runner, 2b3, robocop.
  Pour diagnostiquer un projet, applique le protocole godspeed (00).
  Pour générer une spec, applique shuri mode=spec (01).
```

### Boucle task-runner

```bash
# Enchaîner les tâches depuis docs/todo.md
while grep -q '^\- \[ \]' docs/todo.md; do
  NEXT=$(grep '^\- \[ \]' docs/todo.md | head -1)
  aider --message "$(cat framework/agents/docs/04-task-runner.md)

  Tâche courante : $NEXT" --yes
done
```

### Conseils

- **`Task` tool** : pas de sub-agents dans Aider — décomposer en appels séquentiels
- **Mémoire persistante** : utiliser `--chat-history-file` pour simuler la continuité
- **Hooks** : Aider supporte `--lint-cmd` et `--test-cmd` — brancher robocop (11)

---

## Codex (OpenAI Assistants API)

### Quick Start — System Prompt

```python
import openai

with open("framework/agents/session/00-godspeed.md") as f:
    agent_content = f.read()

client = openai.OpenAI()
thread = client.beta.threads.create()
client.beta.threads.messages.create(
    thread_id=thread.id,
    role="user",
    content="Diagnostique ce projet.",
)
run = client.beta.threads.runs.create(
    thread_id=thread.id,
    assistant_id="asst_...",
    instructions=agent_content,
)
```

### Adaptation pour l'API Chat

```python
# Injecter l'agent comme system message
messages = [
    {"role": "system", "content": open("framework/agents/session/00-godspeed.md").read()},
    {"role": "user", "content": "Diagnostique le projet dans le répertoire courant."},
]
response = openai.chat.completions.create(
    model="gpt-4o",
    messages=messages,
)
```

### Conseils

- **`Task` tool** : utiliser `tools=[{"type": "function", ...}]` pour simuler les sous-agents
- **Fichiers** : passer le contexte via la [Files API](https://platform.openai.com/docs/api-reference/files)
- **Batch** : les tâches P0 de `docs/todo.md` peuvent être traitées via [Batch API](https://platform.openai.com/docs/guides/batch)

---

## Frontmatter à retirer / adapter

Les champs suivants sont spécifiques à Claude Code et doivent être adaptés ou supprimés :

| Champ | Claude Code | Autres outils |
|-------|-------------|---------------|
| `type: custom-command` | requis | supprimer |
| `tools:` | liste des outils MCP | adapter aux tools disponibles |
| `model: opus` | alias Claude | remplacer par le modèle cible |
| `invocation:` | déclencheurs Claude | documenter dans README |
| `memory: local` | état inter-sessions CC | simuler via fichier ou DB |
| `phase:` | métadonnée ulk | conserver comme commentaire |

---

## Agents recommandés pour démarrer

Pour une première intégration, commencer par ces 3 agents autonomes (peu de dépendances outils) :

1. **godspeed** (00) — scan passif, aucune écriture
2. **shuri mode=spec** (01) — génère `docs/spec.md`
3. **robocop** (11) — corriger les erreurs de build

Éviter pour commencer : les orchestrateurs (bruce, blackemperor) qui utilisent `Task` intensivement.
