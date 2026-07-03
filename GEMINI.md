# ulk — AI-Assisted Development Toolkit (Gemini CLI)

> Fichier de contexte projet pour **Google Gemini CLI**.
> Pour Codex CLI et Mistral Vibe, voir `AGENTS.md`.
> Sous-agents Gemini : `.gemini/agents/`

## Présentation

ulk est un monorepo de **<!-- ulk:count:roster -->78<!-- /ulk:count --> agents IA spécialisés**, architecturé autour de Claude Code et portable vers Gemini CLI via ce fichier + les sous-agents dans `.gemini/agents/`.

Gemini CLI reconnaît automatiquement ce fichier `GEMINI.md` ainsi que les sous-agents dans `.gemini/agents/<name>.md`.

## Structure du projet

```
framework/agents/         # agents source (format Claude Code)
  _shared/               # Protocoles partagés
  orchestrators/         # Bruce, Blackemperor, Tony, Obiwan
  audit/                 # Sargeras, ED-209, Harper, Vision
  session/               # 2b3, Godspeed, Gandalf, Task-Runner, Verify
  docs/                  # Shuri, Strange, Agamotto, Georges
  frontend/              # Stark, Brique, Agathe, Frontend-QA
  deploy/                # Vercel, Cloudflare, AWS, Netlify, Fly, Docker
  mobile/                # Isaac (iOS), Andreide (Android), Happy (API)
  vps/                   # 17 agents VPS
.gemini/agents/          # Sous-agents Gemini CLI portés depuis ulk
docs/backlog/            # Cartes Faru (kanban git-natif)
```

## Sous-agents disponibles (`.gemini/agents/`)

| Sous-agent | Modèle | Rôle |
|------------|--------|------|
| `bruce` | gemini-2.5-pro | Orchestrateur principal — point d'entrée |
| `godspeed` | gemini-2.0-flash | Diagnostic projet rapide |
| `sargeras` | gemini-2.5-pro | Audit omniscient 10 axes |
| `2b3` | gemini-2.5-flash | Checkpoint session (tests, commit, docs) |
| `task-runner` | gemini-2.5-flash | Implémente les tâches depuis docs/todo.md |
| `verify` | gemini-2.5-flash | Conformité spec ↔ code |

Pour invoquer un sous-agent : `@bruce`, `@godspeed`, `@sargeras`, etc.

## Workflow recommandé

```
1. @godspeed   → diagnostic du projet (stack, état, prochaines étapes)
2. @bruce      → orchestration (analyse + délégation aux bons agents)
3. @task-runner → implémentation tâches (docs/todo.md)
4. @2b3        → checkpoint fin de session (tests + commit + docs)
```

## Conventions de travail

- **Langue** : tout en français (rapports, commentaires de docs)
- **Format kanban** : `docs/todo.md` (colonnes `## Backlog / En cours / Terminé`)
- **Format cartes** : `docs/backlog/YYYY-MM-DD-TYPE-SLUG/CARD.md` (Faru)
- **Règle CLI** : si un outil CLI existe → l'utiliser (0 tokens). Sinon → API/MCP.
- **Changements chirurgicaux** : toucher uniquement ce qui est nécessaire

## Règles absolues

1. **Exhaustif** — couvrir l'intégralité du périmètre demandé
2. **Factuel** — chaque finding avec `fichier:ligne` quand applicable
3. **Actionnable** — chaque issue = une recommandation concrète
4. **Priorisé** — Sécurité > Performance > Qualité > Style
5. **Non destructif** — ne pas supprimer sans archiver
6. **Jamais auto-sélectionner** — toujours demander à l'utilisateur en cas d'ambiguïté

## CLIs essentielles

```bash
./install.sh                    # Installer les agents dans ~/.claude (Claude Code)
ulk export --target gemini      # Régénérer GEMINI.md + .gemini/agents/
ulk skills update               # Fetch/refresh skills registry (HIG, creative-director, design-md…)
node framework/cheatheet/generate-registry.cjs  # Régénérer registry.json
curl.md <url>                   # URL → Markdown
gh pr list                      # GitHub CLI
```

## Mapping modèles ulk → Gemini

| Alias ulk | Claude Code | Gemini CLI |
|-----------|-------------|------------|
| `fable` | claude-fable-5 | gemini-2.5-pro *(fallback)* |
| `opus` | claude-opus-4-8 | gemini-2.5-pro |
| `sonnet` | claude-sonnet-4-6 | gemini-2.5-flash |
| `haiku` | claude-haiku-4-5 | gemini-2.0-flash |

## Skills registry notables

| Skill | Usage |
|-------|-------|
| `ios/macos/watchos/tvos/ipados-design-guidelines` | Isaac (27) — Apple HIG, détectées auto Phase 0 |
| `creative-director` | Stark, Agathe, Mathieu — direction créative brief → critique 5D (nexu-io/open-design, 150 design systems) |
| `design-md` | Stark, Agathe, Mathieu — design.md structuré depuis brief/URL, pipeline `/hue` → `design-md` |
| `android-design-guidelines` | Andreide (48) — Material Design 3 |
| `gstack` | Isaac (27) — browser headless QA + équipe virtuelle 23 spécialistes (garrytan/gstack, MIT, 103k★) |

Install : `ulk skills update`

## Mémoire inter-sessions

ulk utilise `docs/_memory/` comme vault de mémoire (format Obsidian). Pour Gemini CLI, la mémoire persistante peut être stockée dans `.gemini/memory.md`.

> Référence multi-provider : `framework/agents/_shared/multi-provider-protocol.md`
