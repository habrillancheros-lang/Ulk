# Changelog

All notable changes to ulk will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Fixed

- **`scripts/release.sh`** — fallback `gh auth token` pour `HOMEBREW_TAP_TOKEN` (parité avec le fallback `GITHUB_TOKEN` existant) + `export` requis par goreleaser (process enfant). Supprime le point de friction du cut v7.2.0 où une entrée Keychain introuvable avait fait échouer les étapes Homebrew tap + upload VPS.

## [7.2.0] — 2026-07-02

### Added

- **Review & Simplify Gate** (`_shared/review-gate-protocol.md`) — review + simplification rendues **systématiques sur le diff** (plus opt-in par phase). Profondeur adaptative par taille de tâche : XS/S → 1× `feature-dev:code-reviewer` · M → `/pr-review-toolkit:review-pr` · L/XL → Quality Review de `/feature-dev` (anti-doublon). Trois niveaux d'enforcement : gate dur **task-runner** Phase 3.1.6 (bloque `wip→done` sur findings 🔴), backstop **2b3** Phase 4.5, convention **base-rules** (édition ad-hoc). Filet mécanique opt-in `--with-review-gate` : hook Stop pur shell (0 token) qui rappelle `/code-review` + `/simplify` si un fichier non-doc a changé sans review récente. Catalogue CLI : 52 → **53 modules**.

## [7.1.0] — 2026-06-30

