---
paths:
  - "install.sh"
  - "framework/cli/**"
  - "framework/community-skills/**"
---

# Options install.sh et Community Skills

> **Architecture (v6.x)** : `install.sh` est désormais un wrapper de 15 lignes qui compile et délègue à `ulk install`. Source de vérité : `framework/cli/` (Go). Référence complète : `ulk install --help`.

## Options install.sh (= ulk install)

```bash
./install.sh                              # Installation de base (Swift + Flutter skills + RTK CLI recommandée)
./install.sh --with-figma-skills          # + 7 skills Figma (opt-in depuis 2026-05-28)
./install.sh --with-vps                   # + agents VPS
./install.sh --with-teams                 # + Agent Teams (expérimental)
./install.sh --with-figma-mcp             # + configurer le serveur MCP Figma automatiquement
./install.sh --with-spi-mcp              # + MCP Swift Package Index (elchika) — prérequis : npm install -g @elchika-inc/swift-package-readme-mcp-server
./install.sh --with-addy-skills           # + skills addyosmani
./install.sh --with-a11y-skills           # + skills accessibilité (RAWeb/RAAM)
./install.sh --without-obsidian-skills    # opt-out skills Obsidian (5 bundlées par défaut depuis 2026-04-29)
./install.sh --with-nothing-design        # + skill Nothing design system (dominikmartn)
./install.sh --with-hue-skill             # + skill Hue design language generator (dominikmartn)
./install.sh --with-memory-loop           # + hooks memory loop
./install.sh --with-auto-dream            # + hook Auto Dream consolidation REM-style (24h + 5 sessions → merge doublons, normalise horodatages, archive obsolètes, reconstruit MOC) — sandbox stricte, lock multi-instances, background ; voir _shared/auto-dream-protocol.md
./install.sh --with-xavier-hook           # + hook SessionStart Xavier (carte contexte + mini-diff, 0 tokens Claude)
./install.sh --with-handoff-hook          # + skill /ulk:handoff (default · --quick · --read) + hooks Stop (rappel si stale > 30min) / SessionStart (affiche HANDOFF.md si < 7j) — snapshot session→session gitignored, 0 token bash. Voir _shared/handoff-protocol.md
./install.sh --with-agent-bootstrap       # + hook SessionStart forcing-function (opt-in, le plus invasif) : injecte mini-carte agents pivots (bruce/godspeed/shuri/task-runner/robocop/2b3/tony/sargeras/ed209) + règle « vérifie un agent pertinent avant de répondre » + table Red Flags. Pur shell (0 token Claude). ⚠️ Altère le préfixe de cache (Règle 5) — off par défaut ; ne PAS activer/désactiver en cours de projet. Script : `framework/tools/hooks/agent-bootstrap.sh`. Voir _shared/behavioral-eval-protocol.md.
./install.sh --with-auto-skill-review     # + génération auto de skills via Auto Dream Phase D4.5 (mode review : patterns → ~/.claude/skills/_pending/) — TF-IDF + Jaccard sur docs/_memory/, seuil confidence 0.75, synthèse haiku, désactivé si vault < 20 entrées. Gestion : `lovecraft skill list|show|accept|demote|promote`. Voir _shared/auto-dream-protocol.md § D4.5
./install.sh --with-update-check          # (activé par défaut) vérification quotidienne propose-only (binaire, agents/skills, CLIs manquantes) — 1×/jour, pur shell (0 token), n'applique jamais sans accord. Opt-out : `--without-update-check`. Voir _shared/update-check-protocol.md
./install.sh --with-cli-telemetry         # + hook CLI usage tracking → ./framework/tools/cli-report.sh
./install.sh --with-accountability        # + audit trail mutations (Edit/Write/Bash) → .ulk-reports/accountability.jsonl + read coverage ratio (doc loadable/lue, inspiré nav-stats ULK-280) → .ulk-reports/read-coverage.jsonl · rapport : `accountability-report.sh --read-coverage`
./install.sh --with-context-mode          # + Context Mode hook + skill /context-mode (query/list/stats/purge) → ~/.claude/state/context-mode.sqlite, économie -$8 à -$24/mois sur output tokens
./install.sh --with-statusline            # + statusline ulk (cwd · modèle · ctx% · P0 Kanban · git hash) → ~/.claude/statusline-command.sh
./install.sh --with-logo-generator-skill  # + skill logo-generator (SVG+PNG logos via Gemini API, requiert GEMINI_API_KEY)
./install.sh --with-cwb-app-icon          # + skill cwb-app-icon (SnapAI → AppIcon natif iOS/macOS, requiert clé OpenAI)
./install.sh --with-caveman-skill         # + skill caveman-compress (compression CLAUDE.md -46% tokens, MIT)
./install.sh --with-caveman-output-skill  # + skill /caveman output mode (-79% tokens rapports agents, ADOPT-CONDITIONAL)
./install.sh --with-tech-debt-skill       # + skill /tech-debt-audit (ksimback, MIT) — audit dette technique cité file:line → TECH_DEBT_AUDIT.md (complémentaire à sargeras 45)
./install.sh --with-engineering-rules     # + 5 livres fondamentaux en règles MUST/SHOULD path-scoped (Clean Code, Clean Architecture, DDD Distilled, Pragmatic Programmer, Release It! — ciembor/agent-rules-books, MIT) → ~/.claude/rules/books/
./install.sh --with-web-design-skill      # + skill /web-design-guidelines (vercel-labs, MIT) — review UI code (a11y, focus, semantics, copy) contre les Vercel Web Interface Guidelines (complémentaire à visual-auditor 03 / khadgar 02 / agathe 60)
./install.sh --with-ux-movement-skill     # + skill ux-movement-design (rogertinch, MIT) — UX advisor sur le corpus UX Movement (319 articles, Anthony Hobday, 2020–2026) : diagnostic → mécanisme → pattern → tradeoff (complémentaire à agathe 60 / stark 58 / khadgar 02 / brique)
./install.sh --with-laws-of-ux-skill      # + skill laws-of-ux-design (rogertinch, MIT) — audit UI contre les 30 Laws of UX (lawsofux.com) : violations + severity + fixes actionnables (complémentaire à visual-auditor 03 / frodo 62 / agathe 60)
./install.sh --with-lang-game-skill       # + skill lang-game-design (rogertinch, MIT) — consultant game design tabletop sur les 28 tenets d'Eric M. Lang (factions, victory conditions, asymétrie) ; opt-in niche
./install.sh --with-visual-explainer-skill # + skill visual-explainer (nicobailon, MIT) — transforme la sortie terminale en pages HTML self-contained : diagrammes Mermaid (zoom/pan), diff-review, plan-review, project-recap, slides, fact-check, share-page, tables stylées (rendu auto > 3 colonnes) ; output dans ~/.agent/diagrams/ ; complémentaire à architecture-diagram (HTML+SVG simple) et kami (documents pro parcheminés)
./install.sh --with-ai-adoption-skill     # + skill /ai-adoption (ulk, MIT ; méthodo loupe) — part de code IA via signaux git (Co-Authored-By, footers, bots) ; agrégation hebdo + adoption % ; ground truth `.ulk-reports/accountability.jsonl` ; 0 token, sans API. Complémentaire à obiwan (61), picsou (56).
./install.sh --with-ehmo-web-skill        # + skill web-platform-guidelines (ehmo, MIT) — référentiel design web + WCAG 2.2 (70+ règles, 11 catégories) ; renommée de web-design-guidelines → web-platform-guidelines pour éviter la collision avec la skill vercel-labs (review de code). Les 6 skills natives ehmo (macOS/iOS/iPadOS/watchOS/tvOS/Android) sont en registry — voir `ulk skills update`, pas de flag.
./install.sh --with-caveman-shrink        # + caveman-shrink MCP proxy (-60% cache write sur tools/list descriptions, MIT) — voir docs/research/spike-caveman-shrink.md
./install.sh --with-managed-agents        # + Managed Agents support : ant CLI (beta) + generate-managed-agents.cjs + env templates → framework/managed-agents/ · IDs → .ulk/managed-agents/ids.json
./install.sh --with-faru                  # (no-op depuis 2026-05-18 : faru actif par défaut) → installe faru CLI si absent ; kanban git-natif, une spec = un CARD.md dans `docs/backlog/`.
./install.sh --without-faru               # opt-out : ne pas installer faru CLI. Bruce détecte alors les projets legacy (docs/07-spec/spec.md) et reste en mode obsidian. Pour pérenniser : déclarer `doc-mode: obsidian` dans le frontmatter de `CLAUDE.md`.
# HARD-GATE spec→code (opt-in, config projet, PAS un flag d'install) : `gate: spec-required` dans frontmatter CLAUDE.md (ou `ULK_SPEC_GATE=1`) → task-runner + bruce refusent le build sans carte spec approuvée. Défaut OFF. Spec : `_shared/faru-protocol.md` § HARD-GATE.
./install.sh --with-sentinel              # + hook Sentinel (cascade xavier+ed209 pre-push, picsou+ed209 pre-deploy, mode remind par défaut) → ~/.claude/hooks/sentinel.sh · log: .ulk-reports/sentinel-log.jsonl · unlock: touch .ulk/sentinel-cleared
./install.sh --with-review-gate           # + filet Stop review-gate : rappelle /code-review + /simplify si un fichier non-doc (code/tests/config, exclut *.md et docs/) a changé sans review récente (.ulk/review-cleared < 30min) ni trailer review-overridden. Non bloquant, pur shell (0 token). Complète le gate dur task-runner (Phase 3.1.6) + backstop 2b3. Bypass : REVIEW_GATE_BYPASS=1. Doctrine : _shared/review-gate-protocol.md
./install.sh --with-worktree-guard        # + hook SessionStart/SessionEnd worktree-guard (#228) : détecte les sessions Claude concurrentes sur un même working tree (lockfiles .ulk/sessions/, purge PID mort/24h) → recommande `ulk wt new <slug>` (propose-only, pur shell, 0 token hors collision). Complément CLI : `ulk wt new|list|done`. Voir _shared/worktree-protocol.md § Sessions interactives
./install.sh --with-code-graph           # + Code Review Graph MCP (ADOPT-CONDITIONAL, Python 3.10+ requis) : pip install code-review-graph && code-review-graph index . — gain −8.2× moyen (−49× cas optimal monorepo) · MCP-native 22 tools · Tree-sitter + SQLite
./install.sh --with-session-defaults     # + skill /session-defaults (opt-in) — écrit CLAUDE_CODE_DISABLE_1M_CONTEXT=1 + CLAUDE_AUTOCOMPACT_PCT_OVERRIDE=80 dans ~/.claude/settings.json ; désactive contexte 1M Opus (4.7/4.8), force compact proactif à 80% ; idempotent
./install.sh --with-kami-skill             # + skill kami (tw93) — documents pro (One-Pager, Long Doc, Letter, Portfolio, Resume, Slides) ; esthétique parcheminée + accents encre
./install.sh --with-container-clis        # + bundle container (docker · kubectl · helm · k9s · lazydocker)
./install.sh --with-monitoring-clis       # + bundle monitoring (vegeta · hyperfine · gping · mtr)
./install.sh --with-ai-clis              # + bundle AI (ollama · apfel · aider · llm)
./install.sh --with-doc-clis             # + bundle doc (mdbook · vale · markdownlint-cli2 · pandoc déjà required)
./install.sh --with-data-clis            # + bundle data (jq · yq · csvkit · duckdb · visidata)
./install.sh --with-design-clis          # + bundle design (imagemagick · ffmpeg · svgo · sharp-cli)
./install.sh --with-devops-clis          # + bundle devops (terraform · ansible · pulumi · act)
./install.sh --with-mobile-clis          # + bundle mobile (xcrun · bundler · fastlane · expo · eas-cli)
./install.sh --with-obscura              # + Obscura headless browser Rust (required, depuis 2026-05-07) — scraping JS-rendered, JS eval, multi-URL parallèle, serveur CDP · coexiste avec shot-scraper
./install.sh --with-curl-md              # + curl.md CLI (required, depuis 2026-05-07, activé par défaut) — URL → Markdown pour agents (wevm, MIT) · remplace WebFetch + defuddle parse <url> · service public gratuit, pas d'API key
./install.sh --with-mini-browser         # + mb CLI navigateur (required, depuis 2026-05-14, activé par défaut) — **CLI navigateur primaire** pour toute interaction stateful (login/form/multi-étapes, observe→act loop, recording, audit one-shot) · runablehq, MIT · npm install -g @runablehq/mini-browser · démarrer Chrome : `mb-start-chrome`
# --- Sélection Camille Roux 2026 v3 (skills + plugins externes) ---
./install.sh --with-token-efficient-skill   # + skill token-efficient (drona23, MIT) — drop-in CLAUDE.md -63% tokens output, merger dans CLAUDE.md projet ou user-global
./install.sh --with-best-practice-skill     # + skill best-practice (shanraisshan) — référence bonnes pratiques Claude Code production (prompts, decomposition, contexte, hooks, plugins, MCP)
./install.sh --with-claude-seo-skill        # + skill /claude-seo (AgriciDaniel, MIT) — audit SEO + GEO universel (technique, on-page, moteurs IA, GSC/GA4) ; complément ad-hoc à seo-auditor (32)
./install.sh --with-claude-health-skill     # + skill /health (tw93, MIT) — audit config Claude Code 6 couches (permissions, hooks, MCP, skills, agents, settings) ; complément à gandalf (34) + /context-audit
./install.sh --with-understand-anything-skill # + skill /understand-anything (Lum1104, MIT) — codebase → knowledge graph interactif ; complément à code-review-graph
./install.sh --with-jeffallan-skills        # + skill jeffallan-skills (Jeffallan, MIT) — catalogue référence 66 skills full-stack (cherry-pick uniquement)
./install.sh --with-claude-hud              # + instructions install plugin claude-hud (jarrodwatts, MIT) — HUD temps réel session, complément statusline ulk
./install.sh --with-claude-subconscious     # + instructions install claude-subconscious (letta-ai, expérimental) — mémoire persistante inter-sessions, complément à memory loop ulk
./install.sh --with-codeburn                # + instructions install codeburn (AgentSeal, MIT) — TUI dashboard coût tokens multi-client, complément à picsou (56)
./install.sh --with-claudoscope             # + instructions install Claudoscope (cordwainersmith) — app macOS native, dashboard inter-sessions
./install.sh --with-claude-replay           # + instructions install claude-replay (es617) — convertit transcripts en lecteurs HTML autonomes
./install.sh --with-desktop-recorder-skill # + skill desktop-recorder (MobAI-App, MIT) + CLI deskagent (brew, macOS 14+ Apple Silicon) — screencasts macOS déterministes via ScreenCaptureKit + AXPress + Vision OCR ; pipeline explore→screenplay→dry-run→record→export. Mode scénariste disponible hors Apple Silicon.
# --- Skills dev workflow (inbox Melvynx, absorbed + improved) ---
./install.sh --with-oneshot-skill         # + skill /oneshot (izo, MIT) — Explore→Code→Test→Ship ultra-rapide ; Phase SHIP optionnelle (commit conventionnel) ; absorbe commit + ultrathink
./install.sh --with-prompt-creator-skill  # + skill /prompt-creator (izo, MIT) — prompt engineering Claude/GPT ; Phase 0 discovery interview (absorbe grill-me) ; stress_test_mode
./install.sh --with-merge-skill           # + skill /merge (izo, MIT) — Mode MERGE (conflits contextuel) + Mode FIX (commentaires PR non résolus, absorbe fix-pr-comments) ; FIX→MERGE combinable
./install.sh --with-skill-manager-skill   # + skill /skill-manager (izo, MIT) — authoring SKILL.md (CC, Codex, Cursor) + AGENTS.md/.agents/rules/*.md (absorbe rules-manager) ; init, add, optimize
./install.sh --with-environments-manager-skill # + skill /environments-manager (izo, MIT) — worktree-up/down/dev idempotents ; DB isolée ; Claude Code, Cursor, Codex ; refs Codex Local Environments
./install.sh --with-agents-managers-skill # + skill /agents-managers (izo, MIT) — création agents Claude Code (XML prompts, tools, background) + conventions ulk (durability, golden tests, numbering 80-99)
./install.sh --with-nextjs-skills         # + bundle 4 skills Next.js (izo, MIT) : nextjs-setup-project (Next.js 15+TanStack+shadcn+themes), nextjs-add-prisma-db (Prisma+PostgreSQL), nextjs-setup-better-auth (Better Auth+Email OTP+Resend), create-vitejs-app (Vite+Tailwind v4+shadcn)
./install.sh --with-playwright-qa-skill   # + skill /playwright-qa (Shubham Sharma, MIT) — audit QA live : headed browser, vidéo .webm + chapters, console errors, audit liens, rapport HTML auto ; distinct de l'agent e2e (CI). Prérequis : npm install -g playwright-cli
./install.sh --dry-run                    # Simuler sans modifier
./install.sh --wizard                     # Forcer le wizard interactif même sur reinstall
```

