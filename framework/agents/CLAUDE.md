# CLAUDE.md — agents/

Guidance for Claude Code when working in this directory.

## Overview

<!-- ulk:count:roster -->78<!-- /ulk:count --> specialized AI agent definitions for the ulk toolkit. Each agent is a Markdown file with YAML frontmatter defining a focused, autonomous sub-agent for Claude Code.

## Agent Definition Structure

```yaml
---
name: agent-name
description: What the agent does and when to use it
tools: Read, Glob, Grep, Bash, Write, Task
model: opus | sonnet        # see _shared/model-policy.md
phase: build                # define|plan|build|verify|review|ship|orchestrator
invocation: /ulk:name or "trigger phrase"
type: custom-command
---
```

Full spec: `.claude/rules/agents-authoring.md`

## Agent Registry

> Auto-generated — do not edit manually.

- **Machine-readable**: `registry.json` — <!-- ulk:count:roster -->78<!-- /ulk:count --> agents, full frontmatter
- **Human-readable**: `registry.md` — table by category
- **Regenerate**: `node framework/cheatheet/generate-registry.cjs`
- **Check counts (anti-dérive)**: `node framework/cheatheet/check-doc-counts.cjs` — vérifie que les counts d'agents dans la prose restent alignés sur le registry ; `--fix` pour resynchroniser. Chaque nombre est encadré d'un marqueur HTML-comment `ulk:count:<clé>` (clés : `roster` · `dur-amplifier`/`dur-mixed`/`dur-compensatory` · `model-opus`/`model-sonnet`/`model-haiku` · `next-id`). Câblé au hook pre-push. NE PAS marquer l'historique (CHANGELOG, `docs/audits/*`) ni les générés (`AGENTS.md`/`GEMINI.md`). Voir `docs/backlog/2026-07-04-feat-derive-agent-counts-from-registry`.

## Shared Protocols (_shared/)

