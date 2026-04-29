---
kanban-plugin: board
project: ulk — AI Development Toolkit
version: "4.2.0"
updated: 2026-04-27
enriched: 2026-04-27
enriched: 2026-04-25
enriched: 2026-04-27 # ULK-213→222 architecture agentique + dette CI post-PR #104
enriched: 2026-04-29 # ULK-223→240 audit MCP→CLI (drifts + Tier 1 + bundles)
generated-by: shuri (mode=todo)
spec: docs/spec.md
---

## Backlog

### Audit MCP→CLI (analyse 2026-04-29)

> Analyse exhaustive des remplacements MCP → CLI dans Ulk (cf. `docs/spec.md` § 5.5). Source : awesome-cli-apps + awesome-shell + audit codebase. Ordre proposé : `drifts (P1) → Tier 1 essential/required (P1) → bundles thématiques (P2) → wrapper Linear + doc (P2)`.

#### Drifts à corriger en priorité

- [ ] #ULK-223 [P1] Compléter `replaces_mcp` pour `wrangler` (Cloudflare) — `framework/tools/cli-registry.json` : passer `replaces_mcp: null` → `replaces_mcp: cloudflare-mcp` ; ajouter exemples `wrangler kv:key list`, `wrangler d1 execute`, `wrangler r2 object` ; preuve : MCP Cloudflare encore chargé en session (~10-12K tokens) alors que `wrangler` couvre 90% #cli-first #registry #effort-XS
- [ ] #ULK-224 [P1] Promouvoir `gws` `optional` → `recommended` — `framework/tools/cli-registry.json` (entrée `gws`) ; remplace 3 MCPs Google (Calendar + Gmail + Drive, ~10-12K tokens cumulés) ; mettre à jour `_shared/cli-tools-protocol.md` pour mentionner explicitement la bascule #cli-first #registry #effort-XS
- [ ] #ULK-225 [P1] Dédoublonner Figma MCP dans agamotto — `framework/agents/docs/17-agamotto.md:5` charge `mcp__claude_ai_Figma__*` ET `mcp__plugin_figma_figma__*` ; garder seulement le canonique référencé par `_shared/figma-protocol.md` ; tester que les opérations Figma de l'agent restent fonctionnelles #agents #cleanup #effort-XS
- [ ] #ULK-226 [P2] Wrapper `framework/tools/linear.sh` — script bash + jq + curl qui factorise les 5-6 ops Linear courantes (list issues, create issue, add comment, list projects, list cycles) via GraphQL ; permet de réduire l'usage du MCP Linear sans le supprimer (fallback) ; doc : nouveau `_shared/linear-protocol.md` calqué sur `notion-protocol.md` #cli-first #tooling #effort-M

#### Tier 1 — CLIs `essential`/`required` à ajouter au registry

- [ ] #ULK-227 [P1] Ajouter `ripgrep` (`rg`) + `fd` au registry — priority `essential` ; remplace `grep`/`find` partout dans les agents (Strange, Sargeras, Gandalf, etc.) — 10× plus rapide ; install : `brew install ripgrep fd` ; mettre à jour `cli-tools-protocol.md` pour recommander `rg` par défaut #cli-first #registry #effort-S
- [ ] #ULK-228 [P1] Ajouter `mise` au registry — priority `required` ; remplace asdf/nvm/rbenv/pyenv (un seul outil pour Node/Python/Ruby/Go/Java/Rust) ; install : `brew install mise` ; consommateur : Tony (50) provisionne `.tool-versions` lors du brief ; tous les agents honorent l'env automatiquement #cli-first #registry #effort-S
- [ ] #ULK-229 [P1] Ajouter `jc` + `yq` au registry — priority `required` ; `jc` convertit la sortie de 80+ commandes Unix en JSON (`dig | jc --dig | jq`, `df | jc --df`) ; `yq` parse YAML (CI configs, k8s, Astro frontmatter) ; install : `brew install jc yq` ; consommateurs : tous les agents qui parsent des sorties shell #cli-first #registry #effort-S
- [ ] #ULK-230 [P1] Ajouter `sentry-cli` au registry — priority `required`, `replaces_mcp: sentry-mcp` ; install : `brew install getsentry/tools/sentry-cli` ; consommateurs : Killbill (56) corrèle erreurs/coûts, CI Guard (54) upload sourcemaps, Robocop (11) fetch dernière issue avant fix #cli-first #registry #monitoring #effort-S
- [ ] #ULK-231 [P1] Ajouter `playwright` au registry — priority `required`, `replaces_mcp: browser-mcp / puppeteer-mcp` ; install : `npm i -g playwright && playwright install` ; consommateurs : Frodo (62) audit générationnel multi-device, mdr (61) UX testing, complément `defuddle` pour pages JS-heavy #cli-first #registry #browser #effort-S
- [ ] #ULK-232 [P1] Ajouter `gitleaks` + `trivy` au registry — priority `required` ; `gitleaks` scanne secrets dans git (pre-commit), `trivy` scanne vulns Docker/IaC/dépendances ; install : `brew install gitleaks trivy` ; consommateur principal : ED-209 (52) audit sécurité ; integration possible dans `.hooks/pre-commit` #cli-first #registry #security #effort-S
- [ ] #ULK-233 [P1] Ajouter `fastlane` + `xcbeautify` + `swiftformat` + `swiftlint` au registry — priority `required` (mobile) / `recommended` ; install : `brew install fastlane xcbeautify swiftformat swiftlint` ; consommateurs : Steve (27), Bill, agents `mobile/` ; supporte le pipeline TestFlight/App Store et le format/lint Swift agentique #cli-first #registry #apple #effort-S
- [ ] #ULK-234 [P1] Ajouter `imagemagick` (`magick`) au registry — priority `required` ; install : `brew install imagemagick` ; consommateurs : Stark (58), Hue (skill), `logo-generator` (skill), `cwb-app-icon` (skill) ; conversion/resize/format des assets #cli-first #registry #design #effort-XS

#### Tier 2 — Bundles thématiques `install.sh` opt-in

- [ ] #ULK-235 [P2] Bundle `--with-cloud-clis` — ajouter `aws`, `gcloud`, `doctl`, `render`, `railway`, `netlify`, `s5cmd`, `rclone` au registry (priority `recommended`) ; flag opt-in `install.sh --with-cloud-clis` ; bundle pensé pour Routine (53) cloud, Killbill (56) audit coûts multi-cloud, deploy/* agents #cli-first #registry #install #effort-M
- [ ] #ULK-236 [P2] Bundle `--with-database-clis` — ajouter `mycli`, `litecli`, `iredis`, `usql`, `mongosh`, `prisma`, `redis-cli` au registry (priority `recommended`) ; flag opt-in ; consommateurs : Tony, Bruce, agents `analyze/`, Robocop debug DB #cli-first #registry #install #effort-M
- [ ] #ULK-237 [P2] Bundle `--with-security-clis` — ajouter `sops`, `age`, `bw` (Bitwarden), `doppler`, `trufflehog` au registry (priority `recommended`) ; flag opt-in ; consommateur principal : ED-209 (52), agents deploy gérant secrets #cli-first #registry #install #security #effort-M
- [ ] #ULK-238 [P2] Bundle `--with-notif-clis` — ajouter `himalaya` (mail), `gcalcli` (calendar), `twilio-cli` (SMS), `ntfy`, `pingme` (multi-canal), `slack-cli`, `terminal-notifier` au registry (priority `recommended`) ; flag opt-in ; consommateurs : Brigitte, CI Guard, Routine (notif fin de cron), 2b3 (push checkpoint) #cli-first #registry #install #effort-M
- [ ] #ULK-239 [P2] Bundles `--with-{container,monitoring,ai,doc,data,design,devops,mobile}-clis` — déclinaisons restantes selon `spec.md` § 5.5.4 ; au total ~40-50 CLIs supplémentaires `recommended` ; chaque bundle doit avoir un agent consommateur identifié dans le `required_by` du registry ; mettre à jour `.claude/rules/install-reference.md` #cli-first #registry #install #effort-L

#### Documentation et protocoles

- [ ] #ULK-240 [P2] Mettre à jour `_shared/cli-tools-protocol.md` — section nouvelle "MCPs incompressibles" listant les 5 confirmés (Figma, Linear, Pencil/Penpot, Chrome DevTools, shadcn registry) avec justification ; section "Drifts à surveiller" (renvoi vers `gandalf` pour audit régulier) ; ajouter règle d'or "avant de créer un MCP wrapper, vérifier qu'aucune CLI ne couvre 80% du besoin" ; cross-link `cli-registry.json` → `cli-tools-protocol.md` #docs #cli-first #effort-S