## CLIs requises en base

NotesMD CLI (Yakitrak, communautaire) — CLI Go vault Obsidian sans app desktop (CI / headless / hooks). Priority `required`, depuis 2026-04-29. Source : github.com/Yakitrak/notesmd-cli (MIT).
Install : `brew tap yakitrak/yakitrak && brew install yakitrak/yakitrak/notesmd-cli`. Vérifier : `notesmd-cli --version`. Setup : `notesmd-cli add-vault path="$(pwd)"`.
Usage : `notesmd-cli daily|create|print|search|frontmatter|move|list …`. Protocole : `_shared/obsidian-doc-protocol.md`.

Defuddle (kepano) — Extracteur HTML → Markdown propre. **Fallback** depuis 2026-05-07 (priority `recommended`, anciennement `required` 2026-04-29). Source : https://github.com/kepano/defuddle (MIT). Note : le package `defuddle-cli` historique est fusionné dans `defuddle`.
Install : `npm install -g defuddle` (ou `npx defuddle …` pour usage ponctuel). Vérifier : `defuddle --version`.
Usage : `defuddle parse <url|file.html> [--markdown|--json] [--property X]`. **Rôle révisé** depuis 2026-05-07 : **fallback** lorsque `curl.md` est down ou pour les **fichiers HTML locaux** uniquement. Le premier réflexe URL→Markdown est désormais `curl.md`. Skill associée : `~/.claude/skills/kepano-defuddle/`.

