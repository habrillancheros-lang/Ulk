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
./install.sh                              # Installation de base (Figma + Swift + Flutter skills + RTK CLI recommandée)
./install.sh --with-vps                   # + agents VPS
./install.sh --with-teams                 # + Agent Teams (expérimental)
./install.sh --with-figma-mcp             # + configurer le serveur MCP Figma automatiquement
./install.sh --with-addy-skills           # + skills addyosmani
./install.sh --with-a11y-skills           # + skills accessibilité (RAWeb/RAAM)
./install.sh --without-obsidian-skills    # opt-out skills Obsidian (5 bundlées par défaut depuis 2026-04-29)
./install.sh --with-nothing-design        # + skill Nothing design system (dominikmartn)
./install.sh --with-hue-skill             # + skill Hue design language generator (dominikmartn)
./install.sh --with-memory-loop           # + hooks memory loop
./install.sh --with-auto-dream            # + hook Auto Dream consolidation REM-style (24h + 5 sessions → merge doublons, normalise horodatages, archive obsolètes, reconstruit MOC) — sandbox stricte, lock multi-instances, background ; voir _shared/auto-dream-protocol.md
./install.sh --with-xavier-hook           # + hook SessionStart Xavier (carte contexte + mini-diff, 0 tokens Claude)
./install.sh --with-cli-telemetry         # + hook CLI usage tracking → ./framework/tools/cli-report.sh
./install.sh --with-accountability        # + audit trail mutations (Edit/Write/Bash) → .ulk-reports/accountability.jsonl + read coverage ratio (doc loadable/lue, inspiré nav-stats ULK-280) → .ulk-reports/read-coverage.jsonl · rapport : `accountability-report.sh --read-coverage`
./install.sh --with-context-mode          # + Context Mode hook + skill /context-mode (query/list/stats/purge) → ~/.claude/state/context-mode.sqlite, économie -$8 à -$24/mois sur output tokens
./install.sh --with-statusline            # + statusline ulk (cwd · modèle · ctx% · P0 Kanban · git hash) → ~/.claude/statusline-command.sh
./install.sh --with-logo-generator-skill  # + skill logo-generator (SVG+PNG logos via Gemini API, requiert GEMINI_API_KEY)
./install.sh --with-cwb-app-icon          # + skill cwb-app-icon (SnapAI → AppIcon natif iOS/macOS, requiert clé OpenAI)
./install.sh --with-caveman-skill         # + skill caveman-compress (compression CLAUDE.md -46% tokens, MIT)
./install.sh --with-caveman-output-skill  # + skill /caveman output mode (-79% tokens rapports agents, ADOPT-CONDITIONAL)
./install.sh --with-tech-debt-skill       # + skill /tech-debt-audit (ksimback, MIT) — audit dette technique cité file:line → TECH_DEBT_AUDIT.md (complémentaire à sargeras 45)
./install.sh --with-web-design-skill      # + skill /web-design-guidelines (vercel-labs, MIT) — review UI code (a11y, focus, semantics, copy) contre les Vercel Web Interface Guidelines (complémentaire à visual-auditor 03 / frontend-qa 02 / agathe 60)
./install.sh --with-ux-movement-skill     # + skill ux-movement-design (rogertinch, MIT) — UX advisor sur le corpus UX Movement (319 articles, Anthony Hobday, 2020–2026) : diagnostic → mécanisme → pattern → tradeoff (complémentaire à agathe 60 / stark 58 / frontend-qa 02 / brique)
./install.sh --with-laws-of-ux-skill      # + skill laws-of-ux-design (rogertinch, MIT) — audit UI contre les 30 Laws of UX (lawsofux.com) : violations + severity + fixes actionnables (complémentaire à visual-auditor 03 / frodo 62 / agathe 60)
./install.sh --with-lang-game-skill       # + skill lang-game-design (rogertinch, MIT) — consultant game design tabletop sur les 28 tenets d'Eric M. Lang (factions, victory conditions, asymétrie) ; opt-in niche
./install.sh --with-visual-explainer-skill # + skill visual-explainer (nicobailon, MIT) — transforme la sortie terminale en pages HTML self-contained : diagrammes Mermaid (zoom/pan), diff-review, plan-review, project-recap, slides, fact-check, share-page, tables stylées (rendu auto > 3 colonnes) ; output dans ~/.agent/diagrams/ ; complémentaire à architecture-diagram (HTML+SVG simple) et kami (documents pro parcheminés)
./install.sh --with-caveman-shrink        # + caveman-shrink MCP proxy (-60% cache write sur tools/list descriptions, MIT) — voir docs/research/spike-caveman-shrink.md
./install.sh --with-managed-agents        # + Managed Agents support : ant CLI (beta) + generate-managed-agents.cjs + env templates → framework/managed-agents/ · IDs → .ulk/managed-agents/ids.json
./install.sh --with-faru                  # (no-op : faru est activé par défaut depuis 2026-05-18, flag conservé pour compat) → installe faru CLI (npm install -g github:fluado/faru) si absent ; kanban git-natif agent-first, *une spec = un dossier = un CARD.md* dans `docs/backlog/`. Le `mkdir docs/backlog` et l'injection `doc-mode: faru` dans `CLAUDE.md` se font lazilly à la première invocation de Bruce/Shuri dans un projet vierge.
./install.sh --without-faru               # opt-out : ne pas installer faru CLI. Bruce détecte alors les projets legacy (docs/07-spec/spec.md) et reste en mode obsidian. Pour pérenniser : déclarer `doc-mode: obsidian` dans le frontmatter de `CLAUDE.md`.
./install.sh --with-sentinel              # + hook Sentinel (cascade xavier+ed209 pre-push, killbill+ed209 pre-deploy, mode remind par défaut) → ~/.claude/hooks/sentinel.sh · log: .ulk-reports/sentinel-log.jsonl · unlock: touch .ulk/sentinel-cleared
./install.sh --with-code-graph           # + Code Review Graph MCP (ADOPT-CONDITIONAL, Python 3.10+ requis) : pip install code-review-graph && code-review-graph index . — gain −8.2× moyen (−49× cas optimal monorepo) · MCP-native 22 tools · Tree-sitter + SQLite
./install.sh --with-session-defaults     # + skill /session-defaults (opt-in) — écrit CLAUDE_CODE_DISABLE_1M_CONTEXT=1 + CLAUDE_AUTOCOMPACT_PCT_OVERRIDE=80 dans ~/.claude/settings.json ; désactive contexte 1M Opus 4.7, force compact proactif à 80% ; idempotent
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
./install.sh --dry-run                    # Simuler sans modifier
./install.sh --wizard                     # Forcer le wizard interactif même sur reinstall
```

## CLIs requises en base

NotesMD CLI (Yakitrak, communautaire) — CLI Go pour interagir avec un vault Obsidian **sans nécessiter l'app desktop ouverte** (utilisable en CI / headless / hooks Git / cloud routines). Adoptée en base ulk depuis 2026-04-29 (priority `required` dans `framework/tools/cli-registry.json`). Source : https://github.com/Yakitrak/notesmd-cli (MIT). Anciennement appelé `obsidian-cli`, renommé pour éviter la confusion avec la CLI officielle Obsidian.
Install : `brew tap yakitrak/yakitrak && brew install yakitrak/yakitrak/notesmd-cli` (macOS/Linuxbrew) · `scoop bucket add scoop-yakitrak https://github.com/yakitrak/scoop-yakitrak.git && scoop install notesmd-cli` (Windows) · `yay -S notesmd-cli-bin` (Arch) · `go install github.com/yakitrak/notesmd-cli@latest`.
Vérifier : `notesmd-cli --version`. Setup vault : `notesmd-cli add-vault path="$(pwd)"`.
Usage : `notesmd-cli daily|create|print|search|search-content|frontmatter|move|list|list-vaults|set-default-vault …`. Voir protocole `framework/agents/_shared/obsidian-doc-protocol.md`.

