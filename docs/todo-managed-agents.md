---
kanban-plugin: board
project: ulk — Managed Agents Integration
version: "0.1.0"
updated: 2026-04-27
generated-by: shuri (manual)
spec: docs/spec-managed-agents.md
priorities:
  P0: Critique — bloquant pour la phase
  P1: Élevée — valeur forte, intégration directe
  P2: Moyenne — à faire après P0/P1
  P3: Basse — nice to have / observation
efforts:
  XS: < 30min
  S: 1-2h
  M: 4-8h
  L: 1-2 jours
  XL: > 2 jours
prefixes:
  MA: Managed Agents (général)
  SPIKE: Spike d'évaluation
  TOOL: Tooling / générateur / install
  PORT: Portage d'un agent existant
  ROUT: Routines (intégration agent 53)
  MEM: Memory bridge (lovecraft + memory_store)
  SKILL: Skills upload pipeline
  DOC: Documentation
---

## Backlog

### Phase 0 — Spike (validation avant industrialisation)

- [ ] #SPIKE-MA-001 [P0] POC `ed209` en Managed Agents — créer manuellement un agent + environment + session via `ant` CLI ; injecter le prompt actuel d'ed209 (52) ; faire tourner sur le repo ulk lui-même ; mesurer durée + coût + qualité du rapport vs Claude Code ; livrable : `docs/research/spike-managed-agents-ed209.md` (ID agent, durée, coût $, comparaison rapport) #managed-agents #spike #effort-L
- [ ] #SPIKE-MA-002 [P0] POC `lovecraft memory capture` en Managed Agents — même exercice mais avec `memory_store` attaché ; vérifier que les écritures dans `/mnt/memory/<store>/` persistent ; livrable : `docs/research/spike-managed-agents-memory.md` #managed-agents #spike #memory #effort-L
- [ ] #SPIKE-MA-003 [P1] Test custom tool host-side (Pattern 9) — POC d'un agent qui appelle `gh pr create` via custom tool exécuté côté orchestrateur Node ; valider que le secret reste host-side ; livrable : `docs/research/spike-managed-agents-custom-tool.md` #managed-agents #spike #security #effort-M
- [ ] #SPIKE-MA-004 [P2] Bench coût Sonnet 4.6 vs Opus 4.7 sur `sargeras` — même prompt, même repo, mesurer `usage` SSE ; décider modèle par défaut (cf. décision ouverte §8.2 spec) ; livrable : `docs/research/spike-managed-agents-models.md` #managed-agents #spike #cost #effort-M

### Phase 1 — Tooling (générateur + install)

- [ ] #TOOL-MA-001 [P0] Installer `ant` CLI dans `install.sh` — détection OS + brew tap (macOS) / curl release (Linux) ; ajout flag `--with-managed-agents` ; doc dans `.claude/rules/install-reference.md` ; vérifier `xattr -d com.apple.quarantine` sur macOS #managed-agents #install #effort-M
- [ ] #TOOL-MA-002 [P0] Générateur `framework/cheatheet/generate-managed-agents.cjs` — lit `framework/agents/<category>/<name>.md`, extrait frontmatter + corps, produit `framework/managed-agents/<name>.agent.yaml` (champs : `name`, `model`, `system`, `tools`, `mcp_servers`, `skills`) ; respecte un nouveau frontmatter optionnel `managed-agents:` (model, tools whitelist, custom tools) ; idempotent #managed-agents #tooling #effort-L
- [ ] #TOOL-MA-003 [P0] Environments par défaut — créer `framework/managed-agents/_shared/environments/` avec 3 templates : `audit.environment.yaml` (unrestricted), `dev.environment.yaml` (package_managers_and_custom + GitHub allowed), `ci.environment.yaml` (restreint) ; doc `_shared/environments/README.md` #managed-agents #tooling #effort-S
- [ ] #TOOL-MA-004 [P0] Orchestrateur TypeScript template — `framework/managed-agents/_shared/orchestrator-template.ts` : ouvre stream SSE first, send kickoff, gère `agent.custom_tool_use` (Pattern 9), `requires_action`, terminaison propre (Pattern 5), reconnect avec dedup (Pattern 1) ; type-safe via `@anthropic-ai/sdk` ; commenté ligne à ligne #managed-agents #orchestrator #effort-L
- [ ] #TOOL-MA-005 [P0] `install.sh --with-managed-agents` end-to-end — installe ant + applique tous les `*.agent.yaml` et `*.environment.yaml` ; capture les IDs dans `.ulk/managed-agents/ids.json` (gitignored) ; idempotent (update via `--version` si déjà créé) ; output utilisateur lisible #managed-agents #install #effort-M
- [ ] #TOOL-MA-006 [P1] Audit-only mode — `ulk install --audit-only --with-managed-agents` simule sans créer (estime tokens system prompt × 5 agents, coût création agents/env, vault setup nécessaire) ; output JSON dans `.ulk-reports/ma-audit-<ts>.json` #managed-agents #install #audit #effort-M
- [ ] #TOOL-MA-007 [P1] Helper `ulk ma <agent> <prompt>` — CLI thin wrapper qui charge l'AGENT_ID depuis `ids.json`, crée une session, ouvre stream, affiche output text ; remplace le besoin d'écrire un orchestrateur custom pour des invocations one-off #managed-agents #cli #effort-M
- [ ] #TOOL-MA-008 [P2] Golden tests pour le générateur — `framework/tests/managed-agents/<agent>.golden.yaml` ; vérifie que `generate-managed-agents.cjs` produit le YAML attendu ; intégré au CI #managed-agents #tests #effort-M