curl.md (wevm) — URL → Markdown optimisé pour agents. Priority `required`, depuis 2026-05-07. Source : github.com/wevm/curl.md (MIT). Gratuit, pas d'API key.
Install : `curl -fsSL https://curl.md/install.sh | bash` ou `npm install -g curl.md`. Vérifier : `curl.md --version`. Sans install : `curl https://curl.md/<URL>`.
**Premier réflexe** pour toute URL — remplace `WebFetch` et `defuddle parse <url>`. Fallback : `curl.md` → `defuddle` (HTML local) → `WebFetch`. ⚠️ Jamais avec secrets/query-string ni intranet. Protocole : `_shared/curl-md-protocol.md`.

Pandoc — Convertisseur universel de documents. Promu en base ulk depuis 2026-04-29 (priority `required` dans `framework/tools/cli-registry.json`). Source : https://pandoc.org (GPL-2.0+).
Install : `brew install pandoc` · `apt install pandoc` · `winget install pandoc`. Vérifier : `pandoc --version`.
Règle : à invoquer dès qu'un agent lit/produit un format non-Markdown (`.docx`, `.pdf`, `.rst`, `.org`, `.epub`, `.tex`, `.odt`, HTML riche). Ne JAMAIS réécrire un parser ad-hoc. Voir protocole `framework/agents/_shared/obsidian-doc-protocol.md` (section *CLI Pandoc*).