Defuddle (kepano) — Extracteur HTML → Markdown propre. **Fallback** depuis 2026-05-07 (priority `recommended`, anciennement `required` 2026-04-29). Source : https://github.com/kepano/defuddle (MIT). Note : le package `defuddle-cli` historique est fusionné dans `defuddle`.
Install : `npm install -g defuddle` (ou `npx defuddle …` pour usage ponctuel). Vérifier : `defuddle --version`.
Usage : `defuddle parse <url|file.html> [--markdown|--json] [--property X]`. **Rôle révisé** depuis 2026-05-07 : **fallback** lorsque `curl.md` est down ou pour les **fichiers HTML locaux** uniquement. Le premier réflexe URL→Markdown est désormais `curl.md`. Skill associée : `~/.claude/skills/kepano-defuddle/`.

curl.md (wevm) — URL → Markdown optimisé pour agents. **Adopté en base ulk depuis 2026-05-07** (priority `required` dans `framework/tools/cli-registry.json`, activé par défaut). Source : https://github.com/wevm/curl.md (MIT). Service public gratuit (rate limit généreux, pas d'API key obligatoire — login optionnel pour des quotas plus élevés).
Install : `curl -fsSL https://curl.md/install.sh | bash` (ou `npm install -g curl.md` · `bun add -g curl.md`). Vérifier : `curl.md --version`. **Sans install** : `curl https://curl.md/<URL>` (1-shot, idéal en CI / hooks).
Usage : `curl.md <url>` (CLI, stdout Markdown) · `curl https://curl.md/<url>` (sans CLI) · préfixage navigateur `https://curl.md/<URL>`.
**Premier réflexe** dès qu'un agent consulte/cite/extrait/indexe une URL — **remplace `WebFetch` et `defuddle parse <url>` partout**. Coexiste avec `shot-scraper` (visuel) et `obscura` (scraping JS-rendered/CDP). Fallback ordonné : `curl.md` → `defuddle` (HTML local ou curl.md down) → `WebFetch` (dernier recours, qualité moindre). ⚠️ Ne **jamais** y passer une URL avec un secret en query string ni une page d'admin/intranet : utiliser `defuddle` local. Plugin Claude officiel : https://curl.md/docs/plugins/claude (non bundlé — la CLI suffit). Protocole : `framework/agents/_shared/curl-md-protocol.md`.