### Architecture agentique — gaps post-PR #104 (analyse 2026-04-27)

> Suite directe à PR #104 (accountability layer = gap #3 livré). Reste 5 gaps stratégiques + 4 dettes CI/suites. Ordre proposé : `audit trail (✅) → refusal scope → permissions → Sentinel → vault curation → feedback loop`.

- [ ] #ULK-213 [P1] Refusal scope explicite par agent — frontmatter `refuses:` (ou `out_of_scope:`) sur les 83 agents ; enforcer via PreToolUse hook qui bloque si l'agent tente une action déclarée out-of-scope (ex : Stark écrit du business logic, ED-209 désactive une protection sans approbation) ; cible la promesse "brutally clear on the role the agent absolutely does not [play]" #governance #agents #effort-L
- [ ] #ULK-214 [P1] Permissions par agent (read-only / scoped-write / full) — frontmatter `permissions:` + glob de scope ; PreToolUse hook valide qu'un agent `read-only` ne peut pas Edit/Write, qu'un `scoped-write:framework/agents/**` ne peut pas toucher `.env`, etc. ; complète #ULK-213 ; rend la barrière bidirectionnelle "protect the world from your agents" tangible #governance #security #effort-L
- [ ] #ULK-215 [P1] Sentinel — orchestrateur de la triade de protection — agent ou protocole `framework/agents/_shared/sentinel-protocol.md` qui déclenche en cascade Xavier+ED-209 avant push, Killbill+ED-209 avant deploy, Gandalf auto à 50% contexte ; aujourd'hui les 4 vivent en silos et l'utilisateur doit s'en souvenir ; gap #6 mis en évidence par les CI failures de PR #104 (drift caché par path filters) #agents #governance #effort-M
- [ ] #ULK-216 [P2] Vault curation — Lovecraft (47) gagne `memory curate` — scoring de pertinence + dédup + aging (>N jours sans usage = archive) ; sans ça la promesse "curating the datasets your agents reason on" reste wishful thinking ; prolonge `lovecraft memory capture/distribute/surface` existants #agents #memory #effort-M
- [ ] #ULK-217 [P3] Feedback loop — agent meta-analyse — détecte les patterns d'échec récurrents (commits revertés, robocop appelé après tel agent, accountability journal montre Edit→Edit sur même fichier en boucle) et propose des PR de patch sur les prompts agents concernés ; consomme `accountability.jsonl` (livré PR #104) ; c'est le différenciant qui matche le claim "shaped by our data" #agents #ai #effort-XL
- [x] #ULK-218 [P1] Wiring accountability dans Killbill (56) — premier consommateur réel : Killbill lit `accountability.jsonl`, corrèle les commandes Bash coûteuses (vercel/neonctl) avec leur fenêtre temporelle pour estimer le coût d'une session ; preuve de valeur du journal ; spec : `framework/accountability/protocol.md` § Consommateurs #agents #cost #effort-M <!--done:2026-04-27-->
- [x] #ULK-219 [P2] Wiring accountability dans Gandalf (34) — détection drift contexte : trop de Edit sur le même fichier = signal de boucle, déclenche `/rewind` ou `/compact` proactif ; deuxième preuve de valeur après #ULK-218 #agents #context #effort-M <!--done:2026-04-27-->
- [x] #ULK-220 [P2] Fix cli-telemetry hook silencieusement cassé — bug pattern `python3 - <<'PY'` consume le heredoc comme stdin, donc `sys.stdin.read()` retourne vide et aucun log n'est jamais écrit (découvert en écrivant `log-accountability.sh` PR #104) ; appliquer le même pattern `HOOK_INPUT="$(cat)"` env var ; vérifier `~/.claude/cli-usage.jsonl` après fix #install #hooks #effort-XS <!--done:2026-04-27-->
- [ ] #ULK-221 [P3] Roadmap accountability v1.1 — protocole d'attribution agent : chaque orchestrateur logge `{"type":"agent_invoke","agent":"<nom>"}` avant délégation ; permet de répondre "qui a fait quoi" et pas seulement "quoi a été fait" ; spec : `framework/accountability/protocol.md` § Limites connues v1 #accountability #agents #effort-M
- [ ] #ULK-222 [P3] CI Guard — forcer test.yml hors path filters — workflow distinct ou cron weekly qui exécute `test`/`test-shell`/`test-go` même sans changement de fichier qualifiant ; sinon le drift type "PR #104 surface 9/11 bats rouges" se reproduira ; complémentaire au Sentinel (#ULK-215) #ci #quality #effort-S

### Compatibilité Claude Code 2.1 (analyse changelog, 2026-04-27)

- [x] #ULK-206 [P2] Évaluer distribution ulk comme plugin Claude Code — packager `framework/agents/` + `framework/commands/` dans un manifest plugin (CC 2.0.12+) ; permettrait `claude plugin install izo/ulk` au lieu de `install.sh` ; étudier compat marketplace officiel + co-existence avec install.sh actuel #plugins #distribution #effort-L <!--no-go:2026-04-28-->
- [x] #ULK-207 [P2] Migrer agents d'audit vers `isolation: "worktree"` — Sargeras (45), ED-209 (52), Vision (05), Robocop (11) déclarent worktree-isolated dans frontmatter (CC 2.1.49) ; contexte propre, pas de pollution main thread ; tester que rapports sont écrits au bon endroit (main repo, pas worktree temporaire) #agents #cleanup #effort-M
- [x] #ULK-208 [P3] Évaluer remplacement Routine (53) par `/loop` natif — Claude Code 2.1.71 introduit `/loop` pour prompts récurrents ; comparer avec routines cloud actuelles (cron-based) ; documenter migration dans `_shared/routines-protocol.md` ou déprécier Routine si redondant #agents #routines #effort-M <!--done:2026-04-28 verdict: complémentaires, Routine (53) non redondant, table décision ajoutée dans routines-protocol.md-->
- [x] #ULK-209 [P3] Status line custom ulk — fournir un script `framework/tools/statusline.sh` qui affiche état Kanban (P0 restantes / total, dernier agent invoqué, dernier commit) ; opt-in via `--with-statusline` dans install.sh ; doc dans CLAUDE.md #tooling #ux #effort-M <!--done:2026-04-28-->
- [x] #ULK-210 [P3] Skills `context: fork` pour audits ulk — adopter le frontmatter `context: fork` (CC 2.1.0) pour les skills d'audit (context-audit, etc.) afin qu'elles s'exécutent dans un fork isolé ; documenter dans `_shared/discovery-protocol.md` #skills #cleanup #effort-S <!--done:2026-04-28-->
- [x] #ULK-211 [P3] Migration TodoWrite → TaskCreate — Claude Code 2.1.16 introduit système de tâches natif avec dépendances ; évaluer migration de TodoWrite (utilisé par task-runner 04) vers TaskCreate ; impacterait shuri/task-runner/2b3 #agents #tasks #effort-M <!--done:2026-04-28 verdict: pas de migration — docs/todo.md reste source de vérité, TaskCreate opt-in pour tracking intra-session, décision documentée dans update-protocol.md-->
- [x] #ULK-212 [P3] Audit mentions `/fork` dans la doc — Claude Code 2.1.71 a renommé `/fork` en `/branch` (alias conservé) ; grep dans `framework/agents/`, `docs/`, `site/` et remplacer par `/branch` (avec note "ex `/fork`" si pédagogique) #docs #cleanup #effort-XS <!--done:2026-04-28 rien à changer, codebase déjà propre-->

### Site — Chantiers DA (audit Agathe, 2026-04-27)


### Recherche Apple

- [ ] #APPLE-001 [P2] Intégrer Apple Vision framework — wrapper Swift pour Wails (ULK-178+) : OCR screenshots Figma, analyse a11y dashboard → voir `docs/research/apple-frameworks-spike.md` #apple #macos #effort-M
- [ ] #APPLE-002 [P2] Intégrer Apple FoundationModels dans l'app Wails — appel Swift natif (sans subprocess apfel) pour micro-tâches in-app → voir `docs/research/apple-frameworks-spike.md` #apple #macos #effort-S

### Epic : Managed Agents Anthropic (intégration cloud)

> Spec : `docs/spec-managed-agents.md` · Backlog détaillé : `docs/todo-managed-agents.md`
> Beta header `managed-agents-2026-04-01` · 5 agents prioritaires : ed209, sargeras, lovecraft, ci-guard, 2b3

- [ ] #ULK-213 [P2] Spike POC ed209 en Managed Agents — voir `#SPIKE-MA-001` dans todo-managed-agents.md ; valider faisabilité avant industrialisation #managed-agents #spike #effort-L
- [ ] #ULK-214 [P2] Générateur YAML + flag `--with-managed-agents` — voir Phase 1 dans todo-managed-agents.md (TOOL-MA-001 à 005) #managed-agents #tooling #effort-XL