Shot-Scraper (simonw) — Capture web headless : screenshots, PDF, arbre d'accessibilité, auth. **Priority `required` depuis 2026-05-06**. Source : https://github.com/simonw/shot-scraper (MIT).
Install : `pip install shot-scraper && shot-scraper install`. Vérifier : `shot-scraper --version`.
Usage : `shot-scraper <url> -o file.png` · `shot-scraper accessibility <url>` · `shot-scraper pdf <url> file.pdf` · `shot-scraper auth <url> auth.json`. JS eval + scraping multi-URL → Obscura.
Protocole : `framework/agents/_shared/shot-scraper-protocol.md`. Agents : visual-auditor (03), khadgar (02), seo-auditor (32), agamotto (17).

mb (runablehq/mini-browser) — CLI navigateur Unix-style. **Primaire pour toute interaction stateful** (priority `required`, depuis 2026-05-14). Source : github.com/runablehq/mini-browser (MIT).
Install : `npm install -g @runablehq/mini-browser`. Bootstrap : `mb-start-chrome`. Vérifier : `mb --help`.
Usage : `mb go <url>` · `mb snap` · `mb shot <f.png>` · `mb click/type/fill` · `mb record start/stop` · `mb js <code>` · `mb wait` · `mb audit`.
Routage : URL texte → `curl.md` · stateful/login/form → **`mb`** · visuel/PDF → `shot-scraper` · scraping ≥5 URLs → `obscura`. Protocole : `_shared/mini-browser-protocol.md`.

Obscura (h4ckf0r0day) — Headless browser Rust, 30 MB RAM, CDP, stealth. Priority `required`, depuis 2026-05-07. Source : github.com/h4ckf0r0day/obscura (Apache-2.0).
Install : `cargo install --git https://github.com/h4ckf0r0day/obscura` ou binaires GitHub. Activation : `./install.sh --with-obscura`. Vérifier : `obscura --version`.
Usage : `obscura fetch <url> --eval "<js>"` · `obscura scrape urls.txt --concurrency N` · `obscura serve --port 9222 --stealth`. Rôle : scraping JS-rendered, JS eval, multi-URL parallèle (~5-10× plus rapide), CDP.
Protocole : `framework/agents/_shared/obscura-protocol.md`. Agents : visual-auditor (03), khadgar (02), seo-auditor (32), agamotto (17).

gcloud CLI (Google Cloud SDK) — **opt-in pour Vertex AI ADC**. Requis uniquement si vous utilisez Google Gemini via Vertex AI (sans `GEMINI_API_KEY`). Non installé par `./install.sh` — setup manuel une fois par machine.
Install : `brew install --cask google-cloud-sdk` (macOS) · `curl https://sdk.cloud.google.com | bash` (Linux). Vérifier : `gcloud --version`.
Auth ADC : `gcloud auth application-default login` → écrit `~/.config/gcloud/application_default_credentials.json`. Projet : `gcloud config set project <project-id>`.
Contexte ulk : `ulk export --target vertex` génère `VERTEX.md` documentant ce flow. Protocole : `framework/agents/_shared/multi-provider-protocol.md` § Vertex AI ADC. Requis si vous utilisez Gemini en contexte GCP/enterprise (IAM, VPC-SC, billing isolé) ; inutile si vous avez `GEMINI_API_KEY`.

RTK (Rust Token Killer) — proxy CLI qui compresse la sortie des commandes verbose (-60 à -90% tokens). Adopté en base ulk depuis 2026-04-27 (priority `required` dans `framework/tools/cli-registry.json`).

