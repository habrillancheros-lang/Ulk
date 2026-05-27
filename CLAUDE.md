# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**ulk** is an AI-assisted development toolkit — a monorepo of 94 specialized AI agents for Claude Code.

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
node framework/cheatheet/generate-registry.cjs     # Regenerate framework/agents/registry.json + registry.md
node framework/cheatheet/generate-commands.cjs     # Regenerate commands/ from agents/ (auto-run by install.sh)
node framework/cheatheet/generate-credits.cjs      # Regenerate CREDITS.md + site/src/data/credits.json (sources: cli-registry.json, skills-sources.json, community-skills SKILL.md, framework/credits/credits-manual.json, CHANGELOG.md)
./install.sh                              # Install agents (compile + run ulk install)
./install.sh --with-vps --with-teams     # With VPS + Agent Teams
./uninstall.sh                            # Remove installation
./framework/tools/check-tools.sh                   # CLI + Skills diagnostic
./install.sh --uninstall                  # Désinstaller
ulk install --audit-only                  # Audit pré-install → .ulk-reports/audit-<ts>.json (sans écrire dans ~/.claude)
ulk clean                                 # Supprimer les fichiers orphelins (agents/skills renommés ou supprimés)
ulk clean --dry-run                       # Lister les orphelins sans supprimer
ulk skills list                           # Lister les sources externes déclarées (framework/skills-sources.json)
ulk skills update                         # Fetch/refresh toutes les skills externes via npx skills add
ulk skills update --dry-run              # Simuler sans installer
./install.sh --with-statusline            # Statusline ulk (cwd · modèle · ctx% · P0 Kanban · git hash)
ulk export --target all                   # Export context files pour Codex CLI + Gemini CLI + Mistral Vibe
ulk export --target codex|gemini|mistral  # Export ciblé (+ --output <dir> --dry-run)
```

Options et community skills : @.claude/rules/install-reference.md

## CLI Tools

**Priority rule**: CLI available → use it (0 tokens). No CLI + MCP configured → use MCP. Neither → inform user.

Key CLIs: `gh` (GitHub), `vercel` (deploy), `neonctl` (DB), `gws` (Google), `resend` (email), `rtk` (token compression), `notesmd-cli` (vault Obsidian), `curl.md` (URL → Markdown, premier réflexe consultation web), `defuddle` (HTML local / fallback URL), `pandoc` (conversions de format), `mb` (mini-browser — **CLI navigateur primaire pour toute interaction stateful**), `shot-scraper` (captures web visuelles, PDF, a11y exhaustif, auth), `obscura` (headless browser Rust — scraping/JS eval/CDP parallèle).
Règle de routage navigateur : *texte d'une URL → `curl.md` · interaction stateful (login/form/multi-étapes) → `mb` · one-shot visuel/PDF/a11y/auth → `shot-scraper` · scraping parallèle ≥ 5 URLs ou serveur CDP → `obscura`.*

| CLI | Priorité | Rôle | Protocole |
|-----|----------|------|-----------|
| `curl.md` | required | URL → Markdown, 1er réflexe web | `_shared/curl-md-protocol.md` |
| `mb` | required | navigateur stateful (primaire) | `_shared/mini-browser-protocol.md` |
| `shot-scraper` | required | captures visuelles / PDF / a11y / auth | `_shared/shot-scraper-protocol.md` |
| `obscura` | required | scraping JS-rendered / CDP parallèle | `_shared/obscura-protocol.md` |
| `notesmd-cli` | required | vault Obsidian sans app desktop | `_shared/obsidian-doc-protocol.md` |
| `defuddle` | recommended | fallback URL + HTML local | skill `kepano-defuddle` |
| `pandoc` | required | conversions multi-format | `_shared/obsidian-doc-protocol.md` |
| `rtk` | required | compression sortie commandes verbose | `RTK.md` |

Détail install/usage : `@.claude/rules/install-reference.md`

LLM-local: `apfel` **(optionnel, macOS Apple Silicon)** + `ollama qwen3.6:35b-a3b-mlx-bf16` **(optionnel)** — micro-tâches gratuites (classification, commit message, extraction tags). Protocole : `framework/agents/_shared/local-llm-protocol.md` · helpers : `framework/tools/llm-local.sh`.
Faru : `faru` **(mode par défaut ulk depuis 2026-05-18, kanban git-natif agent-first)** — *une spec = un dossier = un `CARD.md`*. Chaque carte vit dans `docs/backlog/YYYY-MM-DD-TYPE-SLUG/CARD.md`. La spec narrative tient **entièrement dans CARD.md** (pas de fichier `SPEC.md` satellite — si > 300 lignes, scinder en cartes liées par wikilinks). Board web live (`faru`, localhost:3000) optionnel, `autoSync: false` par défaut (les commits restent contrôlés par Bruce/2b3/task-runner), dispatch natif vers agents Claude, dojo scheduler cron. Install : `./install.sh` provisionne automatiquement `docs/backlog/`, ajoute `doc-mode: faru` à `CLAUDE.md` et tente `npm install -g github:fluado/faru`. Protocole : `framework/agents/_shared/faru-protocol.md`.
Mode documentaire (`doc-mode:` dans le frontmatter de `CLAUDE.md`) — valeurs : `faru` (défaut, tout dans `docs/backlog/`) · `coexist` (transition : tasks session → `docs/todo.md`, specs/kata → `docs/backlog/`) · `obsidian` (legacy, projets antérieurs avec `docs/07-spec/spec.md` + `docs/todo.md`). Auto-détection : `docs/backlog/` présent → `faru` · `docs/07-spec/spec.md`/`docs/spec.md`/`docs/todo.md` détectés sans backlog → `obsidian` (Shuri propose la migration via `shuri mode=refactor`) · projet vierge → `faru`. Opt-out à l'install : `./install.sh --without-faru` (reste en mode obsidian).
MCP-only: Figma (pas de CLI viable). Linear: CLI-first (`framework/tools/linear.sh`). Notion: CLI-first (`notion` via `brew install notion-cli`).

Full registry: `framework/tools/cli-registry.json` · Skills: `~/.claude/skills/ulk-*/` · `swift-*/` · `flutter-*/`

## Agent System

Primary entry: `/ulk:bruce` (or `"bruce"`) — auto-detects project state, orchestrates all agents.

Key agents: **Bruce (25)** orchestrateur clé de voûte — *Banner Masterpiece* (ULK-258, 2026-05-04) : génie scientifique reconverti en super PM, décompose avant d'agir, triple questionnement *pourquoi/risques/impact aval* avant chaque phase, vérification livrables sous-agents sur 4 critères (scope/complétude/cohérence/aval), **Banner Mode** sur signaux critiques (audit 🚨, scope creep, sécu, contexte > 80%), route les 94 agents sans orphelin · Godspeed (00) diagnostic · Shuri (01) docs pipeline · Task Runner (04) · 2b3 (08) checkpoint · Robocop (11) error fix · Blackemperor (18) multi-mode · Sargeras (45) 10-axis audit · Rodin (46) Socratic · Tony (50) engineer-in-chief (brief → stack + archi + timing) · Strange (16) reverse doc + **prompt reverse-engineering** · ED-209 (52) security audit · **Routine (53)** cloud routine architect · **CI Guard (54)** CI/CD auto-fix · **Context Audit (55)** token waste + health score · **Killbill (56)** cost killer + killswitch Vercel/GitHub/Neon (+ mode `detach-github` server-side : Actions/Dependabot/scanning/webhooks via `gh api`, audit délégué à cutkiller 51 mode `detach-github`) · **Xavier (57)** vérificateur de contexte de travail (comptes/machine/restrictions) · **Stark (58)** designer en chef (brief/marque/URL → design system complet via Hue) · **Alex (59)** conseiller-auditeur musitech (Laravel + IA + APIs musicales) · **Agathe (60)** DA garante du goût, du design system, de la mise en page (review/conseil/garante) · **Mathieu (61)** Senior Product Strategist (audit/advise/llm-integration/roadmap — strate produit/business/UX, complémentaire à Tony et Stark) · **Frodo (62)** auditeur générationnel (5 cohortes Boomers→Gen Alpha × 5 dimensions UX, code + rendu, skill canonique `docs/generational-audit/`) · **Jean-Claude (63)** agent support virtuel — triage et réponse aux issues depuis Claude Code (GitHub Issues via `gh` + Linear via `linear.sh`/MCP) · **Benjamin (64)** devil's advocate & DD lens — frère d'Alex (59), pensée à contre-courant systématique (bleu→rouge, monolithe→micro-services, SaaS→hardware layer) ; invoqué par Tony (50) Phase 3 pour forcer une deuxième opinion structurée ; modes : challenge (contre-argument + alternative concrète) et dd (investor/due diligence lens) · **Verify (65)** spec ↔ code conformance — matrice 3 dimensions (completeness × correctness × coherence) × 3 sévérités (CRITICAL/WARNING/SUGGESTION) ; câblé dans 2b3 Phase 4.7 (non-bloquant), Bruce Phase 5.0 (bloque les audits coûteux si CRITICAL), task-runner Phase 3.1.5 (gate pre-done avec override-avec-motif) ; mode Faru + obsidian legacy ; inspiré de `/opsx:verify` (OpenSpec/Fission-AI, MIT) · **Harper (66)** adversarial review agent · **minitel (67)** UX Writer — microcopy/voice & tone (modes write/audit/voice/localize), s'appuie sur la skill externe `ux-writing` (4 standards : Purposeful/Concise/Conversational/Clear), persona composite reader-first (Lille), complémentaire à Agathe (60) — duo mots + image ; rapports `docs/audits/minitel-*.md` + voice chart `docs/voice.md` · **doc-reset (68)** audit et réparation documentaire — vérifie spec/backlog, todo.md Kanban, CLAUDE.md sections, liens morts ; mode `--fix` pour corrections minimales non-destructives ; complémentaire à Strange (reverse doc) et Shuri (génération) · **feedback-loop (69)** méta-analyse patterns d'échec inter-sessions — consomme `accountability.jsonl` + git log, détecte commits revertés / robocop-après-agent / edit loops / sessions abandonnées, score /10 par agent, mode `--patch` pour PR ciblés sur les prompts défaillants · **Georges (71)** réalisateur de vidéos IA — produit des vidéos AI-native (tutoriels, démos, showcases) via le `claude-code-video-toolkit` (digitalsamba, MIT) ; stack Remotion + Qwen3-TTS/ElevenLabs + ACE-Step + FLUX/LTX/SadTalker + Playwright ; pipeline setup→plan→script→assets→review→design→audio→sync→render ; dégradation gracieuse (full AI / Remotion-only / scénariste) ; multi-plateforme ; complémentaire à visual-auditor (03, screenshots) et marketing-maestro (36, stratégie showcase)

Agent folders: `orchestrators/` · `docs/` · `audit/` · `session/` · `mobile/` · `sync/` · `routines/` + `analyze/` · `deploy/` · `test/` · `frontend/` · `vps/` · `specials/` (quarantaine, vide)

Agent numbering: numéros globaux préservés (71 = georges, 70 = skills-radar, 69 = feedback-loop, 68 = doc-reset), prochain: **72**. Registry: `framework/agents/registry.json` (auto-généré via `node framework/cheatheet/generate-registry.cjs`).

Agent phases (frontmatter `phase:`): define · plan · build · verify · review · ship · orchestrator. Grille complète: `framework/agents/_shared/phase-grid.md`.

Agent models & effort (frontmatter `model:` + `effort:`, depuis 2026-05-07) :
- **20 agents `model: opus` + `effort: xhigh`** : orchestrateurs (bruce, blackemperor, lovecraft, tony, mathieu), audits exhaustifs (sargeras, ed209, agathe, frodo, killbill), génération specs/archi (strange, agamotto, happy, steve, fluke, stark), session lourde (robocop, rodin, benjamin, frontend-orchestrateur).
- **3 agents `model: haiku` + `effort: low`** : godspeed (00), gandalf (34), tools-checker (43) — scanners read-only, output structuré.
- **64 agents `model: sonnet`** (sans `effort:` → défaut `high`) : tâches focalisées, audits ciblés.
- **Session Claude Code recommandée** : `/model opus` (Bruce orchestre hors plan mode — `opusplan` dégrade la qualité). `opus[1m]` si gros codebase et plan Max/Team/Enterprise.
- **Variable interdite** : `CLAUDE_CODE_SUBAGENT_MODEL` (écraserait les `model:` frontmatter de tous les sous-agents).

Référence canonique : `framework/agents/_shared/model-policy.md` · authoring rules : `.claude/rules/agents-authoring.md`.

## Managed Agents (Anthropic beta)

Sessions Claude Code cloud sans machine locale. Activation : `./install.sh --with-managed-agents`.

**Agents disponibles** (portés dans `framework/managed-agents/orchestrators/`) :
`ed209` · `sargeras` · `2b3` · `ci-guard` · `lovecraft-memory-capture`

**Invocation CLI** : `ulk ma <agent> "<prompt>"` — charge l'AGENT_ID depuis `.ulk/managed-agents/ids.json`, crée une session SSE, streame la sortie.

```bash
ulk ma sargeras "Audit le repo ulk — 10 axes, rapport dans docs/audits/"
ulk ma ed209 "Audit sécurité framework/agents/ — OWASP top 10"
ulk install --audit-only --with-managed-agents   # → .ulk-reports/ma-audit-<ts>.json
```

**Trigger handlers** : `framework/managed-agents/triggers/cron-daily.ts` (Vercel/Lambda schedule) · `webhook-github.ts` (check_run GitHub event).

Protocole complet : `framework/agents/_shared/managed-agents-protocol.md`

## Accountability (Audit Trail)

Audit trail unifié des mutations agents (Edit · Write · MultiEdit · NotebookEdit · Bash) → `<projet>/.ulk-reports/accountability.jsonl`. Activation : `./install.sh --with-accountability` (PostToolUse hook, opt-in, gitignored).

Le même hook journalise les lectures (`Read`) **séparément** dans `<projet>/.ulk-reports/read-coverage.jsonl` pour mesurer le ratio **doc loadable / doc effectivement lue** (inspiré de `nav-stats`, ULK-280). Le principe "mutations only" du journal de gouvernance reste intact — c'est un journal frère.

Lecture :

```bash
./framework/tools/accountability-report.sh [--since YYYY-MM-DD] [--tool Edit] [--file <pat>] [--json]
./framework/tools/accountability-report.sh --read-coverage [--since YYYY-MM-DD] [--file <pat>] [--json]
```

Consommateurs prévus : Killbill (56) cost correlation · Gandalf (34) drift detection + token waste via read-coverage · Sargeras (45) base factuelle audit · ED-209 (52) écritures suspectes · 2b3 (08) résumé checkpoint · mathieu (61) métriques produit · `/context-audit` global coverage ratio.

Spec complète : `framework/accountability/protocol.md`

## Context Mode (token optimization)

Hook PostToolUse opt-in qui intercepte les outputs > 2 000 tokens (`Bash`, `mcp__github__*`) et les stocke dans `~/.claude/state/context-mode.sqlite`, retournant un pointeur compact `[context-mode#<id>]`. Activation : `./install.sh --with-context-mode`. Économie estimée : **-$8 à -$24/mois** sur les output tokens (cf. `docs/research/spike-context-mode.md`). Requiert `python3` + `sqlite3` (présents par défaut macOS/Linux).

Skill `/context-mode` (installée avec `--with-context-mode`) : `query <id>` · `list [--limit N] [--tool X]` · `stats` · `purge [--older-than Nd|--all]` — lit directement la DB SQLite via `sqlite3`.

## Daily Update Check (Bruce Phase 0.6)

À la **première invocation de Bruce dans la journée**, vérification **propose-only** des mises à jour disponibles : binaire ulk (`ulk self-update --check`) · agents + skills bundlées (`ulk update --check`) · skills externes (`ulk skills update --dry-run`) · CLIs `required` manquantes (probe `command -v` → `ulk install-deps --recommended`). Le check est fait en **pur shell** (`framework/tools/hooks/update-check.sh`, **0 token Claude**), gated **1×/jour calendaire** via `.claude/state/ulk-update-check.json`. Bruce affiche le résumé et **propose** les commandes — rien n'est jamais appliqué sans accord. Silencieux quand tout est à jour ou si `ulk`/le script sont absents.

**Activé par défaut** (`./install.sh` copie le script dans `~/.claude/hooks/`) — opt-out : `--without-update-check`. Sans le script, Bruce dégrade en fallback inline best-effort. Subcommands : `update-check.sh tick|force|status|reset`. Protocole : `framework/agents/_shared/update-check-protocol.md`.

## Memory

9 agents with persistent memory via `.claude/agents/` + `memory: local`. Stored in `~/.claude/agent-memory-local/<agent>/`.

Orchestrators pass `CONTEXTE PROJET:` blocks to sub-agents (saves 3-10K tokens/agent).

State files (format Obsidian canonique depuis 2026-04-29 — voir `framework/agents/_shared/obsidian-doc-protocol.md`) :
- `docs/07-spec/spec.md` — spec narrative (frontmatter Obsidian + wikilinks + callouts)
- `docs/spec.base` — vue agrégée Obsidian Base (filtres + formules + groupBy)
- `docs/todo.md` — board kanban format plugin Obsidian Kanban (mgmeyers/obsidian-kanban) : `kanban-plugin: board` + `## Colonne` + `- [ ]` carte
- `docs/design.md` — **mémoire graphique racine, source de vérité unique du design** (frontmatter Obsidian + tokens + wikilinks vers cartes). Voir section *Design Source of Truth* ci-dessous.
- `docs/design-system/` — artefacts générés (design-model.yaml, SKILL.md, previews HTML)
- `CLAUDE.md` — ce fichier

## Design Source of Truth (depuis 2026-05-05)

**Mémoire graphique du projet** : `docs/design.md` est la source de vérité **unique** du design (tokens, palette, typographie, philosophie, anti-patterns). Elle est complétée par `docs/design-wireframe/` — un dossier de **cartes** (faru-style, une par page / composant / layout / flow).

```
docs/
├── design.md                           ← source de vérité racine (édité main)
├── design-wireframe/
│   ├── _index.md                       ← MOC (index des cartes)
│   ├── page-landing/CARD.md            ← carte page
│   ├── component-button/CARD.md        ← carte composant
│   └── layout-shell/CARD.md            ← carte layout
└── design-system/<name>/               ← artefacts générés (regénérables)
    ├── design-model.yaml
    ├── <name>-design/SKILL.md
    └── *.html (previews)
```

**Avantage** : pour faire évoluer le design, on remplace `docs/design.md` (et on régénère les cartes via les agents) — chaque carte décrit l'anatomie d'un élément en wireframe + tokens utilisés, donc l'évolution se fait sans perdre la décomposition.

**Garante** : **Agathe (60)** orchestre les agents design (Stark, Agamotto, Brique, Visual-Auditor) autour de `docs/design.md`. Tout agent qui touche au design **DOIT** :
1. Lire `docs/design.md` avant toute génération/modification
2. Mettre à jour `docs/design.md` (`## Changelog` + sections concernées) ET la(les) carte(s) touchée(s) — incrémental, jamais réécriture totale
3. Logger `YYYY-MM-DD · <agent> · <one-line>` dans `## Changelog`

**Bootstrap** :
- `docs/design.md` absent + Figma fourni → **Agamotto (17)** crée le fichier en reverse
- `docs/design.md` absent + brief/marque/URL → **Stark (58)** crée en from-scratch (via Hue)
- `docs/design.md` absent + demande de code (Brique) → **Brique BLOQUE** et invoque Agamotto/Stark (économie tokens : pas de code à réécrire)

**Token economy** : chaque agent design déclare `loads_files: docs/design.md` + `context_budget` dans son frontmatter. Lecture sélective des artefacts (uniquement ceux concernés par la requête).

Référence canonique : `framework/agents/_shared/design-source-protocol.md`

### Knowledge Vault Loop (Obsidian-compatible)

Cross-session memory via Obsidian-compatible vault. Four commands on `lovecraft (47)`:

- **`lovecraft memory capture`** — `MEMORY.md` (project root) → `docs/_memory/<category>/` (delegates to obsidian-vault 39)
- **`lovecraft memory distribute`** — `docs/_memory/` → `CLAUDE.md` block `<!-- vault:begin -->...<!-- vault:end -->` (delegates to shuri 01 mode=sync)
- **`lovecraft memory surface`** — read-only summary for godspeed/bruce/gandalf
- **`lovecraft memory dream`** — **(AUTO-DREAM)** REM-style consolidation cycle : merge doublons (≥ 0.85), normalise horodatages relatifs en dates absolues, archive obsolètes (> 90j + non-référencées), promeut patterns récurrents en règles, reconstruit `00-MOC.md`. Sandbox d'écriture stricte. Capture écrit, dream nettoie.

Auto-integration: 2b3 (Phase 5.7) captures, godspeed (Phase 1.5) surfaces, gandalf (Phase 5) audits health.

Opt-in hooks: `./install.sh --with-memory-loop` copies `.claude/hooks-examples/memory-loop.json` (manual merge into `~/.claude/settings.json` required).

Spec: `framework/agents/_shared/memory-protocol.md` · Auto Dream : `framework/agents/_shared/auto-dream-protocol.md`

### Auto Dream — Memory Consolidation (REM-style, depuis 2026-05-07)

Cycle de consolidation mémoire inspiré du sommeil REM, complémentaire à la boucle capture/distribute/surface. Inspiré d'Anthropic *Auto Dream* (Claude Code v2.1.83+, feature flag) et du papier *Sleep-time Compute* (UC Berkeley).

**Problème résolu** : sur la durée, `docs/_memory/` accumule du bruit, des contradictions, des doublons, des horodatages relatifs périmés, des index pourris. Sans nettoyage, Claude lit du contenu désuet et prend des décisions sur cette base. **Capture écrit, dream nettoie.**

**Déclenchement automatique** : hook `SessionStart` qui incrémente un compteur de sessions et déclenche un cycle en arrière-plan (`& disown`) quand **24h écoulées ET ≥ 5 sessions** depuis le dernier dream. État dans `.claude/state/auto-dream.json`. Seuils configurables via `AUTO_DREAM_MIN_HOURS` / `AUTO_DREAM_MIN_SESSIONS`.

**Déclenchement manuel** : `lovecraft memory dream` · `--force` (ignore conditions) · `--dry-run` (simulation) · alias naturel « consolidate my memory files ».

**Garde-fous** :
- **Sandbox d'écriture stricte** — pendant un cycle, écriture autorisée uniquement dans `docs/_memory/**`, `.claude/memory-archive/**`, `.claude/state/auto-dream.json`, `.ulk-reports/auto-dream-*.json` et le bloc `<!-- vault:begin -->` de `CLAUDE.md`. Jamais code source / tests / config / specs. Enforcement : `permissions: scoped-write` + post-flight diff qui flagge `🚨 SCOPE VIOLATION`.
- **Lock file** (`.claude/state/auto-dream.lock`) — `flock -n` ou `mkdir` atomique. Si tenu par une autre instance → exit silencieux. TTL 30 min pour dead-lock cleanup.
- **Background non-bloquant** — fork via `& disown`, ne ralentit jamais la session courante.
- **Aucune création** — strictement transformatif (merge / normalise / archive / rebuild). Pas de nouvelle entrée — c'est le rôle de `capture`.

**Pipeline** (D1-D8) : scan → détection incohérences (doublons/contradictions/obsolètes/horodatages relatifs/wikilinks morts) → promotion patterns récurrents → reconstruction `00-MOC.md` → rapport machine `.ulk-reports/auto-dream-<ts>.json` → reset state + rapport humain.

**Activation** : `./install.sh --with-auto-dream` (copie hook + script). Merge manuel du bloc `hooks` dans `~/.claude/settings.json` (settings jamais modifiés automatiquement — par design).

**Pourquoi c'est bien pour les 94 agents du framework** :
1. **Le vault est partagé** — tous les agents lisent `docs/_memory/`. Le bruit s'amplifie en cascade ; un cycle dream améliore tous les futurs runs (multiplicateur d'effet).
2. **`distribute` injecte dans `CLAUDE.md`** — chaque entrée périmée/contradictoire devient un faux signal pour Claude à chaque session. Dream coupe la chaîne d'erreur à la source.
3. **Complémentaire à `curate`** — `curate` détecte (manuel, lecture seule). `dream` corrige (auto, écrit avec sandbox). Les deux coexistent.
4. **Invisible quand ça marche** — exécution background, 0 token côté hook (pur shell), 0 friction utilisateur. Le coût LLM n'apparaît que quand un cycle est effectivement lancé (~1× / semaine pour un projet actif).
5. **Indépendant du feature flag Anthropic** — la spec Anthropic est server-gated. ulk implémente côté projet, sur le vault projet, sans dépendance externe.
6. **Discipline forcée par sandbox** — la sandbox `permissions: scoped-write` empêche un cycle dream qui dérive de toucher du code. Robuste face à un futur LLM moins prudent.