Pandoc — Convertisseur universel de documents. Promu en base ulk depuis 2026-04-29 (priority `required` dans `framework/tools/cli-registry.json`). Source : https://pandoc.org (GPL-2.0+).
Install : `brew install pandoc` · `apt install pandoc` · `winget install pandoc`. Vérifier : `pandoc --version`.
Règle : à invoquer dès qu'un agent lit/produit un format non-Markdown (`.docx`, `.pdf`, `.rst`, `.org`, `.epub`, `.tex`, `.odt`, HTML riche). Ne JAMAIS réécrire un parser ad-hoc. Voir protocole `framework/agents/_shared/obsidian-doc-protocol.md` (section *CLI Pandoc*).

Shot-Scraper (simonw) — Capture web headless : screenshots, PDF, arbre d'accessibilité, auth interactive. **Adopté en base ulk depuis 2026-05-06** (priority `required` dans `framework/tools/cli-registry.json`). **Remplace `mcp__chrome-devtools__*` pour tous les agents.** Source : https://github.com/simonw/shot-scraper (MIT).
Install : `pip install shot-scraper && shot-scraper install` (télécharge Chromium via Playwright). Vérifier : `shot-scraper --version`.
Usage : `shot-scraper <url> -o file.png [--width W --height H --full-page]` · `shot-scraper accessibility <url>` · `shot-scraper pdf <url> file.pdf` · `shot-scraper multi shots.yml` · `shot-scraper auth <url> auth.json`.
Depuis 2026-05-07, **les use cases JS eval (`shot-scraper javascript`) et scraping multi-URL sont délégués à Obscura** (voir ci-dessous). Shot-scraper conserve le rôle visuel : screenshots, PDF, arbre d'accessibilité, auth.
Protocole : `framework/agents/_shared/shot-scraper-protocol.md`. Agents : visual-auditor (03), frontend-qa (02), seo-auditor (32), agamotto (17).

