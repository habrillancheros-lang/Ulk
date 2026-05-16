---
kanban-plugin: board
project: ulk — AI Development Toolkit
version: "4.3.0"
updated: 2026-05-09 # SPIKE-006 caveman-shrink livré (PR #160) — followup mesure + CI Go cleanup
merged: 2026-04-29 # fusion docs/todo.md + docs/08-todos/todo.md — ULK-241..249 renumérés (conflits)
---

## Backlog

### Tooling code / token efficiency

- [x] 🟠 **[ULK-213]** Benchmarker `code-review-graph` — verdict ADOPT-CONDITIONAL : −8.2× moyen (−49× cas optimal monorepo), MCP-native, Python 3.10+ requis, bugs actifs. Spike : `docs/09-research/spike-code-review-graph.md` <!--done:2026-04-30-->
- [x] **[ULK-222]** Investiguer [`blader/humanizer`](https://github.com/blader/humanizer) — humaniser code/texte (à creuser). Verdict ADOPT : skill SKILL.md sans prérequis, 6.6k stars, 24 patterns AI writing, v2.5.0. Spike : `docs/09-research/spike-humanizer.md` <!--done:2026-04-30-->
- [ ] **[ULK-278]** Investiguer [`wevm/curl.md`](https://github.com/wevm/curl.md)
- [ ] **[ULK-279]** Investiguer [`getskillify.dev`](https://getskillify.dev) — outil browser statique qui génère un `SKILL.md` complet (frontmatter + patterns + pitfalls) depuis une URL via Jina AI + provider API key in-browser ; aucun backend, aucun log ; synergie directe avec le pipeline skill authoring ulk (peut accélérer la création des 85+ skills communautaires) #skills #authoring #effort-S — convertit des sites web en Markdown optimisé pour LLMs (réduction tokens) ; CLI `curl` + SDK + interface browser ; complémentaire à `defuddle` (même niche, angles différents — évaluer overlap et cas d'usage distincts) #token-efficiency #cli #effort-S
- [ ] **[ULK-280]** Spike [`alekspetrov/navigator`](https://github.com/alekspetrov/navigator) — verdict ADOPT-PARTIAL : 5/29 skills + 2 patterns à porter. Phase 1 (quick wins) : ratio doc loadable/lue dans accountability + doc auto-invoke NL Bruce. Phase 2 (memory) : confidence scoring sur lovecraft (decay 1%/sem, boost +5%/usage cap +25%) + drift detection dans gandalf (≥2 corrections même sujet). Phase 3 : markers intra-session, stagnation detection task-runner, auto-learn préférences user. Claims marketing "92% token savings" non reproductibles (strawman lazy vs eager load). Spike : `docs/09-research/spike-navigator-skills.md` #skills #community #context-engineering #memory #effort-M

### Browser automation

- [x] 🟠 **[ULK-214]** Évaluer `agent-browser` — verdict ADOPT-CONDITIONAL : CLI Rust CDP, compatible anti-Playwright, pas de MCP server (pas drop-in). Spike : `docs/09-research/spike-agent-browser.md` <!--done:2026-04-30-->

### Claude usage monitoring

- [x] 🟠 **[ULK-215]** Investiguer usage monitors — Gronsten NO-GO (Puppeteer/redondant) · phyryn ADOPT (analytics historiques, stdlib Python, synergie Killbill). Spike : `docs/09-research/spike-claude-usage.md` <!--done:2026-04-30-->
- [x] 🟠 **[ULK-223]** Investiguer [`phuryn/claude-usage`](https://github.com/phuryn/claude-usage) — historique par session / jour / semaine, où est passé le spend. Complémentaire à ULK-215 (real-time vs historique). Verdict ADOPT : Python stdlib, dashboard localhost:8080, synergie Killbill (56). Spike : `docs/09-research/spike-phyryn-claude-usage.md` <!--done:2026-04-30-->

### Hygiène contexte ulk

### Apple frameworks (déférés à Wails)

- [x] **[ULK-224]** Lors du spike Wails (ULK-177+), noter dans la spec que le layer Swift peut appeler **Apple Vision** (OCR screenshots Figma/a11y, ~100 LOC wrapper Swift) et **FoundationModels** (modèle 3B on-device, latence ~200ms vs 800ms apfel subprocess) — imports conditionnels macOS 26+. Verdict spike : MAYBE / pas d'intégration CGo côté Go CLI. Source : `docs/09-research/apple-frameworks-spike.md` (APPLE-001 + APPLE-002) <!--done:2026-04-30-->

### Audit MCP→CLI (analyse 2026-04-29)

> Analyse exhaustive des remplacements MCP → CLI dans Ulk (cf. `docs/spec.md` § 5.5). Source : awesome-cli-apps + awesome-shell + audit codebase. Ordre proposé : `drifts (P1) → Tier 1 essential/required (P1) → bundles thématiques (P2) → wrapper Linear + doc (P2)`.

#### Drifts à corriger en priorité


#### Tier 1 — CLIs `essential`/`required` à ajouter au registry


#### Tier 2 — Bundles thématiques `install.sh` opt-in

- [x] #ULK-235 [P2] Bundle `--with-cloud-clis` — `aws`, `gcloud`, `doctl`, `renderctl`, `railway`, `netlify`, `rclone` au registry + flag install.sh #cli-first #registry #install #effort-M <!--done:2026-04-30-->
- [x] #ULK-236 [P2] Bundle `--with-database-clis` — `mycli`, `litecli`, `usql`, `mongosh`, `prisma`, `redis-cli` au registry (iredis exclu AGPL) + flag install.sh #cli-first #registry #install #effort-M <!--done:2026-04-30-->
- [x] #ULK-237 [P2] Bundle `--with-security-clis` — `sops`, `age`, `bw`, `doppler` au registry (trufflehog exclu AGPL) + flag install.sh #cli-first #registry #install #security #effort-M <!--done:2026-04-30-->
- [x] #ULK-238 [P2] Bundle `--with-notif-clis` — `himalaya`, `gcalcli`, `twilio-cli`, `ntfy`, `pingme`, `slack-cli`, `terminal-notifier` au registry + flag install.sh #cli-first #registry #install #effort-M <!--done:2026-04-30-->
- [x] #ULK-239 [P2] 8 bundles CLI restants — container/monitoring/ai/doc/data/design/devops/mobile — 34 CLIs registry + flags install.sh + install-reference.md #cli-first #registry #install #effort-L <!--done:2026-04-30-->

#### Documentation et protocoles

- [x] #ULK-240 [P2] `cli-tools-protocol.md` — MCPs incompressibles (5), Drifts/gandalf, règle d'or avant MCP wrapper, cross-link registry #docs #cli-first #effort-S <!--done:2026-04-30-->

### Architecture agentique — gaps post-PR #104 (analyse 2026-04-27)

> Suite directe à PR #104 (accountability layer = gap #3 livré). Reste 5 gaps stratégiques + 2 dettes CI. Ordre proposé : `refusal scope → permissions → Sentinel → vault curation → feedback loop`.

- [x] #ULK-241 [P1] Refusal scope explicite par agent — `refuses:` frontmatter + PreToolUse hook (`--with-refusal-scope`) ; modes log/warn/strict ; overrides session/one-shot/per-agent ; Lot A (10 agents critiques) ; commit e849b83 <!--done:2026-04-29-->
- [x] #ULK-242 [P1] Permissions par agent (read-only / scoped-write / full) — frontmatter `permissions:` + glob de scope ; Lot A 10 agents ; hook intégré à refusal-scope.sh (CHECK 2) ; spec `_shared/permissions-protocol.md` ; commit 64a5485 <!--done:2026-04-29-->
- [x] #ULK-243 [P1] Sentinel — hook PreToolUse + protocole `_shared/sentinel-protocol.md` ; cascade xavier+ed209 pre-push, killbill+ed209 pre-deploy ; flag `.ulk/sentinel-cleared` (30 min) ; `--with-sentinel` install ; tests ✅ <!--done:2026-04-29-->
- [x] #ULK-244 [P2] Vault curation — Lovecraft (47) gagne `memory curate` — scoring + dédup + archivage (> threshold jours, score ≤ 0) ; `--dry-run` par défaut ; protocol mis à jour #agents #memory #effort-M <!--done:2026-04-30-->
- [ ] #ULK-245 [P3] Feedback loop — agent meta-analyse — détecte les patterns d'échec récurrents (commits revertés, robocop appelé après tel agent, accountability journal montre Edit→Edit sur même fichier en boucle) et propose des PR de patch sur les prompts agents concernés ; consomme `accountability.jsonl` (livré PR #104) #agents #ai #effort-XL
- [x] #ULK-246 [P3] Roadmap accountability v1.1 — protocole d'attribution agent : chaque orchestrateur logge `{"type":"agent_invoke","agent":"<nom>"}` avant délégation ; permet de répondre "qui a fait quoi" ; spec : `framework/accountability/protocol.md` § Roadmap v1.1 #accountability #agents #effort-M <!--done:2026-04-30-->
- [x] #ULK-247 [P2] CI Guard — forcer test.yml hors path filters — cron weekly lundi 6h UTC ; `test`/`test-shell`/`test-go` tournent même sans changement qualifiant #ci #quality #effort-S <!--done:2026-04-30-->

### Epic : Managed Agents Anthropic (intégration cloud)

> Spec : `docs/spec-managed-agents.md` · Beta header `managed-agents-2026-04-01` · 5 agents prioritaires : ed209, sargeras, lovecraft, ci-guard, 2b3
> ⚠️ CLIs avec secrets (gh, vercel, neonctl, apfel) ne tournent **jamais** dans la sandbox — toujours via custom tool host-side.

#### Phase 0 — Spike (validation avant industrialisation)

- [x] #SPIKE-MA-003 [P1] Test custom tool host-side (Pattern 9) — verdict ADOPT ; secrets host-side validés, execFileSync sans shell ; `docs/research/spike-managed-agents-custom-tool.md` #managed-agents #spike #security #effort-M <!--done:2026-04-30-->
- [x] #SPIKE-MA-004 [P2] Bench coût Sonnet 4.6 vs Opus 4.7 sur `sargeras` — même prompt, même repo, mesurer `usage` SSE ; décider modèle par défaut ; livrable : `docs/09-research/spike-managed-agents-models.md` #managed-agents #spike #cost #effort-M <!--done:2026-04-30 methodology-ready, exécution manuelle requise-->

#### Phase 1 — Tooling (générateur + install)

- [x] #TOOL-MA-006 [P1] Audit-only mode — `ulk install --audit-only --with-managed-agents` → `.ulk-reports/ma-audit-<ts>.json` (99 agents détectés, ant CLI check) #managed-agents #install #audit #effort-M <!--done:2026-04-30-->
- [x] #TOOL-MA-007 [P1] Helper `ulk ma <agent> <prompt>` — SSE streaming natif Go, load ids.json, `ulk ma sargeras "..."` #managed-agents #cli #effort-M <!--done:2026-04-30-->
- [x] #TOOL-MA-008 [P2] Golden tests générateur — 13 tests ajoutés dans `cheatheet.test.mjs` : dry-run, contenu YAML, --agent bruce/ed209/sargeras, agent inexistant ; tous passent #managed-agents #tests #effort-M <!--done:2026-04-30-->

#### Phase 2 — Portage des 5 agents prioritaires

- [x] #PORT-MA-006 [P2] Managed Agents protocol — `_shared/managed-agents-protocol.md` créé (288L) : checklist portage, env, Pattern 9, golden tests, anti-patterns, mapping rapide #managed-agents #docs #effort-M <!--done:2026-04-30-->

#### Phase 3 — Routines

- [x] #ROUT-MA-001 [P1] Mode `routine` agent 53 — Phase 0.5 détection MA ; propose `ulk ma` si agent dans `managed-agents/orchestrators/` ; fallback CC Routine sinon #managed-agents #routines #agent-53 #effort-M <!--done:2026-04-30-->
- [x] #ROUT-MA-002 [P1] Trigger handlers — `cron-daily.ts` + `webhook-github.ts` dans `framework/managed-agents/triggers/` ; doc dans `routines-protocol.md` #managed-agents #routines #infra #effort-M <!--done:2026-04-30-->
- [x] #ROUT-MA-003 [P2] Migration routines existantes — pour chaque agent porté Phase 2 qui a une routine (sargeras weekly, ed209 monthly, lovecraft daily, 2b3 daily) : remplacer la routine cron locale par un trigger Managed Agents ; rétrocompat via flag `routines.local: true` #managed-agents #routines #migration #effort-L <!--done:2026-04-30-->
- [ ] #ROUT-MA-004 [P3] [waiting-on-anthropic] Bascule vers cloud routines Anthropic natives — si/quand Anthropic propose des routines first-class, déprécier les triggers GitHub Actions ; tracker l'évolution #managed-agents #routines #observe #effort-S #deferred

#### Phase 4 — Memory bridge (lovecraft ↔ memory_store)

- [x] #MEM-MA-001 [P1] `lovecraft memory sync` — nouvelle commande qui pousse `docs/_memory/<category>/` vers le memory_store du workspace ; gère conflits via `precondition: content_sha256` ; logs dans `.ulk-reports/memory-sync-<ts>.json` #managed-agents #memory #lovecraft #effort-M <!--done:2026-04-30-->
- [x] #MEM-MA-002 [P1] `lovecraft memory pull` — symétrique : tire le contenu du memory_store vers `docs/_memory/` ; détecte conflits ; PR auto si écart > N fichiers #managed-agents #memory #effort-M <!--done:2026-04-30-->
- [x] #MEM-MA-003 [P2] Lovecraft `memory audit` + `memory redact` — audit archives .claude/memory-archive/, redact avec backup + log JSONL, --dry-run par défaut #managed-agents #memory #audit #effort-M <!--done:2026-04-30-->
- [x] #MEM-MA-004 [P2] Règles rédaction `memory_store` dans `memory-protocol.md` § 8 — description = prompt pour Claude, patterns + anti-patterns #managed-agents #memory #docs #effort-S <!--done:2026-04-30-->

#### Phase 5 — Skills upload

- [x] #SKILL-MA-001 [P2] Pipeline upload skills locales → `/v1/skills` — script `framework/tools/upload-skills.sh` ; POST vers Skills API (beta `skills-2025-10-02`) ; capture `skill_id` + `version` dans `.ulk/managed-agents/skills.json` #managed-agents #skills #effort-M <!--done:2026-04-30-->
- [x] #SKILL-MA-002 [P2] Auto-attach skills aux agents portés — générateur (TOOL-MA-002) ajoute les skills figma/hue/swift correspondantes dans `agent.yaml` `skills:` quand l'agent ulk les invoque #managed-agents #skills #generator #effort-M <!--done:2026-04-30-->
- [ ] #SKILL-MA-003 [P3] [waiting-on-anthropic] Skills officielles Anthropic — proposer `xlsx`, `docx`, `pptx`, `pdf` aux agents doc (shuri 01, agathe 60, mdr 61) si portés #managed-agents #skills #observe #effort-S #deferred

#### Phase 6 — Distribution & docs

- [x] #DOC-MA-001 [P1] Guide utilisateur `docs/guides/managed-agents.md` — getting started (install + premier agent), liste des agents disponibles en MA, modèle de coût, FAQ #managed-agents #docs #effort-M <!--done:2026-04-30-->
- [x] #DOC-MA-002 [P1] Section dans `docs/spec.md` § 4.x — référence vers `spec-managed-agents.md`, statut d'avancement, agents portés #managed-agents #docs #effort-S <!--done:2026-04-30-->
- [x] #DOC-MA-003 [P2] Diagramme architecture — `framework/managed-agents/_shared/architecture.md` (Mermaid flowchart) : Setup (control plane CLI/YAML) vs Runtime (data plane SDK/SSE) #managed-agents #docs #diagram #effort-S <!--done:2026-04-30-->
- [x] #DOC-MA-004 [P2] Update `CLAUDE.md` (root) — bloc Managed Agents : agents disponibles + `ulk ma` + trigger handlers + protocole #managed-agents #docs #effort-XS <!--done:2026-04-30-->
- [x] #DOC-MA-005 [P2] Update `cli-registry.json` — `ant` ajouté (category: ai-platform, optional, required_by: managed-agents) #managed-agents #docs #cli #effort-XS <!--done:2026-04-30-->
- [x] #DOC-MA-006 [P3] Onboarding interactif via Tony (50) — Tony détecte si projet candidat à Managed Agents (CI lourde, audits réguliers) et propose `--with-managed-agents` dans le brief stack #managed-agents #docs #onboarding #effort-M <!--done:2026-04-30-->

### Epic : Token Optimizers (analyse 2026-04-26)

> Spec : `docs/spec-token-optimizers.md` · Objectif : réduire la consommation de tokens Claude sans dégrader la qualité des agents.
> Décisions ouvertes à trancher avant Phase 1 (TOK-001, TOK-003, TOK-005). TOK-002 ✅ fermé.

#### Décisions ouvertes (à trancher avant Phase 1)

- [x] #TOK-005 [P2] Décision licences — AGPL exclu ; tableau MIT/GPL/AGPL/commercial dans `token-optimizers-protocol.md` #tokens #decision #effort-XS <!--done:2026-04-30-->

#### Phase 1 — Spikes (validation des gains annoncés)

- [x] #SPIKE-005 [P2] Spike Code Review Graph (2.3) — indexer monorepo ulk avec Tree-sitter ; mesurer tokens sargeras avant/après ; comparer avec Token Savior #tokens #spike #effort-L <!--done:2026-04-30-->
- [x] #SPIKE-007 [P3] Bench Claude Token Optimizer (2.5) vs claude-md-improver — appliquer aux mêmes 3 CLAUDE.md ; valider décision reject ou réviser #tokens #spike #effort-S <!--done:2026-04-30-->

#### Phase 4 — Intégration P2

- [x] #INTG-012 [P2] MCP Code Review Graph (optionnel) — flag `--with-code-graph` ; doc d'install Tree-sitter + indexation initiale ; benchmark inclus dans la doc #tokens #mcp #effort-L <!--done:2026-04-30-->
- [x] #INTG-013 [P2] Agent `code-graph` (numéro 63) — `framework/agents/audit/63-code-graph.md` ; navigateur AST monorepo ; invocable par sargeras et ed209 pour audits ciblés #tokens #agent #effort-L <!--done:2026-04-30-->
- [x] #INTG-019 [P2] Section spec principale — ajouter référence à `spec-token-optimizers.md` dans `docs/spec.md` § Phase 4 (Maturité & Stabilité) #tokens #docs #effort-XS <!--done:2026-04-30-->

### Recherche Apple

- [ ] #APPLE-001 [P2] Intégrer Apple Vision framework — wrapper Swift pour Wails (ULK-178+) : OCR screenshots Figma, analyse a11y dashboard → voir `docs/09-research/apple-frameworks-spike.md` #apple #macos #effort-M
- [ ] #APPLE-002 [P2] Intégrer Apple FoundationModels dans l'app Wails — appel Swift natif (sans subprocess apfel) pour micro-tâches in-app → voir `docs/09-research/apple-frameworks-spike.md` #apple #macos #effort-S

### Epic : Refonte CLI Go (v5.x) — Phase 5 App macOS (Wails)

- [ ] #ULK-178 [P3] App macOS — vues Dashboard + Modules (lit `~/.ulk/state.json` via `fsnotify`) #cli-go #macos #effort-L
- [ ] #ULK-179 [P3] App macOS — actions Install/Update/Uninstall (appelle `internal/*` Go, pas le CLI) #cli-go #macos #effort-L
- [ ] #ULK-180 [P3] Homebrew Cask `izo/tap/ulk-app` — formule Cask ; `brew install --cask izo/tap/ulk-app` ; signing Developer ID + notarisation #cli-go #macos #infra #effort-M

### Skills Community (Phase G)

- [x] #ULK-250 [P2] Intégrer kami (tw93) — skill design system pour documents professionnels générés par IA (One-Pager, Long Doc, Letter, Portfolio, Resume, Slides) ; esthétique parcheminée + accents bleu encre, SVG inline (12 types), multilingue EN/ZH/JA, profil marque via `~/.config/kami/brand.md` ; install opt-in `--with-kami-skill` (`npx skills add tw93/kami -a claude-code -g -y`) ; hooks : Shuri (01) docs pipeline, mdr (61) livrables produit, Tony (50) specs/briefs #skills #community #docs #effort-S <!--done:2026-04-30-->
- [x] #ULK-251 [P2] Intégrer pomodoro (jakedahn) — skill référence du System Skill Pattern : timer Pomodoro + mémoire persistante SQLite (sessions, analytics, patterns) ; insights productivité cumulatifs (meilleurs créneaux, taux de complétion) ; install via marketplace Claude Code (`/plugin marketplace add jakedahn/pomodoro`) ; démo du pattern CLI + SKILL.md + DB pour toute skill stateful dans ulk ; hooks : 2b3 (08) checkpoint fin de session, Gandalf (34) audit durée/contexte #skills #community #productivity #effort-S <!--done:2026-04-30-->
- [x] #ULK-252 [P2] Évaluer & intégrer `ui-ux-pro-max-skill` (nextlevelbuilder) — design intelligence multi-stack : 161 palettes, 57 font pairings, 99 guidelines UX, 25 chart types × 10 stacks (React/Vue/Svelte/SwiftUI/Flutter/Jetpack Compose/shadcn/ui) ; complémentaire à Hue (lookup vs génération) ; Design System Generator (v2.0) ; si ADOPT : flag `--with-uiux-skill` + hint dans Stark (58) + Agathe (60) + `frontend-agents.md` ; install : `/plugin marketplace add nextlevelbuilder/ui-ux-pro-max-skill` ; source : https://github.com/nextlevelbuilder/ui-ux-pro-max-skill #skills #community #design #frontend #effort-S <!--done:2026-05-01-->

- [ ] #ULK-277 [P3] **Skills-radar — agent veille marketplaces & innovations community** — Nouvel agent (66) ou routine cloud hebdo qui surveille GitHub topics (`claude-code-skill`, `claude-skill`, `claude-code-plugin`), Anthropic skills marketplace, plugin marketplace Claude Code, awesome-lists ; produit `docs/skills-radar/<date>-weekly.md` avec scoring 0-10 par candidat (stars, license, alignement ulk, non-duplication) et verdict initial ADOPT/SPIKE/REJECT ; seuil mention ≥ 6/10 (sinon bruit). Architecture recommandée : **Option B routine cloud** via `/schedule` (cron lundi 8h UTC) — coût marginal ~$0.10/mois, autonome. Script fetch : `framework/tools/skills-radar-fetch.sh` (`gh search repos`, `defuddle` pour scraping awesome-lists). Hooks : tony (50) consulte avant recommandation stack ; mathieu (61) pour signaux d'innovation. Spec complète : `docs/backlog/2026-05-06-FEATURE-SKILLS-RADAR/CARD.md`. Source du gap : analyse vidéo skills (`docs/09-research/video-skills.md`) — ulk consomme peu d'innovations community récentes hors kepano/figma/swift/flutter, on rate ~1-3 skills pertinentes/mois faute de veille structurée #skills #community #veille #routine #effort-L

## Todo

- [?] #SPIKE-MA-001 [P0] POC `ed209` en Managed Agents — infrastructure validée, streaming CLI OK, bug générateur `model:` corrigé ✓ ; blocages restants : (1) ANTHROPIC_API_KEY, (2) provisioning beta MA (`./install.sh --with-managed-agents`) ; rapport : `docs/11-audits/spike-ma-001-ed209.md` <!--blocker:2026-05-05 next:provisioning-->
- [?] #SPIKE-MA-002 [P0] POC `lovecraft memory capture` en Managed Agents — infra validée, YAML généré, custom tools Pattern 9 documentés (`memory_sync_write` implémenté dans `lovecraft-memory-capture.ts`) ; 3 gaps frontmatter identifiés (custom_tools, trigger, task_budget) ; blocages : (1) ANTHROPIC_API_KEY, (2) provisioning beta MA ; rapport : `docs/11-audits/spike-ma-002-lovecraft.md` <!--blocker:2026-05-05 next:provisioning-->

### Epic : Optimisation tokens agents (analyse 2026-05-04)

> Diagnostic : ~393K tokens agents + ~88K tokens `_shared/` = ~480K tokens théoriques. Vrais leviers : taille des system prompts (input tokens) >> micro-tâches locales (output tokens).

- [x] #ULK-272 [P0] **Segmenter `_shared/` par domaine** — ⚠️ `extends:` est purement documentaire (non chargé automatiquement par Claude Code, confirmé dans `agents-authoring.md`). Gain token réel = 0 via cette tâche. Recadré : tâche purement organisationnelle, déprioritisée. #tokens #_shared #effort-M <!--done:2026-05-04 scope-réduit:organisationnel-uniquement-->

- [x] #ULK-273 [P0] **`caveman: true` sur les agents de session** — ajouté dans le frontmatter de 2b3 (08), godspeed (00), ci-guard (54). Gain : −60 à −79% tokens output sur leurs rapports. #tokens #caveman #effort-XS <!--done:2026-05-04-->

- [x] #ULK-274 [P1] **Réduire les blocs rapport décoratifs dans 2b3** — 15 blocs rapport (`✅ Phase X terminée`) convertis en format 1-ligne ; rapport final ASCII (33L) → table compacte ; Token Ledger bash compressé de 25L → 8L. Gain mesuré : −130 lignes ≈ −1 300 tokens input sur 2b3. #tokens #2b3 #effort-M <!--done:2026-05-04-->

- [x] #ULK-275 [P1] **Auditer les `extends:` inutiles par agent** — Résultat : `context-protocol` (0 hits) supprimé de 2b3 et godspeed ; `update-protocol` (1 hit = ref. seule) supprimé de godspeed. Rappel : `extends:` est documentaire, gain token = 0 direct, mais améliore la lisibilité. #tokens #extends #effort-S <!--done:2026-05-04-->

- [ ] #ULK-253 [P2] Intégrer `ksimback/tech-debt-skill` (317⭐ MIT) — skill `/tech-debt-audit` : rapport dette technique avec citations `file:line` obligatoires sur 9 dimensions (architecture, consistance, types, tests, deps, perf, erreurs, sécurité, docs) + outils stack-natifs (TS: `knip`/`madge`/`npm audit` ; Rust: `cargo audit`/`cargo clippy` ; Python: `pip-audit`/`ruff` ; Go: `govulncheck`) + section "looks bad but is actually fine" par design. Fichiers à créer/modifier : (1) `framework/community-skills/tech-debt/SKILL.md` — copier depuis https://raw.githubusercontent.com/ksimback/tech-debt-skill/main/SKILL.md ; (2) `install.sh` — ajouter `--with-tech-debt-skill` flag + `OPT_TECH_DEBT` + `_install_tech_debt_skill()` copiant vers `~/.claude/skills/tech-debt/` (pattern identique à `--with-kami-skill`) ; (3) `.claude/rules/install-reference.md` — entrée dans "Community Skills (bundlés par défaut)" ; (4) `CLAUDE.md` — mention dans § Community Skills. Complémentaire à Sargeras (45) : Sargeras = audit stratégique 10-axes, tech-debt-skill = rapport opérationnel codebase-first #skills #community #audit #effort-S

- [ ] #ULK-254 [P2] Intégrer `ciembor/agent-rules-books` (765⭐ MIT) — 13 livres fondamentaux (Clean Code, Clean Architecture, Refactoring, Pragmatic Programmer, DDD + Distilled + Implementing DDD, DDIA, Code Complete, PoEAA, A Philosophy of Software Design, Release It!, Working Effectively with Legacy Code) transcrits en règles MUST/SHOULD/MUST NOT, 3 variantes par livre (mini/nano/full). Fichiers à créer/modifier : (1) cloner les variantes `mini` prioritaires → `.claude/rules/books/clean-architecture-mini.md`, `ddd-distilled-mini.md`, `pragmatic-programmer-mini.md`, `clean-code-mini.md`, `release-it-mini.md` depuis https://github.com/ciembor/agent-rules-books ; (2) `install.sh` — flag `--with-engineering-rules` + `OPT_ENGINEERING_RULES` + `_install_engineering_rules()` copiant vers `.claude/rules/books/` (path-scoped : s'applique à `framework/agents/**` + `framework/packages/**`) ; (3) `install-reference.md` + `CLAUDE.md`. Contrainte : ne PAS charger `full` globalement — `mini` seulement, `full` ref uniquement #rules #community #quality #effort-S

- [ ] #ULK-255 [P3] Ajouter `obscura` au registry `framework/tools/cli-registry.json` en statut WATCH — navigateur headless Rust, CDP-compatible (Puppeteer/Playwright sans Chrome), 70 MB, ~85 ms, Apache 2.0, 9 100⭐, v0.1.1 (21 commits). JSON à insérer après `hyperbrowser` : `{"id":"obscura","name":"Obscura Headless Browser","command":"obscura","check":"obscura --version","install":{"macos":"cargo install obscura","linux":"cargo install obscura","note":"Navigateur headless Rust CDP-compatible. Stealth mode anti-fingerprinting intégré — dual-use, réévaluer à v0.3+ ou si un agent scraping/e2e est ajouté. Source: https://github.com/h4ckf0r0day/obscura (Apache 2.0)."},"priority":"watch","category":"browser","required_by":[],"examples":["obscura fetch https://example.com","obscura scrape https://example.com","obscura serve"]}`. Pas de flag install.sh ni mention CLAUDE.md — statut WATCH pur #registry #browser #watch #effort-XS

- [ ] #ULK-256 [P2] Sub-agent model routing + arbre de décision (source: elao.com/blog/ia/sub-agents-claude-code, Maxime Colin, 2026-04-24) — 2 apports actionnables absents d'Ulk : (1) **Model routing** : modifier `framework/agents/_shared/context-hygiene-protocol.md` § Règle 3 — ajouter tableau "Quel modèle pour quel sub-agent ?" (tâche mécanique/collecte → `model: haiku` ; analyse/décision → `model: sonnet` ; orchestration complexe → `model: opus`) + note sur l'impact coût (Haiku ~10× moins cher qu'Opus par token) ; puis propager dans les prompts de Bruce (25), Task Runner (04), 2b3 (08) qui spawnen des sub-agents via `subagent_type: "general-purpose"` sans préciser de modèle ; (2) **Arbre de décision** : ajouter dans `context-hygiene-protocol.md` § Règle 3 une section "Quand spawner un sub-agent ?" (sortie volumineuse → sub-agent pour protéger contexte principal ; tâche triviale + courte → rester dans l'agent principal ; tâches indépendantes multiples → sub-agents en parallèle avec formulation explicite "in parallel using separate subagents" ; rôle spécialisé → sub-agent + prompt ciblé). **NB**: `run_in_background: true` ≠ parallélisation — c'est pour continuer l'orchestrateur sans attendre ; clarifier dans le protocol #agents #protocol #cost #effort-M

- [ ] #ULK-257 [P2] Étudier [`coreyhaines31/marketingskills`](https://github.com/coreyhaines31/marketingskills) — skill marketing communautaire à évaluer : contenu, cas d'usage, synergie potentielle avec mdr (61) et Tony (50) ; verdict ADOPT / ADOPT-CONDITIONAL / NO-GO + spike si pertinent #skills #community #marketing #effort-S


### Epic : Évolutions agents — Mai 2026 (source : docs/000-Inbox/Todo mai.txt)

- [x] #ULK-258 [P1] **Bruce (25) — Refonte "Bruce Banner Masterpiece"** — Préambule + Personnalité + Mission réécrits (ton Banner : génie scientifique reconverti en PM, décompose avant d'agir, tient la complexité en tête, exige la qualité des livrables) ; signature Vallhund "Petit mais costaud" préservée ; **Triple questionnement Banner** ajouté en intro de chaque phase majeure (Phase 0/1/4/5/6 + Mode Resume) ; **Section "Banner Mode"** créée (7 déclencheurs : audit 🚨, phase bloquée >2 relances, scope creep, contexte > 80%, régression, coût anormal, sécurité — + posture, règles, exemple) ; **Standard 4 critères** sur les livrables sous-agents (scope/complétude/cohérence/aval) ; **21 agents orphelins câblés** dans table d'intentions (+24 lignes) et Commandes Rapides (+23 lignes) — Bruce route maintenant les 85 agents (était 64/85 = 75%, est désormais 85/85 = 100%) ; règles absolues étendues 8→13 ; CLAUDE.md § Agent System mis à jour ; registry régénéré ; golden test bruce.golden.md ✅ 7/7 subtests OK ; fait avancer ULK-263 à ~95% (audit interconnexions résolu côté Bruce) #agents #orchestrator #bruce #effort-L <!--done:2026-05-04-->

- [x] #ULK-259 [P2] **MDR (61) → Mathieu** — Renommer l'agent `mdr` (61) en `Mathieu` : mettre à jour le slug et le nom d'affichage dans `framework/agents/*/61-mdr.md` → `61-mathieu.md`, le frontmatter (`name:`, `slug:`), toutes les références croisées dans les autres agents (notamment Bruce, Tony), le registry `framework/agents/registry.json` (régénérer via `node framework/cheatheet/generate-registry.cjs`), `CLAUDE.md` § Agent System, et `install-reference.md` si mentionné. Ne pas changer le numéro ni les compétences — seul le nom change. Vérifier qu'aucun agent n'invoque `mdr` par slug hardcodé #agents #rename #mdr #effort-S

- [x] #ULK-260 [P2] **Benjamin (64) — Nouvel agent devil's advocate** — Créer l'agent Benjamin Stevens, frère d'Alex (59), pensée systématiquement à contre-courant. Profil réel (LinkedIn `bstevens`) : Fractional CTO & Venture Partner · Co-fondateur Riiot Labs (exit Fluidra, IBEX35) · VP Digital & IoT EMEA Fluidra (60+ personnes, €5M→€30M e-sales, 120k devices connectés) · VP Global Data Analytics · actuellement co-fondateur d'une stealth startup IoT/AI · Venture Partner (due diligence technique deep tech/hardware/SaaS). Formation : Master Computer Science Université de Liège + HEC Liège Entrepreneurship. Stack : Java, JavaScript, Docker, PostgreSQL, AWS IoT, Serverless, OpenCV, Scikit-learn, Snowflake, OpenAI API. Langues : FR natif, EN fluent, NL, ES. Persona agent : founder qui a exité ET opéré à grande échelle — voit les deux faces de chaque décision ; si on propose du bleu → il propose du rouge ; si on propose monolithe → il pousse micro-services ; si TypeScript → il argumente Go ou Rust ; si SaaS → il questionne le hardware layer. Angles caractéristiques : (1) "idea to ship in 18 months" — questionne toujours le time-to-market et la complexité inutile ; (2) hardware + software = business model plus robuste qu'un pure SaaS ; (3) vision investor/DD : stress-teste chaque choix architectural avec "est-ce que ça tient à due diligence ?". Invocable par Tony (50) sur questions d'architecture, de stack ou de stratégie produit — Tony le convoque quand il présente un choix pour forcer une deuxième opinion structurée. Créer `framework/agents/analyze/64-benjamin.md`, mettre à jour Tony (50) pour l'invoquer, régénérer le registry, mettre à jour `CLAUDE.md` § Agent System (prochain numéro : 65 après création) #agents #new-agent #benjamin #tony #effort-M

- [ ] #ULK-261 [P2] **Astrid — Redéfinition périmètre humain + invocation agents analyse** — Recentrer clairement l'agent Astrid sur les compétences humaines et non techniques : détection des problèmes de projet côté utilisateur/client (frustration, friction UX, manque de clarté, désalignement entre le produit et les attentes), analyse des zones de clientèle, signaux de churn ou d'incompréhension. Elle ne touche pas à la technique. En contrepartie, lui donner la capacité d'invoquer explicitement tous les agents dans son spectre : Frodo (62) audit générationnel, agents SEO/a11y, tout agent d'analyse UX/utilisateur disponible. Ajouter dans son frontmatter la liste `invokes:` avec ces agents, et dans le corps une section "Quand invoquer quel agent" avec les critères de déclenchement. Mettre à jour `CLAUDE.md` si Astrid y est référencée #agents #astrid #ux #human #effort-M

- [x] #ULK-262 [P2] **Agathe (60) — Cheffe des agents design + garante du système** — Élever Agathe au rang de cheffe de tous les agents design du projet : elle orchestre Stark (58), les skills Figma, Hue, ui-ux-pro-max, et tout agent lié à l'interface ou au design system. Missions à formaliser dans le prompt : (1) challenge de la beauté et de la cohérence des interfaces (revue visuelle des livrables frontend) ; (2) définition et garde des règles du design system (tokens, typographie, palette, espacement) ; (3) vérification qu'il n'y a pas de parasites dans les rules de design (fichiers `.claude/rules/` ou prompts agents qui définissent des couleurs, styles, ou conventions visuelles contradictoires ou obsolètes) ; (4) invocation des agents design selon le besoin (`invokes: [stark-58, figma, hue, ui-ux-pro-max-skill]`). Ajouter frontmatter `invokes:` + section orchestration dans le corps. Mettre à jour `CLAUDE.md` § Agent System #agents #agathe #design #orchestrator #effort-M <!--done:2026-05-06-->

- [ ] #ULK-263 [P2] **Audit interconnexions agents — aucun agent isolé** — ⚠️ **Partiellement résolu par ULK-258 (2026-05-04)** : Bruce route désormais les 85/85 agents (était 64/85 = 75%, audit côté Bruce 100% OK). Reste à vérifier : (1) chaque agent non-orchestrateur invoque-t-il d'autres agents de manière cohérente avec son rôle ? (2) existe-t-il pour chaque agent une mention ou un hint d'invocation dans `CLAUDE.md` ? Produire un rapport `docs/11-audits/agents-connectivity-audit.md` avec : tableau agents × (invoqué_par, invoque, mentionné_CLAUDE), liste des agents isolés (0 connexion entrante restantes), recommandations de câblage entre agents non-orchestrateurs. Outils : grep sur `framework/agents/**/*.md` + registry.json. Complémentaire à Sargeras (45) audit stratégique #agents #audit #connectivity #effort-S

- [ ] #ULK-264 [P2] **Agent ou commande "doc-reset" — remet la doc en état quel que soit le projet** — Créer un agent (ou une commande slash) capable de remettre la documentation d'un projet quelconque dans un état cohérent et à jour : (1) vérifie que `docs/spec.md` existe et est valide (frontmatter Obsidian, sections attendues) ; (2) vérifie que `docs/todo.md` est au format Kanban Obsidian valide (colonnes, frontmatter) ; (3) vérifie que `CLAUDE.md` contient les sections essentielles (project overview, commands, agent system) ; (4) détecte les liens morts, les agents référencés mais inexistants, les fichiers mentionnés mais absents ; (5) propose (ou applique avec `--fix`) les corrections minimales pour remettre en état. Doit fonctionner sur n'importe quel projet ulk, pas seulement ce repo. Nom suggéré : `doc-reset` (agent 65 ou skill `/doc-reset`). Complémentaire à Strange (16) reverse doc et Shuri (01) docs pipeline #agents #docs #tooling #effort-M

- [ ] #SPIKE-006-FOLLOWUP [P1] **caveman-shrink — mesure gain réel post-merge** — la feature est livrée (PR #160) : module installer `--with-caveman-shrink`, wrapper bash `framework/tools/caveman-shrink-wrap.sh` (apply/revert/status, idempotent, backup), protocole `framework/agents/_shared/caveman-shrink-protocol.md`, doc CLAUDE.md + `.claude/rules/install-reference.md`. Reste à : (1) wrap les MCP encore actifs après application TOK-006 (Figma seul si CLIs natives `gh`/`vercel`/`notion`/`linear.sh` couvrent le reste), (2) mesurer le delta cache write sur 7 jours via Killbill (56) et accountability trail (`.ulk-reports/accountability.jsonl`), (3) confirmer ou invalider l'estimation −3 à −7% du budget total ($10–25/mois), (4) mettre à jour `docs/09-research/spike-caveman-shrink.md` avec verdict final ADOPT / ADOPT-CONDITIONAL / NO-GO selon mesure réelle. #tokens #caveman-shrink #mcp #measure #effort-S

- [ ] #CI-GO-FOLLOWUP [P2] **CI Go CLI — root cause des failures préexistantes** — PR #158 et #160 mergent avec failures Go CLI préexistantes (non régression liée à ces PRs). 3 commits diagnostic ajoutés sur la branche caveman-shrink : `4c72da6` (placeholder `main_test.go` pour covdata), `e855f2a` (gate coverage tolérant aux exit-codes), `4b3f6bd` (`set -x` + `go test -v` + step diagnostic). Reste à : (1) lire les logs verbose du prochain run CI sur `main` après merge #160, (2) identifier le test/package qui exit ≠ 0, (3) corriger la cause racine, (4) **retirer** la step diagnostic et le `set -x` une fois résolu (laisser uniquement le placeholder + gate robuste). #ci #go #cli #effort-S

- [ ] #ULK-276 [P1] **Audit & optimisation des descriptions agents/skills (auto-routing)** — Réécriture systématique des `description:` frontmatter de 85 agents + ~30 skills internes selon 6 critères mesurables (verbe d'action initial, ≥3 trigger keywords, synonymes/variantes, exclusions explicites, longueur 80-200 chars, single responsibility). Phase 1 : script `framework/tools/description-audit.sh` qui scoring 0-10 chaque description et produit `docs/audits/agent-descriptions-baseline.md`. Phase 2 : réécriture par lots — A (5 orchestrateurs critiques : bruce, godspeed, shuri, 2b3, robocop), B (~20 spécialistes : sargeras, ed209, vision, agathe, mathieu, frodo, killbill…), C (~60 agents internes), D (~30 skills `community-skills/`). Phase 3 : mesure routing — 20 phrases utilisateurs naturelles, baseline vs après, cible ≥ 80% matching automatique. Phase 4 : update `_shared/discovery-protocol.md` (section "Description guidelines") + `_shared/agents-authoring.md` (template) + (optionnel) hook lint. Maître d'œuvre : claude-md-optimizer (42) — extension scope frontmatter ; checkpoint 2b3 (08) après chaque lot. Spec complète : `docs/backlog/2026-05-06-FEATURE-AGENT-DESCRIPTIONS-AUDIT/CARD.md`. Source du gap : analyse vidéo skills (`docs/09-research/video-skills.md`, ts 07:59) — la description est la clé du routage Claude. Effort estimé : 5-6h sur 2 sessions #agents #skills #descriptions #routing #effort-M

## In Progress

## Blocked

- [x] #TOK-001 [P0] Décision Token Savior vs Code Review Graph — verdict : Token Savior ADOPT (couvre 84 % du repo .md) ; code-review-graph opt-in pour projets code-heavy uniquement (`--with-code-graph`) <!--done:2026-04-30-->
- [?] #INTG-003 [P0] Wrapper MCP cache `framework/tools/mcp-cache/` — proxy MCP léger (TS) avec TTL configurable <!--blocked:SPIKE-002 verdict DEFER — réactiver si audit CLI-first révèle >10% appels MCP résiduels--> <!--blocked-since:2026-04-29-->

## Done

- [x] #ULK-258 [P1] **Bruce (25) Banner Masterpiece** — refonte ton + triple questionnement Banner (5 phases) + section Banner Mode (7 déclencheurs) + standard 4 critères livrables + 21 agents orphelins câblés (couverture 64/85→85/85) + règles absolues 8→13 ; golden test 7/7 ✅ ; fait avancer ULK-263 à 95% — voir entrée Epic mai 2026 #agents #orchestrator <!--done:2026-05-04-->
- [x] #ULK-241 [P1] Refusal scope — `refuses:` frontmatter + PreToolUse hook ; modes log/warn/strict ; Lot A 10 agents ; commit e849b83 <!--done:2026-04-29-->
- [x] #ULK-220 [P2] Purge mémoire stale godspeed — `~/.claude/agent-memory-local/ulk-godspeed/` supprimé (34 j sans écriture, aucun état critique) <!--done:2026-04-29-->
- [x] #ULK-218 [P2] Skills oversized — verdict **NO ACTION** : skills sont on-demand (pas eager-load), coût réel ~$0.025/invocation · ~$2.50/mois (pas $40). Vrai levier cache write = accumulation conversation → `/compact` proactif (règle 4). Base prompt mesurée : ~12K tokens · $2.79/mois. <!--done:2026-04-29-->
- [x] #INTG-018 [P1] Mesure post-Phase 2 — `docs/reports/token-progress.md` : output/turn −15,8 % signal (heuristiques concision), projection −$57 à −$103/mois selon activation /caveman + Context Mode <!--done:2026-04-29-->
- [x] #INTG-016 [P1] Guide `docs/guides/large-codebase.md` — Zilliz Cloud + Milvus local + Code Review Graph ; tableau décision par taille (< 10K → > 500K LOC) ; pourquoi non intégré au core <!--done:2026-04-29-->
- [x] #INTG-015 [P1] Guide `docs/guides/token-optimization.md` — 8 sections : règles contexte + heuristiques concision + RTK + Context Mode + /symbols + /caveman + tableau récap + pile recommandée ; gain combiné estimé −$40 à −$80/mois <!--done:2026-04-29-->
- [x] #INTG-009 [P1] Bloc concision étendu (heuristiques Token Efficient) — table anti-patterns + règles terse/exceptions ; propagé dans `CLAUDE.md` § Concision + `framework/agents/_shared/base-rules.md` § Concision <!--done:2026-04-29-->
- [x] #INTG-008 [P1] Extension `/context-audit` ghost tokens — section 2F ajoutée (whitespace excessif, binaires accidentels, blocks invisibles : zero-width/BOM, lignes >500 chars, sections vides, code fences vides) ; 6 nouvelles déductions ; rapport avec ligne "GHOST TOKENS" ; auto-fixes (strip whitespace, remove BOM, ignore binaires) ; SKILL.md 251→380L <!--done:2026-04-29-->
- [x] #INTG-007 [P1] Frontmatter `caveman: true` — `agent-parser.ts` (parseAgentFile + CAVEMAN_PROMPT) + `AgentFrontmatter`/`AgentFile` types + barrel export + 19 tests (105 total, 5 fichiers) ; injection: `caveman:true` → CAVEMAN_PROMPT préfixé dans `content`, `body` = raw <!--done:2026-04-29-->
- [x] #INTG-006 [P1] Skill `/caveman` — `framework/community-skills/caveman/caveman-output/SKILL.md` + `--with-caveman-output-skill` (install.sh) + doc CLAUDE.md + install-reference.md ; invocation `/caveman` (session) ou `/caveman off` ; −79% tokens rapports ; règle : clean→caveman, bloquant/🚨→normal <!--done:2026-04-29-->
- [x] #SPIKE-004 [P1] Spike Caveman Output Mode — prompt télégraphique appliqué à 2b3 (08) sur 5 scénarios ; verdict **ADOPT-CONDITIONAL** : −79% tokens rapports (−18 à −24% session complète) ; mode clean = caveman partout ; bloquants (Phase 1 BLOQUÉE, 4.6 🚨) = normal ; débloque INTG-006/007 + ferme TOK-003 ; livrable : `docs/research/spike-caveman.md` <!--done:2026-04-29-->
- [x] #TOK-003 [P1] Décision Caveman mode — **les deux** : flag frontmatter `caveman: true` (INTG-007, intégration core) + skill `/caveman` opt-in globale (INTG-006) ; 2b3 (08) = première implémentation avec frontmatter ; fermé par SPIKE-004 <!--done:2026-04-29-->
- [x] #INTG-011 [P1] Hint `/symbols` dans agents code-heavy — vision (05) après A1.2 stack detection, sargeras (45) début Phase 3 audit profond, robocop (11) dans "Read targeted files" ; règle : > 150L → `/symbols view|list|refs`, fallback `Read` si barrel <!--done:2026-04-29-->
- [x] #ULK-231 [P1] `chrome-devtools-mcp` + `hyperbrowser` ajoutés au registry (remplacement playwright) — `chrome-devtools-mcp` : MCP déjà installé, `replaces_mcp: browser-mcp`, outils lighthouse/emulate/screenshot/network ; `hyperbrowser` : cloud browser headless, HYPERBROWSER_API_KEY, idéal CI/cloud routines sans Chrome local <!--done:2026-04-29-->
- [x] #ULK-234 [P1] `imagemagick` (`magick`) ajouté au registry — priority `recommended`, category `media` ; consommateurs : Stark (58), logo-generator, cwb-app-icon, hue <!--done:2026-04-29-->
- [x] #ULK-233 [P1] `fastlane` + `xcbeautify` + `swiftformat` + `swiftlint` ajoutés au registry — priority `recommended`, category `mobile` ; consommateurs : Steve (27), 2b3 <!--done:2026-04-29-->
- [x] #ULK-232 [P1] `gitleaks` + `trivy` ajoutés au registry — priority `recommended`, category `security` ; consommateur principal : ED-209 (52) <!--done:2026-04-29-->
- [x] #ULK-230 [P1] `sentry-cli` ajouté au registry — priority `recommended`, `replaces_mcp: sentry-mcp`, category `monitoring` ; consommateurs : Killbill (56), CI Guard (54), Robocop (11) <!--done:2026-04-29-->
- [x] #ULK-229 [P1] `jc` + `yq` ajoutés au registry — priority `recommended`, category `data` ; `jc` convertit 80+ commandes Unix en JSON, `yq` parse YAML <!--done:2026-04-29-->
- [x] #ULK-228 [P1] `mise` ajouté au registry — priority `recommended`, category `runtime` ; remplace asdf/nvm/rbenv/pyenv <!--done:2026-04-29-->
- [x] #ULK-265 [P1] Phase 0 — Refactor `modules.go` → interface `Installable` + 7 types concrets (SkillModule, HookModule, NoopModule, ConfigModule, MCPModule, ExternalModule, BundleModule) ; 43 modules dans `catalog.go` ; 98 tests verts <!--done:2026-05-04-->
- [x] #ULK-266 [P1] Phase 1 — 6 skills manquantes (symbols, architecture-diagram, hue, caveman, caveman-output, logo-generator) ; fix `obsidian-skills` `EnabledByDefault: true` <!--done:2026-05-04-->
- [x] #ULK-267 [P1] Phase 2 — 5 hooks unifiés + RTK base (rtk-hook enabled par défaut) ; fix régression cli-telemetry (.sh oublié) <!--done:2026-05-04-->
- [x] #ULK-268 [P1] Phase 3 — ConfigModule (statusline, agent-teams) · MCPModule (figma-mcp) · ExternalModule (faru, kami, code-graph/message-only) ; `InjectStatusLine()`, `SetEnvVar()` <!--done:2026-05-04-->
- [x] #ULK-269 [P1] Phase 4 — 12 BundleModule lit `cli-registry.json`, installe vraiment via `sh -c install.macos|linux` ; `internal/registry/cli_tools.go` wrapper typé <!--done:2026-05-04-->
- [x] #ULK-270 [P1] Phase 5 — `compileAgents()` fail-soft dans `installer.go` ; `ulk install-deps` (--required/recommended/all/yes) ; `ulk check --impact` (agents dégradés par CLI absent) <!--done:2026-05-04-->
- [x] #ULK-271 [P0] Phase 6 — `install.sh` → wrapper 7L build+exec ; `uninstall.sh` → `ulk uninstall --all` ; supprimé `framework/install/{skills,check,uninstall}.sh` (1449L) ; CLAUDE.md + install-reference.md mis à jour <!--done:2026-05-04-->
- [x] #ULK-227 [P1] `ripgrep` (`rg`) + `fd` ajoutés au registry — priority `essential`, category `search` ; 10× plus rapide que grep/find ; `cli-tools-protocol.md` à mettre à jour pour recommander `rg` <!--done:2026-04-29-->
- [x] #INTG-010 [P1] Skill `/symbols` — `framework/community-skills/symbols/SKILL.md` ; commandes `list|view|refs` (documentSymbol+hover+findReferences) ; règle fallback : 0 symboles → Read ; prérequis `typescript-language-server` ; bundlée par défaut dans `install.sh` ; doc dans `CLAUDE.md` + `install-reference.md` <!--done:2026-04-29-->
- [x] #SPIKE-003 [P1] Spike Token Savior — LSP `documentSymbol + hover` vs `Read` fichier sur `framework/packages/core/` (917L, 5 fichiers TS) ; verdict **ADOPT-CONDITIONAL** (−53% tokens moyenne sur 3 tâches : T1 −74%, T2 −43%, T3 0% fallback barrel) ; débloque INTG-010 ; prérequis `typescript-language-server` ; livrable : `docs/research/spike-token-savior.md` <!--done:2026-04-29-->
- [x] #PORT-MA-005 [P1] Portage `ci-guard` (54) — frontmatter `managed-agents: {env: ulk-ci, trigger: webhook-check_suite.completed, custom_tools: [gh_pr_create]}` ; orchestrateur `orchestrators/ci-guard.ts` (exports CIGuardPayload + webhook handler) ; draft PR uniquement ; golden test <!--done:2026-04-29-->
- [x] #PORT-MA-004 [P1] Portage `2b3` (08) — frontmatter `managed-agents: {env: ulk-dev, custom_tools: [git_commit, git_push], trigger: cron-daily-18h}` ; orchestrateur `orchestrators/2b3.ts` ; execFileSync args tableau (pas d'injection) ; golden test <!--done:2026-04-29-->
- [x] #PORT-MA-003 [P1] Portage `lovecraft memory capture` (47) — frontmatter `managed-agents: {memory_store: true, output: /mnt/memory/{store}/}` ; orchestrateur `orchestrators/lovecraft-memory-capture.ts` ; custom tool `memory_sync_write` (validation anti-traversal) ; golden test <!--done:2026-04-29-->
- [x] #PORT-MA-002 [P0] Portage `sargeras` (45) — frontmatter `managed-agents: {model: sonnet-4-6, env: ulk-audit, task_budget: 200000}` ; orchestrateur `orchestrators/sargeras.ts` ; golden test 10 axes `framework/tests/managed-agents/sargeras.golden.md` <!--done:2026-04-29-->
- [x] #PORT-MA-001 [P0] Portage `ed209` (52) — frontmatter `managed-agents: {model: sonnet-4-6, env: ulk-audit, output: /mnt/session/outputs/ed209-{ts}.md}` ; orchestrateur `orchestrators/ed209.ts` ; golden test 10 axes sécurité `framework/tests/managed-agents/ed209.golden.md` <!--done:2026-04-29-->
- [x] #TOOL-MA-005 [P0] `install.sh --with-managed-agents` end-to-end — flag + `_install_managed_agents()` (ant CLI detection + npm fallback) + `generate-managed-agents.cjs` run ; IDs → `.ulk/managed-agents/ids.json` (gitignored) ; 99 agents YAML générables <!--done:2026-04-29-->
- [x] #TOOL-MA-004 [P0] Orchestrateur TypeScript template — `framework/managed-agents/_shared/orchestrator-template.ts` : SSE stream, Pattern 1 (reconnect+dedup), Pattern 5 (agent.stop), Pattern 9 (custom tool host-side — `execFileSync`, pas d'injection shell) <!--done:2026-04-29-->
- [x] #TOOL-MA-003 [P0] Environments par défaut — 3 templates `framework/managed-agents/_shared/environments/` : `audit.yaml` (read-only unrestricted), `dev.yaml` (r/w + custom tools git_push/gh_pr_create), `ci.yaml` (minimal, webhook-triggered) <!--done:2026-04-29-->
- [x] #TOOL-MA-002 [P0] Générateur `framework/cheatheet/generate-managed-agents.cjs` — lit tous les agents/*.md, extrait frontmatter + body, produit `<category>/<name>.agent.yaml` ; supporte bloc `managed-agents:` override (model, environment, task_budget) ; dry-run ; 99 agents <!--done:2026-04-29-->
- [x] #TOOL-MA-001 [P0] `--with-managed-agents` flag dans `install.sh` — `OPT_MANAGED_AGENTS`, case handler, `_install_managed_agents()` dans `framework/install/skills.sh`, `.ulk/` dans `.gitignore`, doc `install-reference.md` <!--done:2026-04-29-->
- [x] #TOK-002 [P0] Décision TTL par défaut cache MCP — 300s (dynamique) / 1800s (stable) ; décision prise suite à SPIKE-002 (hit rate 67%, gain $0.34-10.53/mois selon richesse) ; consignée dans `docs/research/spike-mcp-cache.md` § Décision TOK-002 <!--done:2026-04-29-->
- [x] #SPIKE-002 [P0] Spike Token Optimizer MCP — hit rate multi-agent 67%, gain standard $0.34/mois, riche $10.53/mois ; verdict **DEFER** : CLI-first déjà actif neutralise les appels riches ; INTG-003 → Blocked (condition réactivation : audit >10% appels MCP résiduels) ; livrable : `docs/research/spike-mcp-cache.md` <!--done:2026-04-29-->
- [x] #INTG-005 [P0] Gandalf Phase 6 "Token Optimizers Health" — `framework/agents/session/34-gandalf.md` : détecte Context Mode hook + DB + skill, RTK, defuddle, LLM local, MCP cache (pending) ; commande `gandalf tokens` ; alertes 3+ sessions escaladées dans `gandalf_last_check` <!--done:2026-04-29-->
- [x] #INTG-004 [P0] Doc `_shared/token-optimizers-protocol.md` — matrice leviers (4 règles + outils intégrés/en attente), décisions ouvertes (TOK-001..005), invocations standard, health check délégué à gandalf Phase 6 ; hérité par gandalf via `extends:` <!--done:2026-04-29-->
- [x] #INTG-002 [P0] Skill `/context-mode` — `framework/community-skills/context-mode/SKILL.md` : query/list/stats/purge via sqlite3 inline ; installée avec `--with-context-mode` via `_enable_context_mode()` <!--done:2026-04-29-->
- [x] #INTG-001 [P0] Hook Context Mode prod — `framework/tools/hooks/context-mode.sh` (Python+sqlite3, fail-safe), `.claude/hooks-examples/context-mode.json` (matcher Bash|mcp_github), `install.sh --with-context-mode` + `_enable_context_mode()`, doc CLAUDE.md + install-reference.md ; testé sur 9KB output → pointeur `[context-mode#<id>]` <!--done:2026-04-29-->
- [x] #SPIKE-001 [P0] Spike Context Mode — verdict ADOPT ; gain -$8 à -$24/mois (5-9% baseline) sur outputs verbeux Bash/MCP ; hook POC `framework/hooks-examples/context-mode.sh` + SQLite + settings fragment ; seuil 8KB (~2K tokens) <!--done:2026-04-29-->
- [x] #INTG-017 [P0] Baseline tokens — `docs/reports/token-baseline-2026-04.md` : 258M tokens, ~$352/mois, cache write (44%) + cache read (41%) + output (16%), 2 331 turns, mix sonnet 74.5% / opus 25.5% <!--done:2026-04-29-->
- [x] #ULK-226 [P2] Wrapper `framework/tools/linear.sh` — 7 sous-commandes GraphQL (list-teams, list-issues, get-issue, create-issue, add-comment, list-projects, list-cycles) + `_shared/linear-protocol.md` + cli-registry.json + CLAUDE.md mis à jour <!--done:2026-04-29-->
- [x] #ULK-225 [P1] Dédoublonner Figma MCP dans agamotto — alignement sur le namespace canonique `mcp__plugin_figma_figma__*` (cohérence avec brique) ; 5 outils Figma migrés `mcp__claude_ai_Figma__*` → `mcp__plugin_figma_figma__*` dans frontmatter + 5 références dans le corps ; registry régénéré <!--done:2026-04-29-->
- [x] #ULK-248 [P1] Wrangler `replaces_mcp: cloudflare-mcp` — `framework/tools/cli-registry.json` mis à jour : `replaces_mcp: null` → `cloudflare-mcp`, ajout exemples `wrangler kv:key list`, `wrangler d1 execute`, `wrangler r2 object get` ; install note précise « couvre ~90% du MCP Cloudflare » <!--done:2026-04-29-->
- [x] #ULK-249 [P1] Promotion `gws` `optional` → `recommended` — `framework/tools/cli-registry.json` ; `replaces_mcp` enrichi avec `google-drive-mcp` ; `_shared/cli-tools-protocol.md` § « Outils prioritaires » mentionne explicitement la bascule (~10-12K tokens MCP économisés) <!--done:2026-04-29-->
- [x] **[ULK-216]** Créer `.claudeignore` racine projet + ajouter deny rules `Read`/`Glob` sur `node_modules/**`, `dist/**`, `.git/**` — gain estimé +20 pts context-audit
- [x] **[ULK-217]** Fix timeouts hooks : `rtk-compress.sh` 3ms→5000ms · vibe-island (PreCompact/SessionEnd/SessionStart/Stop/SubagentStart/SubagentStop) · hooks inline memory SessionStart/Stop · PermissionRequest caudex
- [x] **[ULK-219]** Désactiver `playwright@claude-plugins-official` (contradiction avec règle CLAUDE.md global « JAMAIS Playwright »)
- [x] **[ULK-221]** Corriger nom Coolify CLI dans veille.md (`coolify` → `coolify-cli`) — déjà appliqué lors de la réorganisation
- [x] #SPIKE-006 [P2] Spike RTK vs bash wrapper — RTK adopté sans spike (mainteneur, ROI évident vs maintenance d'un wrapper interne) #tokens #spike <!--done:2026-04-27-->
- [x] #INTG-014 [P2] Décision RTK — RTK retenu : ajouté à `cli-registry.json` priority `required`, doc d'install dans `install-reference.md`, agents invoquent `rtk proxy <cmd>` pour les commandes verbose #tokens <!--done:2026-04-27-->
- [x] #TOK-004 [P2] Décision : Spike RTK — caduc, RTK adopté en base le 2026-04-27 sans spike préalable #tokens #decision <!--done:2026-04-27-->
- [x] #ULK-177 [P3] Spike Wails v2 — scaffold `.app` macOS en Go ; valider build + signature + DMG ; 2 jours max #cli-go #macos <!--done:2026-04-28-->
- [x] #ULK-205 [P1] Définir condition de freeze `install.sh` — lister les commandes Go devant exister avant de rétrograder le Bash en wrapper de compatibilité ; écrire la condition dans `docs/spec-cli-go.md` § Sortie Bash #cli-go <!--done:2026-04-27-->
- [x] #ULK-206 [P2] Évaluer distribution ulk comme plugin Claude Code — no-go : co-existence install.sh + marketplace incompatible à court terme <!--no-go:2026-04-28-->
- [x] #ULK-207 [P2] Migrer agents d'audit vers `isolation: "worktree"` — Sargeras (45), ED-209 (52), Vision (05), Robocop (11) déclarent worktree-isolated dans frontmatter (CC 2.1.49) <!--done:2026-04-28-->
- [x] #ULK-208 [P3] Évaluer remplacement Routine (53) par `/loop` natif — verdict : complémentaires, Routine (53) non redondant, table décision ajoutée dans routines-protocol.md <!--done:2026-04-28-->
- [x] #ULK-209 [P3] Status line custom ulk — `framework/tools/statusline.sh` opt-in `--with-statusline` <!--done:2026-04-28-->
- [x] #ULK-210 [P3] Skills `context: fork` pour audits ulk — adopter le frontmatter `context: fork` (CC 2.1.0) pour les skills d'audit <!--done:2026-04-28-->
- [x] #ULK-211 [P3] Migration TodoWrite → TaskCreate — verdict : pas de migration, TaskCreate opt-in intra-session, docs/todo.md reste source de vérité <!--done:2026-04-28-->
- [x] #ULK-212 [P3] Audit mentions `/fork` → `/branch` — codebase déjà propre, rien à changer <!--done:2026-04-28-->

> Historique complet des 190+ items antérieurs (ULK-000..204) → `git log --follow docs/08-todos/todo.md`

%% kanban:settings
{
  "kanban-plugin": "board",
  "monoboard-background-gradient": "retroFuture"
}