Spec : `framework/agents/_shared/auto-dream-protocol.md` · Script : `framework/tools/hooks/auto-dream.sh` · Hook : `.claude/hooks-examples/auto-dream.json`

## Path-Specific Rules (`.claude/rules/`)

- `agents-authoring.md` — agent creation conventions (`framework/agents/**`)
- `frontend-agents.md` — frontend agent rules (`framework/agents/frontend/**`)
- `cheatheet.md` — doc generator rules (`framework/cheatheet/**`)
- `packages.md` — build & test commands (`framework/packages/**`)
- `native-features.md` — /batch, auto memory, /schedule (key agents)
- `session-practices.md` — **5 règles d'hygiène de contexte** (`/rewind`, `/clear`, sub-agents, `/compact` proactif, session lock), Gandalf usage

## Hygiène de contexte (5 règles obligatoires)

Référence canonique : `framework/agents/_shared/context-hygiene-protocol.md` — héritée par tous les agents via `base-rules.md`.

1. **`/rewind`** au lieu de corriger — quand Claude dérive, recule au dernier checkpoint propre et reformule
2. **`/clear`** quand on change de tâche — nouvelle tâche = nouvelle session (après commit + todo + état externe)
3. **Sub-agents** pour explorations lourdes — contexte propre, retourne juste la synthèse
4. **`/compact` proactif à 50-60%** — avec instruction explicite (préserve X, oublie Y), avant le compact auto à 80%
5. **Session lock** — geler outils + modèle au démarrage ; ne jamais ajouter/retirer un MCP ou `/model` mid-session (invalide le cache prefix)

