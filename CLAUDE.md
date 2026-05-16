# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**ulk** is an AI-assisted development toolkit — a monorepo of 87 specialized AI agents for Claude Code.

- **framework/agents/** — Agent definitions (custom commands)
- **framework/packages/core** — Shared TypeScript library (parser, types, GitHub client)
- **framework/packages/status-board** — Project tracking dashboard
- **framework/schemas/** — JSON Schemas shared between JS/TS packages (todo, spec, project, dashboard, recettage)
- **site/** — Documentation (GitHub Pages, Astro)
- **framework/cheatheet/** — Doc generator (Node.js, no dependencies)
- **install.sh** — Wrapper 15 lignes → `ulk install` (Go CLI, `framework/cli/`)
- **framework/cli/** — CLI Go : installateur, modules typés, bundles CLI, `ulk install-deps`, `ulk check --impact`
- **apps/macos/Ulk/** — Application macOS native (Swift/SwiftUI, 2 379 lignes)

## Essential Commands

```bash
node framework/cheatheet/generate-registry.cjs     # Regenerate framework/agents/registry.json + registry.md
node framework/cheatheet/generate-commands.cjs     # Regenerate commands/ from agents/ (auto-run by install.sh)
./install.sh                              # Install agents (compile + run ulk install)
./install.sh --with-vps --with-teams     # With VPS + Agent Teams
./uninstall.sh                            # Remove installation
./framework/tools/check-tools.sh                   # CLI + Skills diagnostic
./install.sh --uninstall                  # Désinstaller
ulk install --audit-only                  # Audit pré-install → .ulk-reports/audit-<ts>.json (sans écrire dans ~/.claude)
ulk clean                                 # Supprimer les fichiers orphelins (agents/skills renommés ou supprimés)
ulk clean --dry-run                       # Lister les orphelins sans supprimer
./install.sh --with-statusline            # Statusline ulk (cwd · modèle · ctx% · P0 Kanban · git hash)
```

Options et community skills : @.claude/rules/install-reference.md

## CLI Tools

**Priority rule**: CLI available → use it (0 tokens). No CLI + MCP configured → use MCP. Neither → inform user.

Key CLIs: `gh` (GitHub), `vercel` (deploy), `neonctl` (DB), `gws` (Google), `resend` (email), `rtk` (token compression), `notesmd-cli` (vault Obsidian), `curl.md` (URL → Markdown, premier réflexe consultation web), `defuddle` (HTML local / fallback URL), `pandoc` (conversions de format), `mb` (mini-browser — **CLI navigateur primaire pour toute interaction stateful**), `shot-scraper` (captures web visuelles, PDF, a11y exhaustif, auth), `obscura` (headless browser Rust — scraping/JS eval/CDP parallèle).
curl.md : **obligatoire** depuis 2026-05-07 (priority `required`). Source : https://github.com/wevm/curl.md (MIT, wevm). Service public gratuit (rate limit généreux, pas d'API key obligatoire). Install : `curl -fsSL https://curl.md/install.sh | bash` (ou `npm install -g curl.md` · `bun add -g curl.md`). Usage : `curl.md <url>` (CLI) · `curl https://curl.md/<url>` (1-shot sans install) · préfixe `https://curl.md/<URL>` dans le navigateur. **Premier réflexe** dès qu'un agent consulte/cite/extrait/indexe une URL — **remplace `WebFetch` et `defuddle parse <url>` partout**. Coexiste avec `mb` (interaction navigateur stateful), shot-scraper (visuel : screenshots/PDF/a11y/auth) et Obscura (scraping JS-rendered, multi-URL parallèle, CDP). Règle simple (depuis 2026-05-14) : *curl.md pour le texte, **mb pour l'interaction navigateur**, shot-scraper pour le visuel one-shot, Obscura pour le scraping parallèle*. Fallback ordonné texte : curl.md → defuddle (HTML local ou curl.md down) → WebFetch (dernier recours, qualité moindre). ⚠️ Ne **jamais** passer à curl.md une URL contenant un secret en query string ou une page d'admin/intranet — utiliser `defuddle` local. Plugin Claude officiel disponible (https://curl.md/docs/plugins/claude) mais **non bundlé** (CLI suffit). Protocole : `framework/agents/_shared/curl-md-protocol.md`. Activation ulk : `./install.sh --with-curl-md` (activé par défaut).
mb (mini-browser) : **obligatoire et primaire** depuis 2026-05-14 (priority `required`, `enabledByDefault: true`). Source : https://github.com/runablehq/mini-browser (MIT, runablehq). Install : `npm install -g @runablehq/mini-browser` (livre `mb`, `mb-start-chrome`, `mb-restart-chrome`). Activation ulk : `./install.sh --with-mini-browser` (activé par défaut). Bootstrap session (une fois par machine) : `mb-start-chrome` lance Chrome avec `--remote-debugging-port=9222`, profil frais 1024×768, no-op si déjà lancé. **Outil primaire pour toute interaction navigateur stateful**. Commandes : `mb go <url>` (waits networkidle0) · `mb snap` (AX tree + box model → `[i] role "name" (x,y)`, base de l'observe→act loop) · `mb fill "Email=…" "Password=…"` (matching heuristique aria-label > placeholder > name > id > label > selector) · `mb click x y` · `mb type` · `mb key Meta+a` · `mb shot file.png --width W --height H` · `mb record start demo.mp4 --fps 30` (daemon CDP screencast, formats `.webm|.mp4|.gif`) · `mb audit [--json]` (palette + typo + spacing + contraste CDP + a11y + SEO en un passage) · `mb tab list|new|close` (id stable Chrome `targetId`) · `mb js <code>` ou `cat script.js | mb js -` · `mb wait <ms|selector|networkidle|url:pattern>` · `mb logs` (stream console). Flags clés : `--tab <id>`, `--json`, `--timeout <ms>`, `--right/--double`, `--width/--height`, `--fps/--scale`. **Remplace** : (1) tous les hacks `shot-scraper javascript` quand il faut **interagir** avec une page, (2) tout pipeline ad-hoc Puppeteer/Playwright pour login/form/multi-étapes, (3) `chrome-devtools-mcp` pour l'interaction stateful. **Coexiste avec** shot-scraper (one-shot stateless, PDF, a11y exhaustif, `--auth`) et Obscura (scraping parallèle ≥ 5 URLs, JS eval massif, serveur CDP). **Règle de routage canonique** : *interactif/stateful* → mb · *one-shot visuel/auth/PDF* → shot-scraper · *N URLs parallèle ou serveur CDP* → Obscura · *texte d'une URL* → curl.md. Skill upstream disponible (`npx skills add runablehq/mini-browser --all --global`) mais non bundlée — la CLI suffit, ulk fournit son propre protocole agent. Protocole : `framework/agents/_shared/mini-browser-protocol.md`. Agents concernés : visual-auditor (03), frontend-qa (02), seo-auditor (32), agamotto (17), frodo (62), vision (05), brique.
Shot-Scraper : **obligatoire** depuis 2026-05-06 (priority `required`). Source : https://github.com/simonw/shot-scraper (Simon Willison, MIT). Install : `pip install shot-scraper && shot-scraper install`. Usage : `shot-scraper <url> -o file.png [--width W --height H --full-page]` · `shot-scraper accessibility <url>` · `shot-scraper pdf <url> file.pdf` · `shot-scraper multi shots.yml` · `shot-scraper auth <url> auth.json`. **Remplace `mcp__chrome-devtools__*` pour tous les agents**. Depuis 2026-05-07, **les use cases JS eval / scraping multi-URL sont délégués à Obscura** (voir ci-dessous) — shot-scraper conserve screenshots, PDF, arbre d'accessibilité, auth interactive. Protocole : `framework/agents/_shared/shot-scraper-protocol.md`. Agents concernés : visual-auditor (03), frontend-qa (02), seo-auditor (32), agamotto (17).
Obscura : **obligatoire** depuis 2026-05-07 (priority `required`). Source : https://github.com/h4ckf0r0day/obscura (Apache-2.0). Install : binaires releases (`curl -fsSL .../obscura-{aarch64-macos,x86_64-linux,x86_64-macos}.tar.gz`) ou `cargo install --git https://github.com/h4ckf0r0day/obscura` (Rust 1.75+). Activation ulk : `./install.sh --with-obscura`. Usage : `obscura fetch <url> --eval "<js>" [--selector S --wait-until networkidle --stealth]` · `obscura scrape urls.txt --concurrency N --eval "<js>" --format json` · `obscura serve --port 9222 --stealth`. Headless browser engine en Rust (V8 + CDP, compatible Puppeteer/Playwright) : 30 MB RAM (vs 200+ MB Chrome), 85 ms page load (vs ~500 ms). **Coexiste avec shot-scraper** : règle simple — *shot-scraper pour ce qui est visuel, Obscura pour ce qui est donnée*. Obscura prend les use cases scraping JS-rendered, JS eval (`--eval`), multi-URL parallèle (`obscura scrape`, workers natifs Rust ~5-10× plus rapides que `shot-scraper multi`) et CDP (clients Puppeteer/Playwright). Protocole : `framework/agents/_shared/obscura-protocol.md`. Agents concernés : visual-auditor (03), frontend-qa (02), seo-auditor (32), agamotto (17).
NotesMD CLI : **obligatoire** depuis 2026-04-29 (priority `required`). Source : https://github.com/Yakitrak/notesmd-cli (Go, MIT). Install : `brew tap yakitrak/yakitrak && brew install yakitrak/yakitrak/notesmd-cli`. Tous les agents qui touchent `docs/spec*` et `docs/todo.md` doivent privilégier `notesmd-cli daily|create|print|search|frontmatter|move` quand la CLI est dispo, et fallback fichier sinon. Avantage majeur sur la CLI officielle Obsidian : **n'exige pas que l'app desktop soit ouverte** (utilisable CI/headless). Voir `framework/agents/_shared/obsidian-doc-protocol.md`.
Defuddle CLI : **fallback** depuis 2026-05-07 (priority `recommended`, anciennement `required` 2026-04-29). Source : https://github.com/kepano/defuddle (MIT, kepano). Install : `npm install -g defuddle`. Usage : `defuddle parse <url|file.html> [--markdown|--json]`. **Rôle révisé** : utiliser **curl.md en premier** pour les URLs ; defuddle est conservé pour les **fichiers HTML locaux** (`page.html`) et comme **fallback** quand curl.md est down ou que l'URL ne peut pas transiter par un service tiers (intranet, secrets en query string). Skill associée : `kepano-defuddle`.
Pandoc : **obligatoire** depuis 2026-04-29 (priority `required`). Source : https://pandoc.org (GPL-2.0+). Install : `brew install pandoc` · `apt install pandoc` · `winget install pandoc`. À invoquer dès qu'un agent lit/produit un format non-Markdown : `.docx`, `.pdf`, `.rst`, `.org`, `.epub`, `.tex`, `.odt`, HTML riche. Jamais de parser ad-hoc. Exemples : `pandoc -f docx -t markdown brief.docx -o docs/brief.md` · `pandoc -f markdown -t pdf docs/spec.md -o docs/exports/spec.pdf`. Voir `framework/agents/_shared/obsidian-doc-protocol.md` (section *CLI Pandoc*).
Token compression: `rtk` (rtk-ai/rtk, MIT) — adopté en base ulk depuis 2026-04-27. Pour les commandes verbose (`git status/log/diff`, `gh pr list/view`, `npm test`, `pytest`, `cargo test`, `terraform plan`, logs CI…), préférer `rtk proxy <cmd>` — gain -60 à -90% tokens. Hook PreToolUse `rtk-compress.sh` actif en base avec whitelist : suggère `rtk proxy` quand approprié. Install : `brew install rtk` · `curl -fsSL https://raw.githubusercontent.com/rtk-ai/rtk/refs/heads/master/install.sh | sh`. Stats : `rtk gain`.
LLM-local: `apfel` **(optionnel, macOS 26+ Apple Silicon)** + `ollama qwen3.6:35b-a3b-mlx-bf16` **(optionnel, multiplateforme, Apple Silicon MLX)** — délèguent les micro-tâches (classification, TODO/secrets, commit message, extraction tags) à un LLM local gratuit. apfel = fichiers courts (<4K tokens), ollama = diffs longs (128K ctx). Install : `brew install Arthur-Ficial/tap/apfel` · `brew install ollama && ollama pull qwen3.6:35b-a3b-mlx-bf16`. Protocole unifié : `framework/agents/_shared/local-llm-protocol.md` · helpers : `framework/tools/llm-local.sh` (`llm_detect`, `llm_commit_message`, `llm_classify_ci_error`, `llm_extract_spec_meta`, …). Utilisé par godspeed (00), 2b3 (08), task-runner (04), ci-guard (54), shuri (01) ; fallback Claude si aucun. Gain mesuré : ~355-795 output tokens/session + latence (apfel ~1s vs Claude 2-5s par micro-tâche). Sprint : `docs/09-research/llm-local-sprint.md`.
Faru : `faru` **(optionnel, kanban git-natif agent-first)** — alternative à Obsidian Kanban pour specs, todos et kata récurrents (dojo). Chaque carte = dossier `docs/backlog/YYYY-MM-DD-TYPE-SLUG/CARD.md`. Board web live (`faru`, localhost:3000), auto-commit git atomique, dispatch natif vers agents Claude, dojo scheduler cron. Install : `npm install -g fluado/faru` (GitHub — non publié sur npm). Protocole : `framework/agents/_shared/faru-protocol.md`. Coexistence recommandée : `docs/todo.md` (Obsidian) pour les tâches de session, `docs/backlog/` (faru) pour specs long-courrier et kata.
Activation mode faru : déclarer `doc-mode: faru` (ou `coexist`) dans le frontmatter de `CLAUDE.md` (ligne `doc-mode: <valeur>`). Auto-détection : si `docs/backlog/` existe et `doc-mode` absent → `coexist`. Valeurs : `obsidian` (défaut sans `docs/backlog/`) · `coexist` (session tasks → `docs/todo.md`, specs/kata → `docs/backlog/`) · `faru` (tout dans `docs/backlog/`).
MCP-only: Figma (no viable CLI). Linear: CLI-first (`framework/tools/linear.sh` + `$LINEAR_API_KEY` + `jq`) — fallback MCP pour opérations complexes. Protocole: `framework/agents/_shared/linear-protocol.md`. Notion: CLI-first (`notion` via `brew install notion-cli` + `notion auth`) — fallback MCP. Protocole: `framework/agents/_shared/notion-protocol.md`.

Full registry: `framework/tools/cli-registry.json` · Skills: `~/.claude/skills/ulk-*/` · `swift-*/` · `flutter-*/`

## Agent System

Primary entry: `/ulk:bruce` (or `"bruce"`) — auto-detects project state, orchestrates all agents.

Key agents: **Bruce (25)** orchestrateur clé de voûte — *Banner Masterpiece* (ULK-258, 2026-05-04) : génie scientifique reconverti en super PM, décompose avant d'agir, triple questionnement *pourquoi/risques/impact aval* avant chaque phase, vérification livrables sous-agents sur 4 critères (scope/complétude/cohérence/aval), **Banner Mode** sur signaux critiques (audit 🚨, scope creep, sécu, contexte > 80%), route les 85 agents sans orphelin · Godspeed (00) diagnostic · Shuri (01) docs pipeline · Task Runner (04) · 2b3 (08) checkpoint · Robocop (11) error fix · Blackemperor (18) multi-mode · Sargeras (45) 10-axis audit · Rodin (46) Socratic · Tony (50) engineer-in-chief (brief → stack + archi + timing) · Strange (16) reverse doc + **prompt reverse-engineering** · ED-209 (52) security audit · **Routine (53)** cloud routine architect · **CI Guard (54)** CI/CD auto-fix · **Context Audit (55)** token waste + health score · **Killbill (56)** cost killer + killswitch Vercel/GitHub/Neon · **Xavier (57)** vérificateur de contexte de travail (comptes/machine/restrictions) · **Stark (58)** designer en chef (brief/marque/URL → design system complet via Hue) · **Alex (59)** conseiller-auditeur musitech (Laravel + IA + APIs musicales) · **Agathe (60)** DA garante du goût, du design system, de la mise en page (review/conseil/garante) · **Mathieu (61)** Senior Product Strategist (audit/advise/llm-integration/roadmap — strate produit/business/UX, complémentaire à Tony et Stark) · **Frodo (62)** auditeur générationnel (5 cohortes Boomers→Gen Alpha × 5 dimensions UX, code + rendu, skill canonique `docs/generational-audit/`) · **Jean-Claude (63)** agent support virtuel — triage et réponse aux issues depuis Claude Code (GitHub Issues via `gh` + Linear via `linear.sh`/MCP) · **Benjamin (64)** devil's advocate & DD lens — frère d'Alex (59), pensée à contre-courant systématique (bleu→rouge, monolithe→micro-services, SaaS→hardware layer) ; invoqué par Tony (50) Phase 3 pour forcer une deuxième opinion structurée ; modes : challenge (contre-argument + alternative concrète) et dd (investor/due diligence lens)

Agent folders: `orchestrators/` · `docs/` · `audit/` · `session/` · `mobile/` · `sync/` · `routines/` + `analyze/` · `deploy/` · `test/` · `frontend/` · `vps/` · `specials/` (quarantaine, vide)

Agent numbering: numéros globaux préservés, prochain: **65**. Registry: `framework/agents/registry.json` (auto-généré via `node framework/cheatheet/generate-registry.cjs`).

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

## Memory

11 agents with persistent memory via `.claude/agents/` + `memory: local`. Stored in `~/.claude/agent-memory-local/<agent>/`.

Orchestrators pass `CONTEXTE PROJET:` blocks to sub-agents (saves 3-10K tokens/agent).

State files (format Obsidian canonique depuis 2026-04-29 — voir `framework/agents/_shared/obsidian-doc-protocol.md`) :
- `docs/07-spec/spec.md` — spec narrative (frontmatter Obsidian + wikilinks + callouts)
- `docs/spec.base` — vue agrégée Obsidian Base (filtres + formules + groupBy)
- `docs/todo.md` — board kanban format plugin Obsidian Kanban (mgmeyers/obsidian-kanban) : `kanban-plugin: board` + `## Colonne` + `- [ ]` carte
- `docs/design.md` — **mémoire graphique racine, source de vérité unique du design** (frontmatter Obsidian + tokens + wikilinks vers cartes). Voir section *Design Source of Truth* ci-dessous.
- `docs/12-design-system/` — artefacts générés (design-model.yaml, SKILL.md, previews HTML)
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