### Epic : Refonte CLI Go (v5.x)

> Spec : `docs/spec-cli-go.md` · Audit : `docs/engineering-audit.md`
> Stack : Go + cobra + bubbletea · Distribution : Homebrew (`brew install izo/tap/ulk`)

#### Phase 0 — Spike & Setup

#### Phase 1 — Core (feature parity)

- [x] #ULK-205 [P1] Définir condition de freeze `install.sh` — lister les commandes Go devant exister avant de rétrograder le Bash en wrapper de compatibilité uniquement ; écrire la condition dans `docs/spec-cli-go.md` § Sortie Bash #cli-go #quality #effort-XS

#### Phase 2 — Commandes CLI

#### Phase 3 — TUI bubbletea

#### Phase 4 — Distribution & Migration

#### Phase 5 — App macOS (Wails, v5.x+)
- [ ] #ULK-178 [P3] App macOS — vues Dashboard + Modules (lit `~/.ulk/state.json` via `fsnotify`) #cli-go #macos #effort-L
- [ ] #ULK-179 [P3] App macOS — actions Install/Update/Uninstall (appelle `internal/*` Go, pas le CLI) #cli-go #macos #effort-L
- [ ] #ULK-180 [P3] Homebrew Cask `izo/tap/ulk-app` — formule Cask ; `brew install --cask izo/tap/ulk-app` ; signing Developer ID + notarisation #cli-go #macos #infra #effort-M

### Epic : Maturité & Stabilité (v4.2)

> Réponse aux 10 inconvénients structurels (analyse 2026-04-25). Spec : `docs/spec.md` § Phase 4.

#### Phase A — Tests de régression de prompts

#### Phase B — Budget tokens API Claude


#### Phase C — UX Starter Pack



### Skills Community (Phase G)

- [ ] #ULK-241 [P2] Intégrer kami (tw93) — skill design system pour documents professionnels générés par IA (One-Pager, Long Doc, Letter, Portfolio, Resume, Slides) ; esthétique parcheminée + accents bleu encre, SVG inline (12 types), multilingue EN/ZH/JA, profil marque via `~/.config/kami/brand.md` ; install opt-in `--with-kami-skill` (`npx skills add tw93/kami -a claude-code -g -y`) ; hooks : Shuri (01) docs pipeline, mdr (61) livrables produit, Tony (50) specs/briefs ; OWNERSHIP.md + CLAUDE.md mis à jour #skills #community #docs #effort-S
- [ ] #ULK-242 [P2] Intégrer pomodoro (jakedahn) — skill référence du System Skill Pattern : timer Pomodoro + mémoire persistante SQLite (sessions, analytics, patterns) ; insights productivité cumulatifs (meilleurs créneaux, taux de complétion) ; install via marketplace Claude Code (`/plugin marketplace add jakedahn/pomodoro`) ; démo du pattern CLI + SKILL.md + DB pour toute skill stateful dans ulk ; hooks : 2b3 (08) checkpoint fin de session, Gandalf (34) audit durée/contexte ; OWNERSHIP.md + CLAUDE.md mis à jour #skills #community #productivity #effort-S

## Todo

### Qualité processus (audit Alex, 2026-04-27)


### Site — Quick wins DA (audit Agathe, 2026-04-27)


## In Progress

## Done (ajouts récents)
- [x] #ULK-177 [P3] Spike Wails v2 — scaffold `.app` macOS en Go ; valider build + signature + DMG ; 2 jours max #cli-go #macos #effort-S <!--done:2026-04-28-->

## Blocked


## Done- [x] #ULK-200 [P2] Nettoyage aliases `--nd-*` dans global.css + pages .astro — auditer toutes les occurrences `--nd-` hors `tokens.css` et remplacer par leurs équivalents `--uz-*` ; supprimer le bloc backward-compat de `tokens.css` une fois migration complète #site #design-system #effort-M <!--done:2026-04-27-->
- [x] #ULK-201 [P2] Introduire `.u-h3` intermédiaire — Geist Mono 16px, weight 500, sans uppercase, sans tracking caps ; destiné aux sous-sections dans les pages docs longues ; documenter dans `tokens.css` #site #typographie #effort-S <!--done:2026-04-27-->
- [x] #ULK-184 [P1] Hook PreToolUse token estimator — `.claude/hooks-examples/estimate-tokens.sh` + `token-estimator.json` ; PreToolUse matcher=Task ; log JSONL (agent, tokens_est, tokens_input_est, tokens_output_est, timestamp) <!--done:2026-04-26-->
- [x] #ULK-185 [P1] Mode `api-budget` killbill (56) — section + script Python inline ; top 5 agents, historique mensuel, coût $USD (Sonnet $3/$15 per 1M) ; invocation `killbill api-budget` ou `budget` <!--done:2026-04-26-->
- [x] #ULK-186 [P2] Alerte coût pré-audit Bruce — Phase 5.1 : bash + python3 one-liner lit api-usage.jsonl, affiche "≈ Xk tokens (~$Y)" avant la liste des audits ; skip si fichier absent <!--done:2026-04-26-->
- [x] #ULK-187 [P1] Mode First Run Bruce — Phase -1 : détection MEMORY.md absent → mode restreint 5 agents (godspeed/shuri/task-runner/2b3/robocop) + message accueil ; `bruce unlock` → mode normal ; `first_run: false` persisté après checkpoint 2b3 <!--done:2026-04-26-->
- [x] #ULK-188 [P1] Commandes verbes métier Bruce — table d'intentions : `budget`→killbill api-budget, `audit code`→vision (05), `audit security`→ed209 (52), `doc`→shuri mode=sync ; Commandes Rapides : 4 nouvelles entrées <!--done:2026-04-26-->
- [x] #ULK-202 [P1] Règle golden test obligatoire dans `agents-authoring.md` — ajouter une ligne explicite : créer `framework/tests/agents/<name>.golden.md` au moment de la création de tout nouvel agent ; gap de processus confirmé (stark/agathe/mdr/alex absents) #quality #process #effort-XS <!--done:2026-04-27-->
- [x] #ULK-203 [P1] Golden tests stark, agathe, mdr, alex — 4 fichiers `.golden.md` manquants pour les agents créés en avril 2026 ; couvrir assertions frontmatter + invocation + outputs attendus #quality #tests #effort-S <!--done:2026-04-27-->
- [x] #ULK-204 [P2] Coverage TS vitest — ajouter `@vitest/coverage-v8` + flag `--coverage` dans `vitest run` ; intégrer le rapport dans le CI (`test.yml`) ; baseline actuelle inconnue #quality #tests #effort-XS <!--done:2026-04-27-->
- [x] #ULK-196 [P2] Migration prose tokens — remplacer les 8 occurrences `--nd-*` dans la section `.prose` de `global.css` par leurs équivalents `--uz-*` (blockquote, hr, table, th, td) ; zéro risque visuel, les aliases pointent déjà vers --uz #site #design-system #effort-XS <!--done:2026-04-27-->
- [x] #ULK-197 [P2] h1 mobile trop petit — `.u-h1` mobile passe de `var(--text-subheading)` (16px) à `var(--uz-heading)` (20px) dans le media query ≤640px de `global.css` ; le titre doit tenir son rôle d'ancrage #site #typographie #effort-XS <!--done:2026-04-27-->
- [x] #ULK-198 [P3] Typo "sargeas" → "sargeras" dans `site/src/pages/index.astro` — Quick Start ligne `/ulk:sargeas audit` #site #contenu #effort-XS <!--done:2026-04-27-->
- [x] #ULK-199 [P2] Contraste text-4 dark — vérifier tous les usages de `--uz-text-4` (#525252) sur fond `--uz-bg` dark (#0A0A0A) pour les éléments < 14px ; passer à `--uz-text-3` sur les cas < AA (ratio cible ≥ 4.5:1) #site #accessibilite #effort-XS <!--done:2026-04-27-->


### Recherche Apple