Install : `brew install rtk` (macOS) · `curl -fsSL https://raw.githubusercontent.com/rtk-ai/rtk/refs/heads/master/install.sh | sh` (Linux/macOS) · `cargo install --git https://github.com/rtk-ai/rtk` · binaires : github.com/rtk-ai/rtk/releases.
Source : github.com/rtk-ai/rtk (MIT) · ⚠️ collision de nom avec `reachingforthejack/rtk` (Rust Type Kit) — vérifier avec `rtk --version`.
Usage : `rtk proxy <cmd>` ou `<cmd> | rtk` pour les sorties volumineuses (npm test, gh pr list, terraform plan, logs CI). Stats : `rtk gain` · `rtk gain --history`.
Hook PostToolUse de réécriture transparente : suivi (limites actuelles du protocole hooks Claude Code pour la modification d'output).

## Community Skills (bundlés par défaut)

Swift (7) : SwiftUI Pro, SwiftData Pro, Concurrency Pro, Testing Pro, iOS A11y, Architecture, Security — installés sous `~/.claude/skills/swift-*/`
Flutter (12) : 10 skills officielles `flutter/skills` (BSD-3, équipe Flutter) — `flutter-add-integration-test` · `flutter-add-widget-preview` · `flutter-add-widget-test` · `flutter-apply-architecture-best-practices` · `flutter-build-responsive-layout` · `flutter-fix-layout-issues` · `flutter-implement-json-serialization` · `flutter-setup-declarative-routing` · `flutter-setup-localization` · `flutter-use-http-package` ; + 2 communautaires Harishwarrior (MIT) : `flutter-tester`, `owasp-mobile-security` — toutes installées sous `~/.claude/skills/flutter-*/`. Source officielle : https://github.com/flutter/skills. Consommées par Andreide (48).
context-audit (1) : `/context-audit` — health score 0-100, détecte token waste (MCP inutiles · CLAUDE.md bloaté · skills surdimensionnées · settings manquants) — installé sous `~/.claude/skills/context-audit/`
symbols (1) : `/symbols list|view|refs` — navigation LSP TypeScript/JavaScript ; remplace la lecture fichier entier quand on cherche un symbole spécifique ; économies mesurées −40 à −74% sur fichiers > 150L — installé sous `~/.claude/skills/symbols/` · prérequis : `npm install -g typescript-language-server typescript`
architecture-diagram (1) : `/architecture-diagram` — diagrammes d'architecture HTML+SVG self-contained, $0, aucune API, 100% local (Cocoon-AI, MIT) — installé sous `~/.claude/skills/architecture-diagram/` · hint d'invocation depuis shuri (01) et strange (16)
Obsidian/kepano (5) : `obsidian-markdown` (frontmatter+wikilinks+callouts) · `obsidian-bases` (.base files, vues filtrées avec formules) · `obsidian-cli` (interaction vault en ligne de commande) · `json-canvas` (.canvas files, mind maps/flowcharts) · `defuddle` (extraction Markdown propre depuis le web) — installés sous `~/.claude/skills/kepano-*/` · **base canonique pour la doc ulk** (specs = `obsidian-markdown` + `obsidian-bases` ; todo = format plugin Kanban Obsidian, voir `framework/agents/_shared/obsidian-doc-protocol.md`) · opt-out via `--without-obsidian-skills`

figma-skills (7, opt-in) : figma-use, figma-implement-design, figma-code-connect, figma-generate-library, figma-generate-design, figma-create-design-system-rules, figma-create-new-file — installés sous `~/.claude/skills/figma-*/` via `--with-figma-skills` · hints : brique, agamotto (17)

cwb-app-icon (1, opt-in) : `/cwb-app-icon` — génère AppIcon.appiconset natif via SnapAI (IA, ~$0.04) + mobicon · iOS 26 Liquid Glass · macOS/watchOS · installé sous `~/.claude/skills/cwb-app-icon/` via `--with-cwb-app-icon`
hue (1, opt-in) : `/hue` — génère un design language complet (design-model.yaml + SKILL.md + tokens + composants + previews HTML) à partir d'une marque, URL, screenshots ou codebase · installé sous `~/.claude/skills/hue/` via `--with-hue-skill`
logo-generator (1, opt-in) : `/logo-generator` — génère logos SVG+PNG via Google Gemini API (~$0.01-0.05/image, requiert `GEMINI_API_KEY`) · pipeline 5 phases (brief → concepts → SVG → PNG → showcase) · installé sous `~/.claude/skills/logo-generator/` via `--with-logo-generator-skill` · hint d'invocation depuis Stark (58)
caveman-output (1, opt-in) : `/caveman` — mode output télégraphique ; −79% tokens rapports agents (2b3, ci-guard), −18 à −24% session complète ; règle : clean→caveman, bloquant/🚨→normal ; aucun prérequis — installé sous `~/.claude/skills/caveman-output/` via `--with-caveman-output-skill` · spike : `docs/research/spike-caveman.md`
session-defaults (1, opt-in) : `/session-defaults` — écrit `CLAUDE_CODE_DISABLE_1M_CONTEXT=1` + `CLAUDE_AUTOCOMPACT_PCT_OVERRIDE=80` dans `~/.claude/settings.json` ; idempotent, non-destructif (merge) ; désactive contexte 1M Opus (4.7/4.8) → force 200K + compact auto à ~155K ; redémarrer Claude Code après application — installé sous `~/.claude/skills/session-defaults/` via `--with-session-defaults`
tech-debt-audit (1, opt-in) : `/tech-debt-audit` — audit dette technique opinionné (3 phases : orient → audit 9 dimensions → deliverable), file:line cité, section *"looks bad but actually fine"* obligatoire, mode repeat-run (RESOLVED/NEW), spawn subagents si > 50k LOC ; produit `TECH_DEBT_AUDIT.md` à la racine du repo · ksimback, MIT — installé sous `~/.claude/skills/tech-debt-audit/` via `--with-tech-debt-skill` · **complémentaire** à sargeras (45) audit 10 axes scoré et ed209 (52) sécurité OWASP · hint d'invocation depuis sargeras (45)
ai-adoption (1, opt-in) : `/ai-adoption` — part de code IA via signaux git (Co-Authored-By, footers, bots) ; agrégation hebdo + adoption % ; ground truth `.ulk-reports/accountability.jsonl` ; rendu visual-explainer ; 0 token, aucune API. Méthodo loupe (StephanSchmidt, MIT) — installé via `--with-ai-adoption-skill` · complémentaire à obiwan (61), picsou (56), 2b3 (08)
web-design-guidelines (1, opt-in) : `/web-design-guidelines <file-or-pattern>` — review code UI contre les Vercel Web Interface Guidelines (a11y, focus states, semantics, performance, copy) ; fetch live des règles via `curl.md` à chaque run (fallback `defuddle` puis `WebFetch`) ; output terse `file:line` ; vercel-labs, MIT — installé sous `~/.claude/skills/web-design-guidelines/` via `--with-web-design-skill` · **complémentaire** à visual-auditor (03) visuel, khadgar (02) fonctionnel, agathe (60) DA design system
ux-movement-design (1, opt-in) : UX advisor sur le corpus UX Movement (319 articles, Anthony Hobday, 2020–2026) ; structure de réponse *diagnostic → mécanisme → pattern → tradeoff* ; références par domaine dans `references/` (forms, navigation, tables, layout, components) ; rogertinch, MIT — installé sous `~/.claude/skills/ux-movement-design/` via `--with-ux-movement-skill` · **hints d'invocation** depuis agathe (60), stark (58), brique (15-frontend/01), khadgar (02)
laws-of-ux-design (1, opt-in) : auditeur UX contre les 30 Laws of UX (lawsofux.com) ; pipeline 4 phases (orient → law selection 8–12 → assessment → severity high/medium/low) ; output structuré violations + cautions + strengths ; refs `laws-summary.md` + `laws-of-ux.json` ; rogertinch, MIT — installé sous `~/.claude/skills/laws-of-ux-design/` via `--with-laws-of-ux-skill` · **hints d'invocation** depuis visual-auditor (03), agathe (60), frodo (62)
lang-game-design (1, opt-in, niche) : consultant game design tabletop sur les 28 tenets d'Eric M. Lang (*A Game of Thrones CCG*, *Blood Rage*, *Rising Sun*…) ; faction design, victory conditions, resource systems, asymétrie ; *"Components are the game, not the rules"* ; rogertinch, MIT — installé sous `~/.claude/skills/lang-game-design/` via `--with-lang-game-skill`
kami (1, opt-in) : documents pro générés par IA (One-Pager, Long Doc, Letter, Portfolio, Resume, Slides) ; esthétique parcheminée + accents bleu encre, SVG inline (12 types), multilingue EN/ZH/JA, profil marque via `~/.config/kami/brand.md` — installé via `./install.sh --with-kami-skill` (`npx skills add tw93/kami -a claude-code -g -y`) · hooks : Shuri (01) docs pipeline, obiwan (61) livrables produit, Tony (50) specs/briefs
visual-explainer (1, opt-in) : sortie terminale → pages HTML self-contained. 8 commandes : `generate-web-diagram` · `generate-visual-plan` · `diff-review` · `plan-review` · `project-recap` · `generate-slides` · `fact-check` · `share-page`. Rendu auto tables ≥ 3 colonnes. Output `~/.agent/diagrams/`. nicobailon, MIT — via `--with-visual-explainer-skill` · complémentaire à `architecture-diagram` et `kami` · hints : shuri (01), strange (16), 2b3 (08), obiwan (61), sargeras (45)
web-platform-guidelines (1, opt-in) : référentiel de design web framework-agnostique (WCAG 2.2, MDN, web.dev) — 70+ règles sur 11 catégories : a11y, responsive, sémantique HTML, perf, formulaires, animations, typo, dark mode, i18n, PWA ; déclenchée auto sur les tâches web. **Renommée de `web-design-guidelines` → `web-platform-guidelines`** pour éviter la collision avec la skill vercel-labs homonyme (review de code). ehmo, MIT — installé sous `~/.claude/skills/web-platform-guidelines/` via `--with-ehmo-web-skill` · **distincte** de `web-design-guidelines` (vercel-labs, *review de code* `file:line`) : celle-ci est un *référentiel* de design · hooks d'invocation : agathe (60), stark (58), brique, khadgar (02) · pendant web des 6 skills natives ehmo (registry, voir ci-dessous)
desktop-recorder (1, opt-in) : screencasts macOS — pipeline `explore → screenplay → dry-run → record → export`. Double dépendance : skill MobAI-App (MIT) + CLI `deskagent` (brew, macOS 14+ Apple Silicon — `deskagent doctor`). Mode scénariste disponible hors Apple Silicon. Via `--with-desktop-recorder-skill` · complémentaire à visual-auditor (03)

## Skills externes (registry — via `ulk skills update`)

Skills tierces déclarées dans `framework/skills-sources.json` et récupérées à la demande via `ulk skills update` (npx skills add) — **pas** vendorées dans le repo, **pas** de flag `--with-X` (le flag est réservé aux skills bundlées dans `community-skills/`). Lister : `ulk skills list`.

hallmark (Nutlope/hallmark, MIT — Together AI) — **skill design PRIORITAIRE**. Génère/audite/refond des UI (HTML+CSS) anti-slop : 22 thèmes, 4 verbes (build/audit/redesign/study), 65+ tests. **En tête** du `loads_skills` de stark (58), agathe (60), brique (01), visual-auditor (03), agamotto (17). Install : `ulk skills update` ou `npx skills add nutlope/hallmark`. Voir `_shared/design-source-protocol.md` §5bis.

ux-writing (content-designer/ux-writing-skill, MIT, 83★) — UX writing / microcopy (boutons, erreurs, états vides, formulaires, onboarding, voice & tone). 4 standards Purposeful · Concise · Conversational · Clear. **Dépendance de minitel (67)**. Install : `ulk skills update` ou `npx skills add https://github.com/content-designer/ux-writing-skill --skill ux-writing`.

platform-design-skills × 6 (ehmo/platform-design-skills, MIT) — Apple HIG + Material Design 3 : `macos-design-guidelines` · `ios-design-guidelines` · `ipados-design-guidelines` · `watchos-design-guidelines` · `tvos-design-guidelines` · `android-design-guidelines`. Install : `ulk skills update` ou `npx skills add https://github.com/ehmo/platform-design-skills --skill <slug>`. **Hints** : isaac (27) Apple, andreide (48) Android. Note : `web-design-guidelines` (7e skill) vendoré renommé `web-platform-guidelines` pour éviter collision.

modern-web-guidance (GoogleChrome/modern-web-guidance, Apache-2.0, 1130★) — référentiel d'**APIs web modernes** (Chrome + Edge). Pousse les agents à utiliser View Transitions, scroll-driven animations, container queries, `:has()`, `popover`, `content-visibility`, `:user-valid`, CWV (LCP/INP) — pas le backend. (+33pp d'uplift évalué). Install : `ulk skills update` ou `npx skills add GoogleChrome/modern-web-guidance`. Recherche : `npx modern-web-guidance@latest search "<tâche>"`. **Hints** : brique (01), khadgar (02), perf-auditor (07). Distincte de `web-design-guidelines` (vercel-labs, code) et `web-platform-guidelines` (ehmo, WCAG 2.2).

