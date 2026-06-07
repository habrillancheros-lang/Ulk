# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**ulk** is an AI-assisted development toolkit — a monorepo of 95 specialized AI agents for Claude Code.

- **framework/agents/** — Agent definitions (custom commands)
- **framework/packages/core** — Shared TypeScript library (parser, types, GitHub client)
- **framework/packages/status-board** — Project tracking dashboard
- **framework/schemas/** — JSON Schemas shared between JS/TS packages (todo, spec, project, dashboard, recettage)
- **site/** — Documentation (GitHub Pages, Astro)
- **framework/cheatheet/** — Doc generator (Node.js, no dependencies)
- **install.sh** — Wrapper 15 lignes → `ulk install` (Go CLI, `framework/cli/`)
- **framework/cli/** — CLI Go : installateur, modules typés, bundles CLI, `ulk install-deps`, `ulk check --impact`, `ulk dashboard` (TUI Bubble Tea + export HTML)

## Essential Commands

```bash
node framework/cheatheet/generate-registry.cjs   # Regenerate framework/agents/registry.json + registry.md
node framework/cheatheet/generate-commands.cjs   # Regenerate commands/ from agents/ (auto-run by install.sh)
node framework/cheatheet/generate-credits.cjs    # Regenerate CREDITS.md + site/src/data/credits.json
./install.sh                                     # Install agents (compile + run ulk install)
./uninstall.sh                                   # Remove installation
ulk install --audit-only                         # Audit pré-install → .ulk-reports/audit-<ts>.json
ulk clean [--dry-run]                            # Supprimer les fichiers orphelins
ulk skills list / update [--dry-run]             # External skills (framework/skills-sources.json)
ulk export --target codex|gemini|mistral|all     # Export context for multi-LLM CLIs
```

Options et community skills : @.claude/rules/install-reference.md

## Build, Test & Lint

```bash
# Go CLI (framework/cli/)
cd framework/cli && go test ./...
cd framework/cli && go test ./cmd/ -run TestInstall  # Single test
cd framework/cli && make build                       # Build → dist/ulk

# Node.js tests (node:test, no extra deps)
node --test framework/tests/cheatheet.test.mjs       # Registry + commands generators
node --test framework/tests/agents-golden.test.mjs   # Structural regression (pivot agents)

# TypeScript packages (npm workspaces)
npm run test -w @ulk/core          # vitest — parsers, types, GitHub client
npm run test -w @ulk/status-board  # node:test — dashboard CLI
npm run build -w @ulk/core         # tsc → dist/

# Lint (Biome)
npm run lint
npx biome check --write framework/packages framework/cheatheet
```

## CLI Tools

**Priority rule**: CLI available → use it (0 tokens). No CLI + MCP configured → use MCP.

Browser routing: *URL text → `curl.md` · stateful/login/form → `mb` · one-shot visual/PDF/a11y → `shot-scraper` · parallel scraping ≥5 URLs / CDP → `obscura`.*

| CLI | Priorité | Rôle |
|-----|----------|------|
| `curl.md` | required | URL → Markdown, 1er réflexe web |
| `mb` | required | navigateur stateful (primaire) |
| `shot-scraper` | required | captures visuelles / PDF / a11y / auth |
| `obscura` | required | scraping JS-rendered / CDP parallèle |
| `notesmd-cli` | required | vault Obsidian sans app desktop |
| `defuddle` | recommended | fallback URL + HTML local |
| `pandoc` | required | conversions multi-format |
| `rtk` | required | compression sortie commandes verbose |

LLM-local: `apfel` + `ollama qwen3.6:35b-a3b-mlx-bf16` — micro-tâches gratuites. Protocole : `_shared/local-llm-protocol.md`.
Faru (doc-mode par défaut) : `docs/backlog/YYYY-MM-DD-TYPE-SLUG/CARD.md`. Protocole : `_shared/faru-protocol.md`.
Mode documentaire : `faru` (défaut) · `coexist` · `obsidian` (legacy). Déclaré dans frontmatter `CLAUDE.md`.
MCP-only : Figma. CLI-first : Linear (`framework/tools/linear.sh`), Notion (`brew install notion-cli`).

Full registry: `framework/tools/cli-registry.json`

## Agent System

Primary entry: `/ulk:bruce` (or `"bruce"`) — auto-detects project state, orchestrates all agents.

Key agents (prochain #: **76**, registry complet: `framework/agents/registry.json`):

| # | Agent | Rôle |
|---|-------|------|
| 00 | godspeed | Diagnostic — haiku |
| 01 | shuri | Docs pipeline |
| 04 | task-runner | Execute tasks from backlog |
| 08 | 2b3 | Checkpoint + commit |
| 11 | robocop | Error/CI fix |
| 16 | strange | Reverse doc + prompt reverse-engineering |
| 17 | agamotto | Design reverse (Figma → design.md) |
| 18 | blackemperor | Multi-mode orchestrator |
| 25 | bruce | Orchestrateur principal — opus |
| 34 | gandalf | Context health — haiku |
| 45 | sargeras | 10-axis audit |
| 46 | rodin | Socratic |
| 47 | lovecraft | Memory vault (capture/distribute/surface/dream) |
| 50 | tony | Engineer-in-chief (brief → stack + archi) |
| 51 | cutkiller | GitHub detach / cost audit |
| 52 | ed209 | Security audit OWASP |
| 54 | ci-guard | CI/CD auto-fix |
| 56 | killbill | Cost killer + Vercel/GitHub/Neon killswitch |
| 57 | xavier | Work context verifier |
| 58 | stark | Designer en chef (→ design system via Hue) |
| 60 | agathe | DA garante design system |
| 61 | obiwan | Chief Product Officer (ex-mathieu) |
| 65 | verify | Spec ↔ code conformance (3D × 3 sévérités) |
| 71 | georges | Vidéos IA via claude-code-video-toolkit |
| 72 | hardcode | Audit + fix données hardcodées (secrets, config, magic numbers, PII) |
| 73 | harvey | Jury à 2 verdicts — review/note code (panel ou cross-provider) + duel A vs B |
| 74 | thor | Pipeline overnight autonome : brief → plan adversarial → CI self-heal → PR draft |
| 75 | loki | Explorateur overnight (mode dream) : scan codebase → CARD.md backlog scorés |

Agent folders: `orchestrators/` · `docs/` · `audit/` · `session/` · `mobile/` · `sync/` · `routines/` + `analyze/` · `deploy/` · `test/` · `frontend/` · `vps/`

Agent models: **opus+xhigh** (orchestrateurs, audits lourds) · **haiku+low** (godspeed 00, gandalf 34, tools-checker 43) · **sonnet** (tous les autres). Session recommandée : `/model opus`. **Ne pas** utiliser `CLAUDE_CODE_SUBAGENT_MODEL`. Référence : `_shared/model-policy.md` · authoring : `.claude/rules/agents-authoring.md`.

## State Files & Memory

- `docs/backlog/*/CARD.md` — specs Faru (doc-mode par défaut)
- `docs/todo.md` — Kanban Obsidian (legacy obsidian doc-mode)
- `docs/design.md` — **source de vérité design unique** (tokens, palette, typo, anti-patterns)
- `~/.claude/agent-memory-local/<agent>/` — 9 agents with persistent memory
- `docs/_memory/` — knowledge vault (lovecraft). Auto-dream consolide 1×/semaine + Phase D4.5 génère `~/.claude/skills/auto-*/` (opt-in `--with-auto-skill-review`). Protocole : `_shared/auto-dream-protocol.md`
- `docs/_handoff/HANDOFF.md` — snapshot session→session (gitignored, ≤7j). Généré par `/ulk:handoff`. Protocole : `_shared/handoff-protocol.md`

Agents design **DOIVENT** : lire `docs/design.md` avant toute génération · logger `YYYY-MM-DD · <agent> · <one-line>` dans son `## Changelog`. Bootstrap : Figma → Agamotto (17) · brief/URL → Stark (58). Protocole : `_shared/design-source-protocol.md`.