### Epic : Refonte CLI Go (v5.x) — Phase D/E
- [x] #ULK-189 [P2] Guide portabilité Cursor/Aider/Codex — `docs/guides/portability.md` : matrice 5 agents pivots, snippets Cursor/Aider/Codex, table frontmatter #docs #oss #effort-M <!--done:2026-04-26-->
- [x] #ULK-190 [P2] Template contribution "agent en 5 min" — `CONTRIBUTING.md` reécrit + `.github/ISSUE_TEMPLATE/new-agent.md` ; checklist 8 items, frontmatter minimal, 5 étapes #oss #community #effort-S <!--done:2026-04-26-->
- [x] #ULK-191 [P2] Flag `--audit-only` dans install.sh — `cmd/install.go` : flag cobra + `runAuditReport()`, JSON vers `.ulk-reports/audit-<ts>.json` ; install.sh délègue via Go wrapper #install #ux #effort-M <!--done:2026-04-26-->
- [x] #ULK-192 [P2] CI matrix multiplateforme — `test.yml` : job `test-go` matrix `[ubuntu-latest, macos-latest]`, `-race`, build check ; paths trigger `framework/cli/**` #ci #oss #effort-S <!--done:2026-04-26-->
- [x] #ULK-193 [P2] Schémas JSON rapports structurés — `framework/schemas/report-sargeras.json` (10 axes, score/null N/A, issues P0-P3) + `report-ed209.json` (findings CRITIQUE→INFO, CVSS, CWE, OWASP, verdict) #quality #schemas #effort-M <!--done:2026-04-26-->

### Epic : Skills Community (Phase F)
- [x] #ULK-194 [P2] Intégrer logo-generator-skill (op7418) — opt-in `--with-logo-generator-skill` ; Gemini API (~$0.01-0.05/run) ; hooks remplacés : Stark (58) au lieu de brique/agamotto ; MIT ; OWNERSHIP.md + CLAUDE.md mis à jour #skills #community #effort-S <!--done:2026-04-26-->
- [x] #ULK-195 [P2] Intégrer architecture-diagram-generator (Cocoon-AI) — **bundlé par défaut** (zero-dep, $0, MIT) ; HTML+SVG self-contained ; hooks shuri (01) + strange (16) ; OWNERSHIP.md + CLAUDE.md mis à jour #skills #community #docs #effort-S <!--done:2026-04-26-->

### Epic : Refonte CLI Go (v5.x) — Phase 0
- [x] #ULK-160 [P0] Spike goreleaser — chaîne build → 4 cibles (darwin/linux × arm64/amd64) validée ; homebrew tap OSS via GitHub Action (ULK-174) #cli-go #infra #effort-S
- [x] #ULK-161 [P0] Init module Go — `framework/cli/`, `go.mod`, cobra root, Makefile (`make build`, `make test`, `make release-dry`) #cli-go #effort-XS
- [x] #ULK-162 [P1] `internal/installer/state.go` — r/w `~/.ulk/state.json`, écriture atomique via tmp+rename, 6 tests unitaires #cli-go #effort-S
- [x] #ULK-163 [P1] `internal/config/hooks.go` — MergeHooks unifié (remplace 3 heredocs Python), dédup (matcher,command), préserve champs settings.json, 8 tests avec fixtures réelles #cli-go #effort-M
- [x] #ULK-164 [P1] `internal/installer/modules.go` — 14 modules (slice ordonnée), ByKey/ByFlag/DefaultModules, state.go refactorisé pour utiliser DefaultModules(), 5 tests #cli-go #effort-S
- [x] #ULK-165 [P1] `internal/installer/installer.go` — Options/Installer/Result, copie commands+subagents+skills+community, mergeHooks, dry-run, progress callback, 9 tests #cli-go #effort-L
- [x] #ULK-166 [P1] `internal/installer/rollback.go` — Backup/Restore/Cleanup, snapshot ulk-owned paths uniquement, préserve configs user tierces, 7 tests #cli-go #effort-M
- [x] #ULK-167 [P1] `cmd/install.go` — cobra install, tous --with-* flags, --profile, --dry-run, backup→install→state (ordre garanti), auto-restore sur échec, 8 tests #cli-go #effort-L
- [x] #ULK-168 [P1] `internal/registry/diff.go` + `cmd/update.go` — checksums SHA256 par bucket, Diff, --check/--force, rollback auto, 7 tests diff #cli-go #effort-M
- [x] #ULK-169 [P1] `cmd/uninstall.go` — --module (RemoveGlobs par module) + --all, idempotent, state.json mis à jour, 4 tests #cli-go #effort-S
- [x] #ULK-173 [P1] Pipeline goreleaser + GitHub Actions — `.github/workflows/release.yml` ; 4 cibles (darwin/linux × arm64/amd64) ; `go test` pré-release ; snapshot validé localement <!--done:2026-04-26-->
- [x] #ULK-174 [P1] Homebrew tap — job `homebrew` dans `release.yml` (goreleaser-homebrew-action) ; template `framework/cli/homebrew/ulk.rb.template` ; secret `HOMEBREW_TAP_TOKEN` documenté <!--done:2026-04-26-->
- [x] #ULK-171 [P2] Wizard sélecteur modules — `tui/wizard.go` ; bubbletea (Elm Architecture) ; ↑/↓ navigation, space toggle, 'a' toggle-all, enter confirm, q cancel ; 10 tests unitaires sur le modèle <!--done:2026-04-26-->
- [x] #ULK-172 [P2] Barre de progression + dashboard — `tui/progress.go` (progressModel + ProgressPrinter fallback non-interactif) + `tui/status.go` (RenderModuleTable lipgloss) ; intégration wizard→install + RenderModuleTable→status ; 13 tests <!--done:2026-04-26-->
- [x] #ULK-176 [P2] `install.sh` → wrapper mince — `exec ulk install "$@"` si binaire disponible ; fallback bash conservé ; syntaxe validée ; à supprimer en v5.1 <!--done:2026-04-26-->
- [x] #ULK-175 [P2] Tests unitaires Go — `config/hooks` 95% (≥90% ✓) ; `installer/state` Load 90%/Save 75% (≥80% ✓) ; `registry/diff` 85% (≥80% ✓) ; `installer/rollback` 85%/80% (≥80% ✓) ; 75 tests au total <!--done:2026-04-26-->
- [x] #ULK-170 [P1] `cmd/status.go` — `ulk status` (modules ✓/○ + version), `ulk verify` (chemins + prérequis + LLM locaux), `ulk check` (CLIs + skills installés) ; `UlkSkillPrefixes()` dérivé dynamiquement des RemoveGlobs ; 21 tests <!--done:2026-04-26-->

### Epic : Maturité & Stabilité (v4.2) — Phase A

- [x] #ULK-181 [P1] Framework golden files — `framework/tests/agents/` : 10 fichiers `<agent>.golden.md` pour agents pivots (bruce, shuri, godspeed, 2b3, task-runner + vision, sargeras, robocop, ed209, killbill) ; runner node:test ; valide structure (sections H2, patterns requis/interdits, volume tableaux) ; 71/71 tests vert en ~83ms #quality #testing #effort-M <!--done:2026-04-25-->
- [x] #ULK-182 [P1] CI job `test-agents` — `.github/workflows/test-agents.yml` ; déclenché sur push/PR modifiant `framework/agents/**` ; timeout 5min ; bloque merge si régression structurelle détectée #ci #quality #effort-S <!--done:2026-04-25-->

### Epic : Installateur CLI Intelligent (Astride Edition)