desktop-recorder (MobAI-App/desktop-recorder-skill, MIT) — skill seule = mode scénariste uniquement. Pour l'enregistrement effectif : `deskagent` requis (`brew tap mobai-app/tap && brew install mobai-app/tap/deskagent` — macOS 14+ Apple Silicon). Install skill : `ulk skills update` ou `npx skills add https://github.com/MobAI-App/desktop-recorder-skill --skill desktop-recorder`. Full : `./install.sh --with-desktop-recorder-skill`.

foundation-models × 2 (rudrankriyam/Foundation-Models-Framework-Example, MIT — Rudrank Riyam, même auteur que `asc-cli-skills` utilisée par isaac) — skills pour les apps Apple qui embarquent l'**IA on-device** via le framework `FoundationModels` (modèle 3B Apple Intelligence, iOS 26+/macOS 26+, Apple Silicon). Deux slugs : `foundation-models-app-builder` (recettes Swift : sessions, structured/guided generation `@Generable`, dynamic schemas, tool calling, RAG, voice, HealthKit, App Intents, multilingue) · `foundation-models-os27-updater` (migration des APIs OS 26 → OS 27/Xcode 27 : Private Cloud Compute, image input, reasoning controls, transcripts, custom executors). Install : `ulk skills update` ou `npx skills add rudrankriyam/Foundation-Models-Framework-Example --skill <slug>`. **Hint d'invocation** : isaac (27) — `app-builder` en Phase 2-3 quand l'app embarque de l'IA on-device, `os27-updater` en mode ENHANCE sur un projet FoundationModels existant. ⚠️ **Distinctes d'`apfel`** (CLI registry, `framework/tools/cli-registry.json`) : apfel expose FoundationModels en *ligne de commande* pour les micro-tâches internes d'ulk (commit messages, classification — voir `_shared/local-llm-protocol.md`), tandis que ces skills génèrent le *code de l'app finale* qui appelle `LanguageModelSession` nativement.