Audit : agent `gandalf` (34, vérifie les 5 règles) · skill `/context-audit` (score 0-100)

## Performance & Token Economy

### Règle 5 — Session lock (geler outils et modèle)

Ne jamais ajouter, retirer un outil MCP ou changer de modèle en cours de session. Chaque changement invalide le préfixe de cache et force une relecture complète (cache miss). Cache hit = **0.1×** le prix d'entrée ; cache write = **1.25×** (TTL 5 min). Geler dès le démarrage.

```json
// ~/.claude/settings.json (variables d'environnement recommandées)
{
  "env": {
    "CLAUDE_CODE_DISABLE_1M_CONTEXT": "1",
    "CLAUDE_AUTOCOMPACT_PCT_OVERRIDE": "80"
  }
}
```

- `CLAUDE_CODE_DISABLE_1M_CONTEXT=1` — désactive le contexte 1M d'Opus 4.7, force 200K (compact auto à ~155K, plus prévisible et moins cher)
- `CLAUDE_AUTOCOMPACT_PCT_OVERRIDE=80` — déclenche le compact à 80% plutôt qu'à l'overflow

Activation : `./install.sh --with-session-defaults` (opt-in, skill `/session-defaults`).

### PDF — pdftotext > Read

`Read` sur un PDF charge les pages comme images (coût élevé). Utiliser `pdftotext` :