- [x] #ULK-091 [P1] Registry v2.3 — fix Linear/Notion `check_type: "config"`, fix Gemini CLI package `@google/gemini-cli`, ajout tier `essential` (node, python3, claude) #install #epic-cli #effort-S <!--done:2026-04-15-->
- [x] #ULK-092 [P1] Rewrite `check-tools.py` — output groupé par priorité, flag `--missing-recommended`, exit code 1 si essentiels manquants, affichage contextuel (non configuré vs non installé) #install #epic-cli #effort-M <!--done:2026-04-15-->
- [x] #ULK-093 [P1] `install.sh --install-deps` — installation automatique des CLIs essentiels/recommandés via brew/npm, détection OS, support `--dry-run`, hint post-install #install #epic-cli #effort-M <!--done:2026-04-15-->
- [x] #ULK-094 [P2] +15 CLIs au registry — rtk, wrangler, wp-cli, wp-env, composer, jq, httpie, stripe, mkcert, supabase, fly + catégories (cms, dev-tools, payments, security) #install #epic-cli #effort-S <!--done:2026-04-15-->
- [x] #ULK-095 [P2] Intégration agents — stack-detection.md (jq, supabase, stripe, fly), picsou (CLIs deploy), brigitte (jq), securite (mkcert), marketing-maestro (stripe) #install #epic-cli #effort-M <!--done:2026-04-15-->
- [x] #ULK-096 [P2] Nouvel agent `deploy/fly.md` — déploiement Fly.io, detection Dockerfile/fly.toml, secrets, postgres, scaling multi-région #install #epic-cli #effort-S <!--done:2026-04-15-->
- [x] #ULK-097 [P2] Smart detection — `--install-deps` analyse `package.json`, `Dockerfile`, `go.mod` etc. pour recommander uniquement les CLIs réellement utilisés par le projet #install #epic-cli #effort-M <!--done:2026-04-17-->
- [x] #ULK-098 [P2] Impact reporting — `check-tools.py --impact` affiche quels agents sont débloqués/dégradés par chaque CLI manquant (lecture de `tools:` frontmatter) #install #epic-cli #effort-M <!--done:2026-04-17-->
- [x] #ULK-099 [P3] Usage telemetry locale — tracker quels CLIs sont effectivement invoqués via les hooks, rapport via `rtk gain`-style analytics #install #epic-cli #effort-L <!--done:2026-04-20-->
- [x] #ULK-100 [P3] Graceful config updates — backup automatique des configs modifiées avant overwrite (`settings.json`, `CLAUDE.md`), diff affiché, confirmation si divergence #install #epic-cli #effort-M <!--done:2026-04-20-->
- [x] #ULK-101 [P3] `check-tools.sh` wrapper — script shell léger qui appelle `check-tools.py` sans dépendre de l'utilisateur sachant que c'est du Python #install #epic-cli #effort-XS <!--done:2026-04-16-->
- [x] #ULK-102 [P1] ASCII banner au démarrage — logo ulk box-drawing + version + tagline, gum si disponible, fallback ANSI pur, respect `NO_COLOR` #install #epic-cli #ux #effort-XS <!--done:2026-04-16-->
- [x] #ULK-103 [P1] gum spin en dehors du wizard — compilation agents avec spinner même en mode non-interactif si gum disponible #install #epic-cli #ux #effort-XS <!--done:2026-04-16-->
- [x] #ULK-104 [P1] Résumé final gum box — `gum style --border rounded` : agents/skills/modules actifs + hints CLIs ; fallback box-drawing Unicode ASCII #install #epic-cli #ux #effort-S <!--done:2026-04-16-->
- [x] #ULK-105 [P2] `install.sh --status` — health check instantané : table gum agents/skills/version + CLIs recommandés manquants, sans réinstaller #install #epic-cli #ux #effort-M <!--done:2026-04-16-->

### Epic : OSS Hardening (Amiral Edition)

- [x] #ULK-109 [P0] Créer fichiers de gouvernance OSS — `LICENSE` (MIT), `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md` (Contributor Covenant 2.1), `SECURITY.md` (canal signalement + mention ed209) à la racine #oss #docs #effort-XS <!--done:2026-04-18-->
- [x] #ULK-110 [P0] Purger chemins absolus `/Users/izo/` — docs/superpowers/ untracké via .gitignore + git rm --cached (artefacts de session, 49 occurrences supprimées du repo) #oss #docs #effort-S <!--done:2026-04-18-->
- [x] #ULK-111 [P0] Untrack MEMORY.md — `git rm --cached MEMORY.md`, ajouté à `.gitignore` (staging area local, ne doit pas être commité) #oss #install #effort-XS <!--done:2026-04-18-->
- [x] #ULK-112 [P1] Dépersonnaliser agent amiral — `heya` → `project-a`, `sonicband-2` → `project-b` + commands/ régénéré #oss #agents #effort-XS <!--done:2026-04-18-->
- [x] #ULK-113 [P1] Anonymiser références HEYA dans skills/CLI — `HEYA` → `My Project` dans cli-productivity/SKILL.md + tools/cli-registry.json #oss #dx #effort-XS <!--done:2026-04-18-->
- [x] #ULK-114 [P1] Untrack `.nova/Artwork` — `git rm --cached .nova/Artwork` #oss #effort-XS <!--done:2026-04-18-->
- [x] #ULK-115 [P1] Nettoyer `.claude/settings.local.json` — commandes sed obsolètes supprimées, patterns génériques conservés #oss #dx #effort-XS <!--done:2026-04-18-->

### Epic : Cohérence & Drift Documentation

- [x] #ULK-116 [P0] Fixer drift comptage agents dans CLAUDE.md — `45+` → `77` à L6 #docs #dx #effort-XS <!--done:2026-04-18-->
- [x] #ULK-117 [P0] Corriger référence `generate-unified-docs.js` dans CLAUDE.md — ligne supprimée (fichier inexistant dans cheatheet/) #docs #dx #effort-XS <!--done:2026-04-18-->
- [x] #ULK-118 [P1] Refondre `agents/CLAUDE.md` — 756L → 92L ; workflows extraits vers `_shared/workflows.md` ; D-grade → structuré propre #agents #docs #effort-M <!--done:2026-04-18-->
- [x] #ULK-119 [P1] Corriger header `generate-registry.cjs` — `.js` → `.cjs` dans le commentaire autogénéré #dx #agents #effort-XS <!--done:2026-04-18-->
- [x] #ULK-120 [P1] Fixer catégorie registry pour agents routines — `routines` ajouté à la liste `known` dans `generate-registry.cjs` ; registry régénéré #agents #dx #effort-XS <!--done:2026-04-18-->
- [x] #ULK-121 [P2] Condenser 3 sections CLAUDE.md racine — Plugins/Figma/Routines condensées (tableaux → 1 ligne chacun) ; gain ~30 lignes ; @imports non retenus (_shared/ 536L trop lourd à charger) #docs #dx #effort-S <!--done:2026-04-18-->
- [x] #ULK-122 [P2] Extraire workflow patterns vers `_shared/workflows.md` — fait dans P1 (ULK-118) ; agents/CLAUDE.md pointe vers workflows.md #agents #docs #effort-S <!--done:2026-04-18-->
- [x] #ULK-123 [P2] Unifier `docs/audits/` et `docs/reports/` — sargeras-2026-04-10.md migré vers docs/reports/, dossier docs/audits/ supprimé #docs #effort-S <!--done:2026-04-18-->

### Epic : Qualité Agents (Frontmatter)

- [x] #ULK-124 [P1] Ajouter `invocation:` aux 24 agents sans — deploy/ (6), test/ (2), vps/ (17) patchés via script batch #agents #dx #effort-M <!--done:2026-04-18-->
- [x] #ULK-125 [P1] Ajouter `type: custom-command` aux 26 agents sans — deploy/, test/, vps/ patchés en batch #agents #dx #effort-S <!--done:2026-04-18-->
- [x] #ULK-126 [P2] Statuer sur `agents/specials/`, `blueprints/`, `bundles/` — specials/ confirmé vide (quarantaine) ; blueprints/bundles = templates non-invocables pour blackemperor, documentés dans agents/CLAUDE.md #agents #effort-S <!--done:2026-04-18-->

### Epic : Install.sh & Sécurité

- [x] #ULK-127 [P1] Éliminer `eval` dans install.sh — remplacé par `sh -c` (isolation subshell) pour check et install_cmd #security #install #effort-M <!--done:2026-04-20-->
- [x] #ULK-128 [P1] Découper install.sh god file (1442→765L) — `install/skills.sh` (185L) · `install/check.sh` (327L) · `install/uninstall.sh` (175L) ; point d'entrée conservé #install #effort-L <!--done:2026-04-20-->
- [x] #ULK-129 [P2] Ajouter checksum SHA256 à `install-remote.sh` — vérification SHA256 de install.sh post-extraction si version pinée et sha256sum/shasum disponibles #security #install #effort-S <!--done:2026-04-18-->

### Epic : Sargeras Findings (audit 10 axes)

- [x] #ULK-149 [P1] Sargeras F#1 — corriger nom `generate-registry.js` → `.cjs` dans `cheatheet/generate-registry.cjs` (header + commentaire de régénération) ; registry.md régénéré #docs #dx #effort-XS <!--done:2026-04-21-->
- [x] #ULK-150 [P2] Sargeras F#2 — documenter `clients/app-apple/` (SwiftUI macOS app) et `schemas/` (JSON Schemas JS↔Swift) dans CLAUDE.md section Project Overview #docs #effort-XS <!--done:2026-04-21-->
- [x] #ULK-151 [P2] Sargeras F#5 — unifier convention `docs/audits/` (audits auto) vs `docs/reports/` (reviews ponctuelles) ; sargeras-*.md orphelins migrés vers `docs/audits/` ; convention documentée dans `agents/CLAUDE.md` #docs #governance #effort-XS <!--done:2026-04-21-->
- [x] #ULK-152 [P2] Sargeras F#3 — migrer vps-agents/mcp/orchestration.md vers `docs/guides/vps/` (docs de référence, non des agents invocables) #vps #docs #effort-XS <!--done:2026-04-21-->
- [x] #ULK-153 [P2] Sargeras F#4 — documenter `specials/` (quarantaine vide) + `blueprints/bundles/` (SKIP_DIRS délibéré) dans `agents/CLAUDE.md` #agents #docs #effort-XS <!--done:2026-04-21-->