open-design suite (nexu-io/open-design, Apache-2.0, 53 730★) — 137 skills, 150 design systems brand-grade, 5 directions visuelles. Deux slugs en registry :
- **`creative-director`** — brief → directions visuelles → critique 5D → artefact. `npx skills add nexu-io/open-design --skill creative-director`.
- **`design-md`** — génère `design.md` (tokens, palette, typo). Pipeline `/hue` → `design-md`. `npx skills add nexu-io/open-design --skill design-md`.

**Hints** : stark (58) · agathe (60). **Coexistence** : `/hue` → `creative-director` → `design-md` → Brique/Figma.

gstack (garrytan/gstack, MIT, 103 587★) — équipe d'ingénierie virtuelle (Garry Tan, YC). **23 spécialistes** + **8 power tools** (slash commands Markdown). `/gstack` : browser headless QA + anti-prompt-injection. Commandes : `/review` (gate pass/fail) · `/qa` · `/security` (OWASP+STRIDE) · `/office-hours` · `/pair-agent`. Install : `ulk skills update` ou `npx skills add garrytan/gstack`. **Hint** : isaac (27) Phase 0 + Phase 5.

improve (shadcn/improve, MIT) — advisor codebase **read-only** par shadcn. Audite **9 catégories** (correctness · security · perf · tests · tech-debt · deps · DX · docs · direction), priorise par leverage, écrit des **plans handoff** dans `plans/` — pour un modèle moins cher. Variantes : `full` · `quick` · `deep` · `security` · `branch` · `next` · `plan` · `execute` (worktree isolé) · `reconcile`. Ne modifie JAMAIS le code source. Install : `ulk skills update` ou `npx skills add shadcn/improve`. **Complémentaire** à sargeras (45), ed209 (52), tech-debt-audit, verify (65). Hints : sargeras (45), bruce (25), task-runner (04).

fable-mode × 3 (mrtooher/fable-mode, MIT) — **discipline d'exécution étagée**. Skill qui impose une boucle procédurale sur les tâches **multi-fichiers / multi-sources / multi-sessions** : (1) **plan étagé écrit** — numéroter les étapes avant d'exécuter, un artefact vérifiable par étape, document vivant ; (2) **délégation parallèle** des étapes indépendantes (1 niveau de profondeur) ; (3) **vérification failable** à chaque étape — condition tangible (« le test passe », « le fichier existe », « la source a été lue »), jamais « ça a l'air bon » ; (4) **auto-critique sceptique** avant livraison — *« confirmer puis signaler »*, un flag non vérifié est lui-même une erreur. Garde-fous : seuil de 3 warnings, remplacements de chaîne ancrés, signaler le hors-portée. **Ne pas** activer sur une tâche simple en une passe (l'étagement gaspille l'effort). Trois slugs : `fable-mode` (inline, modèle courant) · `fable-sonnet` / `fable-haiku` (sous-agent épinglé Sonnet/Haiku, pinning porté par la skill — **pas** via `CLAUDE_CODE_SUBAGENT_MODEL`). Install : `ulk skills update` ou `npx skills add mrtooher/fable-mode --skill <slug>`. **Équivalent in-prompt léger** des Dynamic Workflows (orchestration native) ; complémentaire à `verify` (65, vérif failable scorée spec↔code) et benjamin (64, auto-critique poussée). **Porteurs canoniques** (`extends:` + `loads_skills:`) : bruce (25), obiwan (61), blackemperor (18), thor (74), loki (75) — les orchestrateurs qui mènent le travail multi-étapes. Protocole : `_shared/fable-mode-protocol.md`. ⚠️ Sans rapport avec le modèle *Fable 5* ni le *Fast mode* (`/fast`).