| File | Purpose |
|------|---------|
| `base-rules.md` | Common rules, formats, scoring |
| `context-hygiene-protocol.md` | **5 mandatory rules**: `/rewind`, `/clear`, sub-agents, proactive `/compact`, session lock |
| `pacing-protocol.md` | **Pacing (rythme énergétique)** — respecter l'énergie de l'utilisateur (origine douleur/fatigue chronique, adopté par la communauté autiste). 5 règles : incréments digestes · points d'arrêt reprenables · anti boom-bust · prévisibilité · rythme fixé par l'humain (signal `pacing: low\|normal\|deep`). Pacing *humain* en miroir du pacing *machine* (hygiène de contexte). Hérité par `base-rules.md`, gardé par Gandalf (34) Phase 1.8. |
| `model-policy.md` | opus vs sonnet criteria + current assignment |
| `update-protocol.md` | Incremental doc updates (never full rewrite) |
| `context-protocol.md` | Inter-agent context passing (saves 3-10K tokens/agent) |
| `agent-teams.md` | Agent Teams coordination (experimental) |
| `dynamic-workflows-protocol.md` | **Dynamic Workflows** (Opus 4.8, CC ≥ 2.1.154) — script auto-orchestrant des dizaines→centaines de sous-agents hors conversation, vérification adversariale jusqu'à convergence (16 //, 1000 max/run, reprise). Activation : « crée un workflow… » ou mode `ultracode` (`/effort`). 3ᵉ palier de parallélisme au-dessus de subagents + Agent Teams. ⚠️ coût tokens élevé. |
| `subagent-handoff-protocol.md` | Échange brief/diff/rapport par fichiers (`.ulk/handoff/`) — le diff ne traverse jamais le contrôleur (token economy) |
| `subagent-ledger-protocol.md` | **Piste d'audit des sous-agents** (`ledger.sh` → `.ulk-reports/subagents.jsonl`) — qui a dispatché quoi/quel modèle/quel résultat. Auditabilité fluado-style, 0 token contrôleur. Lu par picsou (56), gandalf (34). |
| `workflows.md` | Invocation patterns by use case |
| `memory-protocol.md` | Vault loop: MEMORY.md → docs/_memory/ |
| `auditor-base.md` | Report template + scoring system |
| `plugins-protocol.md` | Official plugins delegation |
| `discovery-protocol.md` | Extended frontmatter spec |
| `phase-grid.md` | 6-phase grid + agent mapping |
| `cli-tools-protocol.md` | CLI > MCP priority — mentions `notesmd-cli`, `curl.md`, `defuddle`, `pandoc` (required/recommended) |
| `curl-md-protocol.md` | **URL → Markdown** : `curl.md` premier réflexe pour consultation/extraction web (depuis 2026-05-07). Remplace `WebFetch` et `defuddle parse <url>` |
| `mini-browser-protocol.md` | **CLI navigateur primaire** : `mb` premier réflexe pour toute interaction navigateur stateful (depuis 2026-05-14). Observe→act loop, fill heuristique, recording, audit one-shot. Coexiste avec shot-scraper (one-shot visuel/auth/PDF) et Obscura (scraping parallèle/CDP) |
| `obsidian-doc-protocol.md` | **Canonical format** for `docs/spec*`, `docs/todo.md`, `docs/_memory/` (Obsidian) + required CLIs |
| `faru-protocol.md` | Faru mode (git-native kanban): DOC_MODE detection, `docs/backlog/` card format, coexistence rule — Shuri 01, Task Runner 04, 2b3 08 |
| `design-source-protocol.md` | **Design source of truth** : `docs/design.md` (racine) + `docs/design-wireframe/<slug>/CARD.md` (cartes faru-style). Garante : Agathe (60). Hérité par Agathe, Stark, Agamotto, Brique, Visual-Auditor. |
| `verify-protocol.md` | **Spec ↔ code conformance** : matrice 3 dimensions (completeness/correctness/coherence) × 3 sévérités (CRITICAL/WARNING/SUGGESTION) ; pipeline 6 étapes ; graceful degradation selon sections présentes ; format rapport `docs/audits/verify-<slug>-<date>.md`. Hérité par Verify (65), câblé dans 2b3 Phase 4.7, Bruce Phase 5.0, task-runner Phase 3.1.5. Inspiré de `/opsx:verify` (OpenSpec / Fission-AI, MIT). |
| `review-gate-protocol.md` | **Review + simplify systématiques sur le diff** : profondeur adaptative par taille (XS/S → 1× `feature-dev:code-reviewer` · M → `/pr-review-toolkit:review-pr` · L/XL → `/feature-dev` Quality Review) ; simplify non bloquant (rollback sur casse) ; review bloquante sur 🔴 confiance ≥ high ; filet hook Stop opt-in (`--with-review-gate`). Câblé dans task-runner Phase 3.1.6, backstop 2b3 Phase 4/4.5, convention ad-hoc via `base-rules.md`. |
| `update-check-protocol.md` | **Daily update check** (propose-only) : binaire ulk (`self-update`) · agents+skills (`update`) · skills externes (`skills update`) · CLIs requises manquantes. Gated 1×/jour via `.claude/state/ulk-update-check.json`, pur shell (`framework/tools/hooks/update-check.sh`, 0 token). Pilote : Bruce (25) Phase 0.6. Install : `--with-update-check`. |
| `managed-agents-protocol.md` | Sessions cloud sans machine locale — Anthropic Managed Agents beta. Agents portés : ed209, sargeras, 2b3, ci-guard. Invocation : `ulk ma <agent> "<prompt>"`. |
| `auto-dream-protocol.md` | Consolidation mémoire REM-style : merge doublons (≥0.85), normalise horodatages, archive obsolètes (>90j), reconstruit 00-MOC.md. Déclenchement : 24h + ≥5 sessions. Sandbox stricte. |
| `worktree-protocol.md` | Isolation worktree (CC 2.1.49+) — écrire les rapports en chemin absolu via `MAIN_REPO=$(cd "$(git rev-parse --git-common-dir)/.." && pwd)`. Agents : vision (05), sargeras (45), ed209 (52), robocop (11). **+ Sessions interactives (#228)** : 1 session = 1 worktree sur repo multi-sessions — `ulk wt new/list/done`, hook opt-in `--with-worktree-guard`. |
| `context-manifest-protocol.md` | ULK-CM1 : frontmatter étendu `context_budget` + `loads_skills` + `mcp_cap_strategy`. Bruce calcule la somme avant routing pour prévenir le context rot. |
| `vibe-protocol.md` | Portabilité Mistral Vibe V7 : AGENTS.md (contexte, trusted folder requis) + `.vibe/agents/*.toml` générés depuis registry.json. Mapping outils/modèles (alias `-latest`), mode programmatique `vibe -p --output json`, matrice skills. |
| `anthropic-skills-protocol.md` | **Skills officielles Anthropic** (`anthropics/skills`, 17 skills, préfixe `anthropic-` en registry) installées en **global** via `ulk skills update` → disponibles à tous les agents. Catalogue + règles de coexistence (docx/pdf/pptx/xlsx vs pandoc, frontend-design vs hallmark, webapp-testing vs mb/shot-scraper). Référencé depuis `base-rules.md`. |
| `artifacts-protocol.md` | **Artifacts Claude Code** (capacité native, beta Team/Enterprise) : publier le travail d'une session comme page web live/versionnée/partageable via l'outil `Artifact`. Décision quand *proposer* un artifact (audit, walkthrough PR, incident, statut, dashboard, variations UX), coexistence (repo `.md` = source · `visual-explainer` = HTML local · `web-artifacts-builder`/`artifact-design` = authoring · natif = hébergé), sécurité (publier = action sortante, confirmation, pas de secrets). Hints : ed209 (52), sargeras (45), 2b3 (08), robocop (11), bruce (25), obiwan (61), picsou (56), verify (65), stark (58), strange (16). Référencé depuis `base-rules.md`. |
| `fable-mode-protocol.md` | **Discipline d'exécution étagée** (skill externe `fable-mode`, mrtooher, MIT — registry). Boucle sur les tâches multi-fichiers/sources/sessions : plan étagé écrit · délégation parallèle (1 niveau) · vérification failable par étape (jamais « ça a l'air bon ») · auto-critique sceptique (un flag non vérifié est une erreur). 3 variantes (inline / `fable-sonnet` / `fable-haiku`). Équivalent in-prompt léger des Dynamic Workflows ; complémentaire à verify (65) + benjamin (64). Porteurs : bruce (25), obiwan (61), blackemperor (18), thor (74), loki (75). |