**Pourquoi c'est bien pour les 85 agents du framework** :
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
- `session-practices.md` — **4 règles d'hygiène de contexte** (`/rewind`, `/clear`, sub-agents, `/compact` proactif), Gandalf usage

## Hygiène de contexte (4 règles obligatoires)

Référence canonique : `framework/agents/_shared/context-hygiene-protocol.md` — héritée par tous les agents via `base-rules.md`.

1. **`/rewind`** au lieu de corriger — quand Claude dérive, recule au dernier checkpoint propre et reformule
2. **`/clear`** quand on change de tâche — nouvelle tâche = nouvelle session (après commit + todo + état externe)
3. **Sub-agents** pour explorations lourdes — contexte propre, retourne juste la synthèse
4. **`/compact` proactif à 50-60%** — avec instruction explicite (préserve X, oublie Y), avant le compact auto à 80%

Audit : agent `gandalf` (34, vérifie les 4 règles) · skill `/context-audit` (score 0-100)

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

## Skill /web-design-guidelines (opt-in — UI code review)

Review code UI contre les **Vercel Web Interface Guidelines** (a11y, focus states, semantics, performance, copy). La skill fetch les règles **live** depuis `https://raw.githubusercontent.com/vercel-labs/web-interface-guidelines/main/command.md` à chaque run (via `curl.md`, fallback `defuddle` puis `WebFetch` per politique ulk). Installée via `./install.sh --with-web-design-skill` dans `~/.claude/skills/web-design-guidelines/`.