### Phase 2 — Portage des 5 agents prioritaires

- [ ] #PORT-MA-001 [P0] Portage `ed209` (52) — security audit — frontmatter `managed-agents: {model: claude-sonnet-4-6, tools: [bash, read, grep, glob, web_fetch], custom_tools: []}` ; rapport écrit dans `/mnt/session/outputs/ed209-<ts>.md` ; orchestrateur `framework/managed-agents/orchestrators/ed209.ts` ; golden test sur output sample #managed-agents #portage #security #effort-M
- [ ] #PORT-MA-002 [P0] Portage `sargeras` (45) — 10-axis audit — même pattern qu'ed209, plus long → activer `task_budget: {type: tokens, total: 200000}` (beta `task-budgets-2026-03-13`) ; effort `high` ; golden test sur les 10 axes #managed-agents #portage #audit #effort-M
- [ ] #PORT-MA-003 [P1] Portage `lovecraft memory capture` (47) — attache `memory_store` du workspace ; lit `MEMORY.md` du repo monté, écrit dans `/mnt/memory/<store>/` ; orchestrateur capture les writes pour sync inverse vers `docs/_memory/` #managed-agents #portage #memory #effort-L
- [ ] #PORT-MA-004 [P1] Portage `2b3` (08) — daily checkpoint — needs `github_repository` resource (clone+push) ; custom tool `git_push` côté orchestrateur (token GitHub host-side) ; produit commit + push + update `docs/todo.md` #managed-agents #portage #checkpoint #effort-L
- [ ] #PORT-MA-005 [P1] Portage `ci-guard` (54) — CI auto-fix — trigger webhook `check_suite.completed` (handler GitHub Actions ou Vercel function, cf. décision §8.5 spec) ; clone repo + analyse logs CI + propose patch via PR ; custom tool `gh_pr_create` host-side #managed-agents #portage #ci #effort-XL
- [ ] #PORT-MA-006 [P2] Documenter pattern de portage — `framework/agents/_shared/managed-agents-protocol.md` à partir des 5 portages ; checklist (frontmatter, custom tools, env, golden test, orchestrateur) ; héritée par tous les agents portés ensuite #managed-agents #docs #effort-M

### Phase 3 — Routines (agent 53 émet sessions Managed Agents)

- [ ] #ROUT-MA-001 [P1] Mode `routine` agent 53 — quand l'agent crée une routine, propose Managed Agents si l'agent cible est dans `framework/managed-agents/` ; sinon fallback Claude Code routine #managed-agents #routines #agent-53 #effort-M
- [ ] #ROUT-MA-002 [P1] Trigger handlers — Lambda/Vercel function templates : `cron-daily.ts` (appelle `sessions.create`), `webhook-github.ts` (parse event, route vers agent) ; doc dans `framework/agents/_shared/routines-protocol.md` #managed-agents #routines #infra #effort-M
- [ ] #ROUT-MA-003 [P2] Migration routines existantes — pour chaque agent porté Phase 2 qui a déjà une routine (sargeras weekly, ed209 monthly, lovecraft daily, 2b3 daily) : remplacer la routine cron locale par un trigger Managed Agents ; rétrocompat via flag `routines.local: true` dans frontmatter #managed-agents #routines #migration #effort-L
- [ ] #ROUT-MA-004 [P3] Bascule vers cloud routines Anthropic natives — si/quand Anthropic propose des routines first-class (cron-as-a-service), déprécier les triggers GitHub Actions ; tracker l'évolution #managed-agents #routines #observe #effort-S

### Phase 4 — Memory bridge (lovecraft ↔ memory_store)