## Workflow Templates (blueprints/ · bundles/)

Not agents — non-invocable workflow blueprints used by blackemperor (18) as reference:
- `blueprints/` — project archetypes (legacy-revival, mobile, saas)
- `bundles/` — agent bundles by stack (backend, frontend, mobile)

Both are deliberately excluded from `agents/registry.json` via `SKIP_DIRS` in `cheatheet/generate-registry.cjs`. This is intentional — they are not invocable agents.

## Quarantine (specials/)

`agents/specials/` is the quarantine zone for agents without a clear category. Currently empty.
Policy (ULK-072): an agent must not stay in `specials/` for more than 2 versions — either move it to an existing category or create a new one.

## Tool Usage

- **Read, Grep, Glob**: navigation and reading
- **Write, Edit**: file creation and editing
- **Bash**: commands (tests, linters, builds, git)
- **Task**: launching sub-agents
- **AskUserQuestionTool**: interactive input
- **mcp__linear__***: Linear API (brigitte)
- **notion CLI** (prioritaire): `brew install notion-cli` + `notion auth` — brigitte, bifrost — voir `_shared/notion-protocol.md`
- **mcp__notion__***: Notion API (fallback si CLI absent ou non-auth)
- **notesmd-cli** (required, gestion vault Obsidian sans app desktop): `brew tap yakitrak/yakitrak && brew install yakitrak/yakitrak/notesmd-cli` — privilégier pour `docs/spec*`, `docs/todo.md`, `docs/_memory/**` — voir `_shared/obsidian-doc-protocol.md`
- **curl.md** (required, URL → Markdown pour agents — premier réflexe consultation web depuis 2026-05-07): `curl -fsSL https://curl.md/install.sh | bash` (ou `npm install -g curl.md`) — **remplace `WebFetch` et `defuddle parse <url>`**. Usage : `curl.md <url>` ou `curl https://curl.md/<url>`. Voir `_shared/curl-md-protocol.md`.
- **defuddle** (recommended, fallback URL→Markdown si curl.md down + fichiers HTML locaux): `npm install -g defuddle`
- **pandoc** (required, conversions multi-format): `brew install pandoc` — à invoquer dès qu'un format non-Markdown est en jeu (`.docx`, `.pdf`, `.rst`, `.org`, `.epub`, `.tex`, `.odt`)
- **mb (mini-browser)** (required & primaire depuis 2026-05-14, CLI navigateur Unix pour agents): `npm install -g @runablehq/mini-browser` — **outil primaire pour toute interaction navigateur stateful** (login/form/multi-étapes, observe→act loop, recording, audit one-shot). Bootstrap : `mb-start-chrome` (lance Chrome avec `--remote-debugging-port=9222`, no-op si déjà lancé). Règle : *interactif → mb · one-shot visuel/auth/PDF → shot-scraper · scraping parallèle/CDP → obscura · texte d'URL → curl.md*. Voir `_shared/mini-browser-protocol.md`.
- **shot-scraper** (required, captures web visuelles + PDF + a11y exhaustif + auth interactif): `pip install shot-scraper && shot-scraper install`. Voir `_shared/shot-scraper-protocol.md`.
- **obscura** (required, headless browser Rust — scraping JS-rendered parallèle / CDP server): voir `_shared/obscura-protocol.md`.

## Model Distribution