### Epic : Réduction god files agents

- [x] #ULK-154 [P3] Réduire god file agamotto (17) — extraire Phase 4 templates vers `_shared/design-system-template.md` (701L) ; agamotto 1027L → 322L (-705L, -69%) #agents #refacto #effort-M <!--done:2026-04-21-->
- [x] #ULK-155 [P3] Réduire god file amiral (41) — extraire Mode Graft (G0-G5) vers `_shared/amiral-graft-protocol.md` (459L) ; amiral 1337L → 890L (-447L, -33%) #agents #refacto #effort-M <!--done:2026-04-21-->
- [x] #ULK-156 [P3] Réduire god file steve (27) — extrait `swift-starter-kit-templates.md` (~170L templates Swift 6) + `asc-commands.md` (~53L CLI ASC) vers `_shared/` ; steve 1099L → 884L (-215L, -20%) #agents #mobile #refacto #effort-M <!--done:2026-04-21-->
- [x] #ULK-157 [P3] Réduire god file strange (16) — extraits `strange-rewrite-templates.md` (460L, 7 templates docs/rewrite/) + `strange-prompt-mode.md` (283L, mode reverse-prompt P1-P5) vers `_shared/` ; strange 999L → 285L (-714L, -71%) #agents #refacto #effort-M <!--done:2026-04-21-->
- [x] #ULK-158 [P3] Réduire god file amiral (41) — extraits `amiral-audit-axes.md` (307L, 8 axes d'audit 2.1-2.8) + `amiral-delivery-protocol.md` (168L, Phase 6 livraison) vers `_shared/` ; amiral 889L → 452L (-437L, -49%) #agents #refacto #effort-M <!--done:2026-04-21-->
- [x] #ULK-159 [P3] Extraire templates rapport seo-auditor (32) 803L + marketing-maestro (36) 788L vers `_shared/checklists/seo-report-template.md` + `_shared/checklists/marketing-report-template.md` ; seo-auditor 803L → 518L (-285L, -36%), marketing-maestro 788L → 576L (-212L, -27%) #agents #refacto #effort-M <!--done:2026-04-21-->

### Epic : Apfel local-LLM integration

- [x] #ULK-074 [P1] Résoudre le paradoxe apfel/CONTEXTE PROJET — documenter dans `_shared/apfel-protocol.md` + créer le pattern "Phase 0.5" : invocations apfel sur fichiers modifiés (`git diff --name-only`) même quand Phase 1 est sautée #apfel #quality #effort-S <!--done:2026-04-15-->
- [x] #ULK-075 [P1] Valider le flow apfel end-to-end — tester une vraie session 2b3 ou godspeed avec apfel disponible, vérifier que `docs/apfel-report.md` est bien appendé #apfel #quality #effort-XS <!--done:2026-04-15-->
- [x] #ULK-076 [P1] Renforcer détection apfel — remplacer `command -v apfel` par un test de validation réelle (`apfel -q "ok"`) dans les 10 agents intégrés #apfel #quality #effort-XS <!--done:2026-04-15-->
- [x] #ULK-077 [P2] Intégrer apfel dans les 3 auditors manquants (a11y-auditor, perf-auditor, seo-auditor) — classification Phase 1 : type de composant, métriques config, métadonnées SEO. Pattern identique aux auditors existants #apfel #effort-S <!--done:2026-04-15-->
- [x] #ULK-078 [P2] Intégrer apfel dans les 5 agents analyze/ (next, astro, nuxt, spip, swiftui) — extraction frontmatter / classification stack au démarrage #apfel #effort-S <!--done:2026-04-15-->
- [x] #ULK-079 [P2] Intégrer apfel dans brigitte (24) — résumé docs avant sync Notion/Linear (tâche mécanique, ~300 tokens/doc) #apfel #effort-XS <!--done:2026-04-15-->
- [x] #ULK-080 [P2] Corriger robocop (11) — limiter apfel à la classification (ce fichier est-il pertinent ?), retirer `"identify any obvious errors"` qui nécessite du raisonnement Claude #apfel #quality #effort-XS <!--done:2026-04-15-->
- [x] #ULK-140 [P3] Token ledger par session dans `docs/apfel-report.md` — 2b3 Phase 5.7 : ajouter bloc agrégé tokens apfel + estimés read/edit/grep par session ; lisible par gandalf/context-audit #apfel #dx #effort-S <!--done:2026-04-20-->
- [x] #ULK-141 [P3] `estimated_tokens` par fichier dans rapport godspeed — approximation chars/4 ; flagger CLAUDE.md >4000 tokens ; prioriser fichiers coûteux pour exploration #dx #quality #effort-S <!--done:2026-04-20-->

### Backlog général — améliorations P2/P3

- [x] #ULK-130 [P2] Ajouter liste agents dans README.md — section "Agents (77)" + lien vers registry.md #docs #dx #effort-XS <!--done:2026-04-18-->
- [x] #ULK-131 [P2] Adopter convention `extends:` sur les agents restants — 77/77 agents couverts, merge des 8 doublons #agents #effort-L <!--done:2026-04-18-->
- [x] #ULK-132 [P2] Étendre typecheck CI — non applicable : status-board et ulk-sdk sont en JS pur (pas de tsconfig) #dx #effort-S <!--done:2026-04-18-->
- [x] #ULK-133 [P2] Documenter prérequis explicites dans README — section "Prérequis" ajoutée (Claude Code, git, Node.js 18+, macOS/Linux, curl) #docs #oss #effort-S <!--done:2026-04-18-->
- [x] #ULK-134 [P2] Clarifier apfel comme optionnel dans CLAUDE.md — "(optionnel, macOS 26+ Apple Silicon)" + fallback mentionné #docs #dx #effort-XS <!--done:2026-04-18-->
- [x] #ULK-135 [P3] Archiver plans superpowers historiques — déplacer `docs/superpowers/plans/` (1784L) vers `docs/_archive-2026-04/superpowers/` pour désencombrer l'index documentaire #docs #effort-XS <!--done:2026-04-20-->
- [x] #ULK-136 [P3] Retirer mention `ULK-020 done` de CLAUDE.md — fix one-shot déjà appliqué, ne doit pas rester (guideline officielle) #docs #effort-XS <!--done:2026-04-20-->
- [x] #ULK-137 [P3] Revue semestrielle modèles agents opus → sonnet — 13 agents en opus peu utilisés (agamotto, bifrost, etc.) ; évaluer downgrade vers sonnet pour réduire coût #agents #effort-S <!--done:2026-04-20-->
- [x] #ULK-138 [P3] Pinner bats-core à un SHA dans CI — `test.yml:52` télécharge `bats-core` depuis `main` à chaque run ; pinner pour reproductibilité #dx #effort-XS <!--done:2026-04-20-->
- [x] #ULK-139 [P3] Hook pre-commit anti `/Users/` hardcodés — ajouter via ci-guard ou ed209 un check qui bloque les chemins absolus personnels avant commit #security #oss #effort-S <!--done:2026-04-20-->

### Backlog général