- [ ] #MEM-MA-001 [P1] `lovecraft memory sync` — nouvelle commande qui pousse `docs/_memory/<category>/` vers le memory_store du workspace (un fichier = un memory, path = chemin relatif) ; gère conflits via `precondition: content_sha256` (Pattern §managed-agents-memory) ; logs dans `.ulk-reports/memory-sync-<ts>.json` #managed-agents #memory #lovecraft #effort-M
- [ ] #MEM-MA-002 [P1] `lovecraft memory pull` — symétrique : tire le contenu du memory_store vers `docs/_memory/` ; détecte conflits ; PR auto si écart > N fichiers #managed-agents #memory #effort-M
- [ ] #MEM-MA-003 [P2] Audit + redact UI — `lovecraft memory audit` liste les memory_versions récentes (qui, quand, opération) ; `lovecraft memory redact <version_id>` pour purger contenu d'une version (PII, secret leak) #managed-agents #memory #audit #effort-M
- [ ] #MEM-MA-004 [P2] Description memory_store écrite pour le modèle — protocole `_shared/memory-protocol.md` Phase 6 : règles de rédaction (description = prompt destiné à Claude, pas à l'humain) ; exemples de bonnes/mauvaises descriptions #managed-agents #memory #docs #effort-S

### Phase 5 — Skills upload (figma, hue, swift, etc.)

- [ ] #SKILL-MA-001 [P2] Pipeline upload skills locales → `/v1/skills` — script `framework/tools/upload-skills.sh` qui lit `~/.claude/skills/<name>/` et POST vers Skills API (beta `skills-2025-10-02`) ; capture `skill_id` + `version` ; stocké dans `.ulk/managed-agents/skills.json` #managed-agents #skills #effort-M
- [ ] #SKILL-MA-002 [P2] Auto-attach skills aux agents portés — quand le générateur (TOOL-MA-002) voit qu'un agent ulk invoque `/figma-implement-design` ou `/hue`, il ajoute la skill correspondante dans `agent.yaml` `skills:` (max 64) #managed-agents #skills #generator #effort-M
- [ ] #SKILL-MA-003 [P3] Skills officielles Anthropic — proposer `xlsx`, `docx`, `pptx`, `pdf` aux agents qui font de la doc (shuri 01, agathe 60, mdr 61) si portés un jour #managed-agents #skills #observe #effort-S

### Phase 6 — Distribution & docs

- [ ] #DOC-MA-001 [P1] Guide utilisateur `docs/guides/managed-agents.md` — getting started (install + premier agent), liste des agents disponibles en MA, modèle de coût, FAQ ; lié depuis `_HOME.md` #managed-agents #docs #effort-M
- [ ] #DOC-MA-002 [P1] Section dans `docs/spec.md` § 4.x — référence vers `spec-managed-agents.md`, statut d'avancement, agents portés #managed-agents #docs #effort-S
- [ ] #DOC-MA-003 [P2] Diagramme architecture — `framework/managed-agents/_shared/architecture.svg` (généré via `/architecture-diagram` skill) montrant Setup (control plane CLI/YAML) vs Runtime (data plane SDK/SSE) #managed-agents #docs #diagram #effort-S
- [ ] #DOC-MA-004 [P2] Update `CLAUDE.md` (root) — bloc "Managed Agents" listant les agents disponibles + invocation `ulk ma <agent>` + lien vers guide #managed-agents #docs #effort-XS
- [ ] #DOC-MA-005 [P2] Update `framework/tools/cli-registry.json` — ajouter `ant` dans la liste des CLIs ulk-aware ; protocole CLI-first applicable #managed-agents #docs #cli #effort-XS
- [ ] #DOC-MA-006 [P3] Onboarding interactif via Tony (50) — Tony détecte si projet candidat à Managed Agents (CI lourde, équipe distribuée, audits réguliers) et propose `--with-managed-agents` dans le brief stack ; doc protocole #managed-agents #docs #onboarding #effort-M

## Todo

_(vide — déplacer ici les items P0 quand spike validé)_

## In Progress

_(vide)_

## Done

_(vide)_

## Notes

- **Beta header** : `managed-agents-2026-04-01` — pin dans tous les YAMLs et orchestrateurs.
- **Pas de Bedrock/Vertex** : si un user ulk déploie sur un de ces providers, `--with-managed-agents` doit refuser proprement.
- **Coût** : monitoring obligatoire via `killbill` (56) — un mode `killbill ma-budget` à créer en Phase 6 (ticket à ouvrir dans `docs/todo.md` principal).
- **Sécurité secrets** : les CLIs avec secrets (gh, vercel, neonctl, apfel) **ne tournent jamais dans la sandbox** — toujours via custom tool host-side. Documenter dans le générateur (warning si frontmatter référence un CLI sensible).
- **Versioning** : `agents.update()` automatique sur `install.sh` ; sessions en cours non-impactées (pinned à leur version) ; rollback possible via `{type: agent, id, version: N-1}`.
- **Archive permanent** : ne jamais archiver un agent en prod sans confirmation utilisateur (cf. avertissement skill `claude-api`). `install.sh --uninstall` ne doit **pas** archive — juste retirer les IDs locaux.