mb (runablehq/mini-browser) — CLI navigateur Unix-style pour agents. **Adopté en base ulk depuis 2026-05-14 (priority `required`, `enabledByDefault: true`) — primaire pour toute interaction navigateur stateful.** Source : https://github.com/runablehq/mini-browser (MIT).
Install : `npm install -g @runablehq/mini-browser` (livre `mb`, `mb-start-chrome`, `mb-restart-chrome`). Activation ulk : `./install.sh --with-mini-browser` (activé par défaut via `install.sh` nu). Vérifier : `mb --help`. Bootstrap Chrome : `mb-start-chrome` (no-op si déjà lancé · profil frais 1024×768 · honore `CHROME_PORT`, `CHROME_BIN`, `CHROME_PID_FILE`, `CHROME_USER_DATA_DIR`). Vérification ready : `which mb && curl -sf http://127.0.0.1:9222/json/version > /dev/null && echo "mb: ready"`.
Usage : navigation (`mb go <url>` · `mb back` · `mb forward` · `mb url`) · observation (`mb text [selector]` · `mb shot file.png --width W --height H` · `mb snap` — AX tree + box model → `[i] role "name" (x,y) [state]`, base de l'observe→act loop) · interaction (`mb click x y --right/--double` · `mb type [x y] <text>` · `mb fill "Email=…" "Password=…"` — matching aria-label > placeholder > name > id > label > selector · `mb key Meta+a` · `mb move/drag/scroll`) · recording (`mb record start demo.mp4 --fps 30 --scale 1` · `mb record stop` · `mb record status` — daemon détaché, state `~/.mb-recorder.json`, formats `.webm|.mp4|.gif`) · tabs (`mb tab list|new [url]|close [id]` — id stable Chrome `targetId`, flag `--tab <id>` sur n'importe quelle commande) · utilities (`mb js <code>` ou `cat script.js | mb js -` · `mb wait <ms|selector|networkidle|url:pattern>` · `mb audit [--json]` palette + typo + spacing + contraste CDP + a11y + SEO en un passage · `mb logs` stream console).
Règle de routage navigateur (depuis 2026-05-14) : *texte d'une URL* → `curl.md` · *interaction/login/form/multi-étapes/screencast/audit one-shot* → **`mb`** · *one-shot visuel, PDF, a11y exhaustif, auth interactif* → `shot-scraper` · *scraping parallèle ≥ 5 URLs, JS eval massif, serveur CDP* → `obscura`. Protocole : `framework/agents/_shared/mini-browser-protocol.md`. Agents concernés : visual-auditor (03), frontend-qa (02), seo-auditor (32), agamotto (17), frodo (62), vision (05), brique.

Obscura (h4ckf0r0day) — Headless browser engine en Rust, alternative légère à Chrome headless. **Adopté en base ulk depuis 2026-05-07** (priority `required` dans `framework/tools/cli-registry.json`). V8 + Chrome DevTools Protocol (CDP), compatible Puppeteer/Playwright, stealth mode anti-fingerprinting. Bench : 30 MB RAM (vs 200+ MB Chrome), binaire 70 MB (vs 300+ MB), 85 ms page load (vs ~500 ms). Source : https://github.com/h4ckf0r0day/obscura (Apache-2.0).
Install : binaires releases (`curl -fsSL -o /tmp/obscura.tar.gz https://github.com/h4ckf0r0day/obscura/releases/latest/download/obscura-{aarch64-macos|x86_64-macos|x86_64-linux}.tar.gz && tar -xzf /tmp/obscura.tar.gz -C /tmp && sudo mv /tmp/obscura /usr/local/bin/`) ou `cargo install --git https://github.com/h4ckf0r0day/obscura` (Rust 1.75+). Activation ulk : `./install.sh --with-obscura`. Vérifier : `obscura --version`.
Usage : `obscura fetch <url> --eval "<js>" [--selector S --wait-until networkidle --timeout 10000 --stealth]` · `obscura scrape urls.txt --concurrency N --eval "<js>" --format json` · `obscura serve --port 9222 --stealth`.
Règle : *shot-scraper pour ce qui est visuel, Obscura pour ce qui est donnée*. Obscura prend les use cases scraping JS-rendered, JS eval, multi-URL parallèle (workers natifs Rust ~5-10× plus rapides que `shot-scraper multi`), serveur CDP (clients Puppeteer/Playwright). Protocole : `framework/agents/_shared/obscura-protocol.md`. Agents : visual-auditor (03), frontend-qa (02), seo-auditor (32), agamotto (17).