```bash
pdftotext "$1" -   # texte brut → stdout
```

Exception : l'utilisateur demande explicitement d'analyser des images ou graphiques dans le PDF → `Read`.

### Task Delegation — tiers modèles

Spawner des sous-agents pour isoler le contexte, paralléliser le travail indépendant, ou déléguer les tâches mécaniques. Choisir le modèle le moins cher capable de faire la sous-tâche :

- **Haiku** : tâches mécaniques en masse, pas de jugement requis
- **Sonnet** : recherche ciblée, exploration de code, synthèse dans le périmètre
- **Opus** : sous-tâches nécessitant une vraie planification ou des arbitrages

Si un sous-agent réalise qu'il a besoin d'un modèle supérieur → retourner au parent. Le parent possède l'output final et la synthèse cross-spawn.

### Effort — levier par prompt

L'effort de raisonnement s'ajuste **par prompt**, pas par session. Le défaut (`xhigh` sur Opus 4.7) brûle ~2× les tokens de `medium` pour la plupart des tâches.

```
/effort low       # fixes mécaniques, reformatage, tâches sans jugement
/effort medium    # la majorité des prompts — économie massive vs défaut
/effort high      # raisonnement complexe mais pas de planification lourde
/effort xhigh     # défaut Opus 4.7 pour le coding agentique
/effort max       # rendements décroissants — rarement justifié (~2× xhigh)
```

Règle : réserver `xhigh`/`max` aux prompts qui nécessitent vraiment de la planification ou des arbitrages. Les tâches mécaniques en `low`, la plupart des prompts en `medium`.

## Context Manifest (ULK-CM1)

Frontmatter étendu permettant à chaque agent de **déclarer son budget de contexte** + ses dépendances chargées (skills, MCPs, fichiers projet) + sa stratégie de capping MCP. Bruce calcule la somme avant routing pour prévenir le context rot et alerter sur les invocations coûteuses.

```yaml
context_budget: 12000
loads_skills: skill1, skill2
loads_mcps: github, linear
loads_files: docs/07-spec/spec.md, docs/todo.md
mcp_cap_strategy: truncate | summarize | paginate | none
mcp_cap_threshold: 4000
```

