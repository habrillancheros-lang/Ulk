---
kanban-plugin: board
project: ulk — AI Development Toolkit
version: "4.3.0"
updated: 2026-04-29
merged: 2026-04-29 # fusion docs/todo.md + docs/08-todos/todo.md — ULK-241..249 renumérés (conflits)
---

## Backlog

### Tooling code / token efficiency

- [ ] 🟠 **[ULK-213]** Benchmarker [`tirth8205/code-review-graph`](https://github.com/tirth8205/code-review-graph) — claim **49× fewer tokens** sur le coding quotidien via knowledge graph (vs flat files). 1 session ulk type, comparer avec baseline actuelle
- [ ] **[ULK-222]** Investiguer [`blader/humanizer`](https://github.com/blader/humanizer) — humaniser code/texte (à creuser)

### Browser automation

- [ ] 🟠 **[ULK-214]** Évaluer [`vercel-labs/agent-browser`](https://github.com/vercel-labs/agent-browser) comme alternative à `chrome-devtools-mcp` — accessibility tree au lieu de screenshots, pas de mess HTML. Pertinent : règle CLAUDE.md globale interdit `claude-in-chrome` et Playwright → vérifier compatibilité avec la stack `chrome-devtools-mcp` autorisée

### Claude usage monitoring

- [ ] 🟠 **[ULK-215]** Investiguer [`Gronsten/claude-usage-monitor`](https://github.com/Gronsten/claude-usage-monitor) — fenêtre 5 h temps réel + active session tokens, affiche le cap inline. Synergie possible : Killbill (56) `api-budget` mode
- [ ] 🟠 **[ULK-223]** Investiguer [`phuryn/claude-usage`](https://github.com/phuryn/claude-usage) — historique par session / jour / semaine, où est passé le spend. Complémentaire à ULK-215 (real-time vs historique)

### Hygiène contexte ulk

- [ ] **[ULK-220]** Purger ou rafraîchir mémoire stale godspeed (`~/.claude/agent-memory-local/ulk-godspeed/` — 34 j sans écriture)

### Apple frameworks (déférés à Wails)

- [ ] **[ULK-224]** Lors du spike Wails (ULK-177+), noter dans la spec que le layer Swift peut appeler **Apple Vision** (OCR screenshots Figma/a11y, ~100 LOC wrapper Swift) et **FoundationModels** (modèle 3B on-device, latence ~200ms vs 800ms apfel subprocess) — imports conditionnels macOS 26+. Verdict spike : MAYBE / pas d'intégration CGo côté Go CLI. Source : `docs/09-research/apple-frameworks-spike.md` (APPLE-001 + APPLE-002)

### Audit MCP→CLI (analyse 2026-04-29)

> Analyse exhaustive des remplacements MCP → CLI dans Ulk (cf. `docs/spec.md` § 5.5). Source : awesome-cli-apps + awesome-shell + audit codebase. Ordre proposé : `drifts (P1) → Tier 1 essential/required (P1) → bundles thématiques (P2) → wrapper Linear + doc (P2)`.

#### Drifts à corriger en priorité


#### Tier 1 — CLIs `essential`/`required` à ajouter au registry


#### Tier 2 — Bundles thématiques `install.sh` opt-in

- [ ] #ULK-235 [P2] Bundle `--with-cloud-clis` — ajouter `aws`, `gcloud`, `doctl`, `render`, `railway`, `netlify`, `s5cmd`, `rclone` au registry (priority `recommended`) ; flag opt-in `install.sh --with-cloud-clis` ; bundle pensé pour Routine (53) cloud, Killbill (56) audit coûts multi-cloud, deploy/* agents #cli-first #registry #install #effort-M
- [ ] #ULK-236 [P2] Bundle `--with-database-clis` — ajouter `mycli`, `litecli`, `iredis`, `usql`, `mongosh`, `prisma`, `redis-cli` au registry (priority `recommended`) ; flag opt-in ; consommateurs : Tony, Bruce, agents `analyze/`, Robocop debug DB #cli-first #registry #install #effort-M
- [ ] #ULK-237 [P2] Bundle `--with-security-clis` — ajouter `sops`, `age`, `bw` (Bitwarden), `doppler`, `trufflehog` au registry (priority `recommended`) ; flag opt-in ; consommateur principal : ED-209 (52), agents deploy gérant secrets #cli-first #registry #install #security #effort-M
- [ ] #ULK-238 [P2] Bundle `--with-notif-clis` — ajouter `himalaya` (mail), `gcalcli` (calendar), `twilio-cli` (SMS), `ntfy`, `pingme` (multi-canal), `slack-cli`, `terminal-notifier` au registry (priority `recommended`) ; flag opt-in ; consommateurs : Brigitte, CI Guard, Routine (notif fin de cron), 2b3 (push checkpoint) #cli-first #registry #install #effort-M
- [ ] #ULK-239 [P2] Bundles `--with-{container,monitoring,ai,doc,data,design,devops,mobile}-clis` — déclinaisons restantes selon `spec.md` § 5.5.4 ; au total ~40-50 CLIs supplémentaires `recommended` ; chaque bundle doit avoir un agent consommateur identifié dans le `required_by` du registry ; mettre à jour `.claude/rules/install-reference.md` #cli-first #registry #install #effort-L

#### Documentation et protocoles

- [ ] #ULK-240 [P2] Mettre à jour `_shared/cli-tools-protocol.md` — section nouvelle "MCPs incompressibles" listant les 5 confirmés (Figma, Linear, Pencil/Penpot, Chrome DevTools, shadcn registry) avec justification ; section "Drifts à surveiller" (renvoi vers `gandalf` pour audit régulier) ; ajouter règle d'or "avant de créer un MCP wrapper, vérifier qu'aucune CLI ne couvre 80% du besoin" ; cross-link `cli-registry.json` → `cli-tools-protocol.md` #docs #cli-first #effort-S

### Architecture agentique — gaps post-PR #104 (analyse 2026-04-27)

> Suite directe à PR #104 (accountability layer = gap #3 livré). Reste 5 gaps stratégiques + 2 dettes CI. Ordre proposé : `refusal scope → permissions → Sentinel → vault curation → feedback loop`.

- [ ] #ULK-241 [P1] Refusal scope explicite par agent — frontmatter `refuses:` (ou `out_of_scope:`) sur les 84 agents ; enforcer via PreToolUse hook qui bloque si l'agent tente une action déclarée out-of-scope (ex : Stark écrit du business logic, ED-209 désactive une protection sans approbation) #governance #agents #effort-L
- [ ] #ULK-242 [P1] Permissions par agent (read-only / scoped-write / full) — frontmatter `permissions:` + glob de scope ; PreToolUse hook valide qu'un agent `read-only` ne peut pas Edit/Write, qu'un `scoped-write:framework/agents/**` ne peut pas toucher `.env` ; complète #ULK-241 #governance #security #effort-L
- [ ] #ULK-243 [P1] Sentinel — orchestrateur de la triade de protection — agent ou protocole `framework/agents/_shared/sentinel-protocol.md` qui déclenche en cascade Xavier+ED-209 avant push, Killbill+ED-209 avant deploy, Gandalf auto à 50% contexte ; aujourd'hui les 4 vivent en silos ; gap #6 mis en évidence par les CI failures de PR #104 #agents #governance #effort-M
- [ ] #ULK-244 [P2] Vault curation — Lovecraft (47) gagne `memory curate` — scoring de pertinence + dédup + aging (>N jours sans usage = archive) ; prolonge `lovecraft memory capture/distribute/surface` existants #agents #memory #effort-M
- [ ] #ULK-245 [P3] Feedback loop — agent meta-analyse — détecte les patterns d'échec récurrents (commits revertés, robocop appelé après tel agent, accountability journal montre Edit→Edit sur même fichier en boucle) et propose des PR de patch sur les prompts agents concernés ; consomme `accountability.jsonl` (livré PR #104) #agents #ai #effort-XL
- [ ] #ULK-246 [P3] Roadmap accountability v1.1 — protocole d'attribution agent : chaque orchestrateur logge `{"type":"agent_invoke","agent":"<nom>"}` avant délégation ; permet de répondre "qui a fait quoi" ; spec : `framework/accountability/protocol.md` § Limites connues v1 #accountability #agents #effort-M
- [ ] #ULK-247 [P2] CI Guard — forcer test.yml hors path filters — workflow distinct ou cron weekly qui exécute `test`/`test-shell`/`test-go` même sans changement de fichier qualifiant ; sinon le drift type "PR #104 surface 9/11 bats rouges" se reproduira ; complémentaire au Sentinel (#ULK-243) #ci #quality #effort-S

### Epic : Managed Agents Anthropic (intégration cloud)

> Spec : `docs/spec-managed-agents.md` · Beta header `managed-agents-2026-04-01` · 5 agents prioritaires : ed209, sargeras, lovecraft, ci-guard, 2b3
> ⚠️ CLIs avec secrets (gh, vercel, neonctl, apfel) ne tournent **jamais** dans la sandbox — toujours via custom tool host-side.

#### Phase 0 — Spike (validation avant industrialisation)

- [ ] #SPIKE-MA-001 [P0] POC `ed209` en Managed Agents — voir `## Blocked`
- [ ] #SPIKE-MA-002 [P0] POC `lovecraft memory capture` en Managed Agents — voir `## Blocked`
- [ ] #SPIKE-MA-003 [P1] Test custom tool host-side (Pattern 9) — POC agent qui appelle `gh pr create` via custom tool côté orchestrateur Node ; valider que le secret reste host-side ; livrable : `docs/research/spike-managed-agents-custom-tool.md` #managed-agents #spike #security #effort-M
- [ ] #SPIKE-MA-004 [P2] Bench coût Sonnet 4.6 vs Opus 4.7 sur `sargeras` — même prompt, même repo, mesurer `usage` SSE ; décider modèle par défaut ; livrable : `docs/research/spike-managed-agents-models.md` #managed-agents #spike #cost #effort-M

#### Phase 1 — Tooling (générateur + install)

- [x] #TOOL-MA-001 [P0] Installer `ant` CLI dans `install.sh` — voir `## Done` <!--done:2026-04-29-->
- [x] #TOOL-MA-002 [P0] Générateur `generate-managed-agents.cjs` — voir `## Done` <!--done:2026-04-29-->
- [x] #TOOL-MA-003 [P0] Environments par défaut — voir `## Done` <!--done:2026-04-29-->
- [x] #TOOL-MA-004 [P0] Orchestrateur TypeScript template — voir `## Done` <!--done:2026-04-29-->
- [x] #TOOL-MA-005 [P0] `install.sh --with-managed-agents` end-to-end — voir `## Done` <!--done:2026-04-29-->
- [ ] #TOOL-MA-006 [P1] Audit-only mode — `ulk install --audit-only --with-managed-agents` simule sans créer ; output JSON dans `.ulk-reports/ma-audit-<ts>.json` #managed-agents #install #audit #effort-M
- [ ] #TOOL-MA-007 [P1] Helper `ulk ma <agent> <prompt>` — CLI thin wrapper qui charge l'AGENT_ID depuis `ids.json`, crée une session, ouvre stream, affiche output text #managed-agents #cli #effort-M
- [ ] #TOOL-MA-008 [P2] Golden tests pour le générateur — `framework/tests/managed-agents/<agent>.golden.yaml` ; vérifie que `generate-managed-agents.cjs` produit le YAML attendu ; intégré au CI #managed-agents #tests #effort-M

#### Phase 2 — Portage des 5 agents prioritaires

- [x] #PORT-MA-001 [P0] Portage `ed209` (52) — voir `## Done` <!--done:2026-04-29-->
- [x] #PORT-MA-002 [P0] Portage `sargeras` (45) — voir `## Done` <!--done:2026-04-29-->

- [x] #PORT-MA-003 [P1] Portage `lovecraft memory capture` (47) — voir `## Done` <!--done:2026-04-29-->
- [x] #PORT-MA-004 [P1] Portage `2b3` (08) — voir `## Done` <!--done:2026-04-29-->
- [x] #PORT-MA-005 [P1] Portage `ci-guard` (54) — voir `## Done` <!--done:2026-04-29-->
- [ ] #PORT-MA-006 [P2] Documenter pattern de portage — `framework/agents/_shared/managed-agents-protocol.md` à partir des 5 portages ; checklist (frontmatter, custom tools, env, golden test, orchestrateur) #managed-agents #docs #effort-M

#### Phase 3 — Routines

- [ ] #ROUT-MA-001 [P1] Mode `routine` agent 53 — quand l'agent crée une routine, propose Managed Agents si l'agent cible est dans `framework/managed-agents/` ; sinon fallback Claude Code routine #managed-agents #routines #agent-53 #effort-M
- [ ] #ROUT-MA-002 [P1] Trigger handlers — Lambda/Vercel function templates : `cron-daily.ts` (appelle `sessions.create`), `webhook-github.ts` (parse event, route vers agent) ; doc dans `framework/agents/_shared/routines-protocol.md` #managed-agents #routines #infra #effort-M
- [ ] #ROUT-MA-003 [P2] Migration routines existantes — pour chaque agent porté Phase 2 qui a une routine (sargeras weekly, ed209 monthly, lovecraft daily, 2b3 daily) : remplacer la routine cron locale par un trigger Managed Agents ; rétrocompat via flag `routines.local: true` #managed-agents #routines #migration #effort-L
- [ ] #ROUT-MA-004 [P3] Bascule vers cloud routines Anthropic natives — si/quand Anthropic propose des routines first-class, déprécier les triggers GitHub Actions ; tracker l'évolution #managed-agents #routines #observe #effort-S

#### Phase 4 — Memory bridge (lovecraft ↔ memory_store)

- [ ] #MEM-MA-001 [P1] `lovecraft memory sync` — nouvelle commande qui pousse `docs/_memory/<category>/` vers le memory_store du workspace ; gère conflits via `precondition: content_sha256` ; logs dans `.ulk-reports/memory-sync-<ts>.json` #managed-agents #memory #lovecraft #effort-M
- [ ] #MEM-MA-002 [P1] `lovecraft memory pull` — symétrique : tire le contenu du memory_store vers `docs/_memory/` ; détecte conflits ; PR auto si écart > N fichiers #managed-agents #memory #effort-M
- [ ] #MEM-MA-003 [P2] Audit + redact UI — `lovecraft memory audit` liste les memory_versions récentes ; `lovecraft memory redact <version_id>` pour purger contenu d'une version (PII, secret leak) #managed-agents #memory #audit #effort-M
- [ ] #MEM-MA-004 [P2] Description memory_store écrite pour le modèle — protocole `_shared/memory-protocol.md` Phase 6 : règles de rédaction (description = prompt destiné à Claude, pas à l'humain) #managed-agents #memory #docs #effort-S

#### Phase 5 — Skills upload

- [ ] #SKILL-MA-001 [P2] Pipeline upload skills locales → `/v1/skills` — script `framework/tools/upload-skills.sh` ; POST vers Skills API (beta `skills-2025-10-02`) ; capture `skill_id` + `version` dans `.ulk/managed-agents/skills.json` #managed-agents #skills #effort-M
- [ ] #SKILL-MA-002 [P2] Auto-attach skills aux agents portés — générateur (TOOL-MA-002) ajoute les skills figma/hue/swift correspondantes dans `agent.yaml` `skills:` quand l'agent ulk les invoque #managed-agents #skills #generator #effort-M
- [ ] #SKILL-MA-003 [P3] Skills officielles Anthropic — proposer `xlsx`, `docx`, `pptx`, `pdf` aux agents doc (shuri 01, agathe 60, mdr 61) si portés #managed-agents #skills #observe #effort-S

#### Phase 6 — Distribution & docs

- [ ] #DOC-MA-001 [P1] Guide utilisateur `docs/guides/managed-agents.md` — getting started (install + premier agent), liste des agents disponibles en MA, modèle de coût, FAQ #managed-agents #docs #effort-M
- [ ] #DOC-MA-002 [P1] Section dans `docs/spec.md` § 4.x — référence vers `spec-managed-agents.md`, statut d'avancement, agents portés #managed-agents #docs #effort-S
- [ ] #DOC-MA-003 [P2] Diagramme architecture — `framework/managed-agents/_shared/architecture.svg` (via `/architecture-diagram` skill) : Setup (control plane CLI/YAML) vs Runtime (data plane SDK/SSE) #managed-agents #docs #diagram #effort-S
- [ ] #DOC-MA-004 [P2] Update `CLAUDE.md` (root) — bloc "Managed Agents" listant les agents disponibles + invocation `ulk ma <agent>` + lien vers guide #managed-agents #docs #effort-XS
- [ ] #DOC-MA-005 [P2] Update `framework/tools/cli-registry.json` — ajouter `ant` dans la liste des CLIs ulk-aware ; protocole CLI-first applicable #managed-agents #docs #cli #effort-XS
- [ ] #DOC-MA-006 [P3] Onboarding interactif via Tony (50) — Tony détecte si projet candidat à Managed Agents (CI lourde, audits réguliers) et propose `--with-managed-agents` dans le brief stack #managed-agents #docs #onboarding #effort-M

### Epic : Token Optimizers (analyse 2026-04-26)

> Spec : `docs/spec-token-optimizers.md` · Objectif : réduire la consommation de tokens Claude sans dégrader la qualité des agents.
> Décisions ouvertes à trancher avant Phase 1 (TOK-001..003 + TOK-005).

#### Décisions ouvertes (à trancher avant Phase 1)

- [ ] #TOK-001 [P0] Décision Token Savior vs Code Review Graph — voir `## Blocked`
- [ ] #TOK-002 [P0] Décision TTL par défaut cache MCP — voir `## Blocked`
- [ ] #TOK-003 [P1] Décision : Caveman mode — invocation par flag frontmatter, skill globale, ou les deux ? #tokens #decision #effort-XS
- [ ] #TOK-005 [P2] Décision : politique licences — exclure AGPL ; documenter dans `framework/agents/_shared/token-optimizers-protocol.md` #tokens #decision #effort-XS

#### Phase 1 — Spikes (validation des gains annoncés)

- [x] #SPIKE-002 [P0] Spike Token Optimizer MCP — voir `## Done` <!--done:2026-04-29-->
- [x] #SPIKE-003 [P1] Spike Token Savior (2.10) — voir `## Done` <!--done:2026-04-29-->
- [ ] #SPIKE-004 [P1] Spike Caveman Claude (2.1) — appliquer le system prompt à 2b3 (08) en mode checkpoint ; mesurer output tokens sur 5 checkpoints ; vérifier lisibilité PR comments générées #tokens #spike #effort-S
- [ ] #SPIKE-005 [P2] Spike Code Review Graph (2.3) — indexer monorepo ulk avec Tree-sitter ; mesurer tokens sargeras avant/après ; comparer avec Token Savior #tokens #spike #effort-L
- [ ] #SPIKE-007 [P3] Bench Claude Token Optimizer (2.5) vs claude-md-improver — appliquer aux mêmes 3 CLAUDE.md ; valider décision reject ou réviser #tokens #spike #effort-S

#### Phase 2 — Intégration P0

- [x] #INTG-002 [P0] Skill `/context-mode` — voir `## Done` <!--done:2026-04-29-->
- [x] #INTG-004 [P0] Doc protocole token-optimizers — voir `## Done` <!--done:2026-04-29-->
- [x] #INTG-005 [P0] Gandalf Phase 6 — voir `## Done` <!--done:2026-04-29-->

#### Phase 3 — Intégration P1

- [ ] #INTG-011 [P1] Hint d'invocation `/symbols` dans agents code-heavy — vision (05), sargeras (45), robocop (11), simplify ; encourager navigation symbolique avant lecture fichier #tokens #agents #effort-S

#### Phase 4 — Intégration P2

- [ ] #INTG-012 [P2] MCP Code Review Graph (optionnel) — flag `--with-code-graph` ; doc d'install Tree-sitter + indexation initiale ; benchmark inclus dans la doc #tokens #mcp #effort-L
- [ ] #INTG-013 [P2] Agent `code-graph` (numéro 63) — `framework/agents/audit/code-graph.md` ; navigateur AST monorepo ; invocable par sargeras et ed209 pour audits ciblés #tokens #agent #effort-L
- [ ] #INTG-019 [P2] Section spec principale — ajouter référence à `spec-token-optimizers.md` dans `docs/spec.md` § Phase 4 (Maturité & Stabilité) #tokens #docs #effort-XS

### Recherche Apple

- [ ] #APPLE-001 [P2] Intégrer Apple Vision framework — wrapper Swift pour Wails (ULK-178+) : OCR screenshots Figma, analyse a11y dashboard → voir `docs/09-research/apple-frameworks-spike.md` #apple #macos #effort-M
- [ ] #APPLE-002 [P2] Intégrer Apple FoundationModels dans l'app Wails — appel Swift natif (sans subprocess apfel) pour micro-tâches in-app → voir `docs/09-research/apple-frameworks-spike.md` #apple #macos #effort-S

### Epic : Refonte CLI Go (v5.x) — Phase 5 App macOS (Wails)

- [ ] #ULK-178 [P3] App macOS — vues Dashboard + Modules (lit `~/.ulk/state.json` via `fsnotify`) #cli-go #macos #effort-L
- [ ] #ULK-179 [P3] App macOS — actions Install/Update/Uninstall (appelle `internal/*` Go, pas le CLI) #cli-go #macos #effort-L
- [ ] #ULK-180 [P3] Homebrew Cask `izo/tap/ulk-app` — formule Cask ; `brew install --cask izo/tap/ulk-app` ; signing Developer ID + notarisation #cli-go #macos #infra #effort-M

## Todo

## In Progress

## Blocked

- [?] #SPIKE-MA-001 [P0] POC `ed209` en Managed Agents <!--blocked:TOOL-MA-001 (ant CLI absente)--> <!--blocked-since:2026-04-29-->
- [?] #SPIKE-MA-002 [P0] POC `lovecraft memory capture` en Managed Agents <!--blocked:TOOL-MA-001 (ant CLI absente)--> <!--blocked-since:2026-04-29-->
- [?] #TOK-001 [P0] Décision Token Savior vs Code Review Graph <!--blocked:SPIKE-005 non fait (SPIKE-003 ✅ ADOPT-CONDITIONAL)--> <!--blocked-since:2026-04-29-->
- [?] #INTG-003 [P0] Wrapper MCP cache `framework/tools/mcp-cache/` — proxy MCP léger (TS) avec TTL configurable <!--blocked:SPIKE-002 verdict DEFER — réactiver si audit CLI-first révèle >10% appels MCP résiduels--> <!--blocked-since:2026-04-29-->

## Done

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