RTK (Rust Token Killer) — proxy CLI qui compresse la sortie des commandes verbose (-60 à -90% tokens). Adopté en base ulk depuis 2026-04-27 (priority `required` dans `framework/tools/cli-registry.json`).

Install : `brew install rtk` (macOS) · `curl -fsSL https://raw.githubusercontent.com/rtk-ai/rtk/refs/heads/master/install.sh | sh` (Linux/macOS) · `cargo install --git https://github.com/rtk-ai/rtk` · binaires : github.com/rtk-ai/rtk/releases.
Source : github.com/rtk-ai/rtk (MIT) · ⚠️ collision de nom avec `reachingforthejack/rtk` (Rust Type Kit) — vérifier avec `rtk --version`.
Usage : `rtk proxy <cmd>` ou `<cmd> | rtk` pour les sorties volumineuses (npm test, gh pr list, terraform plan, logs CI). Stats : `rtk gain` · `rtk gain --history`.
Hook PostToolUse de réécriture transparente : suivi (limites actuelles du protocole hooks Claude Code pour la modification d'output).

## Community Skills (bundlés par défaut)

Figma (7) : figma-use, figma-implement-design, figma-code-connect, figma-generate-library, figma-generate-design, figma-create-design-system-rules, figma-create-new-file — installés sous `~/.claude/skills/figma-*/`
Swift (7) : SwiftUI Pro, SwiftData Pro, Concurrency Pro, Testing Pro, iOS A11y, Architecture, Security — installés sous `~/.claude/skills/swift-*/`
Flutter (2) : Flutter Tester, OWASP Mobile Security — installés sous `~/.claude/skills/flutter-*/`
context-audit (1) : `/context-audit` — health score 0-100, détecte token waste (MCP inutiles · CLAUDE.md bloaté · skills surdimensionnées · settings manquants) — installé sous `~/.claude/skills/context-audit/`
symbols (1) : `/symbols list|view|refs` — navigation LSP TypeScript/JavaScript ; remplace la lecture fichier entier quand on cherche un symbole spécifique ; économies mesurées −40 à −74% sur fichiers > 150L — installé sous `~/.claude/skills/symbols/` · prérequis : `npm install -g typescript-language-server typescript`
architecture-diagram (1) : `/architecture-diagram` — diagrammes d'architecture HTML+SVG self-contained, $0, aucune API, 100% local (Cocoon-AI, MIT) — installé sous `~/.claude/skills/architecture-diagram/` · hint d'invocation depuis shuri (01) et strange (16)
Obsidian/kepano (5) : `obsidian-markdown` (frontmatter+wikilinks+callouts) · `obsidian-bases` (.base files, vues filtrées avec formules) · `obsidian-cli` (interaction vault en ligne de commande) · `json-canvas` (.canvas files, mind maps/flowcharts) · `defuddle` (extraction Markdown propre depuis le web) — installés sous `~/.claude/skills/kepano-*/` · **base canonique pour la doc ulk** (specs = `obsidian-markdown` + `obsidian-bases` ; todo = format plugin Kanban Obsidian, voir `framework/agents/_shared/obsidian-doc-protocol.md`) · opt-out via `--without-obsidian-skills`

cwb-app-icon (1, opt-in) : `/cwb-app-icon` — génère AppIcon.appiconset natif via SnapAI (IA, ~$0.04) + mobicon · iOS 26 Liquid Glass · macOS/watchOS · installé sous `~/.claude/skills/cwb-app-icon/` via `--with-cwb-app-icon`
hue (1, opt-in) : `/hue` — génère un design language complet (design-model.yaml + SKILL.md + tokens + composants + previews HTML) à partir d'une marque, URL, screenshots ou codebase · installé sous `~/.claude/skills/hue/` via `--with-hue-skill`
logo-generator (1, opt-in) : `/logo-generator` — génère logos SVG+PNG via Google Gemini API (~$0.01-0.05/image, requiert `GEMINI_API_KEY`) · pipeline 5 phases (brief → concepts → SVG → PNG → showcase) · installé sous `~/.claude/skills/logo-generator/` via `--with-logo-generator-skill` · hint d'invocation depuis Stark (58)
caveman-output (1, opt-in) : `/caveman` — mode output télégraphique ; −79% tokens rapports agents (2b3, ci-guard), −18 à −24% session complète ; règle : clean→caveman, bloquant/🚨→normal ; aucun prérequis — installé sous `~/.claude/skills/caveman-output/` via `--with-caveman-output-skill` · spike : `docs/research/spike-caveman.md`
session-defaults (1, opt-in) : `/session-defaults` — écrit `CLAUDE_CODE_DISABLE_1M_CONTEXT=1` + `CLAUDE_AUTOCOMPACT_PCT_OVERRIDE=80` dans `~/.claude/settings.json` ; idempotent, non-destructif (merge) ; désactive contexte 1M Opus 4.7 → force 200K + compact auto à ~155K ; redémarrer Claude Code après application — installé sous `~/.claude/skills/session-defaults/` via `--with-session-defaults`
tech-debt-audit (1, opt-in) : `/tech-debt-audit` — audit dette technique opinionné (3 phases : orient → audit 9 dimensions → deliverable), file:line cité, section *"looks bad but actually fine"* obligatoire, mode repeat-run (RESOLVED/NEW), spawn subagents si > 50k LOC ; produit `TECH_DEBT_AUDIT.md` à la racine du repo · ksimback, MIT — installé sous `~/.claude/skills/tech-debt-audit/` via `--with-tech-debt-skill` · **complémentaire** à sargeras (45) audit 10 axes scoré et ed209 (52) sécurité OWASP · hint d'invocation depuis sargeras (45)
web-design-guidelines (1, opt-in) : `/web-design-guidelines <file-or-pattern>` — review code UI contre les Vercel Web Interface Guidelines (a11y, focus states, semantics, performance, copy) ; fetch live des règles via `curl.md` à chaque run (fallback `defuddle` puis `WebFetch`) ; output terse `file:line` ; vercel-labs, MIT — installé sous `~/.claude/skills/web-design-guidelines/` via `--with-web-design-skill` · **complémentaire** à visual-auditor (03) visuel, frontend-qa (02) fonctionnel, agathe (60) DA design system
ux-movement-design (1, opt-in) : UX advisor sur le corpus UX Movement (319 articles, Anthony Hobday, 2020–2026) ; structure de réponse *diagnostic → mécanisme → pattern → tradeoff* ; références par domaine dans `references/` (forms, navigation, tables, layout, components) ; rogertinch, MIT — installé sous `~/.claude/skills/ux-movement-design/` via `--with-ux-movement-skill` · **hints d'invocation** depuis agathe (60), stark (58), brique (15-frontend/01), frontend-qa (02)
laws-of-ux-design (1, opt-in) : auditeur UX contre les 30 Laws of UX (lawsofux.com) ; pipeline 4 phases (orient → law selection 8–12 → assessment → severity high/medium/low) ; output structuré violations + cautions + strengths ; refs `laws-summary.md` + `laws-of-ux.json` ; rogertinch, MIT — installé sous `~/.claude/skills/laws-of-ux-design/` via `--with-laws-of-ux-skill` · **hints d'invocation** depuis visual-auditor (03), agathe (60), frodo (62)
lang-game-design (1, opt-in, niche) : consultant game design tabletop sur les 28 tenets d'Eric M. Lang (*A Game of Thrones CCG*, *Blood Rage*, *Rising Sun*…) ; faction design, victory conditions, resource systems, asymétrie ; *"Components are the game, not the rules"* ; rogertinch, MIT — installé sous `~/.claude/skills/lang-game-design/` via `--with-lang-game-skill`
kami (1, opt-in) : documents pro générés par IA (One-Pager, Long Doc, Letter, Portfolio, Resume, Slides) ; esthétique parcheminée + accents bleu encre, SVG inline (12 types), multilingue EN/ZH/JA, profil marque via `~/.config/kami/brand.md` — installé via `./install.sh --with-kami-skill` (`npx skills add tw93/kami -a claude-code -g -y`) · hooks : Shuri (01) docs pipeline, mathieu (61) livrables produit, Tony (50) specs/briefs
visual-explainer (1, opt-in) : skill multi-commandes qui transforme la sortie terminale en pages HTML self-contained. 8 commandes : `/visual-explainer:generate-web-diagram` (architecture / flowchart Mermaid avec zoom-pan) · `/visual-explainer:generate-visual-plan` (plan d'implémentation avec analyse de risques) · `/visual-explainer:diff-review` (revue côte-à-côte) · `/visual-explainer:plan-review` (revue d'un plan existant) · `/visual-explainer:project-recap` (recap projet « magazine-quality ») · `/visual-explainer:generate-slides` (slide deck) · `/visual-explainer:fact-check` (vérification structurée) · `/visual-explainer:share-page` (publication via `scripts/share.sh`). **Rendu auto des tables** dès 4 lignes ou 3 colonnes. Esthétiques contraintes (Blueprint, Editorial, Paper/ink, IDE themes) ; règle anti-slop (pas de gradient text, pas d'Inter/Roboto/Arial seul, pas d'indigo/violet `#8b5cf6`). Output dans `~/.agent/diagrams/`. Stack : Mermaid + Chart.js + CSS Grid + anime.js (CDN). nicobailon, MIT — installé sous `~/.claude/skills/visual-explainer/` via `--with-visual-explainer-skill` · **complémentaire** à `architecture-diagram` (HTML+SVG simple, pas de slides) et `kami` (documents pro, pas de Mermaid) · hooks naturels : shuri (01) docs visuelles, strange (16) diagrammes reverse-doc, 2b3 (08) project-recap fin de session, mathieu (61) slide deck livrables, sargeras (45) restitution audit en slides

## Skills disponibles via marketplace Claude Code

Ces skills s'installent via le marketplace Claude Code intégré, **pas** via `./install.sh` :

pomodoro (jakedahn) — timer Pomodoro + mémoire persistante SQLite (sessions, analytics, patterns) ; insights productivité cumulatifs (meilleurs créneaux, taux de complétion) ; démo du System Skill Pattern (CLI + SKILL.md + DB) pour toute skill stateful dans ulk · Install : `/plugin marketplace add jakedahn/pomodoro` · hooks : 2b3 (08) checkpoint fin de session, Gandalf (34) audit durée/contexte

Sources : `framework/community-skills/figma/` (Figma Inc., Figma Terms) · `framework/community-skills/swift/` (twostraws + communauté) · `framework/community-skills/flutter/` (Harishwarrior) · `framework/community-skills/nothing/` (dominikmartn, MIT) · `framework/community-skills/hue/` (dominikmartn, MIT) · `framework/community-skills/context-audit/` (Vesely/skills) · `framework/community-skills/cwb-app-icon/` (Code with Beto, MIT — adapté natif par ulk) · `framework/community-skills/architecture-diagram/` (Cocoon-AI, MIT) · `framework/community-skills/logo-generator/` (op7418, MIT) · `framework/community-skills/kepano/` (Steph Ango / kepano, MIT — github.com/kepano/obsidian-skills) · `framework/community-skills/caveman/caveman-output/` (ulk, MIT) · `framework/community-skills/tech-debt-audit/` (ksimback, MIT — github.com/ksimback/tech-debt-skill) · `framework/community-skills/web-design-guidelines/` (vercel-labs, MIT — github.com/vercel-labs/agent-skills) · `framework/community-skills/rogertinch/` (Roger Tinch, MIT — github.com/rogertinch/claude-skills : ux-movement-design + laws-of-ux-design + lang-game-design) · `framework/community-skills/visual-explainer/` (Nico Bailon, MIT — github.com/nicobailon/visual-explainer)