## Managed Agents (Anthropic beta)

`ulk ma <agent> "<prompt>"` — sessions cloud sans machine locale. Activation : `./install.sh --with-managed-agents`.
Agents : `ed209` · `sargeras` · `2b3` · `ci-guard` · `lovecraft-memory-capture`. Protocole : `_shared/managed-agents-protocol.md`.

## Path-Specific Rules (`.claude/rules/`)

- `agents-authoring.md` — agent creation conventions (`framework/agents/**`)
- `frontend-agents.md` — frontend agent rules
- `cheatheet.md` — doc generator rules (`framework/cheatheet/**`)
- `packages.md` — build & test commands (`framework/packages/**`)
- `native-features.md` — /batch, auto memory, /schedule
- `session-practices.md` — **5 règles d'hygiène de contexte**

## Hygiène de contexte (5 règles)

1. **`/rewind`** au lieu de corriger — recule au dernier checkpoint propre
2. **`/clear`** quand on change de tâche — après commit + todo + état externe
3. **Sub-agents** pour explorations lourdes — contexte propre, retourne synthèse
4. **`/compact` proactif à 50-60%** — avec instruction explicite (préserve X, oublie Y)
5. **Session lock** — geler outils + modèle au démarrage ; pas de MCP ou `/model` mid-session