- [x] #ULK-070 [P3] Déplacer Ranma (31) de `specials/` vers `frontend/` — meilleur classement thématique #refacto #effort-XS <!--done:2026-04-16-->
- [x] #ULK-071 [P3] Déplacer Agamotto (17) de `specials/` vers `docs/` — agent de reverse doc design system #refacto #effort-XS <!--done:2026-04-16-->
- [x] #ULK-072 [P3] Définir politique d'acceptation `specials/` — auditer à chaque ajout d'agent, créer la catégorie manquante si agent y reste >2 versions #governance #effort-XS <!--done:2026-04-16-->
- [x] #ULK-073 [P3] Archiver artefacts VPS — supprimer ou déplacer `COHERENCE_REPORT.md`, `CORRECTIONS_APPLIQUEES.md`, `TEMPLATE_CORRECTIONS.md` de `agents/vps/` #cleanup #effort-XS <!--done:2026-04-16-->
- [x] #ULK-081 [P3] Créer profils d'installation `--profile web|ios|mobile|full` dans install.sh — évite de bundler 7 skills Swift par défaut sur un projet React #skills #governance #effort-M <!--done:2026-04-20-->
- [x] #ULK-082 [P3] Créer `tools/check-skills-update.sh` — compare les versions skills installées aux sources community (Figma, Swift, Flutter), lanceable en CI hebdomadaire #skills #quality #effort-S <!--done:2026-04-20-->
- [x] #ULK-083 [P3] Documenter ownership des skills community — qui met à jour quand l'API Figma change / Swift 7 sort / OWASP révise son Top 10. "Communauté" n'est pas une assignation #skills #governance #effort-XS <!--done:2026-04-16-->
- [x] #ULK-084 [P3] Ajouter `source-url:` + `source-version:` dans les SKILL.md community (figma/, swift/, flutter/) — traçabilité + détection staleness #skills #quality #effort-XS <!--done:2026-04-16-->
- [x] #ULK-085 [P3] Évaluer bundling par défaut des 4 skills a11y RAWeb/RAAM — elles sont opt-in alors que les 7 skills Swift sont bundlées ; inverser si l'audience principale est web #skills #governance #effort-XS <!--done:2026-04-16-->
- [x] #ULK-106 [P2] Analyser la doc Stitch (Google) — lire https://stitch.withgoogle.com/docs/design-md/overview, extraire les patterns design-to-code pertinents pour ulk (agents Figma, brique, agamotto), identifier opportunités d'intégration ou de skill #research #figma #effort-M <!--done:2026-04-17-->
- [x] #ULK-107 [P2] Migration modèles → Claude Opus 4.7 — auditer tous les agents ulk qui hardcodent `claude-opus-4-5` ou `claude-sonnet-4-5`, migrer vers `claude-opus-4-7` pour les agents à fort raisonnement (bruce, sargeras, tony, ed209, rodin), documenter la politique de sélection de modèle dans `_shared/` #models #quality #effort-M <!--done:2026-04-17-->
- [x] #ULK-108 [P2] Refonte outils design + DESIGN.md — dépend de #ULK-106 ✅ ; format Stitch canonique validé (6 sections : Overview/Colors/Typography/Spacing/Components/DosDonts) ; agamotto → output DESIGN.md en plus de docs/design-system/ ; brique → lire DESIGN.md en Phase 0 avant Figma ; option `--with-stitch-mcp` dans install.sh ; référencer awesome-design-md (400+ templates) dans _shared/figma-protocol.md ; hook session-start détecte DESIGN.md absent et propose génération #design #figma #governance #effort-L <!--done:2026-04-17-->
- [x] #ULK-109 [P2] Research OpenWolf patterns — 3 idées à piocher sans copier (AGPL) : (1) token ledger par session dans `apfel-report.md`, (2) hook PreToolUse dedup file-reads opt-in, (3) `estimated_tokens` par fichier dans output godspeed. Livrable : `docs/analysis/openwolf-patterns.md` + go/no-go par pattern. Ref [#86](https://github.com/izo/Ulk/issues/86) #research #effort-S <!--done:2026-04-20-->
- [x] #ULK-110 [P2] Intégrer caveman-compress (MIT) — bundle opt-in `--with-caveman-skill` + hook context-audit (55) qui propose compression CLAUDE.md quand bloat détecté (-46% attendu). Skip caveman-commit/review (doublons plugins officiels). Ref [#88](https://github.com/izo/Ulk/issues/88) #skills #context-audit #effort-M <!--done:2026-04-20-->
- [x] #ULK-111 [P3] Ingestion exports Claude Design dans brique/agamotto — Phase 0 brique accepte handoff bundle + HTML standalone en plus de Figma URL ; mode agamotto `--export claude-design` ; protocole `_shared/claude-design-protocol.md` ; skills opt-in `--with-claude-design-skills`. Tester sur export réel avant specs. Ref [#89](https://github.com/izo/Ulk/issues/89) #frontend #design #effort-M <!--done:2026-04-20-->
- [x] #ULK-142 [P1] Résoudre conflit peerDep TS site/ — `@astrojs/check@0.9.8` + `tsconfck` exigent `typescript@^5`, site/ avait `^6`. Warnings `invalid` npm ls (install passe, CI non bloqué). Fix : pin `typescript@^5.9.3` dans `site/package.json`. #ci #deps #site #effort-S <!--done:2026-04-20-->
- [x] #ULK-143 [P1] iCloud Drive duplicates `.gitignore` — pattern `* 2.md/json/txt/sh` pour ignorer les doublons créés par iCloud en cas de conflit de sync #quality #effort-XS <!--done:2026-04-21-->
- [x] #ULK-144 [P1] Fix gum `--border.foreground` vs `--border-foreground` — `gum table` garde le dot, `gum style` utilise le tiret ; corrigé dans `install.sh` (×3) et `install/check.sh` (×1) #install #bugfix #effort-XS <!--done:2026-04-21-->
- [x] #ULK-145 [P1] Fix Python bug memory-loop — `hooks_data = json.load(…)` itérait sur tout le JSON (incl. `_comment`, `_install`) au lieu de `.get("hooks", {})` → `AttributeError: 'str'.get` #install #bugfix #effort-XS <!--done:2026-04-21-->
- [x] #ULK-146 [P2] `check-tools.sh --install` — nouveau mode d'installation interactive des CLIs manquants (essentiels + recommandés) ; `--install-all` inclut les optionnels #install #epic-cli #effort-S <!--done:2026-04-21-->
- [x] #ULK-147 [P3] GH-006 Cache bats-core — `actions/cache@v4` sur `/tmp/bats` avec clé `bats-v1.13.0` ; git clone ignoré si cache hit ; économise ~12s/run #ci #effort-XS <!--done:2026-04-21-->
- [x] #ULK-148 [P3] VCL-001 Documenter vercel.json vestigial — `_note` ajoutée : "VESTIGIAL — site deployed to GitHub Pages. Do not link this repo to a Vercel project." #ci #effort-XS <!--done:2026-04-21-->

### Done historique