Invocation : `/web-design-guidelines <file-or-pattern>` (ex: `src/components/**/*.tsx`) — output terse `file:line:rule`.

Coexistence : visual-auditor (03) audit visuel (screenshots / regressions via `mb` ou `shot-scraper`) · frontend-qa (02) audit fonctionnel/perf · seo-auditor (32) SEO · agathe (60) DA garante du design system · stark (58) génération design upstream. `/web-design-guidelines` se concentre sur la lecture **code-level** (Tailwind classes, ARIA, semantic HTML) — passe rapide avant de déléguer aux agents pour le visuel/perf/system.
Source : `framework/community-skills/web-design-guidelines/` (vercel-labs, MIT — github.com/vercel-labs/agent-skills).

## Skills rogertinch — UX & Game Design (opt-in)

Trois skills issues de [rogertinch/claude-skills](https://github.com/rogertinch/claude-skills) (Roger Tinch, MIT) — installées sous `framework/community-skills/rogertinch/` puis déployées dans `~/.claude/skills/` via flags d'install dédiés. Les trois sont **complémentaires** aux agents design ulk : elles fournissent le *corpus de référence*, les agents fournissent l'*orchestration* et la *décision*.

### `ux-movement-design` (opt-in — `--with-ux-movement-skill`)

UX advisor sur le corpus **UX Movement** (319 articles, Anthony Hobday, 2020–2026). Structure de réponse canonique : *diagnostic du pattern violé → mécanisme (cognitif/visuel/usabilité) → pattern de remplacement implémentable → tradeoff explicite*. Références par domaine dans `references/` : `forms.md` · `navigation.md` · `tables.md` · `layout.md` · `components.md`. Auto-invoquée sur les questions UI/UX (forms, navigation, tables, buttons, color, accessibility, "X vs Y", "comment fixer ce composant"). **Hints d'invocation** : agathe (60), stark (58), brique (15-frontend/01), frontend-qa (02).

### `laws-of-ux-design` (opt-in — `--with-laws-of-ux-skill`)

Auditeur UX contre les **30 Laws of UX** ([lawsofux.com](https://lawsofux.com)). Pipeline 4 phases : *orient* (purpose/users/journey) → *law selection* (8–12 lois pertinentes, jamais les 30 mécaniquement) → *assessment* (violations / cautions / strengths) → *severity* (high/medium/low avec fix actionnable). Refs : `laws-summary.md` + `laws-of-ux.json`. Auto-invoquée sur "is this good UX?", "review my design", screenshots/wireframes/Figma soumis. **Hints d'invocation** : visual-auditor (03), agathe (60), frodo (62).

### `lang-game-design` (opt-in, niche — `--with-lang-game-skill`)

Consultant game design tabletop sur les **28 tenets d'Eric M. Lang** (*A Game of Thrones CCG*, *Star Wars: The Card Game*, *Blood Rage*, *Rising Sun*, *Chaos in the Old World*). Application structurée : identifier le vrai problème → sélectionner 2–4 tenets pertinents → recommandation concrète + coût en complexité explicite. Auto-invoquée sur faction design, victory conditions, resource systems, card mechanics, asymétrie. Pas de hook agent (niche) — disponible si un projet ulk dérive vers le game design.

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

Spec : `docs/09-research/spike-caveman-shrink.md` · Protocole : `framework/agents/_shared/caveman-shrink-protocol.md`.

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
- `ui-ux-pro-max-skill` (nextlevelbuilder, 72.8k stars) — lookup design contextuel : 161 palettes industry-specific, 57 font pairings, 99 UX guidelines, 25 chart types × 15 stacks ; complémentaire à `/hue` (génération) vs lookup ; actif automatiquement sur requêtes UI/UX. Install : `/plugin marketplace add nextlevelbuilder/ui-ux-pro-max-skill`. Spike : `docs/09-research/spike-uiux-pro-max-skill.md`. Hints : Stark (58) + Agathe (60).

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