Spec : `framework/agents/_shared/context-manifest-protocol.md`
Outil : `framework/tools/mcp-budget-check.sh` (mesure + cap d'une sortie verbose, fallback `apfel`/`ollama`)
Pilotes : `bruce` (25), `sargeras` (45), `task-runner` (04). Propagation progressive aux 69 agents.

## Détection commits hors-ulk (Godspeed phase 1.6)

Godspeed (00) scanne la fenêtre `[dernier checkpoint .. HEAD]` et flagge les commits faits **sans passer par ulk** (Claude Code mobile, dictée vocale, edits IDE manuels, copilotes tiers). Heuristique multi-signaux : absence de trailer `claude.ai/code`, auteur ≠ session, style hors convention, absence dans `.ulk-reports/accountability.jsonl`. Bruce route ensuite vers `doc-mason` (mise en forme) et `chronicler` (archivage) — agents livrés sur la branche `feat/doc-flow`.

## Verify — Spec ↔ Code Conformance (depuis 2026-05-19)

Slash command `/ulk:verify` (agent **65**) qui répond à **une seule question** : *« le code livré correspond-il à ce qui a été spécifié ? »*

Matrice à 3 dimensions × 3 sévérités :

| Dimension | Sources | Question |
|-----------|---------|----------|
| **Completeness** | `## Tasks` + `## Requirements` | A-t-on fait tout ce qui était prévu ? |
| **Correctness** | `## Requirements` + `## Scénarios` + code | Ce qui est fait, est-ce conforme ? |
| **Coherence** | `## Design` + `docs/design.md` + conventions repo | Le code respecte-t-il les décisions design ? |

Sévérités : 🔴 **CRITICAL** (bloque archive) · 🟠 **WARNING** (note) · 🟡 **SUGGESTION** (nice-to-fix). Règle d'or anti-faux-positifs (héritée de `base-rules.md` § *Dégradation gracieuse*) : en cas de doute, **SUGGESTION > WARNING > CRITICAL**.

**Câblage automatique** :

| Agent | Phase | Comportement |
|-------|-------|--------------|
| **2b3 (08)** | Phase 4.7 (checkpoint) | Non-bloquant — signale CRITICAL dans le rapport, le commit passe |
| **bruce (25)** | Phase 5.0 (pre-audit gate) | Bloque les audits coûteux (sargeras/ed209/perf) si CRITICAL ; bypass possible avec trailer `⚠️ verify-bypassed:<slugs>` |
| **task-runner (04)** | Phase 3.1.5 (pre-done gate) | Bloque transition `wip → done` si CRITICAL ; override possible avec trailer `verify-overridden:<slug>` + motif |
| **/ulk:verify (65)** | Sur demande | Slash command direct sur n'importe quelle carte Faru ou spec obsidian |

**Cibles supportées** : mode `faru` (carte unique `docs/backlog/<slug>/CARD.md`) et mode `obsidian` legacy (`docs/07-spec/spec.md` + `docs/todo.md`). Détection auto via `doc-mode:` dans CLAUDE.md.

**Exit codes** : `0` (clean) / `1` (CRITICAL — bloque l'archive) / `2` (carte introuvable ou minimum vital absent).

**Ne pas confondre avec** :
- `frontend-qa (02)` → tests fonctionnels/perf/visuels (le code marche-t-il ?)
- `sargeras (45)` → audit 10 axes scoré (qualité globale du repo)
- `ed209 (52)` → audit sécurité OWASP
- `robocop (11)` → fix erreurs build/CI

Verify répond à une question **distincte** : conformité spec ↔ code. Comble une lacune nette de l'écosystème — aucun agent ne mappait *requirement → file:line* jusqu'ici.

Spec complète : `framework/agents/_shared/verify-protocol.md` · Agent : `framework/agents/session/65-verify.md`. Inspiré du workflow `/opsx:verify` d'OpenSpec (Fission-AI, MIT).

## Plugins Officiels Anthropic (intégrés)

Principe : **ne pas réinventer** — déléguer aux plugins officiels quand ils couvrent le besoin.
Référence complète : `framework/agents/_shared/plugins-protocol.md`

Plugins clés : `/feature-dev` (task-runner) · `/simplify` (vision, 2b3) · `/commit` (2b3) · `/pr-review-toolkit:review-pr` (2b3, blackemperor) · `/frontend-design` (brique) · `/claude-md-improver` (claude-md-optimizer)

Prérequis : plugins installés via le marketplace Claude Code (`~/.claude/plugins/`).

## Skill /symbols (bundlée — token optimization)

Navigation LSP TypeScript/JavaScript. Alternative à `Read` pour les fichiers > 150 lignes.
Installée dans `~/.claude/skills/symbols/`. Prérequis : `npm install -g typescript-language-server typescript`.

Invocations : `/symbols list <fichier>` · `/symbols view <fichier> <symbole>` · `/symbols refs <fichier> <symbole>`

Économies mesurées : −74% (signature fonction 221L) · −43% (interface 191L) · 0% avec fallback sur fichiers barrel.
Règle de fallback : si `documentSymbol` retourne 0 symboles (fichier barrel/re-export) → `Read` directement.
Source : `framework/community-skills/symbols/` (ulk, MIT). Spike : `docs/research/spike-token-savior.md`.

## Skill /caveman (opt-in — token optimization)

Mode output télégraphique. Réduit de **-79%** les tokens de sortie des rapports de phase des agents (2b3, ci-guard, checkpoints). Gain session complète estimé **-18 à -24%**.
Installée via `./install.sh --with-caveman-output-skill` dans `~/.claude/skills/caveman-output/`.

Invocations : `/caveman` (activer pour la session) · `/caveman off` (désactiver) · frontmatter `caveman: true` (per-agent, requiert INTG-007)

Règle : clean → caveman partout. Bloquant / 🚨 sécurité → revenir au mode normal pour cette phase.
Source : `framework/community-skills/caveman/caveman-output/` (ulk, MIT). Spike : `docs/research/spike-caveman.md`.

## Skill /tech-debt-audit (opt-in — code quality)

Audit de dette technique opinionné, **complémentaire** à sargeras (45) et ed209 (52). Pipeline 3 phases : **orient** (README + git log churn + top files) → **audit 9 dimensions** (architectural decay · consistency rot · type debt · test debt · deps · perf · errors · security hygiene · doc drift) → **deliverable** (`TECH_DEBT_AUDIT.md` à la racine du repo). Installée via `./install.sh --with-tech-debt-skill` dans `~/.claude/skills/tech-debt-audit/`.

Invocation : `/tech-debt-audit` (premier run 5–20 min selon repo size · subsequent runs en mode repeat = RESOLVED/NEW).

Règles strictes : `file:line` cité pour **chaque** finding · pas de rewrites recommandés (changements scopés uniquement) · section *"Things that look bad but are actually fine"* **obligatoire** · pas de padding (catégorie sans matière → "Nothing material") · spawn subagents si > 50k LOC ou > 5 modules top-level.

Coexistence : sargeras (45) reste l'audit 10 axes scoré et verdict production-ready (`docs/audits/sargeras-*.md`) · ed209 (52) reste l'audit OWASP sécurité · `/tech-debt-audit` produit `TECH_DEBT_AUDIT.md` à la racine, focus dette + cité, mode repeat-run pour suivi temporel.
Source : `framework/community-skills/tech-debt-audit/` (ksimback, MIT — github.com/ksimback/tech-debt-skill).

## Rules engineering (opt-in — qualité code, path-scoped)

5 livres fondamentaux transcrits en règles MUST/SHOULD/MUST NOT (variante `mini`), installées via `./install.sh --with-engineering-rules` dans `~/.claude/rules/books/`. Source : [`ciembor/agent-rules-books`](https://github.com/ciembor/agent-rules-books) (765★, MIT).

**Livres** : Clean Code · Clean Architecture · DDD Distilled · The Pragmatic Programmer · Release It!

**Path-scoping** : les règles ne se déclenchent que quand le fichier actif correspond à `framework/agents/**` ou `framework/packages/**` — pas de pollution globale.

Source : `.claude/rules/books/` (fichiers du repo) · Commit source : `ciembor/agent-rules-books main/_rule-workbench/*/mini.md`.

## Skill /ai-adoption (opt-in — métrique d'adoption IA)

Répond à une seule question : **quelle part du repo est écrite avec assistance IA, et comment ça évolue ?** Tourne entièrement sur l'historique git local — aucune API, rien ne sort de la machine. Installée via `./install.sh --with-ai-adoption-skill` dans `~/.claude/skills/ai-adoption/`.

Détection **haute-confiance uniquement** (signaux directs, pas d'inférence) : footers `Generated with [Claude Code]`/`[opencode]`, trailers `Co-Authored-By:` (claude/aider/copilot/cursor/devin/gemini/jules), identités bot (`copilot[bot]`, `devin-ai-integration[bot]`, `gemini-code-assist[bot]`, `google-labs-jules[bot]`), **+ l'ajout ulk du trailer URL `claude.ai/code`** (que loupe upstream ne matche pas). Le moteur (`scripts/ai-adoption.sh`, pur shell + git, 0 token) émet un JSON unique : `totals` · `by_source` · `weekly` (par semaine ISO) · `accountability`. Rendu du deck **délégué à visual-explainer** (slides + dashboards Chart.js), fallback table Markdown si absent.

Pipeline : `/ai-adoption` → run engine → lecture honnête (`adoption_pct` = part d'attribution commit, **pas** « % de code » ni productivité) → deck → hand-off mathieu (61)/killbill (56)/2b3 (08).

Coexistence : c'est le pendant **local mono-repo** de loupe (StephanSchmidt/loupe, MIT). Reproduit sa détection de signaux de commit **sans** son ingestion org-wide multi-plateforme (GitHub/GitLab/Jira/Linear) — pour ça, wrapper le binaire `loupe`, ne pas réimplémenter ses connecteurs. Sur un repo ulk, **plus précis que loupe** : `.ulk-reports/accountability.jsonl` et le trailer `claude.ai/code` sont *ground truth* là où loupe doit *inférer*. La propagation « seat-holder » medium-confidence de loupe est **volontairement non implémentée** (elle gonfle les chiffres par inférence).
Source : `framework/community-skills/ai-adoption/` (ulk, MIT — méthodo de détection portée de github.com/StephanSchmidt/loupe, MIT).

## Skill /web-design-guidelines (opt-in — UI code review)

Review code UI contre les **Vercel Web Interface Guidelines** (a11y, focus states, semantics, performance, copy). La skill fetch les règles **live** depuis `https://raw.githubusercontent.com/vercel-labs/web-interface-guidelines/main/command.md` à chaque run (via `curl.md`, fallback `defuddle` puis `WebFetch` per politique ulk). Installée via `./install.sh --with-web-design-skill` dans `~/.claude/skills/web-design-guidelines/`.

Invocation : `/web-design-guidelines <file-or-pattern>` (ex: `src/components/**/*.tsx`) — output terse `file:line:rule`.

Coexistence : visual-auditor (03) audit visuel (screenshots / regressions via `mb` ou `shot-scraper`) · frontend-qa (02) audit fonctionnel/perf · seo-auditor (32) SEO · agathe (60) DA garante du design system · stark (58) génération design upstream. `/web-design-guidelines` se concentre sur la lecture **code-level** (Tailwind classes, ARIA, semantic HTML) — passe rapide avant de déléguer aux agents pour le visuel/perf/system.
Source : `framework/community-skills/web-design-guidelines/` (vercel-labs, MIT — github.com/vercel-labs/agent-skills).

## Skills & plugins Camille Roux 2026 v3 (opt-in)

Sélection issue de l'article [Top 13 skills et plugins Claude Code en 2026](https://www.camilleroux.com/top-skills-plugins-claude-code-2026-v3/) (Camille Roux, 2026-05). Sur les 13 outils recensés, **2 sont déjà bundlés** (`tech-debt-audit` via `--with-tech-debt-skill` · `code-review-graph` via `--with-code-graph`) et **11 nouvelles entrées** ont été ajoutées au catalog `ulk install` — **6 SkillModule** (dans `framework/community-skills/`) et **5 ExternalModule** (instructions d'install upstream).

| # | Outil | Flag d'install | Type |
|---|-------|---------------|------|
| 1 | drona23/claude-token-efficient | `--with-token-efficient-skill` | Skill (CLAUDE.md drop-in -63% tokens) |
| 2 | shanraisshan/claude-code-best-practice | `--with-best-practice-skill` | Skill (référence doc) |
| 3 | AgriciDaniel/claude-seo | `--with-claude-seo-skill` | Skill (SEO + GEO universel) |
| 4 | tw93/claude-health | `--with-claude-health-skill` | Skill (audit config 6 couches) |
| 5 | Lum1104/Understand-Anything | `--with-understand-anything-skill` | Skill (graphe codebase) |
| 6 | Jeffallan/claude-skills | `--with-jeffallan-skills` | Skill (catalogue référence cherry-pick) |
| 7 | jarrodwatts/claude-hud | `--with-claude-hud` | Plugin (HUD temps réel) |
| 8 | letta-ai/claude-subconscious | `--with-claude-subconscious` | Plugin (mémoire persistante) |
| 9 | AgentSeal/codeburn | `--with-codeburn` | TUI (dashboard coût tokens) |
| 10 | cordwainersmith/Claudoscope | `--with-claudoscope` | App macOS native (dashboard) |
| 11 | es617/claude-replay | `--with-claude-replay` | Outil HTML replay sessions |

**Règle de routage avec ulk** :

- **token-efficient** (drona23) — alternative globale à `/caveman` + `caveman-shrink`. Merger les conventions dans le CLAUDE.md projet ou user-global. ulk encode déjà la majorité ; utile en démarrage projet hors-ulk.
- **best-practice** (shanraisshan) — onboarding. ulk encode déjà l'essentiel dans `_shared/base-rules.md`, `_shared/context-hygiene-protocol.md`, `.claude/rules/session-practices.md`.
- **claude-seo** (AgriciDaniel) — passe rapide ad-hoc URL → `/claude-seo <url>`. Pour audit complet projet → agent `seo-auditor` (32).
- **claude-health** (tw93) — audit 6 couches config. Complémentaire à `gandalf` (34, runtime) et `/context-audit` (token waste).
- **understand-anything** (Lum1104) — onboarding/exploration codebase. Pour code review → préférer `code-review-graph` (6.8× moins de tokens).
- **jeffallan-skills** (Jeffallan) — catalogue 66 skills full-stack. **Cherry-pick uniquement** ; ulk couvre déjà la majorité via ses 94 agents.
- **claude-hud** (jarrodwatts) — HUD temps réel session. Complémentaire au statusline ulk (`--with-statusline`).
- **claude-subconscious** (letta-ai, expérimental) — mémoire persistante. ulk a déjà la memory loop via `lovecraft` (47) + auto-dream (`--with-memory-loop` + `--with-auto-dream`).
- **codeburn** (AgentSeal) — dashboard coût TUI. Complémentaire à `killbill` (56, killswitch) côté ulk.
- **Claudoscope** (cordwainersmith) — app macOS native, dashboard inter-sessions. Linux : utiliser claude-hud + statusline ulk.
- **claude-replay** (es617) — replay HTML session, utile pour partage/documentation.

Source des SKILL.md : `framework/community-skills/{token-efficient,best-practice,claude-seo,claude-health,understand-anything,jeffallan-skills}/`. Les externals (claude-hud, claude-subconscious, codeburn, Claudoscope, claude-replay) sont des `ExternalModule msgOnly` — leurs instructions d'install sont affichées par `ulk install --with-<flag>` (pas de fichiers bundlés).

Hints d'invocation propagés : agent `seo-auditor` (32) → claude-seo · `godspeed` (00) phase 1 + `gandalf` (34) phase 6 → claude-health · `lovecraft` (47) modes memory → claude-subconscious · `bruce` (25) registre des outils tokens → table récap.

## Skills rogertinch — UX & Game Design (opt-in)

Trois skills issues de [rogertinch/claude-skills](https://github.com/rogertinch/claude-skills) (Roger Tinch, MIT) — installées sous `framework/community-skills/rogertinch/` puis déployées dans `~/.claude/skills/` via flags d'install dédiés. Les trois sont **complémentaires** aux agents design ulk : elles fournissent le *corpus de référence*, les agents fournissent l'*orchestration* et la *décision*.

### `ux-movement-design` (opt-in — `--with-ux-movement-skill`)

UX advisor sur le corpus **UX Movement** (319 articles, Anthony Hobday, 2020–2026). Structure de réponse canonique : *diagnostic du pattern violé → mécanisme (cognitif/visuel/usabilité) → pattern de remplacement implémentable → tradeoff explicite*. Références par domaine dans `references/` : `forms.md` · `navigation.md` · `tables.md` · `layout.md` · `components.md`. Auto-invoquée sur les questions UI/UX (forms, navigation, tables, buttons, color, accessibility, "X vs Y", "comment fixer ce composant"). **Hints d'invocation** : agathe (60), stark (58), brique (15-frontend/01), frontend-qa (02).

### `laws-of-ux-design` (opt-in — `--with-laws-of-ux-skill`)

Auditeur UX contre les **30 Laws of UX** ([lawsofux.com](https://lawsofux.com)). Pipeline 4 phases : *orient* (purpose/users/journey) → *law selection* (8–12 lois pertinentes, jamais les 30 mécaniquement) → *assessment* (violations / cautions / strengths) → *severity* (high/medium/low avec fix actionnable). Refs : `laws-summary.md` + `laws-of-ux.json`. Auto-invoquée sur "is this good UX?", "review my design", screenshots/wireframes/Figma soumis. **Hints d'invocation** : visual-auditor (03), agathe (60), frodo (62).

### `lang-game-design` (opt-in, niche — `--with-lang-game-skill`)

Consultant game design tabletop sur les **28 tenets d'Eric M. Lang** (*A Game of Thrones CCG*, *Star Wars: The Card Game*, *Blood Rage*, *Rising Sun*, *Chaos in the Old World*). Application structurée : identifier le vrai problème → sélectionner 2–4 tenets pertinents → recommandation concrète + coût en complexité explicite. Auto-invoquée sur faction design, victory conditions, resource systems, card mechanics, asymétrie. Pas de hook agent (niche) — disponible si un projet ulk dérive vers le game design.

## Skill /visual-explainer (opt-in — HTML visuel multi-format)

Skill multi-commandes qui transforme la sortie terminale en pages HTML self-contained (`~/.agent/diagrams/`). Source : [nicobailon/visual-explainer](https://github.com/nicobailon/visual-explainer) (MIT). Installée via `./install.sh --with-visual-explainer-skill` dans `~/.claude/skills/visual-explainer/`.

**Pourquoi** : « anything beyond a 3-box flowchart turns into an unreadable mess » en ASCII. Les diagrammes complexes, plans, diff reviews, tables comparatives et restitutions d'audit ne tiennent pas dans le terminal. Cette skill rend en HTML stylé, avec typographie réelle, theme dark/light, Mermaid interactif (zoom/pan), Chart.js pour les dashboards. **Rendu auto des tables** dès 4 lignes ou 3 colonnes (la skill court-circuite l'ASCII).

**Commandes** :
- `/visual-explainer:generate-web-diagram [contenu]` — diagramme d'architecture / flowchart Mermaid avec zoom-pan-expand
- `/visual-explainer:generate-visual-plan [intention]` — plan d'implémentation avec analyse de risques visuelle
- `/visual-explainer:diff-review [diff]` — revue côte-à-côte avec analyse d'architecture
- `/visual-explainer:plan-review [plan]` — revue critique d'un plan existant
- `/visual-explainer:project-recap` — recap projet « magazine-quality » (idéal fin de session 2b3)
- `/visual-explainer:generate-slides [contenu] [--slides]` — slide deck à partir d'une discussion ou d'un audit
- `/visual-explainer:fact-check [affirmation]` — vérification structurée
- `/visual-explainer:share-page [fichier.html]` — publication via `scripts/share.sh` (déploie sur Vercel)

**Esthétiques contraintes** (préférées car anti-slop) : *Blueprint* · *Editorial* · *Paper/ink* · IDE themes nommés (Solarized, Dracula, Nord, etc.). Anti-patterns proscrits : Inter/Roboto/Arial seuls comme fonte primaire, indigo/violet `#8b5cf6`, gradient text sur titres, animations glowing, emoji comme icônes de section, cards uniformes parfaitement centrées. « Slop test » : *would this look obviously AI-generated?*

**Coexistence** avec les skills visuelles existantes :
- `/architecture-diagram` (Cocoon-AI) — HTML+SVG simple, pas de Mermaid, pas de slides. Garder pour les schémas d'archi pures sans interactivité.
- `/hue` — génère un design language (tokens). Visual-explainer **consomme** un design ; hue **produit** un design system.
- `kami` — documents pro mis en page (One-Pager, Long Doc, Letter, Resume). Pas de Mermaid ni de diff-review. Visual-explainer = restitution visuelle technique ; kami = livrable éditorial.
- `architecture-diagram` reste l'option *cheap & local* ; visual-explainer prend le relais dès qu'il faut interactivité, slides ou diff side-by-side.

**Hooks d'invocation naturels** (non câblés automatiquement — laissés aux agents d'opter) : shuri (01) docs visuelles, strange (16) diagrammes reverse-doc, 2b3 (08) project-recap fin de session, mathieu (61) slide deck livrables, sargeras (45) restitution audit en slides, tony (50) plan visuel d'implémentation.

Output : `~/.agent/diagrams/<descriptive-name>.html` — répertoire persistant cross-session, ouverture auto via `open` (macOS) / `xdg-open` (Linux). Pas de dépendances externes runtime (Mermaid + Chart.js + anime.js via CDN). Optionnel : `surf gemini --generate-image` pour les illustrations IA (skippé si `surf` absent — comportement par défaut sur ulk).

Source : `framework/community-skills/visual-explainer/` (Nico Bailon, MIT — github.com/nicobailon/visual-explainer).

## caveman-shrink MCP proxy (opt-in — cache write)

Proxy stdio (npm `caveman-shrink`, MIT, JuliusBrussee) qui s'intercale entre Claude Code et chaque serveur MCP, et compresse les `description` de `tools/list` / `prompts/list` / `resources/list`. Cible le poste budget **cache write (44%, ~$153/mois)** — gain estimé **-60%** sur les descriptions MCP, soit **-3 à -7%** du budget total ($10–25/mois).

Activation :
```bash
./install.sh --with-caveman-shrink                   # installe le proxy npm
./framework/tools/caveman-shrink-wrap.sh apply       # wrap les MCP de ~/.claude/mcp.json
./framework/tools/caveman-shrink-wrap.sh status      # liste wrapped/raw
./framework/tools/caveman-shrink-wrap.sh revert      # restaurer depuis backup
```

Règle TOK-006 : si une CLI native existe (`gh`, `vercel`, `notion`, `linear.sh`) **désinstaller** le MCP plutôt que le wrapper. Wrap réservé aux MCP sans CLI (Figma, etc.).

Spec : `docs/research/spike-caveman-shrink.md` · Protocole : `framework/agents/_shared/caveman-shrink-protocol.md`.

## Concision — Heuristiques Token Efficient

Règles applicables à tous les agents et à Claude lui-même dans cette session. Source : Anthropic output efficiency guidelines + mesures ulk (SPIKE-004).

| Anti-pattern | Impact estimé | Remplacement |
|-------------|--------------|-------------|
| Préambule ("Je vais maintenant faire X...") | +20–80 tok/phase | Faire X directement |
| Résumé transitoire ("J'ai fait X, je vais Y...") | +30–100 tok | Résultat de X, continuer |
| Récap final après commit/diff | +50–200 tok | [Rien — le diff suffit] |
| Répéter le problème avant de résoudre | +40–120 tok | Résoudre directement |
| Hedging inutile ("Il semblerait que...") | +10–30 tok | Assertion directe |
| "Comme mentionné précédemment..." | +10–20 tok | Référence par ID/titre |
| Certitude → "Certainement ! Je serais ravi..." | +20–50 tok | [Réponse directe] |

**Quand être terse (défaut)** : status de phase → 1 ligne ou tableau · confirmation → ✅/❌ + raison courte · tâche évidente → résultat sans préambule.

**Exceptions obligatoires (jamais de compression)** : décision architecturale (expliquer le WHY pour le futur lecteur) · erreur bloquante (`fichier:ligne:pattern` complet) · sécurité/secrets (détails exhaustifs).

**Outils** : `/caveman` (session, −79% tokens rapports) · frontmatter `caveman: true` (per-agent) · `rtk proxy <cmd>` (output commandes, −60 à −90%). Référence agent : `framework/agents/_shared/base-rules.md` § Concision.

## Skills platform-design (ehmo, opt-in — référentiels HIG/Material par plateforme)

Référentiels de design par plateforme issus de [ehmo/platform-design-skills](https://github.com/ehmo/platform-design-skills) (MIT) — Apple HIG (5 plateformes) + Material Design 3 (Android) + design web. **Référentiels** (le code respecte-t-il les conventions natives de la plateforme ?), à ne pas confondre avec `/web-design-guidelines` (vercel-labs, *review de code* `file:line`).

- **6 skills natives (registry)** : `macos-` · `ios-` · `ipados-` · `watchos-` · `tvos-design-guidelines` (Apple HIG) + `android-design-guidelines` (Material 3 / Jetpack Compose). Déclarées dans `framework/skills-sources.json`, installées à la demande via `ulk skills update` (pas de flag `--with-X`). **Hints d'invocation** : steve (27) pour les 5 plateformes Apple, fluke (48) pour Android.
- **1 skill web vendorée** : `web-platform-guidelines` (WCAG 2.2 + responsive + perf + PWA, 70+ règles). Renommée de `web-design-guidelines` → `web-platform-guidelines` pour éviter la collision avec la skill vercel-labs homonyme. Bundlée opt-in : `./install.sh --with-ehmo-web-skill` → `~/.claude/skills/web-platform-guidelines/`. **Hints** : agathe (60), stark (58), brique, frontend-qa (02).

Coexistence : ces skills couvrent le **design natif** par plateforme (complément des agents mobile steve/fluke et design agathe/stark) ; `web-design-guidelines` (vercel-labs) reste la passe **code-level** sur les Vercel Web Interface Guidelines. Détail : `@.claude/rules/install-reference.md`.

## Skills Figma (bundlées)

Skills officielles Figma → code. Installées dans `~/.claude/skills/figma-*/`.
Référence complète : `framework/agents/_shared/figma-protocol.md`

Invocations : `/figma-implement-design [url]` · `/figma-use` · `/figma-code-connect` · `/figma-generate-design` · `/figma-create-new-file [type] [nom]`

MCP Figma : `./install.sh --with-figma-mcp` ou `claude mcp add --transport http figma https://mcp.figma.com/mcp`

## Skills Obsidian / kepano (bundlées — base canonique pour la doc)

Skills officielles kepano (Steph Ango, MIT) — `~/.claude/skills/kepano-*/`. Source : github.com/kepano/obsidian-skills.
Référence complète : `framework/agents/_shared/obsidian-doc-protocol.md`

5 skills bundlées par défaut depuis 2026-04-29 :
- `obsidian-markdown` — frontmatter (YAML) · wikilinks `[[Note]]` · callouts `> [!NOTE]` · MOC files
- `obsidian-bases` — fichiers `.base` (vues table/cards/list/map · filtres · formules · summaries)
- `obsidian-cli` — interaction vault en ligne de commande (lecture/écriture/recherche · plugin/theme dev)
- `json-canvas` — fichiers `.canvas` (mind maps, flowcharts, JSON Canvas Spec 1.0)
- `defuddle` — extraction Markdown propre depuis le web (token optimization)

Format canonique de la doc projet :
- `docs/07-spec/spec.md` → frontmatter + wikilinks + callouts (skill `obsidian-markdown`)
- `docs/spec.base` → Base Obsidian agrégée (skill `obsidian-bases`)
- `docs/todo.md` → format plugin Obsidian Kanban (mgmeyers/obsidian-kanban) : `kanban-plugin: board` en frontmatter, colonnes = `## H2`, cartes = `- [ ]`

Opt-out : `./install.sh --without-obsidian-skills`

## Plugins Marketplace (opt-in, Claude Code marketplace)

Ces plugins s'installent via le marketplace Claude Code (pas via install.sh) :
- `ui-ux-pro-max-skill` (nextlevelbuilder, 72.8k stars) — lookup design contextuel : 161 palettes industry-specific, 57 font pairings, 99 UX guidelines, 25 chart types × 15 stacks ; complémentaire à `/hue` (génération) vs lookup ; actif automatiquement sur requêtes UI/UX. Install : `/plugin marketplace add nextlevelbuilder/ui-ux-pro-max-skill`. Spike : `docs/research/spike-uiux-pro-max-skill.md`. Hints : Stark (58) + Agathe (60).

## Multi-LLM Support (V6 — Codex CLI · Gemini CLI · Mistral Vibe)

ulk V6 est portable vers trois CLI IA alternatives via `ulk export`. Les fichiers de contexte et agents adaptés sont versionnés dans le repo.

### Fichiers de contexte (racine)

| Fichier | Plateforme | Format |
|---------|-----------|--------|
| `AGENTS.md` | OpenAI Codex CLI + Mistral Vibe | Markdown (32 KiB max pour Codex) |
| `GEMINI.md` | Google Gemini CLI | Markdown + référence `.gemini/agents/` |

### Sous-agents et configs

| Répertoire | Plateforme | Contenu |
|------------|-----------|---------|
| `.gemini/agents/` | Gemini CLI | 6 agents `.md` (frontmatter YAML + Markdown) |
| `.vibe/agents/` | Mistral Vibe | 6 configs `.toml` (model, system prompt, tools) |

**Agents portés** : bruce · godspeed · sargeras · 2b3 · task-runner · verify

### Commande `ulk export`

```bash
ulk export --target codex    # → AGENTS.md (régénéré depuis registry.json)
ulk export --target gemini   # → GEMINI.md + copie .gemini/agents/
ulk export --target mistral  # → copie .vibe/agents/
ulk export --target all      # → tous les formats
ulk export --target all --output /path/to/project  # → autre répertoire
ulk export --target all --dry-run  # simuler sans écrire
```

### Mapping modèles

| Alias ulk | Claude Code | Codex CLI | Gemini CLI | Mistral Vibe |
|-----------|-------------|-----------|------------|--------------|
| `opus` | claude-opus-4-7 | o3 | gemini-2.5-pro | mistral-medium-3-5 |
| `sonnet` | claude-sonnet-4-6 | gpt-4o | gemini-2.5-flash | mistral-small-3-1 |
| `haiku` | claude-haiku-4-5 | gpt-4o-mini | gemini-2.0-flash | mistral-nemo |

### Limitations connues par plateforme

- **Codex** : pas de `Task` tool (sous-agents) natif · limite 32 KiB AGENTS.md · worktree non supporté
- **Gemini** : sous-agents parallèles disponibles · `AskUserQuestionTool` → `ask_user()` · MCP supportés
- **Mistral Vibe** : remote agents disponibles (cloud Mistral Medium 3.5) · worktree non natif

Référence protocole : `framework/agents/_shared/multi-provider-protocol.md`

## Cloud Routines

Sessions autonomes sans machine locale. Référence : `framework/agents/_shared/routines-protocol.md`

Créer : `/schedule` · `https://claude.ai/code/routines` · `"routine"` → agent 53

Triggers recommandés : 2b3 daily 18h · godspeed weekly · robocop/ci-guard `check_suite.completed` (failed) · sargeras weekly Monday · lovecraft daily 8h · ed209 monthly

## Important Notes

- `package.json` at root is for workspaces (packages/*, site) — agents themselves are dependency-free Markdown
- Agent Teams: experimental, activated via `.claude/settings.local.json`
- Site: https://ulk.regrets.app — auto-deploy on `main` push
- Mastery tips: `framework/agents/_shared/claude-code-mastery.md`
- Upgrade existing install: `git pull && ./install.sh`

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