- [x] #ULK-066 [P2] Extraire `reverse-doc-base.md` — factoriser 60-70% de duplication entre Strange (16) et Agamotto (17) dans `_shared/reverse-doc-base.md`. Gain : ~400 lignes #refacto #effort-M <!--done:2026-04-15-->
- [x] #ULK-065 [P2] Décomposer Lovecraft (47) — `_shared/vault-harmonize.md` + `_shared/vault-memory.md` créés ; agent réduit de 1 357 → ~270 lignes (-80%) #refacto #effort-M <!--done:2026-04-15-->
- [x] #ULK-069 [P2] Extraire spec `.pen` de pencil-generator (06) — `_shared/pencil-spec.md` créé (~220 lignes), agent réduit de 940 → 430 lignes (-54%) #refacto #effort-S <!--done:2026-04-15-->
- [x] #ULK-068 [P2] Externaliser roadmap iOS de Steve (27) — `_shared/ios-roadmap.md` créé (P0-P3), Steve orchestre, Phase 4.2 réduite de ~42 lignes à 6 #refacto #effort-S <!--done:2026-04-15-->
- [x] #ULK-064 [P2] Migrer "Règles et Démarrage" vers extends — supprimé `Langue: Tout en français` + `Idempotent` dupliqués dans 6 agents (task-runner, shuri, friday, vision, strange, bifrost) #refacto #effort-XS <!--done:2026-04-15-->
- [x] #ULK-062 [P2] Enrichir `auditor-base.md` — ajout template Mode orchestré, table FOCUS PRE-RELEASE, patron Règles et Démarrage #refacto #effort-S <!--done:2026-04-15-->
- [x] #ULK-063 [P2] Comprimer "Mode orchestré" dans 06-a11y, 07-perf, 32-seo — 7 lignes → 2 lignes avec référence auditor-base.md #refacto #effort-S <!--done:2026-04-15-->
- [x] #ULK-067 [P2] Réduire 2b3 (08) — phases 4, 4.5, 5.5, 5.6, 5.7 compressées ; Phase 3 corrigée pour format Monoboard Kanban (déplacement → Done vs cochage) #refacto #effort-S <!--done:2026-04-15-->
- [x] #ULK-086 [P2] Fixer `cmd_uninstall()` — ajout suppression `context-audit`, memory-loop hooks, Agent Teams flag #install #quality #effort-XS <!--done:2026-04-15-->
- [x] #ULK-087 [P2] Fixer `cmd_verify()` — comptage toutes familles skills (community + ulk) + vérification Node.js et Claude CLI #install #quality #effort-XS <!--done:2026-04-15-->
- [x] #ULK-088 [P2] Remplacer `_has_explicit_opts()` — 8 conditions `||` au lieu de la concaténation fragile de 8 "false" #install #quality #effort-XS <!--done:2026-04-15-->
- [x] #ULK-089 [P2] Memory loop install — merge automatique dans settings.json via python3 au lieu du faux `✓` avec merge manuel #install #ux #effort-S <!--done:2026-04-15-->
- [x] #ULK-090 [P2] Version pinning `install-remote.sh` — `--version` flag, résolution latest release via GitHub API, `set -euo pipefail` #install #quality #effort-XS <!--done:2026-04-15-->
- [x] #ULK-057 [P1] Durcir install.sh — `set -euo pipefail` (était `set -e` seul) #quality #effort-XS <!--done:2026-04-14-->
- [x] #ULK-058 [P2] Remplacer `|| true` aveugles dans install.sh — ajout `warn()`, compilation agents loggée au lieu de silencieuse #quality #effort-S <!--done:2026-04-14-->
- [x] #ULK-059 [P2] Corriger CLAUDE.md "dependency-free" → clarifier que package.json sert aux workspaces, agents sont dependency-free #docs #effort-XS <!--done:2026-04-14-->
- [x] #ULK-060 [P2] Refactorer `_should_wizard()` — extraction `_has_explicit_opts()` avec concaténation au lieu de 10 conditions individuelles #quality #effort-XS <!--done:2026-04-14-->
- [x] #ULK-061 [P3] Optimiser `gum spin` env check — capture des résultats dans un fichier temporaire pendant le spin, plus de double exécution #perf #effort-S <!--done:2026-04-14-->
- [x] #ULK-056 [P2] Site refonte Astro + Sacred Computer — `site/` migré de HTML statique vers Astro 6.1.5 ; design system Sacred Computer (IBM Plex Mono, 1ch grid, box-drawing, lime brand) ; 86 pages générées (/agents, /docs, /install, /credits + pages dynamiques) ; theme switcher dark↔light (Zed-inspired : crème #f7f3e9 + violet #7c3aed, anti-flash script, localStorage) ; icônes Streamline Pixel via `astro-icon` + `@iconify-json/streamline-pixel` (CC BY 4.0, 662 icônes, mapping 80 agents) <!--done:2026-04-11-->
- [x] #ULK-041b [P3] UlkApp macOS — xcodegen régénéré, scheme UlkApp avec test action, fix PRODUCT_NAME (test host), `xcodebuild build/test/archive` verts (22/22 tests), archive Release OK; TestFlight déplacé en #ULK-041c (bloqué sur credentials asc) <!--done:2026-04-11-->
- [x] #ULK-046 [P3] Monoboard event-driven — `monoboard-watcher.cjs` (emit/status/tail/replay), `.events.jsonl` append-only, hooks PostToolUse/SessionStart/Stop <!--done:2026-04-10-->
- [x] #ULK-047 [P2] Intégrer kepano/obsidian-skills — flag `--with-obsidian-skills`, skills obsidian-markdown + defuddle, guide docs/guides/, crédits site/ <!--done:2026-04-10-->
- [x] #ULK-041 [P3] Bridge JS↔Swift — RegistryLoader.swift lit registry.json (Codable, zéro Markdown parsing), AgentCategory aligné sur registry, fallback Markdown, 72 agents chargés <!--done:2026-04-10-->
- [x] #ULK-054 [P3] Tests scripts shell — `tests/install.bats` (9 cas), `tests/cheatheet.test.mjs` (17 tests 100%), CI job test-shell <!--done:2026-04-10-->
- [x] #ULK-045 [P2] Boilerplate audit `_shared/` — 0 n-grams dupliqués, convention `extends:` documentée, rapport boilerplate-audit-2026-04-10.md <!--done:2026-04-10-->
- [x] #ULK-053 [P2] Extraire Python inline de `install.sh` — `tools/check-tools.py` standalone, appel externe depuis `cmd_check()` <!--done:2026-04-10-->
- [x] #ULK-055 [P3] CHANGELOG breaking changes explicites — sections Migration/Breaking Changes pour v1.9.2, v2.0.0, v3.0.0, v4.0.0 <!--done:2026-04-10-->
- [x] #ULK-052 [P2] Version schizophrène — `install.sh` lit `package.json`, fix symlink crash, `v4.0.1` partout <!--done:2026-04-10-->
- [x] #ULK-044 [P1] Agent Registry auto-généré — `cheatheet/generate-registry.cjs` → `agents/registry.json` + `registry.md`, `_shared/discovery-protocol.md`, refonte Bruce (1302 → 848 lignes, -35%) <!--done:2026-04-09-->
- [x] #ULK-048 [P2] Intégrer addyosmani/agent-skills — checklists dans `_shared/checklists/`, grille 6 phases + `phase:` frontmatter sur 71 agents, enrichissement `/simplify`, flag `--with-addy-skills` <!--done:2026-04-09-->
- [x] #ULK-043 [P3] Dashboard local status-board v2 — section AGENTS, @ulk/sdk integration #packages #effort-XL <!--done:2026-04-04-->
- [x] #ULK-040 [P3] SDK agents custom compatibles ulk #sdk #effort-XL <!--done:2026-04-03-->
- [x] #ULK-030 [P2] CLI registry v2 — 28 outils, noms agents alignés, +bundletool +pngquant <!--done:2026-04-03-->
- [x] #ULK-029 [P2] ulk.png sur site GitHub Pages — auto via raw.githubusercontent.com <!--done:2026-04-03-->
- [x] #ULK-028 [P2] Blueprint Legacy Revival — agents/blueprints/legacy-revival.md <!--done:2026-04-03-->
- [x] #ULK-027 [P2] Blueprint Mobile — agents/blueprints/mobile.md <!--done:2026-04-03-->
- [x] #ULK-026 [P2] Blueprint SaaS — agents/blueprints/saas.md <!--done:2026-04-03-->
- [x] #ULK-022 [P2] Compléter couverture de tests (>80% sur packages/core) #tests #effort-M <!--done:2026-04-03-->
- [x] #ULK-021 [P2] Finaliser packages/status-board — dashboard local de suivi projet #packages #effort-XL <!--done:2026-04-03-->
- [x] #ULK-023 [P2] Bundle Frontend — agents/bundles/frontend.md <!--done:2026-04-03-->
- [x] #ULK-024 [P2] Bundle Backend — agents/bundles/backend.md <!--done:2026-04-03-->
- [x] #ULK-025 [P2] Bundle Mobile — agents/bundles/mobile.md <!--done:2026-04-03-->
- [x] #ULK-014 [P1] Traiter update-ulk.md — intégré dans docs/analysis/update-ulk-2026-04.md <!--done:2026-04-03-->
- [x] #ULK-011 [P1] Finaliser packages/core — TypeScript parser, types, GitHub client #packages #effort-L <!--done:2026-04-03-->
- [x] #ULK-D01 [P0] Créer docs/spec.md v3.0.1 via Shuri #docs
- [x] #ULK-D02 [P0] Ajouter agent Rodin (46) — interlocuteur socratique #agents
- [x] #ULK-D03 [P0] Ajouter agent Sargeras (45) — audit omniscient 10 axes #agents
- [x] #ULK-002 [P0] Générer docs/todo.md Monoboard Kanban depuis docs/spec.md <!--done:2026-04-03-->
- [x] #ULK-001 [P0] Merger fix/update-agent-invocation-paths → main — commit 97e0947 <!--done:2026-04-03-->
- [x] #ULK-000 [P0] Stabiliser branche fix/update-agent-invocation-paths <!--done:2026-04-03-->
- [x] #ULK-D04 [P1] Fix chemins invocation agents /ulk:agents:* → /ulk:* #agents
- [x] #ULK-D05 [P1] Installer agents au niveau root (suppression field skills) #agents
- [x] #ULK-D06 [P2] Registre CLI v1 — 33 outils référencés #tools
- [x] #ULK-D07 [P2] 12+ skills CLI custom installés (ulk-*/) #skills
- [x] #ULK-D08 [P2] 7 subagents persistants .claude/agents/ avec memory: local #agents
- [x] #ULK-D09 [P2] Protocoles partagés — 8 fichiers _shared/ #agents
- [x] #ULK-D10 [P2] Site GitHub Pages avec référence des commandes #site
- [x] #ULK-D11 [P3] Générateur de documentation cheatheet/ (Node.js, zéro dépendance) #docs
- [x] #ULK-D12 [P3] Agent Obsidian-vault (39) — docs → vault Obsidian #agents
- [x] #ULK-013 [P1] Vérifier cohérence numérotation agents — trous documentés, prochain: 47 <!--done:2026-04-03-->
- [x] #ULK-013b [P1] Corriger cohérence agents — bruce refondé (13 refs obsolètes), trous corrigés (12≠gap), collision 11 documentée <!--done:2026-04-03-->
- [x] #ULK-012 [P1] Documenter conventions agents-authoring.md — frontmatter, modèles, mémoire <!--done:2026-04-03-->
- [x] #ULK-010 [P1] Réduire CLAUDE.md (222 → 68 lignes) via claude-md-optimizer <!--done:2026-04-03-->
- [x] #ULK-020 [P2] Compresser ulk.png (748K → 179K) via pngquant <!--done:2026-04-03-->

%% kanban:settings
{
  "kanban-plugin": "board",
  "monoboard-background-gradient": "retroFuture"
}
%%
