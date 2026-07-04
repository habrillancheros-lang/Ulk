---
doc-mode: faru        # faru | coexist | obsidian
---

# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**ulk** is an AI-assisted development toolkit — a monorepo of <!-- ulk:count:roster -->78<!-- /ulk:count --> agents for Claude Code (actifs) + 21 archivés dans `framework/agents/_archived/`.

- **framework/agents/** — Agent definitions (custom commands)
- **framework/packages/core** — Shared TypeScript library (parser, types, GitHub client)
- **framework/packages/status-board** — Project tracking dashboard
- **framework/schemas/** — JSON Schemas shared between JS/TS packages (todo, spec, project, dashboard, recettage)
- **framework/cheatheet/** — Doc generator (Node.js, no dependencies)
- **install.sh** — Wrapper 21 lignes → `ulk install` (Go CLI, `framework/cli/`)
- **framework/cli/** — CLI Go : installateur, modules typés, bundles CLI, `ulk install-deps`, `ulk check --impact`, `ulk dashboard` (TUI Bubble Tea + export HTML)
- **site/** — Site vitrine Arcana (Astro 7, statique, `https://ulk.regrets.app`)

## Essential Commands

```bash
node framework/cheatheet/generate-registry.cjs   # Regenerate framework/agents/registry.json + registry.md
node framework/cheatheet/generate-commands.cjs   # Regenerate commands/ from agents/ (auto-run by install.sh)
node framework/cheatheet/generate-credits.cjs    # Regenerate CREDITS.md
node framework/cheatheet/check-doc-counts.cjs    # Vérifie les counts d'agents dans la prose vs registry (--fix pour resync)
./install.sh                                     # Install agents (compile + run ulk install)
./uninstall.sh                                   # Remove installation
ulk install --audit-only                         # Audit pré-install → .ulk-reports/audit-<ts>.json
ulk clean [--dry-run]                            # Supprimer les fichiers orphelins
ulk skills list / update [--dry-run]             # External skills (framework/skills-sources.json)
ulk export --target codex|gemini|mistral|all     # Export context for multi-LLM CLIs
```

Options et community skills : @.claude/rules/install-reference.md

## Site Vitrine (site/)

Astro 7 statique — design system Arcana, 9 sphères, <!-- ulk:count:roster -->78<!-- /ulk:count --> fiches agents.

```bash
cd site
npm run dev       # Dev server http://localhost:4321
npm run build     # Build statique → site/dist/
npm run preview   # Preview du build
npm run gen       # Génère src/content/agents/** depuis framework/agents/registry.json (idempotent)
```

**Architecture site :**
- `src/data/spheres.ts` — **source de vérité** du mapping agents→sphères (9 sphères : souverains, oracles, forgerons, juges, scribes, gardiens, messagers, intendants, economes). Différent des catégories du registry — adaptation intentionnelle.
- `src/content/agents/<sphère>/<slug>/index.md` — contenu généré par `npm run gen`, ne pas éditer manuellement.
- `@registry` — alias Vite → `framework/agents/registry.json` (source de données)
- `@izo/hyperfocale` — intégration Astro custom (routing `/agents/[sphere]/[agent]/`, pagination)
- `src/components/` — `AgentCard`, `TarotCard`, `Badge`, `Icon`, `Navbar`
- `src/styles/global.css` — tokens design system Arcana

**Règle** : toute modification du roster d'agents → régénérer `registry.json` (`node framework/cheatheet/generate-registry.cjs`) **puis** `npm run gen` dans `site/`.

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

LLM-local: `apfel` — micro-tâches gratuites (Apple Intelligence on-device). Protocole : `_shared/local-llm-protocol.md`.
Faru (doc-mode par défaut) : `docs/backlog/YYYY-MM-DD-TYPE-SLUG/CARD.md`. Protocole : `_shared/faru-protocol.md`.
Mode documentaire : `faru` (défaut) · `coexist` · `obsidian` (legacy). Déclaré dans frontmatter `CLAUDE.md`.
MCP-only : Figma. CLI-first : Linear (`framework/tools/linear.sh`), Notion (`brew install notion-cli`).

Full registry: `framework/tools/cli-registry.json`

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

## Pacing (rythme énergétique)

Pendant **humain** de l'hygiène de contexte : répartir l'effort dans le temps pour éviter l'épuisement de l'**utilisateur** (origine douleur/fatigue chronique, adopté par la communauté autiste). 5 règles : incréments digestes · points d'arrêt reprenables · anti boom-bust · prévisibilité · rythme fixé par l'humain (signal `pacing: low|normal|deep`). Hérité par tous les agents (`base-rules.md`), gardé par `gandalf` (34) Phase 1.8. Référence : `_shared/pacing-protocol.md`.

## Concision — Anti-patterns

| Anti-pattern | Impact | Remplacement |
|-------------|--------|-------------|
| Préambule "Je vais faire X..." | +20–80 tok | Faire X directement |
| Résumé transitoire "J'ai fait X, je vais Y..." | +30–100 tok | Résultat + continuer |
| Récap final après commit/diff | +50–200 tok | [Rien — diff suffit] |
| Hedging "Il semblerait que..." | +10–30 tok | Assertion directe |

Exceptions obligatoires (jamais de compression) : décision archi (WHY) · erreur bloquante (`fichier:ligne`) · sécurité.
Outils : `/caveman` (skill output — mode télégraphique) · `rtk proxy <cmd>` (compression bash) · Référence : `_shared/base-rules.md` § Concision.

## Verify — Spec ↔ Code Conformance

`/ulk:verify` (agent 65) — matrice Completeness × Correctness × Coherence × 3 sévérités (🔴 CRITICAL / 🟠 WARNING / 🟡 SUGGESTION).

Câblage : **2b3** Phase 4.7 (non-bloquant) · **bruce** Phase 5.0 (bloque audits coûteux si CRITICAL) · **task-runner** Phase 3.1.5 (bloque wip→done si CRITICAL). Spec : `_shared/verify-protocol.md`.

## Review & Simplify Gate

Review + simplification systématiques sur le **diff** (jamais le repo). Profondeur adaptative : XS/S → 1× `feature-dev:code-reviewer` · M → `/pr-review-toolkit:review-pr` · L/XL → Quality Review de `/feature-dev`.

Câblage : **task-runner** Phase 3.1.6 (gate dur wip→done) · **2b3** Phase 4.5 (backstop checkpoint) · convention **base-rules** (édition ad-hoc) · filet hook Stop opt-in (`--with-review-gate`). Spec : `_shared/review-gate-protocol.md`.

## Plugins Officiels Anthropic

Référence : `_shared/plugins-protocol.md`. Clés : `/feature-dev` · `/simplify` · `/commit` · `/pr-review-toolkit:review-pr` · `/frontend-design` · `/claude-md-improver`.

## Artifacts (Claude Code natif)

Capacité **native** (beta, orgs Team/Enterprise) : publier le travail d'une session comme **page web live, versionnée, partageable dans l'org** via l'outil `Artifact` (aucun install). Les agents à livrables (ed209 52, sargeras 45, 2b3 08, robocop 11, bruce 25, obiwan 61, picsou 56, verify 65, stark 58, strange 16) **proposent** un artifact **en plus** du rapport `.md` — la vérité repo reste le Markdown versionné. Publier = action sortante (confirmer, pas de secrets). Coexistence : `visual-explainer` (HTML local) · `web-artifacts-builder`/`artifact-design` (authoring) · natif (hébergé). Protocole : `_shared/artifacts-protocol.md`.

## Agent System

Primary entry: `/ulk:bruce` (or `"bruce"`) — auto-detects project state, orchestrates all agents.

Pivot agents (prochain #: **<!-- ulk:count:next-id -->81<!-- /ulk:count -->**) — catalogue complet : `framework/agents/registry.json` + `registry.md` :

| # | Agent | Rôle |
|---|-------|------|
| 00 | godspeed | Diagnostic haiku |
| 01 | shuri | Docs pipeline |
| 04 | task-runner | Execute tasks from backlog |
| 08 | 2b3 | Checkpoint + commit |
| 11 | robocop | Error/CI fix |
| 18 | blackemperor | Multi-mode orchestrator |
| 25 | bruce | Orchestrateur principal |
| 34 | gandalf | Context health haiku |
| 45 | sargeras | 10-axis audit |
| 47 | lovecraft | Memory vault |
| 50 | tony | Stack + archi |
| 52 | ed209 | Security audit OWASP |
| 58 | stark | Designer en chef |
| 60 | agathe | DA design system |
| 61 | obiwan | Chief Product Officer |
| 65 | verify | Spec ↔ code conformance |
| 74 | thor | Pipeline overnight |
| 75 | loki | Explorateur overnight |

Agent models: **opus+xhigh** (orchestrateurs, audits lourds) · **haiku+low** (godspeed 00, gandalf 34) · **sonnet** (tous les autres). **fable** (Claude Fable 5, tier au-dessus d'opus, 2× prix) : session-only via `/model fable` — jamais en frontmatter sans justification mesurée. Session recommandée : `/model opus`. **Ne pas** utiliser `CLAUDE_CODE_SUBAGENT_MODEL`. Référence : `_shared/model-policy.md` · authoring : `.claude/rules/agents-authoring.md`.

**Durabilité agents** (frontmatter `durability:` — *See, Act, Correct*, Wulveryck) — chaque agent est classé **amplificateur** (gagne en valeur quand le modèle progresse → `KEEP`), **compensateur** (contourne une limite actuelle → dette transitoire, `sunset_when` requis) ou **mixed**. Roster actuel : <!-- ulk:count:dur-amplifier -->75<!-- /ulk:count --> amplificateurs / <!-- ulk:count:dur-mixed -->2<!-- /ulk:count --> mixed / <!-- ulk:count:dur-compensatory -->1<!-- /ulk:count --> compensateur (<!-- ulk:count:roster -->78<!-- /ulk:count --> agents). Rejouer l'audit à chaque sortie de modèle (kata `2026-06-05-kata-agent-durability-audit`). Réf : `_shared/model-policy.md` § Durabilité · `docs/audits/durability-2026-06-05.md`.

**Archivage (2026-06-09)** : 21 agents archivés dans `framework/agents/_archived/` (traîne morte epic consolidation-maturité v7). Fusions : picsou (56) = ex-killbill + ex-picsou (26) ; benjamin (64) absorbe rodin (46). Agents persona préservés (alex 59, astride 40, brigitte 24). Rapports : `docs/audits/archivage-roster-2026-06-09.md` + `archivage-justifications-2026-06-09.md`.

## Performance & Token Economy

**Session lock** — cache hit = 0.1× ; cache write = 1.25× (TTL 5 min). Settings :
```json
{ "env": { "CLAUDE_CODE_DISABLE_1M_CONTEXT": "1", "CLAUDE_AUTOCOMPACT_PCT_OVERRIDE": "80" } }
```
Activation : `./install.sh --with-session-defaults`.

**Effort** : `/effort low` (mécanique) · `medium` · `high` (défaut Opus 4.8) · `xhigh` (tâches longues) · `/effort` → `ultracode` (xhigh + Dynamic Workflows). Référence : `_shared/model-policy.md`.

**Dynamic Workflows** (Opus 4.8, CC ≥ 2.1.154) — dizaines→centaines de sous-agents hors conversation (16 //, 1000 max/run). Déclenchement : *« crée un workflow… »* ou `ultracode`. ⚠️ coût élevé. Protocole : `_shared/dynamic-workflows-protocol.md`.

**PDF** : `pdftotext "$1" -` (texte brut → stdout) > `Read`.
**Fast mode** (`/fast`) — 2,5× plus rapide, 3× moins cher ($10/M input · $50/M output).
**Context Manifest** — frontmatter agent pour déclarer budget + dépendances. Spec : `_shared/context-manifest-protocol.md`.

## Skills (opt-in)

Tous les flags d'install + détails : `.claude/rules/install-reference.md` · `ulk skills list`

**Skills officielles Anthropic** (`anthropics/skills`, 17, registry préfixe `anthropic-`) installées en **global** via `ulk skills update` → disponibles à **tous les agents** (docx/pdf/pptx/xlsx · frontend-design · mcp-builder · skill-creator…). Protocole : `_shared/anthropic-skills-protocol.md`.

Skills essentielles :
- `/symbols` — LSP TypeScript (−40–74% tokens sur fichiers > 150L)
- `/caveman` — mode télégraphique −79% tokens rapports
- `/context-audit` — health score 0-100
- Token optimization bundle : `--with-caveman-output-skill` · `--with-session-defaults` · `--with-context-mode` · `--with-caveman-shrink` · `--with-code-graph`

## Multi-LLM Support (V6)

`ulk export --target codex|gemini|mistral|vertex|all` — génère `AGENTS.md`, `GEMINI.md`, `.gemini/agents/`, `.vibe/agents/`, `VERTEX.md`.

| Alias | Claude Code | Codex | Gemini / Vertex AI | Mistral |
|-------|-------------|-------|---------------------|---------|
| fable | claude-fable-5 | o3 *(fallback)* | gemini-2.5-pro *(fallback)* | mistral-medium-3-5 *(fallback)* |
| opus | claude-opus-4-8 | o3 | gemini-2.5-pro | mistral-medium-3-5 |
| sonnet | claude-sonnet-4-6 | gpt-4o | gemini-2.5-flash | mistral-small-3-1 |
| haiku | claude-haiku-4-5 | gpt-4o-mini | gemini-2.0-flash | mistral-nemo |

Vertex AI : mêmes model IDs, auth via ADC (`gcloud auth application-default login`) — pas de `GEMINI_API_KEY`. Voir `VERTEX.md` généré par `--target vertex`.
Protocole : `_shared/multi-provider-protocol.md`.

## Cloud Routines

`/schedule` ou agent `routine (53)`. Triggers recommandés : 2b3 daily 18h · godspeed weekly · sargeras Monday · ed209 monthly. Protocole : `_shared/routines-protocol.md`.

## Important Notes

- `package.json` at root is for workspaces (packages/*) — agents are dependency-free Markdown
- Agent Teams: experimental, `.claude/settings.local.json`
- Mastery tips: `_shared/claude-code-mastery.md`
- Upgrade: `git pull && ./install.sh`
- Knowledge vault : `docs/_memory/` (auto-généré par lovecraft, ne pas éditer ici)
- Alignement **AIDD** (Manifeste AI-Driven Development, ai-driven-development.org) : audité 13/16 iso — `docs/audits/aidd-alignment-2026-07-04.md`
- Budget cible CLAUDE.md : < 2 500 tokens (hors @-imports). Garder `## Agent System` borné aux pivots, `## Skills` borné aux essentielles — le catalogue complet est dans install-reference.md + registry.md.

<!-- vault:begin -->
<!-- vault:end -->