resend-skills × 5 (resend/resend-skills, MIT) — suite officielle Resend. Slugs : `resend` (SDK email) · `resend-cli` · `react-email` · `email-best-practices` · `agent-email-inbox` (boîte IA). Auth : `RESEND_API_KEY`. Install : `ulk skills update` ou `npx skills add resend/resend-skills --skill <slug>`. Cascade : CLI → skill → SDK → plugin MCP opt-in. Voir `_shared/resend-protocol.md`. Hints : brigitte (24), marketing-maestro (36), routine (53).

google-cloud-skills × 20 (google/skills, Apache-2.0) — suite officielle Google Cloud. **Cherry-pick par slug** (pas d'installation globale — choisir uniquement les slugs pertinents au projet). Slugs prioritaires : `google-cloud-basics` (IAM/VPC/quotas) · `google-cloud-run` (serverless) · `google-cloud-storage` (GCS) · `google-cloud-armor` (WAF, DDoS) · `google-cloud-bigquery` (analytics SQL) · `google-cloud-firestore` (NoSQL temps réel) · `google-cloud-sql` (Postgres/MySQL managé) · `google-cloud-logging` (structured logs) · `google-agent-builder` (Vertex AI Agent Builder, grounding, RAG) · `google-cloud-well-architected` (framework fiabilité/sécurité/coût). Install : `ulk skills update` ou `npx skills add google/skills --skill <slug>`. Auth : ADC (`gcloud auth application-default login`). Protocole : `_shared/gcp-protocol.md`. **Hints d'invocation** : tony (50) arbitrage GCP, picsou (56) coût BigQuery/GCS, ed209 (52) Cloud Armor WAF. Complémentaire à `MCP Toolbox for Databases` (googleapis/mcp-toolbox — bases GCP sans code glue, voir gcp-protocol.md) et `Developer Knowledge MCP` (documentation API Google anti-hallucination).

asc-skills × 22 (rudrankriyam/asc-skills, MIT) — suite complète App Store Connect via le CLI `asc` (Rork). **Cherry-pick par slug** selon le besoin. Slugs clés : `asc-signing-setup` (certs, provisioning, sync équipe) · `asc-build-lifecycle` (Xcode, archives) · `asc-testflight-orchestration` (groupes, testers, What to Test) · `asc-submission-health` (validation, review status, go-live) · `asc-release-flow` (release notes, déploiement) · `asc-metadata-sync` (metadata, screenshots, localization) · `asc-workflow` (automations multi-étapes `.asc/workflow.json`) · `asc-xcode-build` (build local) · `asc-aso-audit` (ASO optimisation) · `asc-crash-triage` (crashes TestFlight) · `asc-notarization` (macOS notarisation) · `asc-ppp-pricing` (prix par région) · `asc-revenuecat-catalog-sync` (IAP RevenueCat) · `asc-whats-new-writer` (release notes IA). Install : `ulk skills update` ou `npx skills add rudrankriyam/asc-skills --skill <slug>`. **Hints** : isaac (27) phases signing/build/submit · andreide (48) build iOS.

anthropic-skills × 17 (anthropics/skills — **skills officielles Anthropic**) — préfixe `anthropic-`, **installées en global** par `ulk skills update`. Catalogue : `docx` · `pdf` · `pptx` · `xlsx` · `algorithmic-art` · `brand-guidelines` · `canvas-design` · `frontend-design` · `theme-factory` · `claude-api` · `doc-coauthoring` · `internal-comms` · `mcp-builder` · `skill-creator` · `slack-gif-creator` · `web-artifacts-builder` · `webapp-testing`. Install ponctuel : `npx skills add anthropics/skills --skill <slug> -a claude-code -g -y`. Protocole : `_shared/anthropic-skills-protocol.md`.

## Skills disponibles via marketplace Claude Code

Ces skills s'installent via le marketplace Claude Code intégré, **pas** via `./install.sh` :

pomodoro (jakedahn) — timer Pomodoro + mémoire persistante SQLite (sessions, analytics, patterns) ; insights productivité cumulatifs (meilleurs créneaux, taux de complétion) ; démo du System Skill Pattern (CLI + SKILL.md + DB) pour toute skill stateful dans ulk · Install : `/plugin marketplace add jakedahn/pomodoro` · hooks : 2b3 (08) checkpoint fin de session, Gandalf (34) audit durée/contexte

pm-skills (phuryn / Pawel Huryn, MIT) — 68 skills PM sur 9 plugins. **2 plugins recommandés** : `pm-product-discovery` (opportunity-solution-tree, assumptions, interview-script) et `pm-data-analytics` (ab-test, cohort, sql). Les 7 autres redondent obiwan (61), marketing-maestro (36), frodo (62), shuri (01) — ne pas les installer. Install : `/plugin marketplace add phuryn/pm-skills` puis `/plugin install pm-product-discovery pm-data-analytics`. Hint : obiwan (61).

Sources : `framework/community-skills/` — `figma/` (Figma Inc.) · `swift/` (twostraws) · `flutter/` (10 officielles BSD-3 + 2 Harishwarrior MIT) · `nothing/` + `hue/` (dominikmartn) · `context-audit/` (Vesely) · `cwb-app-icon/` (Code with Beto) · `architecture-diagram/` (Cocoon-AI) · `logo-generator/` (op7418) · `kepano/` (Steph Ango, MIT) · `caveman/caveman-output/` (ulk) · `tech-debt-audit/` (ksimback) · `web-design-guidelines/` (vercel-labs) · `rogertinch/` (ux-movement + laws-of-ux + lang-game) · `visual-explainer/` (Nico Bailon) · `ai-adoption/` (ulk, méthodo loupe) · `ehmo-web-platform/` (web-design-guidelines → web-platform-guidelines ; 6 skills natives via registry)
