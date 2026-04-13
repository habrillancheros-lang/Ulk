---
paths:
  - "agents/04-task-runner.md"
  - "agents/08-2b3.md"
  - "agents/05-vision.md"
  - "agents/18-blackemperor.md"
  - "agents/25-bruce.md"
  - "agents/34-gandalf.md"
---

# Claude Code Native Features Integration

## `/batch` — Autonomous Multi-Task Execution
Executes multiple agents sequentially. Used by: task-runner, vision, bruce, blackemperor.
Rule: Always group commits — never create one PR per task/file.

## Auto Memory — Inter-Session Persistence
8 agents use persistent memory via `.claude/agents/` with `memory: local`:
- **gandalf** — Context %, alerts, zone, recommendations
- **bruce** — Project state, stack, last/next task, user preferences
- **godspeed** — Diagnostic cache (expires on new commit)
- **task-runner** — Velocity metrics, category adjustments, recurring blockers
- **2b3** — Recurring issues (lint, console.logs), simplification success rate
- **steve** — API decisions, target Apple platforms, signing setup, phases
- **fluke** — Web stack, API source, flutter vs kotlin, Android form factors, phases
- **tony** — User stack preferences, avoided tech, experience level, project history

Memory stored in `~/.claude/projects/<project>/memory/` with MEMORY.md index + topic files.

## `/schedule` — Scheduled Tasks
```bash
/schedule "Run vision" --cron "0 9 * * 1"            # Weekly audit
/schedule "Run 2b3 checkpoint" --cron "0 18 * * *"   # Daily checkpoint
/schedule "Run gandalf status" --trigger "context_threshold:30%"
```

## Code Review (Native) — 3 Complementary Levels
| Tool | Scope | Focus |
|------|-------|-------|
| Code Review natif | PR / diff | Bugs, regressions, security |
| vision (05) | Full codebase | Architecture, debt, tests |
| blackemperor review | Code vs spec | Completeness matrix |

## `/simplify` — Built-in Simplification
Spawns 3 parallel agents (reuse, quality, efficiency). Integrated in vision and 2b3.

## Settings récents (CC v2.1.84–91)

### Skills
- **`disableSkillShellExecution`** — bloque l'exécution shell dans les skills. Utile en environnement restreint où les 12 skills ulk ne doivent pas exécuter de commandes. Valeur : `true`.

### Hooks
- **Hooks conditionnels `if`** (v2.1.85) — conditionne un hook à une variable d'environnement. Syntaxe : `"if": "env:VAR"` ou `"if": "env:VAR=value"`. Voir `.claude/hooks-examples/conditional-hooks.json`.
- **`defer` PreToolUse** (v2.1.89) — retourner `{"action": "defer"}` dans un hook PreToolUse pause les sessions headless.
- **`PermissionDenied` event** (v2.1.89) — nouveau type d'event hook déclenché lors d'un refus automatique.

### Organisation des settings
- **`managed-settings.d/`** — répertoire drop-in à `~/.claude/managed-settings.d/`. Les fragments JSON sont fusionnés automatiquement. Utile pour déployer des policies d'équipe sans toucher le settings.json principal.
- **`allowedChannelPlugins`** — allowlist de plugins channel (managed settings uniquement).

### Monorepos & Worktrees
- **`worktree.sparsePaths`** — liste de chemins à inclure lors d'un sparse checkout en contexte worktree. Pertinent pour ulk (monorepo) : restreindre les worktrees à `agents/` ou `packages/` uniquement.

  ```json
  { "worktree": { "sparsePaths": ["agents/", "packages/core/"] } }
  ```

### Sandbox & Sécurité
- **`sandbox.failIfUnavailable`** — exit avec erreur si le sandbox n'est pas disponible (au lieu de continuer sans sandbox). Recommandé en CI.

### MCP
- **Taille résultats outils** (v2.1.91) — override de la taille maximale des résultats MCP (jusqu'à 500K). Configurable par serveur MCP. Utile pour les agents VPS qui reçoivent de gros logs.

### Modèles
- **`modelOverrides`** — mappe les model IDs Claude vers des IDs provider custom. Utile pour router `claude-opus-4-6` vers un endpoint proxy ou un déploiement Azure/Bedrock.