Audit : `gandalf` (34) · skill `/context-audit` (score 0-100). Référence : `_shared/context-hygiene-protocol.md`.

## Performance & Token Economy

**Session lock** — cache hit = 0.1× ; cache write = 1.25× (TTL 5 min). Settings recommandés :
```json
{ "env": { "CLAUDE_CODE_DISABLE_1M_CONTEXT": "1", "CLAUDE_AUTOCOMPACT_PCT_OVERRIDE": "80" } }
```
Activation : `./install.sh --with-session-defaults`.

**PDF** : `pdftotext "$1" -` (texte brut → stdout) > `Read` (évite le chargement image coûteux).

**Effort par prompt** : `/effort low` (mécanique) · `/effort medium` · `/effort high` (**défaut Opus 4.8**) · `/effort xhigh` (tâches difficiles + workflows asynchrones longs) · `/effort max` (rarement justifié) · `/effort` → **`ultracode`** (xhigh + Dynamic Workflows auto). Note : Opus 4.8 a abaissé le défaut de `xhigh` (4.7) à `high` ; ulk conserve `effort: xhigh` en frontmatter sur les agents opus comme surcharge délibérée (voir `_shared/model-policy.md`).

**Dynamic Workflows** (Opus 4.8, Claude Code ≥ 2.1.154) — pour les chantiers trop gros pour une passe (audit dépôt entier, migration multi-fichiers), Claude orchestre des dizaines→centaines de sous-agents hors conversation, avec vérification adversariale (16 //, 1000 max/run, reprise sur interruption). Déclenchement : *« crée un workflow… »* ou mode `ultracode`. ⚠️ **coût tokens nettement supérieur** — démarrer sur une tâche cadrée. Protocole : `_shared/dynamic-workflows-protocol.md`.

**Fast mode** (`/fast`, Opus 4.8) — 2,5× plus rapide, et **3× moins cher** que sur les modèles précédents ($10/M input · $50/M output). Utile pour les itérations interactives où la latence prime.

**Modèles sous-agents** : Haiku (mécanique, masse) · Sonnet (recherche, synthèse) · Opus (planification, arbitrages).

**Context Manifest** — frontmatter agent pour déclarer budget + dépendances. Spec : `_shared/context-manifest-protocol.md`.

## Verify — Spec ↔ Code Conformance

`/ulk:verify` (agent 65) — matrice Completeness × Correctness × Coherence × 3 sévérités (🔴 CRITICAL / 🟠 WARNING / 🟡 SUGGESTION).

Câblage : **2b3** Phase 4.7 (non-bloquant) · **bruce** Phase 5.0 (bloque audits coûteux si CRITICAL) · **task-runner** Phase 3.1.5 (bloque wip→done si CRITICAL). Spec : `_shared/verify-protocol.md`.

## Plugins Officiels Anthropic

Référence : `_shared/plugins-protocol.md`. Clés : `/feature-dev` · `/simplify` · `/commit` · `/pr-review-toolkit:review-pr` · `/frontend-design` · `/claude-md-improver`.

## Skills (opt-in)

Tous les flags d'install + détails : @.claude/rules/install-reference.md

Skills clés :
- `/symbols` — LSP TypeScript (−40–74% tokens sur fichiers > 150L ; fallback `Read` si barrel)
- `/caveman` **(skill output)** — mode télégraphique per-agent/session, −79% tokens rapports (`caveman: true` ou `/caveman` — ≠ caveman-compress ≠ caveman-shrink)
- `/context-audit` — health score 0-100, détecte token waste
- `/tech-debt-audit` — audit 9 dimensions `file:line` → `TECH_DEBT_AUDIT.md`
- `/web-design-guidelines` — review UI code contre Vercel Web Interface Guidelines
- `modern-web-guidance` (GoogleChrome + Edge, Apache-2.0) — référentiel d'APIs web modernes (View Transitions, container queries, `:has()`, anchor positioning, CWV) ; pousse les APIs plateforme récentes vs workarounds legacy ; `ulk skills update`. Hints : brique (frontend/01), frontend-qa (02), visual-auditor (03), perf-auditor (07). ≠ web-design-guidelines (review code) ≠ web-platform-guidelines (référentiel WCAG)
- `/visual-explainer` — HTML Mermaid + diff-review + slides → `~/.agent/diagrams/`
- `/ai-adoption` — part code IA via signaux git (0 API, local)
- `caveman-shrink` **(MCP proxy)** — −60% cache write descriptions `tools/list` MCP (≠ `/caveman` output skill)

Design : Figma skills `figma-*/` (opt-in `--with-figma-skills`) · Obsidian/kepano `kepano-*/` · Platform HIG (iOS/macOS/Android via `ulk skills update`) · `/hue` (design language generator) · `creative-director` + `design-md` (nexu-io/open-design, Apache-2.0) — suite open-source Claude Design : `creative-director` orchestre brief → directions visuelles → critique 5D (150 design systems) ; `design-md` génère design.md structuré ; pipeline **`/hue` → `design-md`** ; install : `ulk skills update`. Hints : stark (58), agathe (60), obiwan (61).
`/gstack` (garrytan/gstack, MIT, 103k★) — browser headless QA + équipe virtuelle 23 spécialistes (QA, security, review, release…) ; install : `npx skills add garrytan/gstack` ou `ulk skills update`. Hint : steve (27).
`pm-skills` (phuryn / Pawel Huryn, MIT) — marketplace de 68 skills PM / 9 plugins (canon Teresa Torres / Cagan / Savoia). **Cherry-pick au niveau plugin** : seuls `pm-product-discovery` (OST, assumption testing) + `pm-data-analytics` (A/B, cohortes rétention) comblent des trous — les 7 autres redondent obiwan (61) / marketing-maestro (36) / frodo (62) / shuri (01). Install : `/plugin marketplace add phuryn/pm-skills` puis `/plugin install pm-product-discovery pm-data-analytics`. Hint : obiwan (61) modes advise/audit.

Token optimization bundle : `--with-caveman-output-skill` · `--with-session-defaults` · `--with-context-mode` · `--with-caveman-shrink` · `--with-code-graph`.

## Concision — Anti-patterns

| Anti-pattern | Impact | Remplacement |
|-------------|--------|-------------|
| Préambule "Je vais faire X..." | +20–80 tok | Faire X directement |
| Résumé transitoire "J'ai fait X, je vais Y..." | +30–100 tok | Résultat + continuer |
| Récap final après commit/diff | +50–200 tok | [Rien — diff suffit] |
| Hedging "Il semblerait que..." | +10–30 tok | Assertion directe |

Exceptions obligatoires (jamais de compression) : décision archi (WHY) · erreur bloquante (`fichier:ligne`) · sécurité.
Outils : `/caveman` (skill output — mode télégraphique) · `rtk proxy <cmd>` (compression bash) · Référence : `_shared/base-rules.md` § Concision.

## Multi-LLM Support (V6)

`ulk export --target codex|gemini|mistral|all` — génère `AGENTS.md`, `GEMINI.md`, `.gemini/agents/`, `.vibe/agents/`.

| Alias | Claude Code | Codex | Gemini | Mistral |
|-------|-------------|-------|--------|---------|
| opus | claude-opus-4-8 | o3 | gemini-2.5-pro | mistral-medium-3-5 |
| sonnet | claude-sonnet-4-6 | gpt-4o | gemini-2.5-flash | mistral-small-3-1 |
| haiku | claude-haiku-4-5 | gpt-4o-mini | gemini-2.0-flash | mistral-nemo |

Limites : Codex (pas de Task tool, 32 KiB AGENTS.md) · Gemini (sous-agents parallèles) · Mistral Vibe (cloud remote agents). Protocole : `_shared/multi-provider-protocol.md`.

## Cloud Routines

`/schedule` ou agent `routine (53)`. Triggers recommandés : 2b3 daily 18h · godspeed weekly · sargeras Monday · ed209 monthly. Protocole : `_shared/routines-protocol.md`.

## Important Notes

- `package.json` at root is for workspaces (packages/*, site) — agents are dependency-free Markdown
- Agent Teams: experimental, `.claude/settings.local.json`
- Site: https://ulk.regrets.app — auto-deploy on `main` push
- Mastery tips: `_shared/claude-code-mastery.md`
- Upgrade: `git pull && ./install.sh`

<!-- vault:begin -->
## Knowledge Vault (auto-généré par lovecraft)

> Synthèse des entrées pertinentes de `docs/_memory/`. Dernière MAJ : 2026-05-23.
> Ne pas éditer manuellement — régénéré à chaque `lovecraft memory distribute`.

### 🔴 Lessons critiques (severity: critical)
- **[npm workspaces + peerDeps — conflit TypeScript silencieux](docs/_memory/03-lessons/npm-workspaces-peerdeps-typescript-conflict.md)** — Dans un monorepo npm workspaces, `npm install` déclenche la résolution de tous les membres ; un `typescript@^6` dans un sous-package peut entrer en conflit avec le peerDep `typescript@^5` d'un autre — CI rouge chronique pendant des semaines.

### ⚠️ Lessons à retenir
- **[CI rouge chronique = signal mort](docs/_memory/03-lessons/ci-rouge-chronique-signal-mort.md)** — Un CI cassé masque toutes les vraies régressions ; traiter comme urgence P0 même si ça tourne en prod.
- **[Installateur Go — interface Installable + 6 types concrets](docs/_memory/03-lessons/installateur-go-interface-installable-6-types.md)** — `fsCopyFile` sans dryRun, `LoadCLIRegistry` fail-soft intentionnel, `compileAgents()` avant `createDirs()` — invariants critiques du CLI Go ulk.

### 🧩 Patterns recommandés
- **[CI hardening checklist — 4 lignes YAML à fort impact](docs/_memory/04-patterns/ci-hardening-checklist-4-lignes-yaml.md)** — Quatre ajouts minimalistes qui éliminent ~30% des runs inutiles et bloquent les jobs runaway.
- **[Wrapper Bash → Go CLI (pattern minimal)](docs/_memory/04-patterns/wrapper-bash-go-cli.md)** — 7 lignes : build local si binaire absent, exec propre, aucun PATH système requis.
<!-- vault:end -->