> Trois axes : hardening sécurité CLI (SHA256 fail-closed, CWE-78, 7 Dependabot résolus), site vitrine Arcana (Astro 7, 78 fiches agents), et extension du framework (vinci #80, 16 skills opt-in, pacing protocol, intégration avoid-ai-writing 35 agents).

### Added

- **`vinci` (#80)** — agent Claude Design générique : point d'entrée unique pour les workflows design impliquant hallmark, hue, figma, open-design. 6 modes : `list`, `sync`, `impl`, `audit`, `card`, `dashboard`.
- **16 skills opt-in** — dev workflow (6 : `oneshot`, `prompt-creator`, `merge`, `skill-manager`, `environments-manager`, `agents-managers` — absorption croisée inbox Melvynx), Next.js bundle (4 : `nextjs-setup-project`, `nextjs-add-prisma-db`, `nextjs-setup-better-auth`, `create-vitejs-app`), QA live (`playwright-qa`). Catalogue CLI : 44 → **52 modules**.
- **Site vitrine Arcana** (`site/`) — Astro 7 statique, design system Ulk–Arcana, 9 sphères, 78 fiches agents (`/agents/[sphere]/[agent]/`), page `/install/`. Plugin `@izo/hyperfocale` (routing, pagination). `https://ulk.regrets.app`.
- **`_shared/pacing-protocol.md`** — protocole pacing (rythme énergétique) : 5 règles (incréments digestes, points d'arrêt reprenables, anti boom-bust, prévisibilité, rythme fixé par l'humain). Signal `pacing: low|normal|deep`. Hérité par `base-rules.md`, gardé par gandalf (34) Phase 1.8.
- **Intégration `avoid-ai-writing`** — 6 couches : protocole `_shared/prose-protocol.md`, section §Prose dans `base-rules.md`, 35 agents avec règles prose natives, CLI detector, gate 2b3, signal Bruce Phase 5.
- **`asc-skills × 22`** (rudrankriyam, registry) — suite App Store Connect via CLI `asc` : signing, build, TestFlight, submission, metadata, ASO, crash triage, notarisation, pricing, IAP RevenueCat, release notes IA.
- **`_shared/routines-protocol.md`** — protocole Cloud Routines (`/schedule`, agent `routine 53`).

### Changed

- **`_shared/base-rules.md`** — §Prose (`avoid-ai-writing`) + §Pacing.
- **`framework/agents/CLAUDE.md`** — table protocols étendue (`pacing-protocol.md`).
- **`.claude/rules/agents-authoring.md`** — documentation pacing + `extends:` guidance.
- **`gandalf` (34)** — Phase 1.8 : garde le pacing (signal `pacing:` → adapter le rythme de sortie).
- **`bruce` (25), `2b3` (08), `task-runner` (04)** — référence `pacing-protocol.md`.
- **Biome** — migration 2.4.x → **2.5.1** (`schema`, `rules.preset: none`, exclusions `dist/` + `*.d.ts`).
- **`CLAUDE.md` racine** — section Pacing + count agents corrigé (78, était 98 sur index.astro).
- **Registry** — `registry.json` + `registry.md` régénérés (78 agents, date 2026-06-30).

### Fixed

- **Biome hook** — `files.includes` avec `!**/dist/**` + `!**/*.d.ts` + `overrides` redondant : hook pre-commit stable sur les dist/ compilés.
- **`install.sh` compte agents** — `index.astro` affichait `98 agents` → corrigé `78`.
- **Conflits merge registry** — `registry.json` + `registry.md` (date 2026-06-28 vs 2026-06-30) résolus.

### Security

- **`self-update` durci** (`c5341d2a`) — SHA256 vérifié **fail-closed** avant extraction, staging temp imprévisible, guard path-traversal tar. CWE-494/367/377/22.
- **`InstallCmdAllowed` factorisé** (`7d1bbd93`) — comble le gap CWE-78 sur `exec.Command` ; whitelist centralisée + confirm/checksum.
- **`gstack` vendorisé supprimé** (`ed15e2ae`) — 7 alertes Dependabot résolues.
- **`npx -y` supprimé** (`048b9794`) — CWE-494 (téléchargement sans vérification).
- **yaml CVE-2026-33532** (`9d1127de`) — override npm `^2.8.3`.

## [7.0.0] — 2026-06-21

> Trois chantiers structurants : support Gemini via Vertex AI ADC, intégration GCP native (skills, MCP Toolbox, Developer Knowledge MCP), et refonte de l'architecture agents (policy de modèles, durabilité, context manifests).

### Added

- **`ulk export --target vertex`** — génère `VERTEX.md` à la racine du projet : auth ADC (`gcloud auth application-default login`), mapping modèles (gemini-2.5-pro/flash/2.0-flash), guide Workload Identity pour CI/CD. Vertex AI est désormais un target de première classe aux côtés de Codex / Gemini CLI / Mistral Vibe.
- **`google-cloud-skills × 20`** (google/skills, Apache-2.0) au registry — cherry-pick par slug : `google-cloud-basics` · `google-cloud-run` · `google-cloud-storage` · `google-cloud-armor` · `google-cloud-bigquery` · `google-cloud-firestore` · `google-cloud-sql` · `google-cloud-logging` · `google-agent-builder` · `google-cloud-well-architected` + 10 autres. Install : `ulk skills update` ou `npx skills add google/skills --skill <slug>`.
- **`_shared/gcp-protocol.md`** — protocole GCP ulk : MCP Toolbox for Databases (`googleapis/mcp-toolbox`, 6 sources : BigQuery/Firestore/AlloyDB/Cloud SQL/Spanner/Looker, ADC-only), Developer Knowledge MCP (anti-hallucination API Google sur Cloud/Firebase/Android/SecOps), cherry-pick skills, cohérence ADC.
- **Developer Knowledge MCP** documenté dans `multi-provider-protocol.md` — ancre les agents sur la documentation Google officielle et à jour.
- **Context Manifests** (`_shared/context-manifest-protocol.md`, ULK-CM1) — frontmatter étendu `context_budget` + `loads_skills` + `mcp_cap_strategy` sur 3 agents pilotes (sargeras 45, ed209 52, tony 50). Bruce calcule la somme avant routing pour prévenir le context rot.

### Changed

- **Protocole modèles** (`_shared/model-policy.md`) — politique formalisée opus/sonnet/haiku : critères de choix, table de routage par agent, règle effort (`xhigh` sur tous les agents `model: opus`, `low` sur `model: haiku`), durabilité Wulveryck.
- **Durabilité agents** — 77 agents classés `amplifier` / `compensatory` / `mixed` (See, Act, Correct, Wulveryck). Roster : 74 amplificateurs / 2 mixed / 1 compensateur. Audit : `docs/audits/durability-2026-06-05.md`. Rejouable à chaque sortie de modèle.
- **Archivage 2026-06-09** — 21 agents archivés dans `framework/agents/_archived/` (traîne morte epic consolidation-maturité). Fusions : picsou (56) = ex-killbill + ex-picsou (26) ; benjamin (64) absorbe rodin (46). Agents persona préservés (alex 59, astride 40, brigitte 24).
- **`_shared/local-llm-protocol.md`** — modèle de référence mis à jour : `gemma3:1b` → `qwen3.6:35b-a3b-mlx-bf16` (MoE 35B, 3.5B actifs, 128K ctx, MLX Apple Silicon, ~2-5s/appel).
- **Table des alias modèles** (`CLAUDE.md` + `multi-provider-protocol.md`) — colonne Gemini → Gemini / Vertex AI ; note ADC explicite.
- **Hints GCP** dans 3 agents pivots :
  - tony (50) §3.4 : note Vertex/Cloud Run/skills GCP
  - ed209 (52) : section GCP dans Points de vigilance (Cloud Armor WAF, IAM principe du moindre privilège, Secret Manager, audit logs)
  - picsou (56) §A.4 : GCS + table GCP enterprise (BigQuery, Firestore, Cloud SQL, Cloud Run, pricing indicatif)
- **`gcloud CLI`** documenté dans `install-reference.md` comme opt-in (Vertex AI ADC uniquement).
- **`install-reference.md`** — section `google-cloud-skills × 20` dans les Skills externes (cherry-pick, ADC, protocole).
- **`ulk export`** — commande étendue : `codex|gemini|mistral|vertex|all` (était `codex|gemini|mistral|all`).
- **Registry** — `registry.json` + `registry.md` régénérés (77 agents, durability annotations).

### Fixed

- Alignement `CLAUDE.md` racine avec la table Multi-LLM (Vertex AI ADC, `VERTEX.md`).

## [6.3.0] — 2026-06-21

> Import des garanties d'exécution de [Superpowers](https://github.com/obra/superpowers) (epic W1–W8) + refonte du Panthéon + portail de releases auto-hébergé.

### Added

- **Epic Superpowers W1–W8 — garanties d'exécution importées** (8 cartes, 3 PRs) — forcing-functions de `obra/superpowers` (MIT) câblées dans l'architecture `_shared/` ulk **sans renier l'invocation manuelle** :
  - **W1 — Protocole TDD** (`_shared/tdd-protocol.md`) : loi RED-GREEN-REFACTOR, *aucun code de production sans un test qui échoue d'abord*, format TDD Evidence (commande + sortie rouge → verte). Résout ULK-049. Câblé task-runner (04) Phase 2.2.
  - **W2 — Verification Gate** (`_shared/base-rules.md`) : aucun claim sans preuve fraîche (IDENTIFY→RUN→READ→VERIFY→CLAIM) + table de Red Flags. Câblé 2b3 (08) Phase 4.5.
  - **W3 — Review anti-auto-notation** (`_shared/verify-protocol.md`) : « ne pas faire confiance au rapport » ; le rationale invoqué ne dégrade jamais la sévérité ; calibration Superpowers ↔ ulk.
  - **W4 — HARD-GATE spec→code** (opt-in) : `gate: spec-required` dans le frontmatter `CLAUDE.md` ou `ULK_SPEC_GATE=1` → task-runner (04) / bruce (25) refusent le build sans carte `type: spec` approuvée. Défaut OFF (flux rapide intact).
  - **W5 — Handoff sous-agents par fichiers** (`_shared/subagent-handoff-protocol.md` + 3 scripts) : workspace `.ulk/handoff/` auto-ignoré (jamais sous `.git/`), brief/diff/rapport par fichiers, ~3–5K → ~150–300 tokens sur un diff de 400 lignes. Scripts écrits en TDD (dogfooding de W1 : 🔴 3 failed → 🟢 3 passed).
  - **W6 — Modèle obligatoire au dispatch** (`_shared/model-policy.md`) : `model:` requis sur tout dispatch de sous-agent, table de routage haiku/sonnet/opus.
  - **W7 — Evals comportementaux** (`framework/tests/agents-behavioral/`) : mini-runner node:test (arbitrage vs drill/tmux documenté), 3 scénarios de pression adversariaux (2b3, task-runner, verify), mode structure 0-token en CI + mode live gated `ULK_BEHAVIORAL_LIVE=1`, rejoués au kata durability.
  - **W8 — Hook bootstrap agents** (opt-in, `--with-agent-bootstrap`) : mini-carte des pivots + règle « vérifie un agent pertinent avant de répondre » + Red Flags en SessionStart, pur shell (0 token), no-op hors repo git. ⚠️ altère le préfixe de cache → **strictement opt-in**, off par défaut.
  - Patterns de persuasion (Meincke et al. 2025, N=28 000 — Authority / Commitment / Red-Flags) intégrés dans `agents-authoring.md` pour que les gates résistent à la dérive. **CLAUDE.md non modifié** (budget < 2 500 tok préservé — tout le câblage vit dans `_shared/`).
- **Portail de releases auto-hébergé** (`releases.regrets.app`) — page d'index GoReleaser, design `ulk-zed-orange` (light-first, radius 0, Geist Sans/Mono), liens binaires macOS/Linux corrigés (underscore → dash), déployé sur VPS Coolify.
- **Skill `shadcn/improve`** (registry) — advisor codebase read-only, audit 9 catégories, priorisation par leverage (impact ÷ effort), plans de handoff auto-suffisants dans `plans/`. Complémentaire à sargeras (45) / ed209 (52) / tech-debt-audit / verify (65).

### Changed

- **Migration Biome v1.9.4 → v2.4.16** — `organizeImports` → `assist.actions.source`, `files.ignore` → `files.includes`, nouvelle règle `useIterableCallbackReturn` (4 `forEach` → `for...of` dans `todo-parser.test.ts`).
- **Refonte du Panthéon** (site) — 77 agents avec sphère + épithète complets, navigation `/agents` → `/pantheon`, filtres avancés (recherche / modèle / durabilité), 254 pages **WCAG AA** vérifiées (shot-scraper accessibility).
- Registry régénéré (`registry.{json,md}`) après le renommage khadgar ; exports `.gemini` / `.vibe` resynchronisés.

### Removed

- **Carte `usage-integration` annulée** — `/usage` natif jamais sorti en GA, blocage indéfini.

## [6.2.0] — 2026-06-16

### Changed

- **Renommage `frontend-qa` → `khadgar`** (frontend/02, 2026-06-16) — l'auditeur frontend gagne un nom de persona (Khadgar, l'archiviste-mage de la Kirin Tor ; sphère `juges`, épithète « inquisiteur des interfaces vivantes » conservés). Renommage transverse propagé : fichier agent + golden, `registry.{json,md}`, `commands/`, `managed-agents/`, exports `.gemini`/`.vibe`, `AGENTS.md`, registres `tools/{cli,skills}-registry.json`, `credits`, site (`agent-icons.ts`). Compte d'agents inchangé (77). Les occurrences `frontend-qa` restantes sont volontaires (archives datées, skills tierces homonymes). Nettoyage de 2 orphelins `managed-agents` d'agents archivés.

### Added

- **Khadgar — mode `walkthrough` (recette QA filmée)** (2026-06-16) — 4ᵉ mode de l'agent `khadgar` (ex-`frontend-qa`, frontend/02) : test joué **en live et filmé** via `mb record`, navigation démonstrative (`mb move` = mousemove, highlight outline, marqueur de chapitre 3 s), audits console/liens/images/responsive, puis **rapport HTML auto-suffisant** (screenshots base64) partageable à un non-tech. Portage **iso 1:1** de la recette QA de Shubham Sharma (`playwright-cli` → `mb`, **Playwright interdit** par la règle ulk). Table de correspondance commande-par-commande dans l'agent. Outputs : `docs/audits/walkthrough-<name>-YYYYMMDD.{html,webm}`.
- **`.goreleaser.yaml`** — releases Homebrew automatisées (`-X .../cmd.version={{.Version}}` injecté au build → la version = le tag git).
- **Vague v7 (backlog)** — cartes multi-llm v2, gcp/vertex, agents-v2 + note GCC.

## [6.1.0] — 2026-06-12

### Removed

- **Archivage du roster 93 → 77 agents** (2026-06-09, epic consolidation-maturité v7) — 21 agents déplacés dans `framework/agents/_archived/` (traîne morte). Fusions : `picsou` (56) = ex-killbill + ex-picsou (26) ; `benjamin` (64) absorbe ex-rodin (46). Rapports : `docs/audits/archivage-roster-2026-06-09.md` + `archivage-justifications-2026-06-09.md`.

### Fixed

- **Propagation de l'archivage (remédiation audit sargeras 2026-06-09)** — le compte d'agents et le routage avaient dérivé du registre (seul `registry.json`/`registry.md` était à jour) :
  - Comptes d'agents alignés sur `registry.json` (77) : `CLAUDE.md`, `framework/agents/CLAUDE.md`, `README.md`, `AGENTS.md`, `GEMINI.md`, site (`BaseLayout`, `docs`, `pantheon`, `ia`), `model-policy.md`, `credits-manual.json`, portail releases.
  - Garde-fou : `ulk agents stats` réconcilie désormais 6 cibles (ajout `GEMINI.md` + `README.md`) ; nouveau test Go `TestReconcileTargetsMatchRegistry` échoue en cas de drift.
  - Routage `_shared/*.md` purgé des 16 agents archivés (remap killbill/cutkiller→picsou, rodin→benjamin, obsidian-vault→lovecraft, friday→shuri) ; chaîne de délégation vault réparée.
  - Config site purgée : `sphere-mapping.ts` (21 mappings morts + 2 remaps) et `agent-icons.ts` (18 icônes mortes).
- **Gate de test rétabli** (`scripts/hooks/pre-push`) — remplace le `test.yml` supprimé le 2026-06-04 : `go test` + `node --test` (generators, golden, core, status-board) avant chaque push.
- **4 tests rouges réparés** : `cheatheet.test.mjs` (génère les `.agent.yaml` gitignorés avant assert), `status-board/exporter.test.js` (fixtures déterministes au lieu du repo live), script `test` de `@ulk/status-board` (glob cwd-robuste).

### Changed

- **Audit Fable 5 du roster — clos** (2026-06-10) — étapes 3 et 5 tranchées par analyse : `effort: xhigh` frontmatter **conservé** (la règle Fable 5 « high défaut » vise l'effort de session ; les agents opus restent sur Opus 4.8) · thor/loki **restent `opus`** (bascule fable = condition de réouverture : bench mesuré ou prix ÷ 2). Carte `2026-06-10-task-fable-5-agent-audit` → done.

- **Audit Fable 5 du roster — passe exécutée** (2026-06-10) — durabilité run #3 (`docs/audits/durability-2026-06-10.md` : 0 SUNSET-NOW, file WATCH réduite à godspeed+xavier par l'archivage, gandalf seul SUNSET-CANDIDATE) · allègement : verdict « défaut OK » (marqueurs = labels de sévérité, pas d'instructions) · scan reasoning_extraction : 0 occurrence non-vendorée · règles runs longs câblées dans thor (74), loki (75) et `managed-agents-protocol.md` § 3bis · invariant « une leçon = un fichier vault » dans `memory-protocol.md`. Restent ouverts : benchs effort xhigh et thor/loki fable (carte en `wip`).

- **Adaptation prompts Fable 5** (2026-06-10) — règles canoniques dans `model-policy.md` § *Adaptation des prompts à Fable 5* : alléger avant de réinstruire · `effort` comme réglage principal · piège `reasoning_extraction` (« explique ton raisonnement » → refus + fallback Opus 4.8 ; scan : 1 occurrence vendorée Figma, flaguée) · règles runs longs (claim-audit contre résultats d'outils, rappel autonomie, timeouts longs) · leçons mémoire 1 fichier/run. Nouveau bloc `base-rules.md` § *Frontières — diagnostic ≠ action* (hérité par tous les agents ; anti-suringénierie et brevity y existaient déjà). Chantier roster : `docs/backlog/2026-06-10-task-fable-5-agent-audit/CARD.md` (fusionné avec kata durabilité run #3).

- **Intégration Claude Fable 5** (sortie 2026-06-09) — Fable 5 (`claude-fable-5`, classe Mythos) est un **nouveau tier au-dessus d'Opus** ($10/$50 par MTok, 2× Opus 4.8 ; contexte 1M ; surface API identique à Opus 4.8 sauf `thinking: {type: "disabled"}` explicite → 400). L'alias `opus` continue de résoudre vers `claude-opus-4-8` — **aucun agent ne bascule**. Politique : `fable` est **session-only** (`/model fable`), pas d'attribution frontmatter sans mesure coût/gain ; candidats à évaluer au kata durabilité run #3 (thor 74, loki 75). Mythos 5 (safeguards levés, Project Glasswing) : pas d'accès API public, hors périmètre. Mises à jour :
  - `_shared/model-policy.md` — alias `fable`, critères « `model: fable` — quand ? », trigger kata run #3.
  - `CLAUDE.md`, `GEMINI.md`, `_shared/multi-provider-protocol.md` — ligne `fable` dans les tables de mapping (fallback top tier chez Codex/Gemini/Mistral).
  - `agents-authoring.md`, `framework/agents/CLAUDE.md` — règle de gouvernance frontmatter.

- **Alignement Claude Opus 4.8** (sortie 2026-05-28, Claude Code 2.1.154) — les alias relatifs `opus`/`sonnet`/`haiku` résolvent automatiquement vers 4.8, aucune modification d'agent requise. Mises à jour documentaires :
  - `_shared/model-policy.md`, `agents-authoring.md` — le défaut effort Opus passe de `xhigh` (4.7) à `high` (4.8) ; ulk **conserve `effort: xhigh`** sur tous les agents opus, désormais comme **surcharge délibérée au-dessus du défaut** (et non plus alignement sur le défaut).
  - `CLAUDE.md`, `GEMINI.md`, `_shared/multi-provider-protocol.md`, `README.md` — table de mapping modèles → `claude-opus-4-8` ; ajout note fast mode (2× rate / 2,5× vitesse, 3× moins cher que sur modèles précédents).
  - `_shared/context-hygiene-protocol.md` (Règle 5) — nuance : la Messages API accepte des entrées `system` mid-task → injection de contexte par les orchestrateurs cache-safe (changer modèle/MCP reste un cache miss).
  - `_shared/verify-protocol.md` — note honnêteté Opus 4.8 (~4× moins de défauts laissés passer) ; le filet `/ulk:verify` reste obligatoire.
  - `docs/site-docs/{token-economy,reference}.md`, `session-defaults` skill + `install-reference.md` — défaut effort + mentions 1M context rendues version-agnostiques (4.7/4.8).
- **Dynamic Workflows** (`native-features.md`) — documentation de la feature native research-preview (orchestration de dizaines–centaines de sous-agents, Enterprise/Team/Max) et de son positionnement vs bruce (25) / blackemperor (18). À surveiller, pas d'intégration tant que gated par plan + preview. `/simplify` mis à jour (cleanup-only + applique les fixes depuis 2.1.154).

### Added

- **Durabilité des agents — amplificateur vs compensateur** (cadre *See, Act, Correct*, O. Wulveryck, 2026-06-04) — nouvel axe de classification du roster qui répond à *« cet agent sera-t-il plus ou moins utile quand le modèle sera 2× plus intelligent ? »*.
  - `_shared/model-policy.md` § Durabilité — rubrique : **amplificateur** (exploite une capacité que le modèle fait mieux en progressant → `KEEP`), **compensateur** (contourne une limite actuelle — budget tokens, oubli, introspection runtime → dette transitoire, `sunset_when` obligatoire), **mixed** (cœur durable + coque compensatoire).
  - Frontmatter agents — champs `durability:` / `sunset_when:` appliqués à l'ensemble du roster ; tout `compensatory` DOIT déclarer une condition d'invalidation.
  - `docs/audits/durability-2026-06-05.md` — premier audit (baseline) : **90 amplificateurs / 4 mixed / 4 compensateurs** (92 % durables). 2 candidats au sunset (gandalf 34, code-graph 63), invalidés par le même basculement : contexte large + bon marché avec introspection runtime native.
  - Câblage : revue semestrielle + **rejouer l'audit à chaque sortie de modèle** (kata `2026-06-05-kata-agent-durability-audit`) — une sortie de modèle est l'événement d'invalidation réel de la dette compensatoire.
  - Hygiène pré-release : dédup des clés `durability`, dégraissage de la coque compensatoire des 8 agents de dette, regen registry + golden.
- **Mécanisme anti-données-hardcodées (3 couches + agent)** — détecte secrets/tokens, config env-spécifique (URLs/IPs), magic numbers et PII/fake data.
  - `scripts/hooks/hardcode-check.sh` — hook pre-commit strict (POSIX, 0 dépendance), bypass ligne via `# nocheck` / `# hardcode-ok`. Câblé dans `scripts/hooks/pre-commit` (dispatcher Biome → hardcode).
  - `framework/community-skills/hardcode-audit/` — skill `/hardcode-audit` (scan), `:fix` (migration `.env` + constantes nommées), `:install` (hook).
  - `framework/agents/audit/72-hardcode.md` — agent d'audit dédié (#72), rapport `docs/audits/hardcode-<date>.md`, mode `--fix` AI-powered.
  - `2b3` (08) Phase 4.6.4 — scan config env + PII sur le diff de session (réutilise le hook si présent).

## [6.0.2] — 2026-05-27

### Added

- **LLM local (apfel + ollama)** — pattern sonde+guard intégré à 6 orchestrateurs (sargeras, ed209, robocop, blackemperor…) pour les micro-tâches gratuites (classification TODO, breakdown) ; flag `caveman:true` sur les agents concernés. Protocole : `_shared/local-llm-protocol.md`.
- **CREDITS.md auto-généré** (`generate-credits.cjs`) + page `/credits` du site data-driven (`site/src/data/credits.json`).

### Fixed

- **`ulk self-update --check`** — normalisation du préfixe `v` dans la comparaison de versions.

### Removed

- **vllm-mlx** — serveur d'inférence locale expérimental opt-in retiré.

## [6.0.1] — 2026-05-25

### Fixed

- **C1 — Troncature UTF-8 rune-safe** (`framework/cli/cmd/export.go`) — `buildAgentsMD` tronquait les descriptions/invocations au byte, produisant `U+FFFD` sur les chaînes accentuées (ex: `frodo` — « audit générationnel »). Remplacé par `[]rune(s)[:n]` sur les deux troncatures (descriptions > 90 chars, invocations > 40 chars). Ajout de 3 tests unitaires vérifiant `utf8.ValidString` sur des strings accentuées.
- **C2 — Idempotence `ulk export`** (`framework/cli/cmd/export.go`) — `ulk export --target codex|gemini` écrasait `AGENTS.md` / `GEMINI.md` maintenus manuellement (contenu enrichi perdu). Option B retenue : `exportCodex` et `exportGemini` skippent désormais ces fichiers et affichent un message informatif. Périmètre export = sous-agents `.gemini/agents/` et `.vibe/agents/` uniquement. Invariant d'idempotence (Principe 7 de `multi-provider-protocol.md`) restauré.

### Added

- **W1 — `.vibe/agents/verify.toml`** — agent `verify` portés côté Mistral Vibe (modèle `mistral-small-3-1`), portant la matrice 3 dimensions (completeness × correctness × coherence) depuis `.gemini/agents/verify.md`. Parité Gemini 6 ↔ Mistral 6 agents atteinte.

## [6.0.0] — 2026-05-25

### Added

- **Multi-LLM support** — ulk est désormais portable vers trois CLI IA alternatives via `ulk export` :
  - **`AGENTS.md`** — contexte ulk pour OpenAI Codex CLI + Mistral Vibe (93 agents groupés par catégorie, 17 KB, dans la limite 32 KiB Codex)
  - **`GEMINI.md`** — contexte pour Google Gemini CLI avec 6 sub-agents dans `.gemini/agents/` (bruce · godspeed · sargeras · 2b3 · task-runner · verify)
  - **`.vibe/agents/`** — 5 configurations TOML pour Mistral Vibe (bruce · godspeed · sargeras · 2b3 · task-runner) avec mapping modèle `mistral-medium-3-5` / `mistral-small-3-1` / `mistral-nemo` *(verify ajouté en v6.0.1)*
  - **`ulk export --target codex|gemini|mistral|all`** — commande CLI Go qui régénère les fichiers de contexte depuis `registry.json` ; options `--output <dir>` et `--dry-run`
  - **`framework/agents/_shared/multi-provider-protocol.md`** — protocole canonique multi-provider : mapping outils (Read→read_file, Task→remote agents…), mapping modèles, limitations par plateforme, format sub-agent Gemini, format TOML Mistral

### Added

- **`/ulk:verify` (agent 65)** — spec ↔ code conformance, matrice 3 dimensions (completeness × correctness × coherence) × 3 sévérités (CRITICAL/WARNING/SUGGESTION) ; pipeline 6 étapes ; graceful degradation selon sections présentes dans la carte ; rapport `docs/audits/verify-<slug>-<date>.md` ; exit codes `0` (clean) / `1` (CRITICAL — bloque archive) / `2` (carte introuvable). Mode `faru` (carte unique) + mode `obsidian` legacy supportés. Inspiré du workflow `/opsx:verify` d'OpenSpec (Fission-AI, MIT).
- **`_shared/verify-protocol.md`** — protocole canonique : matrice, sévérités, gradient de vérification (tasks seul → +requirements → +design), heuristiques anti-faux-positifs, anti-patterns interdits, câblage agents.
- **2b3 (08) Phase 4.7 — Verify Matrix** — non-bloquant ; détecte les cartes Faru touchées dans la session, run `/ulk:verify` sur chacune, agrège les findings ; rapport `docs/audits/verify-*.md`.
- **Bruce (25) Phase 5.0 — Verify pre-audit** — bloque les audits coûteux (sargeras/ed209/perf) si CRITICAL trouvé sur les cartes complétées de la session ; bypass possible avec trailer `⚠️ verify-bypassed:<slugs>` en Phase 7.
- **Task-runner (04) Phase 3.1.5 — Pre-done verify gate** — bloque transition `wip → done` si CRITICAL ; override possible avec trailer `verify-overridden:<slug>` + motif requis.
- **`base-rules.md` § Sélection ambiguë** — `AskUserQuestion` obligatoire quand ≥ 2 candidats et le contexte ne tranche pas (carte, branche, environnement…). Interdit aux agents l'auto-sélection silencieuse (« le plus récent », « le premier »…). Inspiré d'OpenSpec.
- **`base-rules.md` § Dégradation gracieuse** — continuer avec les artefacts présents, noter explicitement les checks sautés, ne jamais planter sur champ manquant (sauf minimum vital absent). Règle de tendance : en cas de doute, **SUGGESTION > WARNING > CRITICAL**.
- **`generate-commands.cjs` adapter pattern** — refactor en pattern adapter pour permettre l'émission vers d'autres outils que Claude Code (Cursor, Codex, Windsurf…) sans toucher au générateur central. Architecture : `lib/parse-agent.cjs` (parser .md → `CommandContent` tool-agnostique) + `adapters/<tool>.cjs` (implémentent `toolId`, `getOutputRoot()`, `getFilePath()`, `formatFile()`). Adapter `claude.cjs` (default, passthrough verbatim — comportement historique préservé) + adapter `cursor.cjs` (proof-of-concept, output gitignored). Usage : `node framework/cheatheet/generate-commands.cjs --target=claude,cursor`. Inspiré de `src/core/command-generation/` d'OpenSpec.

### Changed

- **Total agents** : 87 → 88 (Verify ajouté en `framework/agents/session/65-verify.md`).
- **Prochain numéro d'agent** : 65 → 66 (`CLAUDE.md` + `.claude/rules/agents-authoring.md`).
- **`base-rules.md`** : 8 → 10 règles absolues (ajout *Ne jamais auto-sélectionner sur ambiguïté* + *Graceful degradation*).

## [5.2.0] - 2026-05-18

### Added

- **Faru** promu mode documentaire par défaut — *une spec = un dossier = un `CARD.md`* dans `docs/backlog/` ; `faru.config.json` ajouté ; migration `docs/07-spec/` + `docs/todo.md` → cartes faru
- **TUI Mole-style** — `ulk` bare ouvre un menu interactif (launcher) ; panels Bubble Tea viewport pour toutes les commandes display ; sortie styled Catppuccin Mocha sur toutes les sous-commandes
- **Skill `/session-defaults`** (`--with-session-defaults`) — écrit `CLAUDE_CODE_DISABLE_1M_CONTEXT=1` + `CLAUDE_AUTOCOMPACT_PCT_OVERRIDE=80` dans `~/.claude/settings.json` ; désactive contexte 1M Opus 4.7, force compact à 80%
- **Token economy** — règle 5 session lock (invalide cache prefix) + règle PDF (`pdftotext` > `Read`) + règle Task Delegation (Haiku/Sonnet/Opus selon complexité sous-tâche) ; `/effort per-prompt` sur `framework/agents/_shared/`
- **Caveman auto-activation** sur 4 agents : godspeed (00), 2b3 (08), gandalf (34), ci-guard (54) — mode output télégraphique activé par frontmatter `caveman: true`
- **`ulk install` didactique** — couche pédagogique sur 4 surfaces (splash, progress, résultats, wizarddrilldown) ; distinction outils déjà présents / n/a OS / échec avec recette
- **Skills externalisées** — remplacement des skills bundlées par des sources externes vérifiées (`framework/skills-sources.json`) ; skills rogertinch UX & game-design + wire 6 agents (ux-movement-design, laws-of-ux-design, lang-game-design)
- **`accountability-report.sh --read-coverage`** — rapport frère de l'audit trail (ratio doc loadable / doc effectivement lue)

### Fixed

- **`ulk self-update`** : extraction du binaire depuis l'archive `.tar.gz` avant installation (bug fonctionnel depuis 5.0.0 — binaire corrompu) ; warning explicite quand `checksums.txt` absent d'une release (CWE-345, auparavant skip silencieux)
- **TUI** : doctor RunPanel + skills list routing (`73323b7`) ; chemin absolu via `os.Executable()` dans le launcher (`074d897`)
- **Install** : persistance du répertoire source dans `~/.ulk/source-path` après install (`f9bcfee`) ; re-signature binaire ulk après build sur macOS Sequoia+ (`779d565`)
- **Caveman SKILL.md** : réécrit comme instructions directes — activation immédiate sans lecture préambule
- **Installer** : robustification des recettes d'install CLI pour 6 outils ; erreurs d'outils non-fatales (pip échoue → warning + continue)
- **CLI** : affichage version binaire dans le splash (pas la version sauvegardée)

### Changed

- **`docs/`** : suppression des préfixes numériques des dossiers ; réorganisation en `docs/guides/`, `docs/research/`, `docs/audits/`, `docs/backlog/`, `docs/_archive/`
- **`framework/agents/audit/62-frodo.md`** : ajout `context_budget: 20000`

### Security

- **`selfupdate.go`** : warning `os.Stderr` explicite quand `checksums.txt` absent → SHA256 skip visible (CWE-345, HIGH-3 ED-209 v5.2.0) ; `extractBinary()` ajouté — goreleaser tar.gz extrait avant écriture
- Skills sources : HIGH-1 (pin SHA/commit sur `npx skills add`) + HIGH-2 (SHA256 tarball obscura/curl.md) documentés comme known issues → hotfix v5.2.1 sous 14j
- PII dans `read-coverage.jsonl` : chemins `.ssh`/`.aws`/`.env` sans denylist → MEDIUM-1, hotfix v5.2.1

## [5.0.0] - 2026-05-14

### Breaking Changes

- **`WebFetch` supprimé des `tools:` de tous les agents** — les 7 agents qui utilisaient `WebFetch` dans leur frontmatter ont migré vers `curl.md <url>` dans le corps. Agents tiers qui référencent ces agents par leur `tools:` doivent mettre à jour leurs attentes.
- **`mb` (mini-browser) requis par défaut** — `./install.sh` nu installe désormais mb (`npm install -g @runablehq/mini-browser`) ; ajouter `--without-mb` si non souhaité. Bootstrap Chrome requis une fois par machine : `mb-start-chrome`.
- **`curl.md` requis par défaut** — `./install.sh` installe curl.md ; premier réflexe pour toute consultation URL dans les agents (remplace `WebFetch` et `defuddle parse <url>`).

### Added

- **`ulk clean`** — commande CLI pour supprimer les fichiers orphelins (agents/skills/commands renommés ou supprimés) ; `--dry-run` pour prévisualiser sans supprimer ; `--source <dir>` pour override
- **Context Manifest** — frontmatter étendu `context_budget`, `loads_skills`, `loads_mcps`, `loads_files`, `mcp_cap_strategy` sur 7 agents orchestrateurs (bruce, sargeras, task-runner, blackemperor, godspeed, frodo, lovecraft)
- **Biome** configuré sur `framework/packages/` + `framework/cheatheet/` + `framework/tools/`
- **Validation frontmatter CI** — step dédié dans `test-agents.yml` vérifie tous les agents numérotés ; `invocation:` présent sur 100% des 87 agents

### Changed

- **curl.md** promu `required` + activé par défaut (était opt-in) ; `defuddle` rétrogradé à `fallback`
- **mb / mini-browser** promu `required` + activé par défaut ; règle de routage : *interactif* → mb, *one-shot visuel/PDF* → shot-scraper, *scraping parallèle* → Obscura, *texte URL* → curl.md
- **Tous les agents** : corps WebFetch → curl.md migré (P0→P3, 25+ agents mis à jour)
- **Bruce (25)** : Banner Mode + Triple Questioning extraits vers `_shared/banner-mode-protocol.md` + `_shared/triple-questioning.md` (−228L)
- **`invocation:`** ajouté ou normalisé sur tous les agents sans exception (100% conformité)

### Fixed

- CI P0 : `install_helpers_test.go::registeredCmd()` ne déclarait pas `--with-mini-browser` → `TestParseInstallFlagsDefaults` + `TestParseInstallFlagsBoolsPropagate` en échec depuis PR #165
- `framework/agents/audit/26-picsou.md:565,621` — références stale `WebSearch` dans le corps après suppression du `tools:` (commit 41d76e6)
- `ExternalModule.Install()` : erreurs d'outils non fatales — pip échoue → warning + continue (plus de blocage install)
- Sentinel : `SENTINEL_BYPASS=1` en préfixe inline ignoré ; faux positifs hors projets ulk

### Security

- Audit OWASP ED-209 : **8.0/10** — 0 finding CRITIQUE, 0 path traversal, 0 injection shell
- `ulk clean` : pas de path traversal (allowlist `isUlkSkill` + `os.ReadDir` mono-segment)
- Connu (`selfupdate.go:104`) : remplacement binaire écrit le `.tar.gz` brut au lieu du binaire extrait — SHA256 vérifié donc non-exploitable, mais `ulk update` fonctionnellement cassé → correctif prévu en 5.0.1
- Connu : `catalog.go:152,183` — npm `@latest` sans pin pour caveman-shrink + mini-browser → recommandation : pin vers une version mineure stable

## [4.3.0] - 2026-05-14

### Added

- **Agents #61–64** : Mathieu (61, senior product strategist), Frodo (62, audit générationnel 5 cohortes), Jean-Claude (63, agent support virtuel GitHub/Linear), Benjamin (64, devil's advocate & DD lens)
- **Application macOS native** (`apps/macos/Ulk/`) — SwiftUI + Swift Package Manager ; CI workflows `macos-app.yml` + `macos-release.yml`
- **install.sh → wrapper Go** (`install.sh` délègue à `ulk install` ; binaire compilé à la demande ; 75 → 110+ tests Go)
- **Managed Agents** (`framework/managed-agents/`) — sessions cloud sans machine locale ; 102 `.agent.yaml` générés ; agents portés : ed209, sargeras, 2b3, ci-guard, lovecraft ; `ulk ma <agent> "<prompt>"`
- **Auto Dream** (`framework/tools/hooks/auto-dream.sh`) — consolidation mémoire REM-style (merge doublons, normalise horodatages, archive obsolètes, reconstruit MOC) ; hook SessionStart ; sandbox scoped-write
- **curl.md** — adopté en base (required) comme premier réflexe URL→Markdown ; `--with-curl-md` activé par défaut
- **mb / mini-browser** — adopté en base (required) comme CLI navigateur primaire pour agents ; `--with-mini-browser` activé par défaut ; `mb go/text/shot/snap/fill/click/record/audit`
- **Obscura** (`--with-obscura`) — headless browser Rust ; scraping JS, multi-URL parallèle, serveur CDP ; 85 ms page load vs ~500 ms Chrome
- **Shot-scraper** — activé par défaut (`enabledByDefault: true`) ; remplace `mcp__chrome-devtools__*`
- **caveman-shrink MCP proxy** (`--with-caveman-shrink`) — compresse descriptions MCP tools/list ; −60% cache write (~$10–25/mois)
- **skill /tech-debt-audit** (`--with-tech-debt-skill`) — audit dette technique file:line, 9 dimensions, `TECH_DEBT_AUDIT.md`
- **Skill SKILL.md agentskills.io spec** — toutes les skills conformes à la spécification agentskills.io
- **Context Mode** (`--with-context-mode`) — hook PostToolUse SQLite ; stocke outputs > 2K tokens ; économie −$8 à −$24/mois
- **Accountability** (`--with-accountability`) — audit trail mutations (Edit/Write/Bash) → `.ulk-reports/accountability.jsonl`
- **Sentinel** (`--with-sentinel`) — cascade xavier+ed209 pre-push, killbill+ed209 pre-deploy
- **Bruce Banner Mode** (ULK-258) — triple questionnement pourquoi/risques/impact, vérification livrables 4 critères, activation sur signaux critiques

### Changed

- **install.sh** : de 6 lignes (wrapper Bash pur) à 15 lignes (compilation Go conditionnelle + dispatch commandes)
- **Agent count** : 80 → 87 agents enregistrés
- **`framework/cli/`** : factorisation 2.5K Bash → 43 modules Go typés ; `install.sh` 1122 → 7 lignes puis 15 lignes après ajout dispatch
- **CI** : matrix Go multiplateforme renforcée ; couverture ≥ 90% ; diagnostic verbose ; runner `macos-15` (Xcode 16)
- **Faru** : mode `coexist` auto-détecté si `docs/backlog/` existe ; config consolidée `.faru`

### Fixed

- CI rouge depuis PR#165 : `with-mini-browser` absent de `registeredCmd()` mock → `TestParseInstallFlagsDefaults` + `TestParseInstallFlagsBoolsPropagate`
- `ExternalModule.Install()` erreurs outil non fatales — pip échoue → warning + `ToolOutcome{Status:"failed"}`, install continue
- Sentinel : `SENTINEL_BYPASS=1` ignoré en préfixe inline ; faux positifs hors projets ulk
- Faru : compatibilité agents — spec alignment + agents wiring

## [4.2.0] - 2026-04-27

### Added

- **CLI Go natif** (`framework/cli/`) — binaire `ulk` multiplateforme (darwin/linux × arm64/amd64) :
  - Commandes : `install`, `update`, `uninstall`, `status`, `verify`, `check`
  - TUI bubbletea : wizard sélecteur de modules + barre de progression
  - Distribution goreleaser + homebrew tap (`brew install izo/tap/ulk`)
  - 75 tests unitaires Go ≥ 90% coverage
- **Epic Maturité & Stabilité Phase 4** (ULK-181→188) :
  - Framework golden files agents (`framework/tests/agents/` — 21+ agents testés, CI `test-agents.yml`)
  - Hook PreToolUse token estimator + skill `killbill api-budget` + alerte coût pré-audit Bruce
  - Mode First Run Bruce (5 agents restreints, `bruce unlock`) + commandes verbes métier (`audit code`, `audit security`, `budget`)
- **Portabilité & Communauté** (ULK-189→193) :
  - Guide portabilité Cursor/Aider/Codex (`docs/guides/portability.md`)
  - `CONTRIBUTING.md` reécrit + template issue "agent en 5 min"
  - Flag `--audit-only` dans `install.sh` → `.ulk-reports/audit-<ts>.json`
  - CI matrix multiplateforme `ubuntu-latest` + `macos-latest` (Go)
  - Schémas JSON structurés : `report-sargeras.json` + `report-ed209.json`
- **Skills community** (ULK-194→195) :
  - `logo-generator` (op7418, MIT) — SVG+PNG via Gemini API — opt-in `--with-logo-generator-skill`
  - `architecture-diagram` (Cocoon-AI, MIT) — HTML+SVG self-contained, $0 — bundlé par défaut
- **Agents #52–60** : ED-209 (audit sécu OWASP), Routine (cloud routines), CI Guard (auto-fix CI), Context Audit, Killbill (cost killer), Xavier (context vérificateur), Stark (designer en chef), Alex (musitech), Agathe (DA)
- **Site Astro** — pages `/skills`, `/cli`, `/ia` (apfel/vision/ollama) ; page `/agents` restructurée (majeurs ↑, VPS ↓)
- **Chaîne CMS migration** : Tony (Phase 1bis) → Ranma → Stark — analyse SPIP/WordPress/Kirby/Drupal automatique

### Changed

- **`docs/spec.md`** v4.1.0 → v4.2.0 : 10 drifts corrigés (82 agents, structure `framework/**`, 11 subagents, 36 _shared, 13 schemas, 50 CLIs, §5.6 CLI Go, agents #52-60)
- **`CLAUDE.md`** : 11 subagents (ajout tony/xavier/andreide/tools-checker) ; URL site → `ulk.regrets.app`
- **`install.sh`** : `--audit-only` flag ; wrapper mince vers `ulk install` si binaire Go disponible

## [4.1.0] - 2026-04-13

### Added

- **Figma Skills (7)** — Skills officiels Figma pour MCP, vendorisés depuis `github.com/figma/mcp-server-guide` :
  - `figma-use` — skill général Figma MCP (lecture, écriture, inspection)
  - `figma-implement-design` — implémenter un design Figma en code production
  - `figma-generate-library` — générer une design library complète (variables, composants, doc)
  - `figma-create-design-system-rules` — extraire les règles d'un design system existant
  - `figma-create-new-file` — créer un nouveau fichier Figma depuis Claude Code
  - `figma-generate-design` — générer des écrans Figma depuis une description
  - `figma-code-connect` — connecter des composants Figma au code source
- **`community-skills/figma/`** — 45 fichiers vendorisés (7 SKILL.md + 11 références + 9 wwds + 9 scripts JS + 9 autres)
- **`agents/_shared/figma-protocol.md`** — référence partagée : 15+ outils MCP, config, skills, workflow
- **`install.sh --with-figma-mcp`** — configure automatiquement le MCP server Figma (`https://mcp.figma.com/mcp`)
- **Agent `brique` (frontend/01)** — intègre le workflow figma-implement-design + design system rules
- **Agent `agamotto` (17)** — étend figma-protocol
- **Plugins officiels Anthropic** (v4.1.0 release) — délégation vers `feature-dev`, `code-simplifier`, `commit-commands`, `pr-review-toolkit`, `frontend-design`, `claude-md-management`, `claude-code-setup`

### Changed

- **`install.sh`** — Figma skills (7) installés par défaut au même titre que Swift (7) et Flutter (2)
- **`CLAUDE.md`**, **`README.md`**, **`site/`** — documentation mise à jour

## [4.0.1] - 2026-04-10

### Fixed

- **`generate-commands.cjs`** — l'alias de commande dérive désormais du champ `name:` du frontmatter (source de vérité) plutôt que du nom de fichier. Fallback sur `stripNumber(filename)` si absent — aucune régression.
- **`47-obsidian-doc.md` → `47-lovecraft.md`** — nom de fichier aligné sur `name: lovecraft` du frontmatter ; `/ulk:lovecraft` fonctionne désormais correctement.
- **`site/index.html`** — `agentFileMap` mis à jour avec le nouveau chemin `47-lovecraft.md`.
- **Version schizophrène** — `install.sh` lit désormais la version depuis `package.json` (source de vérité unique) au lieu du `VERSION="4.0.0"` hardcodé. `package.json` aligné sur `4.0.1`.
- **`install.sh` symlink crash** — `cp` échouait avec code 1 sur les subagents symlinked (macOS "identical file" error) + `set -e` tuait le script avant l'écriture de `.version`. Fix : `rm -f` avant `cp`.

## [4.0.0] - 2026-04-10

### Breaking Changes

- **`install.sh` interface redesigned** — Le script `install.sh` est réécrit en Bash pur. Les arguments et comportements changent :
  - `--check-tools` → remplacé par `--check` (l'ancien flag n'existe plus)
  - `--with-community-skills` → remplacé par `--with-addy-skills` (plus précis)
  - `--with-obsidian-skills` — nouveau flag, non présent en v3.x
- **Agent 47 renommé** : `obsidian-doc` → `lovecraft` — l'invocation `/ulk:obsidian-doc` ne fonctionne plus
- **Commande `uninstall.sh`** — reste fonctionnelle mais est désormais un wrapper ; utiliser `./install.sh --uninstall`

### Migration depuis v3.x

```bash
# Mettre à jour l'installation
git pull
./install.sh

# Si vous utilisiez --check-tools
./install.sh --check      # remplace --check-tools

# Si vous utilisiez /ulk:obsidian-doc
# Utiliser désormais :
/ulk:lovecraft
```

### Added

- **install.sh v5 — Pure Bash** — Installateur unifié zero-dépendance
  - `./install.sh` — installation avec rapport coloré (NO_COLOR aware)
  - `./install.sh --uninstall` — désinstallation (remplace `uninstall.sh`)
  - `./install.sh --check` — diagnostic CLI/Skills via `tools/cli-registry.json` (python3 natif, plus besoin de `jq`)
  - `./install.sh --verify` — 6 vérifications d'installation avec rapport pass/fail
  - `./install.sh --dry-run` — simulation sans modification
  - `./install.sh --with-teams/vps/addy-skills/memory-loop` — options d'installation
  - Wrappers rétrocompatibles : `uninstall.sh`, `tools/check-tools.sh`, `diagnostic-skills.sh`
  - `install-remote.sh` simplifié : download tarball + exécute `install.sh`

- **CLIG compliance** — Conformité clig.dev sur tous les scripts shell
  - Support `NO_COLOR`, `TERM=dumb`, non-TTY, `--no-color`
  - Flags `--help` / `-h` sur tous les scripts
  - Messages d'erreur sur stderr, codes de sortie cohérents
  - Usage standardisé `./script.sh [OPTIONS]`

- **Site refonte — Swiss International Style** — Réécriture complète de `site/index.html`
  - Layout split asymétrique 38/62 (colonne gauche sticky, colonne droite scrollable)
  - Palette navy `#02065D` + orange `#FF9A04` (référence CBC annual report)
  - 10 use cases numérotés et expandables (Alpine.js accordion)
  - Grille 71 agents avec filtres par catégorie et modal markdown
  - Terminal typing animation (3 lignes), cercles géométriques animés
  - Section Features 3 piliers, section Install "SHIP TODAY"
  - Mobile responsive (layout stack vertical < 768px)

- **Doc refonte** — Réécriture de la documentation
  - `README.md` réduit à 49 lignes (vitrine projet)
  - `docs/guide.md` — 3 workflows, FAQ, tips
  - `docs/reference.md` — 71+ agents par catégorie
  - `docs/adr.md` — 10 ADR (ADR-001 à ADR-010)
  - `docs/glossaire.md` — 32 termes et agents

### Changed

- `site/index.html` — Réécriture complète (Swiss design, Alpine.js, Tailwind CDN v3)
- `site/data/commands.json` — Version bump 4.0.0
- Alpine.js pinné à `@3.14.1` (était `@3.x.x`)
- `agentFileMap` complet avec chemins post-réorganisation (29 agents)
- Fetch `./data/commands.json` (relatif, compatible GitHub Pages subpath)

## [3.5.0] - 2026-03-22

### Added

- **CLI-first Architecture** — Migrate from MCP to CLI tools
  - New `tools/cli-registry.json`: Central registry of 24 CLI tools
  - New `tools/skills-registry.json`: Registry of 12 custom + 4 community skills
  - New `tools/check-tools.sh`: CLI & Skills diagnostic script (TUI consistent with install.sh)
  - New `agents/_shared/cli-tools-protocol.md`: Shared protocol (CLI > MCP)
  - JSON Schemas: `schemas/cli-registry.schema.json`, `schemas/skills-registry.schema.json`

- **Skills System** — 12 custom SKILL.md files in `skills/`
  - `cli-github`: Replaces GitHub MCP (gh CLI)
  - `cli-deploy-vercel`: Replaces Vercel MCP (vercel CLI)
  - `cli-neon`: Replaces Neon MCP (neonctl CLI)
  - `cli-docker`, `cli-spip`, `cli-asc`, `cli-figma`, `cli-shadcn`
  - `cli-pgcli`, `cli-pandoc`, `cli-productivity`, `ulk-find-skill`
  - Skills installed to `~/.claude/skills/ulk-*/` by install.sh

- **Community Skills** — Optional community skills via `--with-community-skills`
  - `frontend-design` (anthropics/skills)
  - `react-best-practices` (vercel-labs/agent-skills)
  - `find-skills` (vercel-labs/skills)

- **Installer enhancements**
  - `--check-tools`: Run CLI + Skills diagnostic only
  - `--with-community-skills`: Install recommended community skills
  - Skills auto-install during regular `./install.sh`
  - CLI diagnostic after installation (requires jq)

- **Site** — New "CLI & Skills" section on landing page
- **Tools category** in `site/data/commands.json` (check, list)

### Changed

- Agents now reference `_shared/cli-tools-protocol.md`: bruce, blackemperor, robocop, brigitte, 2b3, isaac, deploy:vercel, analyze:spip
- Each modified agent includes CLI tool sections with `command -v` verification
- Brigitte: MCP detection expanded to CLI-first with fallback
- `uninstall.sh`: Now cleans skills from `~/.claude/skills/ulk-*/`
- `install-remote.sh`: Now installs skills
- `diagnostic-skills.sh`: New section 9 for skills verification
- `README.md`: CLI Tools & Skills section added

### Notes

- MCP servers NOT removed — marked as fallback for services without viable CLI (Figma, Notion, Linear)
- `./install.sh` without arguments still works as before (backward compatible)
- Skills custom ulk prefixed `ulk-` to avoid naming conflicts

## [3.1.0] - 2026-02-07

### Added

- **Frontend Agent Family** (`agents/15-frontend/`) — New agent group
  - Regrouped 6 frontend agents (brique, frontend-qa, visual-auditor, backoffice-auditor, svg-analyzer, pencil-generator) into a dedicated family
  - New **Frontend Orchestrator** (`00-orchestrateur.md`) routes to the right sub-agent
  - New namespace: `/ulk:frontend:*` (backward compat: `/ulk:agents:*` still works)
  - Follows existing family pattern (10-analyze/, 11-deploy/, 12-test/)

- **Adaptive Brique Agent** — Pixel-perfect Figma/HTML conversion
  - **Phase 0: Automatic Stack Detection** — Detects React/Vue, Next/Nuxt, TypeScript, Tailwind
  - **Design System Rules** — JSON mapping Figma tokens to Tailwind/shadcn classes
  - 95-100% fidelity (vs 70-80% without rules)
  - New JSON Schema: `schemas/figma-design-system-rules.schema.json`
  - Documentation: `agents/15-frontend/design-system/README.md`
  - Generate rules via `/figma:create-design-system-rules`

- **macOS App Improvements** (`packages/apple/`)
  - Design Token system (`DesignTokens.swift`, `AppConstants.swift`)
  - Fixed Claude Code CLI detection (dynamic path resolution)
  - Dynamic agent loading with multi-source support
  - Native macOS styling improvements
  - Agent check-for-updates and pull-and-update support

### Changed

- Frontend agents moved from root `agents/` to `agents/15-frontend/`
- Install scripts now display Frontend category in stats
- `install-remote.sh` Usage section synchronized with `install.sh`

### Fixed

- Broken symlinks in `commands/agents/` after frontend regrouping
- Missing `commands/` directory structure (agents, analyze, deploy, test, frontend)
- `install-remote.sh` missing Frontend count in stats display

---

## [3.0.1] - 2026-02-06

### Fixed

- **Documentation**: Added missing `godspeed` agent to README files
- **Documentation**: Corrected `blackemperor` description in root README (4→5 modes)

---

## [3.0.0] - 2026-02-06

### Breaking Changes

- **Entry point renamed**: Bruce replaces Godspeed as the primary entry point (`/ulk:agents:bruce`)
- **Agent renamed**: C3PO → Bruce — the Viking dog becomes the main orchestrator
- **Godspeed demoted**: Now a diagnostic sub-agent called by Bruce automatically
- **Agent consolidation**: Niche agents removed, unified agents introduced

### Migration depuis v2.x

```bash
# Mettre à jour l'installation
git pull
./install.sh

# L'agent d'entrée change
# Avant (v2.x) :
/ulk:agents:godspeed   # ou /ulk:agents:c3po

# Après (v3.x) :
/ulk:agents:bruce      # nouveau point d'entrée principal

# Les agents supprimés/consolidés :
# - c3po.md → renommé bruce.md (symlink cassé à supprimer manuellement)
# - Agents niche supprimés : beetlejuice intégré dans bifrost
```

### Added

- **macOS App** (`packages/apple/`) — Complete SwiftUI macOS application
  - NavigationSplitView with sidebar agent browser (31 agents, unique SF Symbol icons)
  - Chat interface with Claude Code CLI integration
  - 3-panel layout: sidebar, file editor, repo browser
  - Multi-source agent loading: installed, repo, custom, bundled
  - Nord theme (dark/light), keyboard shortcuts, GitHub bar
  - XcodeGen workflow (`project.yml`)

- **New Agent: Astride (40)** — Snobisme de combat
  - Sarcastic code reviews with real-life advice wrapped in contempt
  - Consultant parody with genuinely excellent advice

- **New Agent: Backoffice Auditor (39)** — Back Office consistency
  - Next.js (App Router) + Shadcn UI expert
  - UX/UI coherence audit, standardization plans

- **New Agent: Beetlejuice (37)** — Markdown to Notion QA
  - Transforms Markdown test files into enriched Notion databases
  - Smart conversion: technical tasks → User Stories with emojis

- **New Agent: Marketing Maestro (36)** — Marketing orchestrator
  - CRO, copywriting, digital presence for showcase sites

- **New Agent: Visual Auditor (35)** — Chrome DevTools MCP audit
  - Screenshots, DOM/CSS analysis, visual performance (LCP/CLS/FCP)

- **Black Emperor mode: review** — Code completeness vs spec/prompt
  - Extracts requirements from spec, issues, prompts, or PRs
  - Generates completeness matrix (REQ-001, REQ-002...)
  - Effort estimation (T-shirt sizing) for gaps
  - Output: `docs/reviews/review-YYYYMMDD.md`

- **Agent Teams support** — Experimental collaborative mode
  - Multiple Claude instances working as a coordinated team
  - Shared mailbox, task list, and independent context windows
  - Supported by Bruce, Black Emperor, and other orchestrators

- **Boris Cherny Claude Code tips** integrated across all agents
  - Parallel work with git worktrees
  - Plan mode first, auto-fix patterns, self-improvement loop
  - Subagents, voice dictation, advanced prompting patterns

- **Status Board** (`packages/status-board/`) — Unified project dashboard
  - Things/Apple minimal design with Google Sans Flex font
  - Admin interface for repository management

- **Nova extension** (`extensions/Ulk-nova/`) — Claude Code extension for Panic Nova

- **JSON Schemas** (`schemas/`) — Cross-platform contracts (JS ↔ Swift)
  - `todo.schema.json`, `project.schema.json`, `dashboard.schema.json`

### Changed

- 11 agents downgraded from opus → sonnet (cost optimization)
- Model choice evaluation documented (`docs/evaluation-model-choice.md`)
- All agent references standardized across 41 agents
- Token usage optimized for shared tips/protocols
- Ghost agent references removed from all documentation

### Fixed

- **Installation audit**: 8 corrections to install procedure
  - Broken symlink `c3po.md` removed
  - Missing symlinks created: `bruce.md`, `astride.md`
  - 3 standalone files converted to symlinks (visual-auditor, beetlejuice, marketing-maestro)
  - Ghost commands fixed in `install-remote.sh`
  - Entry point updated in `install.sh` (godspeed → bruce)
- Site content consistency audit and fixes

---

## [2.1.1] - 2026-01-31

### Improved

- **Agent Black Emperor (30)** - Enhanced delivery orchestrator
  - Added **Phase 2.5: Documentation Organization** (conditional)
    - Triggers on major versions, 5+ docs files modified, or `--with-docs-cleanup` flag
    - Integrates `documentalist` agent for /docs folder maintenance
    - Validates frontmatter, reorganizes files, updates index, archives obsolete files
  - Added **CLAUDE.md update** in Phase 4
    - Now updates both README.md and CLAUDE.md
    - Verifies essential commands, architecture, workflow, and important notes
  - Updated agent orchestration table (added documentalist 2.5, brigitte 24, split 4a/4b)
  - Added `--with-docs-cleanup` command option
  - Enhanced final report with ORGANISATION DOCS and README & CLAUDE.md sections

### Fixed

- Image URLs corrected to use proper repository case (Ulk)
- Optimized images via ImgBot

---

## [2.1.0] - 2026-01-29

### Added

- **New Agent: SEO & GEO Auditor (32)** - Comprehensive SEO and AI optimization audit
  - Technical SEO: meta tags, sitemap.xml, robots.txt, canonical URLs, schema.org markup
  - On-page SEO: heading structure (H1-H6), content analysis, internal linking
  - Performance: Core Web Vitals integration, page speed analysis
  - GEO (Generative Engine Optimization): optimization for AI citations (ChatGPT, Claude, Perplexity)
    - Answer-first content structure
    - FAQ schema markup for AI extraction
    - E-E-A-T signals (Experience, Expertise, Authoritativeness, Trustworthiness)
    - Structured data for AI comprehension
  - Output: `docs/audits/audit-seo-YYYYMMDD.md`
  - GO/NO-GO checklist for launch readiness
  - Model: opus (complex multi-dimensional analysis)

- **New Agent: Pencil Page Generator (33)** - Next.js to Pencil file generator
  - Nicknamed "Jean-Marie" - methodical and exhaustive analyzer
  - Scans Next.js projects (App Router and Pages Router)
  - Detects all pages, layouts, and their hierarchy
  - Extracts design tokens from `globals.css` → `_tokens.pen`
  - Generates `.pen` files for each page with:
    - Layout imports (`_layouts/*.pen`)
    - shadcn/ui component references with props/variants
    - Visual structure preservation
  - Supports advanced routing:
    - Dynamic routes (`[id]`, `[...slug]`)
    - Route groups (`(marketing)`)
    - Parallel routes and intercepting routes
  - Commands: `scan`, `generate [page]`, `generate-all`, `sync-tokens`, `status`
  - Output: `design/` folder with organized .pen files
  - Model: opus (complex analysis and faithful generation)

### Updated

- `install.sh`: Added pencil-generator to usage examples
- `CLAUDE.md`: Added both agents to workflow examples and file structure
- `commands/README.md`: Added both agents to command reference table

---

## [2.0.0] - 2026-01-29

### Breaking Changes

- **Project renamed from Woodman to ulk**
  - All command prefixes changed: `/woodman:` and `/wm:` → `/ulk:`
  - Repository URL: `github.com/izo/ulk`
  - Installation command updated
  - All agent invocations now use `/ulk:` prefix exclusively

### Changed

- Renamed image files: `woodman.png` → `ulk.png`, `woodman-mini.png` → `ulk-mini.png`
- Updated all install scripts with new paths and branding
- Updated site with new branding and URLs
- Updated all 50+ agent markdown files with new invocations
- Updated CLAUDE.md, README.md with new project name

### Migration depuis v1.x (Woodman)

Les anciennes installations Woodman sont automatiquement nettoyées par le nouvel installateur.

```bash
# Désinstaller l'ancienne version (Woodman)
# Supprimer manuellement les anciennes commandes si elles existent :
rm -f ~/.claude/commands/woodman* ~/.claude/commands/wm*

# Installer ulk
curl -fsSL https://raw.githubusercontent.com/izo/ulk/main/install-remote.sh | bash

# Mettre à jour toutes les invocations dans vos projets
# Avant (v1.x) :
/woodman:agents:godspeed
/wm:agents:bruce

# Après (v2.x) :
/ulk:agents:godspeed
/ulk:agents:bruce
```

> Note: Les noms d'agents eux-mêmes n'ont pas changé, seul le préfixe `/ulk:` remplace `/woodman:` et `/wm:`.

---

## [1.14.0] - 2026-01-29

### Added

- **New Agent: Jobs (29)** - Apple implementation architect
  - Isaac's mandatory adjoint for native Apple implementation
  - Prerequisite: requires `docs/api/` generated by Isaac (refuses to start without it)
  - Multi-platform SwiftUI architecture: iOS, macOS, watchOS, tvOS, visionOS
  - Generates compilable Swift starter kit in `docs/apple-starter-kit/`
  - Package.swift with multi-target configuration
  - MVVM + @Observable pattern (iOS 17+) with fallback to ObservableObject
  - Conditional compilation with `#if os()` for platform-specific code
  - Services layer: APIClient, AuthService, TokenManager, KeychainManager
  - Interactive questionnaire: platforms, deployment targets, architecture, persistence, networking
  - Screen inventory matrix by platform with navigation patterns
  - Output: `docs/apple-starter-kit/`, `docs/apple-implementation-guide-*.md`, `docs/apple-roadmap-*.md`
  - Tasks with #SWIFT-NNN prefix, priorities P0/P1/P2
  - Model: opus (complex multi-platform architecture)

### Workflow

- **Isaac → Jobs pipeline**: Complete path from web project to native Apple app
  ```
  /ulk:agents:isaac → docs/api/
  /ulk:agents:jobs → docs/apple-starter-kit/
  ```

### Updated

- Site: Added isaac, jobs, svg-analyzer to commands.json
- Site: Added "App Apple native" workflow
- README: Added jobs agent and Isaac → Jobs workflow
- install.sh: Added isaac and jobs to usage examples

## [1.13.0] - 2026-01-28

### Added

- **New Agent: SVG Analyzer (28)** - React/Next.js project analysis and SVG mockup generation
  - Phase 1 - Analysis: Scans project, identifies all pages, layouts, and shadcn/ui components
  - Phase 2 - Generation: Generates SVG for each page via Shad2SVG API (localhost:3000)
  - Framework detection: Next.js App/Pages Router, Vite, Remix, Astro
  - Component tracing: follows custom components to shadcn/ui primitives
  - Substitution strategies for unsupported components (Dialog, Sheet, Select, etc.)
  - Output: `ANALYSE_PAGES.md` (component inventory) + `output/pages/*.svg` + `output/index.html` (preview gallery)
  - Shortcut: `/svg-analyzer` (in addition to `/ulk:agents:svg-analyzer`)
  - Model: opus (complex analysis and faithful code generation)

### Use Cases

- Generate visual mockups of existing React/Next.js projects
- Inventory all shadcn/ui components used across pages
- Create SVG previews for design reviews
- Document page layouts with ASCII art structures

## [1.12.0] - 2026-01-27

### Added

- **New Agent: Picsou (26)** - Hosting cost estimator
  - Scans project infrastructure: stack, database, storage, external services
  - Interactive questionnaire: traffic, users, geography, budget, constraints (GDPR, HA)
  - Resource matrix calculation: Hobby / Startup MVP / Production / Scale profiles
  - Multi-provider comparison: Vercel, Netlify, Cloudflare, Railway, Render, Fly.io, Hetzner, Scaleway, OVH
  - Managed DB comparison: Supabase, Neon, PlanetScale, Turso
  - Object storage comparison: Cloudflare R2, Backblaze B2, AWS S3
  - Decision matrix with weighted scoring (cost, simplicity, performance, scalability, GDPR, DevOps)
  - 12-month cost projection with growth scenarios
  - Hidden costs tracking: domain, SSL, monitoring, backups, emails, CI/CD
  - Special cases: static sites (free), GPU/ML projects, unpredictable traffic
  - Output: `docs/reports/estimation-couts-YYYYMMDD.md`
  - Model: opus (multi-dimensional analysis)

### Use Cases

- Estimate hosting costs before launching a project
- Compare providers for an existing infrastructure
- Budget planning for startups and PMEs
- GDPR-compliant hosting recommendations for European projects

## [1.11.0] - 2026-01-26

### Added

- **New Agent: Gybe (00)** - Entry point and dispatcher
  - Analyzes project state instantly (spec, todo, code, git, docs)
  - Detects project phase: New, Specified, Planned, In Progress, Advanced, Legacy, Ready to Ship
  - Suggests relevant agents based on context
  - Quick commands: `go`, `next`, `audit`, `fix`, `ship`, `sync`
  - Help system with all agents listed
  - Model: sonnet (fast diagnostic)

### Use Cases

- Start working on any project without knowing which agent to use
- Get instant project diagnostic
- Quick navigation to the right agent

## [1.10.0] - 2026-01-26

### Added

- **New Agent: Bruce (25)** - Product Manager orchestrator (formerly C3PO)
  - Transforms ideas into structured projects through conversational workflow
  - Orchestrates all agents: spec-writer → todo-generator → task-runner → audits → external-sync
  - Synchronizes with Notion (documentation) and Linear (tasks) at the end
  - Conversational personality inspired by the protocol droid
  - Phase-based workflow: Discovery → Specification → Planning → Implementation → Quality → External Sync → Finalization
  - Multiple modes: Assisted, Autonomous (Ralph Loop), Manual
  - Checkpoints and confirmations at each major step
  - Model: opus (complex orchestration and strategic decisions)

### Use Cases

- Start a new project from a vague idea
- Get guided through the entire development process
- Have a PM that orchestrates everything for you

## [1.9.2] - 2026-01-26

### Breaking Changes

- **Structure /docs standardisée** — Les rapports d'agents sont maintenant dans des sous-dossiers organisés (plus de fichiers à la racine de `docs/`)
  - `docs/audits/` — Tous les rapports d'audit
  - `docs/reports/` — Outputs orchestrateurs
  - `docs/imports/` — Imports externes (Notion)
  - `docs/communications/` — Outputs brigitte

### Migration depuis v1.9.1

```bash
# Créer les nouveaux sous-dossiers
mkdir -p docs/audits docs/reports docs/imports docs/communications

# Déplacer les anciens rapports
mv docs/audit-*.md docs/audits/ 2>/dev/null || true
mv docs/update-*.md docs/communications/ 2>/dev/null || true
mv docs/spec_notion.md docs/imports/ 2>/dev/null || true
mv docs/todo_notion.md docs/imports/ 2>/dev/null || true
mv docs/.notion-import-meta.json docs/imports/ 2>/dev/null || true
```

### Changed

- **BREAKING: Standardized /docs output structure** - All agent reports now go to organized subdirectories
  - `docs/audits/` - All audit reports (code, perf, a11y, shadcn, frontend, landing)
  - `docs/reports/` - Orchestrator outputs (pre-release, legacy-revival, simplifier, audit-summary)
  - `docs/imports/` - External imports (spec_notion, todo_notion, spec_landing)
  - `docs/communications/` - Brigitte outputs (update-YYYYMMDD)

### Fixed

- All commands in `commands/` are now symlinks to `agents/` (was 12 divergent copies)
- 12 agents updated to use new /docs structure

### Added

- `docs/00-structure.md` - Convention documentation for /docs organization

## [1.9.1] - 2026-01-26

### Added

- **New Agent: brigitte (24)** - Friendly communications for non-technical teams
  - Transforms commits, changelog, and code evolution into human-readable updates
  - Multiple output formats: email, Slack/Teams, weekly report, release notes
  - Zero jargon: explains "why" before "what" with everyday metaphors
  - Warm, celebratory tone that values the team's work
  - Automatically filters out internal technical details
  - Model: sonnet

### Use Cases

- Weekly team updates without technical jargon
- Client-facing release notes
- Internal newsletters
- Slack/Teams announcements
- Executive summaries

## [1.9.0] - 2026-01-26

### Added

- **New Agent: shadcn-auditor (23)** - Dedicated shadcn/ui audit for React/Next.js projects
  - Configuration audit: components.json, CSS variables, cn() utility, aliases
  - Imports/Usage audit: local imports vs direct Radix, variants, composition patterns
  - Theming audit: dark mode, CSS variables (20+), hardcoded colors detection
  - Accessibility audit: DialogTitle/Description, FormLabel, focus visible
  - Anti-patterns detection: reimplementations, incorrect cn() usage, inline CSS
  - Scoring system: 5 categories with 0-10 scale and severity levels
  - Generates detailed report: `docs/audit-shadcn-YYYYMMDD.md`
  - Updates spec.md and todo.md with #SHAD-XXX prefixed tasks
  - Model: sonnet (structured analysis)

### Documentation

- Updated `CLAUDE.md` with shadcn-auditor agent reference
- Updated `agents/CLAUDE.md` with agent in table and model distribution
- Added `commands/agents/shadcn-auditor.md` for global installation

### Technical Details

- Scope: React/Next.js only (shadcn/ui original)
- Non-destructive: audit only, no code modifications
- Output: scoring report with actionable corrections

## [1.8.0] - 2026-01-19

### Added

- **New Agent: notion-importer (21)** - Unidirectional Notion content extraction
  - Reads Notion master page with recursive link exploration
  - Extracts content from Notion databases (optional)
  - Generates `docs/spec_notion.md` (specifications, architecture, context)
  - Generates `docs/todo_notion.md` (prioritized tasks P0-P3)
  - Smart content categorization (spec vs tasks vs notes)
  - Tracks import metadata in `.notion-import-meta.json`
  - Configurable exploration depth (1-3 levels or unlimited)
  - Model: opus (complex content analysis)

### Use Cases

- **Project onboarding** from existing Notion workspace
- **Notion → Linear migration** (import then external-sync)
- **Backup/archive** of Notion content for offline access

### Documentation

- Updated `CLAUDE.md` with notion-importer workflow examples
- Updated `agents/CLAUDE.md` with agent capabilities and model distribution
- Updated `agents/README.md` and `commands/README.md` with new agent reference
- Added separation of responsibilities section distinguishing from external-sync (08)

### Technical Details

- Direction: Unidirectional (Notion → Local only)
- Output location: `/docs` with `_notion` suffix to avoid conflicts
- Different from external-sync: no bidirectional sync, focused on one-time extraction
- Requires MCP: `mcp__notion`

## [1.7.3] - 2026-01-19

### Fixed

- Remove shell operators from code-auditor causing security warnings

## [1.7.2] - 2026-01-18

### Fixed

- Fix agent invocation issues

## [1.7.1] - 2026-01-17

### Added

- Ralph Loop Integration

## [1.7.0] - 2026-01-17

### Changed

- Standardize agent report outputs across all agents

## [1.6.0] - 2026-01-17

### Added

- Orchestrator agents (audit-complet, legacy-revival, pre-release)

---

[3.1.0]: https://github.com/izo/ulk/compare/v3.0.1...v3.1.0
[3.0.1]: https://github.com/izo/ulk/compare/v3.0.0...v3.0.1
[3.0.0]: https://github.com/izo/ulk/compare/v2.1.1...v3.0.0
[2.1.1]: https://github.com/izo/ulk/compare/v2.1.0...v2.1.1
[2.1.0]: https://github.com/izo/ulk/compare/v2.0.0...v2.1.0
[2.0.0]: https://github.com/izo/ulk/compare/v1.14.0...v2.0.0
[1.14.0]: https://github.com/izo/ulk/compare/v1.13.0...v1.14.0
[1.13.0]: https://github.com/izo/ulk/compare/v1.12.0...v1.13.0
[1.12.0]: https://github.com/izo/ulk/compare/v1.11.0...v1.12.0
[1.11.0]: https://github.com/izo/ulk/compare/v1.10.0...v1.11.0
[1.10.0]: https://github.com/izo/ulk/compare/v1.9.2...v1.10.0
[1.9.2]: https://github.com/izo/ulk/compare/v1.9.1...v1.9.2
[1.9.1]: https://github.com/izo/ulk/compare/v1.9.0...v1.9.1
[1.9.0]: https://github.com/izo/ulk/compare/v1.8.0...v1.9.0
[1.8.0]: https://github.com/izo/ulk/compare/v1.7.3...v1.8.0
[1.7.3]: https://github.com/izo/ulk/compare/v1.7.2...v1.7.3
[1.7.2]: https://github.com/izo/ulk/compare/v1.7.1...v1.7.2
[1.7.1]: https://github.com/izo/ulk/compare/v1.7.0...v1.7.1
[1.7.0]: https://github.com/izo/ulk/compare/v1.6.0...v1.7.0
[1.6.0]: https://github.com/izo/ulk/releases/tag/v1.6.0