- **opus** (<!-- ulk:count:model-opus -->22<!-- /ulk:count --> agents): orchestration complexe, analyse multi-fichiers, génération architectures, design system from-scratch, devil's advocate, killswitch destructif. See `_shared/model-policy.md`.
- **haiku** (<!-- ulk:count:model-haiku -->2<!-- /ulk:count --> agents): diagnostic structuré read-only (godspeed, gandalf) — output JSON/tableau, sans génération créative.
- **sonnet** (all others): tâches focalisées, audits ciblés, automation.

Never hardcode model versions — use aliases `fable` / `opus` / `sonnet` / `haiku` only. `fable` (Claude Fable 5, 2× le prix d'opus) est **session-only** (`/model fable`) — pas d'attribution frontmatter sans justification mesurée (`_shared/model-policy.md` § fable).

## File Outputs (standard)

> **Mode par défaut depuis 2026-05-18** : `faru` — chaque spec/task/kata est un dossier `docs/backlog/YYYY-MM-DD-TYPE-<slug>/CARD.md` (source narrative unique, pas de `SPEC.md` satellite). Le mode `obsidian` ci-dessous reste **legacy** pour les projets antérieurs.

| File | Generated by | Mode |
|------|-------------|------|
| `docs/backlog/YYYY-MM-DD-spec-<slug>/CARD.md` | shuri mode=spec | **faru** (défaut) |
| `docs/backlog/YYYY-MM-DD-task-<slug>/CARD.md` | task-runner, shuri mode=todo | **faru** (défaut) |
| `docs/backlog/YYYY-MM-DD-kata-<slug>/CARD.md` | shuri mode=todo, task-runner | **faru** (défaut) |
| `docs/backlog/YYYY-MM-DD-milestone-<slug>/CARD.md` + `<prefix>-milestones.md` | shuri mode=spec, bruce | **faru** (défaut) |
| `docs/07-spec/spec.md` | shuri mode=spec — Obsidian frontmatter + wikilinks (voir `_shared/obsidian-doc-protocol.md`) | obsidian (legacy) |
| `docs/spec.base` | shuri mode=spec — Obsidian Base agrégée (filtres + formules) | obsidian (legacy) |
| `docs/todo.md` | shuri mode=todo — Obsidian Kanban plugin format (`kanban-plugin: board`) | obsidian (legacy) |
| `CLAUDE.md`, `README.md` | shuri mode=sync | any |
| `docs/context.md` | friday mode=context | any |
| `docs/audits/sargeras-*.md` | sargeras (45) | any |
| `docs/audits/ed209-*.md` | ed209 (52) | any |
| `docs/audits/frodo-*.md` + `.json` | frodo (62) | any |
| `docs/audits/audit-{a11y,perf,seo,visual,marketing,frontend,landing}-*.md` | agents d'audit automatisés | any |
| `docs/reports/{astride,amiral,pre-release,claude-md-audit,audit-summary}-*.md` | reviews ponctuelles + blackemperor | any |
| `docs/api/` | happy (49) | any |
| `docs/apple-starter-kit/` | isaac (27) | any |
| `docs/android-starter-kit/` | andreide (48) | any |
| `docs/rewrite/` | strange (16) | any |
| `docs/design.md` | agathe (60) coordonne · stark (58) génère · agamotto (17) reverse — source de vérité design |
| `docs/design-wireframe/<slug>/CARD.md` | agathe oriente · stark + agamotto remplissent · brique enrichit (`status: implemented`) — cartes faru-style |
| `docs/design-wireframe/_index.md` | agathe / stark / agamotto — MOC des cartes |
| `docs/reports/agathe-orchestrate-*.md` | agathe (60) mode orchestrate |

### Convention `docs/audits/` vs `docs/reports/`

- **`docs/audits/`** — rapports d'audit automatisés et récurrents (datés, comparables entre eux). Générés par les agents de la catégorie `audit/` (sargeras, ed209, frodo) et par les auditeurs spécialisés (a11y, perf, seo, visual, khadgar, marketing).
- **`docs/reports/`** — rapports ponctuels, reviews custom, synthèses manuelles (astride, amiral, pre-release, claude-md-audit, blackemperor audit-summary).

## Configuration

MCP servers: configure in global Claude settings for Linear sync. Notion: CLI-first (`notion-cli`), MCP en fallback.
Agent Teams: requires `CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS=1`.

## Notes

- Agents gather information before generating output (AskUserQuestionTool)
- Stack detection drives agent behavior — see `_shared/stack-detection.md`
- Local sync (shuri) and external sync (brigitte) are SEPARATE
- Orchestrators inject `CONTEXTE PROJET:` to sub-agents (skips reconnaissance)
- Workflow patterns: `_shared/workflows.md`
