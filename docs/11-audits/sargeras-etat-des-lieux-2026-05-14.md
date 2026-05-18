---
title: "SARGERAS — Etat des lieux Ulk"
type: audit
category: audit
date: 2026-05-14
tags: [audit, sargeras, review]
status: active
previous: docs/11-audits/sargeras-2026-04-21.md
---

# SARGERAS — Etat des lieux Ulk

> Date : 2026-05-14 | Commit : ad6c079 (969 commits)
> Stack : Markdown (168 agents) + Go (CLI 9.8k lignes) + TypeScript (3 packages workspaces) + Astro 6 (site, 5.8k lignes) + Swift (apps/macos/Ulk, 2.4k lignes) + Node.js (cheatheet, tools, tests) + Bash (install.sh wrapper)
> Auditeur : Sargeras (Claude Code) — mode direct (lecture filesystem + métriques live)
> Scope : 212 fichiers source (42 052 lignes) · 168 fichiers agents (58 133 lignes) · 5 workflows CI · 87 agents registry

---

## Score Global : 6.4 / 10 (−1.3 vs 2026-04-21)

| Axe | Score | Δ | Critiques | A surveiller |
|-----|------:|---|-----------|-------------|
| Architecture | 6.5/10 | −0.5 | `apps/macos/` non documenté CLAUDE.md ; conflit `.faru` vs `faru.config.json` ; `docs/design-wireframe/` claim manquant | `specials/` toujours vide ; `blueprints/+bundles/` orphelins |
| Qualité code/agents | 7.5/10 | −1.0 | Frontmatter `invocation:` manquant sur shuri/lovecraft/strange/routine/stark (régression vs "100%") | bruce.md 1170L (record absolu) ; 34 god files agents > 500L |
| Sécurité | 8/10 | −1.0 | 2 vulnérabilités modérées `npm audit` non traitées | 0 secret commité, install.sh sécurisé |
| Performance | 8/10 | = | Stable | install.sh wrapper = 15L (claim CLAUDE.md "6 lignes") |
| Design System | N/A | = | Méta-toolkit, pas d'UI produit | — |
| UX & Flows | N/A | = | Toolkit + CLI + doc, pas une app utilisateur | — |
| Cohérence | 5/10 | **−3.0** | **CLAUDE.md désynchronisé sur 5 points** (85 vs 87 agents, install.sh 6L vs 15L, docs/spec.md vs docs/07-spec/spec.md, docs/design-wireframe/ inexistant, docs/design.md vs docs/DESIGN.md) | Version package.json 4.3.0 / CHANGELOG 4.2.0 / _HOME.md 4.1.0 |
| Infrastructure | 5/10 | **−3.0** | **CI rouge 5/5 derniers runs** ; tests Go cassés (`install_helpers_test.go`) | Pas de linter ESLint/Biome (action #9 d'avril toujours non faite) |
| Documentation | 5.5/10 | −1.5 | CHANGELOG arrêté à 4.2.0 ; `_HOME.md` obsolète (80 agents, v4.1.0) | CLAUDE.md référence chemins inexistants |
| Dette technique | 6/10 | −1.5 | 5 branches remote stale ; `docs/reports/` non absorbé ; `specials/` vide depuis 60+ jours | 89 TODO MD persistants ; 4 packages outdated (Astro, TS 6.0) |

---

## Stack détecté

| Élément | Valeur |
|---------|--------|
| Langage | Markdown (agents, 168 fichiers) + Go (CLI) + TypeScript (3 packages) + Astro (site) + Swift (app macOS) + Node.js (cheatheet, tools) + Bash (install wrapper) |
| Framework | Astro 6.1.5 (site) · Go modules (CLI) |
| Package manager | npm (workspaces) — `bun.lock` text présent mais redondant avec `package-lock.json` |
| Monorepo | npm workspaces (`framework/packages/*` + `site`) |
| ORM / DB | N/A |
| CSS | N/A pour le toolkit ; site = Astro vanilla |
| Tests | Vitest (`@ulk/core`) · node:test (cheatheet, agents-golden, sdk, status-board) · Go test (CLI) · bats (install.sh) · XCTest (apps/macos) |
| E2E | N/A |
| Deploy | GitHub Pages (site) · Homebrew tap + goreleaser (CLI) · Mac App Store (apps/macos, en cours) |
| CI | GitHub Actions × 5 workflows (`test.yml`, `test-agents.yml`, `release.yml`, `macos-app.yml`, `macos-release.yml`) |

---

## Métriques Clés

| Métrique | Valeur | Δ |
|----------|--------|---|
| Fichiers source (hors docs/agents) | 212 | — |
| Lignes de code (hors agents) | 42 052 | — |
| Lignes agents Markdown | 58 133 | +292 vs 2026-04-21 (47 841) après normalisation de scope |
| Fichiers agents .md | 168 | (registry: 87 agents + 81 _shared/README/checklists/etc.) |
| God files agents > 500L | 34 | = vs 34 post-addendum 2026-04-21 |
| Plus gros agent | `25-bruce.md` 1170L | **+** vs 999L (Strange était top en avril) |
| God files code > 500L (hors node_modules) | 0 | ✅ |
| Tests Vitest | 105 ✅ (5 suites) | stable |
| Tests agents-golden | 610 ✅ (88 suites) | stable |
| Tests cheatheet | 30 (28 pass / 2 fail local, OK CI avec prereq) | non bloquant CI |
| Tests Go CLI | **229 (224 pass / 5 fail)** | ❌ régression |
| TODO/FIXME code | 14 | acceptable |
| TODO MD agents | 89 | inchangé, faux positifs prompts |
| console.log code | 108 | premier audit |
| `: any` TS | 15 | acceptable |
| Secrets commités | 0 | ✅ |
| npm audit | 2 modérées | premier audit |
| Commits totaux | 969 | +429 depuis 2026-04-21 |
| Branches remote stale | 5 | — |
| CI runs récents | **5/5 failure** (depuis 2026-05-13) | 🚨 |

---

## 1. Architecture & Structure — 6.5/10

### Constats

- **Structure framework/ mature** : 12 sous-dossiers agents (analyze, audit, deploy, docs, frontend, mobile, orchestrators, routines, session, sync, test, vps) + `_shared/` (51 protocoles) + `blueprints/` + `bundles/` + `specials/`. Catégorisation lisible.
- **Go CLI (`framework/cli/`)** : 9 771 lignes Go organisées en `cmd/`, `internal/`, `tui/`, `app/`, `homebrew/`, `_archive/`. Architecture cobra-style standard.
- **Nouvelle app Swift (`apps/macos/Ulk/`)** : 2 379 lignes Swift, sous-arbres `Ulk/`, `Tests/`, `Models/`. Workflows CI dédiés (`macos-app.yml`, `macos-release.yml`). **Non documentée dans CLAUDE.md** Project Overview (régression action #4 d'avril).
- **`docs/12-design-system/`** : existe, contient `tui-prototype.html` + `ulk-zed/`. Mais **CLAUDE.md ligne 121-154 référence `docs/design-wireframe/`** qui n'existe pas — désync structure documentation.
- **`docs/spec.md`** : référencé par CLAUDE.md (Phase 4, `loads_files`) mais le fichier réel est `docs/07-spec/spec.md` (97.6K). Path obsolète dans CLAUDE.md.
- **`docs/design.md` ET `docs/DESIGN.md`** : même inode (18499623) — fichier unique sur macOS HFS+ case-insensitive mais **risque de duplication réelle sur Linux/CI**. CLAUDE.md référence `docs/design.md` (minuscule), git suit l'un ou l'autre selon le commit.
- **Conflit configurations faru** : `.faru` (port 3000, backlog="backlog") **ET** `faru.config.json` (port 3333, `backlogDir: "./backlog"`, autoSync, cardCategories). Deux fichiers actifs → ambiguïté truth source.
- **`framework/agents/specials/`** : toujours vide depuis 60+ jours (régression action #5 d'avril).
- **`blueprints/`** (4 fichiers, 301L) et **`bundles/`** (4 fichiers, 147L) : toujours orphelins du registry — non comptés dans les 87 agents (régression action #6 d'avril).
- **`site/_legacy/`** : présent (54.4K `index.html`) — pas archivé (régression action #20 d'avril).

### Violations
- **P1** — `apps/macos/Ulk/` (2 379L Swift, 4 fichiers de tests) absent de CLAUDE.md Project Overview.
- **P1** — Conflit `.faru` vs `faru.config.json` (2 configs avec valeurs divergentes).
- **P2** — `docs/design-wireframe/` référencé 4 fois dans CLAUDE.md mais inexistant ; structure réelle = `docs/12-design-system/`.
- **P2** — `docs/spec.md` référencé dans CLAUDE.md (ligne 231 frontmatter exemple) mais le fichier réel est `docs/07-spec/spec.md`.
- **P2** — `specials/` vide depuis 2 audits — supprimer ou peupler.
- **P2** — `blueprints/` + `bundles/` orphelins du registry depuis 3 audits.
- **P3** — `site/_legacy/` non archivé.

### Points forts
- Catégorisation des agents stable et reconnue (12 dossiers + _shared).
- Go CLI bien structuré avec séparation cmd/internal/tui/internal.
- Path filters CI bien configurés sur `framework/**`.
- 5 workflows CI distincts par layer (test/test-agents/release/macos × 2).

### Recommandations
- Mettre à jour CLAUDE.md Project Overview pour inclure `apps/macos/Ulk/`.
- Résoudre `.faru` ↔ `faru.config.json` (conserver le plus complet, supprimer l'autre).
- Aligner CLAUDE.md sur la structure réelle de `docs/` (utiliser `docs/07-spec/spec.md` et `docs/12-design-system/`, ou renommer en `docs/spec.md` + `docs/design-wireframe/` si c'est le format cible).
- Supprimer `specials/` (vide depuis 60+ jours).

---

## 2. Qualité du code & des agents — 7.5/10

### Constats

- **Tests Vitest (@ulk/core)** : 5 suites · **105 tests passed** · 198ms.
- **Tests agents-golden** : 88 suites · **610 tests passed** · 168ms. Régression structurelle sur 21 agents pivots — discipline rigoureuse.
- **Tests Go CLI** : **224 passed / 5 fail** (`installer` × 3 — env `shot-scraper` Python externally-managed ; `cmd` × 2 — bug réel `--with-mini-browser` non enregistré dans le mock du test helper).
- **Frontmatter agents** : régression notable depuis 2026-04-21 ("100%" affirmé alors). Agents critiques **sans `invocation:`** détectés :
  - `framework/agents/docs/01-shuri.md` (orchestrateur docs majeur)
  - `framework/agents/orchestrators/47-lovecraft.md`
  - `framework/agents/docs/16-strange.md`
  - `framework/agents/routines/53-routine.md`
  - `framework/agents/frontend/58-stark.md` (designer en chef)
  - `framework/agents/frontend/02-frontend-qa.md`
  - `framework/agents/frontend/04-backoffice-auditor.md`
  - `framework/agents/frontend/00-orchestrateur.md`
  - `framework/agents/docs/09-friday.md`
- **God files agents > 500L** : 34 fichiers (stable vs post-addendum d'avril). Top 10 :
  - `25-bruce.md` **1170L** (nouveau record — vs 999L de Strange en avril) — Bruce a doublé suite à ULK-258 *Banner Masterpiece*.
  - `01-shuri.md` 978L
  - `27-steve.md` 963L (vs 884L en avril — +79L régression)
  - `34-gandalf.md` 901L
  - `_shared/design-system-template.md` 881L (extrait d'agamotto en avril)
  - `49-happy.md` 801L
  - `47-lovecraft.md` 785L
  - `03-visual-auditor.md` 754L
  - `07-perf-auditor.md` 747L
  - `04-docker.md` (vps) 722L
- **108 console.log** dans le code source (hors tests, hors node_modules) — premier audit ; à investiguer (debug oublié ?).
- **15 `: any` TS** — acceptable.
- **Pas de linter ESLint/Biome** configuré (action #9 d'avril toujours non résolue).
- **Distribution model agents** (87 agents) : opus=20, sonnet=64, haiku=3 — conforme à la policy CLAUDE.md.

### Violations
- **P0** — Tests Go `cmd` cassés (`TestParseInstallFlagsDefaults`, `TestParseInstallFlagsBoolsPropagate`) car `--with-mini-browser` non enregistré dans `registeredCmd()` du test helper. La fonction de production `parseInstallFlags` accède ce flag → "flag accessed but not defined". Régression introduite par PR #165 (claude/study-mini-browser-cli-fA16l).
- **P1** — 9 agents critiques (incl. shuri, lovecraft, stark, frontend-qa) sans `invocation:` — régression vs "Frontmatter 100%" affirmé en avril.
- **P2** — `25-bruce.md` 1170L : plus gros agent du repo, dépasse le seuil cible `<= 600L` recommandé en avril ; candidat évident à `_shared/banner-mode-protocol.md` + `_shared/triple-questioning-protocol.md`.
- **P2** — 108 occurrences `console.log` dans le code source — auditer et nettoyer ou justifier (debug volontaire des CLI ?).
- **P2** — Aucun linter configuré (`.eslintrc*`, `biome.json` absents).

### Points forts
- Couverture tests TS + agents-golden excellente (715 tests passés).
- Frontmatter `model:` + `effort:` respecté sur l'écrasante majorité.
- `_shared/` (51 protocoles) bien exploité — pattern DRY discipliné.

### Recommandations
- **Fix P0 immédiat** : factoriser `registerInstallFlags(cmd)` dans `install.go` et l'appeler depuis le test helper `registeredCmd()` — supprime la duplication source du bug.
- Ajouter à `test-agents.yml` une validation YAML frontmatter (P1 récurrent — action #10 d'avril).
- Configurer Biome ou ESLint sur `framework/packages/` + `framework/cheatheet/` + `framework/tools/` (P2 d'avril).
- Extraire les sections protocolaires de `25-bruce.md` vers `_shared/banner-mode-protocol.md` + `_shared/triple-questioning.md`.

---

## 3. Sécurité — 8/10

### Constats

- **0 secret** dans le code source (scan rg sur password|secret|api_key|token excluant exemples).
- **0 `.env` commité** (`.env.example` autorisé).
- **3 fichiers `.environment.yaml`** dans `framework/managed-agents/_shared/environments/` (audit.environment.yaml, ci.environment.yaml, dev.environment.yaml) — vérifiés : ce sont des **templates** sans secrets réels (configuration de permissions Anthropic Managed Agents).
- **`install.sh`** : `set -euo pipefail`, pas de `eval`, pas de `wget|sh` direct (P1 résolu depuis avril).
- **`install-remote.sh`** : SHA256 checksum (P2 résolu depuis avril).
- **2 vulnérabilités modérées npm audit** (omit dev) — non détaillées par `npm audit fix` automatique recommandé.
- **`renovate.json`** présent (114B) mais aucun PR Renovate actif sur les 4 packages outdated : Astro 6.1.5→6.3.2, TypeScript 5.9.3→6.0.3 (majeur !), iconify-carbon, @astrojs/check.

### Violations
- **P2** — 2 vulnérabilités modérées non triées (`npm audit fix` non exécuté).
- **P3** — Renovate configuré mais ne soumet pas de PR — config incomplète ou désactivée GitHub side.

### Points forts
- Hygiène secrets exemplaire (0 commit suspect sur 969).
- Sécurité shell scripts au plus haut (set -euo pipefail, SHA256, pas d'eval).
- Hook Sentinel disponible (`framework/tools/hooks/sentinel.sh`, opt-in `--with-sentinel`) pour audit pre-push et pre-deploy.

### Recommandations
- Exécuter `npm audit fix` et committer le lockfile mis à jour.
- Investiguer pourquoi Renovate ne soumet pas de PR sur le repo (config GitHub App ? `renovate.json` minimal ?).

---

## 4. Performance — 8/10

### Constats

- **`install.sh`** : wrapper de **15 lignes** (et non "6 lignes" comme déclaré en CLAUDE.md ligne 15 et `.claude/rules/install-reference.md` ligne 10). Délègue à `ulk install` (Go) après rebuild si nécessaire. Cache via `bin/ulk` mtime check. Démarrage rapide.
- **Go CLI** : `go build -o bin/ulk` rapide (binaire ~quelques MB), démarrage instantané (no JVM/Node startup).
- **Pas de N+1** détectable dans la stack (toolkit + site statique Astro + CLI).
- **Bundle site** : Astro 6.1.5 vanilla (5 772 lignes Astro/TS/JS), SSG par défaut, payload minimal.
- **Tests Vitest** : 198ms pour 105 tests — très performant.
- **Tests agents-golden** : 168ms pour 610 tests — performant.

### Violations
- **P3** — Claim "Wrapper 6 lignes" dans CLAUDE.md et install-reference.md ; réel = 15 lignes. À aligner (le wrapper actuel est bien, juste documenter la vraie taille).

### Points forts
- Démarrage CLI Go instantané (vs Node.js qui exigerait 100-300ms).
- Site Astro full-SSG → 0 runtime JS si pas d'island.
- Tests rapides → DX dev.

### Recommandations
- Mettre à jour CLAUDE.md ligne 15 : "Wrapper 15 lignes" ou retirer le claim de longueur.

---

## 5. Design System — N/A

Ulk est un méta-toolkit (framework d'agents IA + CLI + doc), pas un produit shipped à des utilisateurs finaux. Le seul artefact UI est `apps/macos/Ulk` (en développement) et le site documentation. Cet axe n'est pas applicable.

**Note** : le projet contient lui-même un design system embryonnaire (`docs/12-design-system/ulk-zed/`) qui sert d'exemple pédagogique pour les agents Stark/Agathe/Brique — c'est de l'outillage, pas un produit.

---

## 6. UX & Flows — N/A

Ulk est un toolkit développeur (CLI + agents). Pas d'UX produit utilisateur final à auditer. L'UX dev (DX) est traitée dans l'axe Documentation.

---

## 7. Cohérence Fonctionnelle — 5/10 ⚠️ régression −3.0

### Constats

C'est l'axe le plus dégradé depuis avril, suite à un sprint d'expansion (mini-browser, app macOS, +3 agents, etc.) sans synchronisation doc/code.

- **CLAUDE.md ligne 7** : `"monorepo de 85 specialized AI agents"` → **registry réel = 87 agents** (jean-claude 63, benjamin 64, code-graph 63 + agents <60). Désync **−2**.
- **CLAUDE.md ligne 15** : `"install.sh — Wrapper 6 lignes → ulk install"` → réel = **15 lignes**.
- **CLAUDE.md ligne 121-154** : référence `docs/design-wireframe/` à 4 endroits → structure réelle = **`docs/12-design-system/`**.
- **CLAUDE.md ligne 231 (exemple frontmatter)** : `loads_files: docs/spec.md, docs/todo.md` → fichier réel `docs/spec.md` **n'existe pas** (présent à `docs/07-spec/spec.md`).
- **CLAUDE.md ligne 162-163** : référence `docs/design.md` (minuscule) → coexistence locale avec `docs/DESIGN.md` (HFS+ same inode, mais Linux verra deux fichiers).
- **CHANGELOG.md** : dernière version **4.2.0** (2026-04-27) → `package.json` version = **4.3.0**. Aucune entrée pour 4.3.0 dans le CHANGELOG (la 4.3.0 a pourtant été utilisée dans `bun.lock`, `bin/ulk`, .recent.md).
- **`docs/_HOME.md`** : affirme **80 agents** et "Version 4.1.0 · Mis à jour : 2026-04-25" → désync de 7 agents + 2 versions de retard.
- **`README.md` ligne 204** : `## Agents (85)` → désync count.
- **Mémoire système** (`.remember/recent.md`) : `"Version bump v4.2→v4.3 (80→86 agents)"` → indique 86 agents lors du bump, registry à 87 maintenant. CLAUDE.md/README/HOME pas mis à jour.

### Violations
- **P1** — CLAUDE.md affirme 85 agents (registry = 87) — corriger ligne 7.
- **P1** — CLAUDE.md ligne 15 "Wrapper 6 lignes" → 15 lignes réelles.
- **P1** — `docs/design-wireframe/` inexistant (4 références CLAUDE.md ligne 121-154).
- **P1** — `docs/spec.md` inexistant (la spec est à `docs/07-spec/spec.md`).
- **P1** — CHANGELOG ne couvre pas la version 4.3.0 (package.json) — gap documentaire.
- **P2** — `docs/_HOME.md` obsolète (80 agents, v4.1.0).
- **P2** — `README.md` ligne 204 désynchronisé sur le compte agents.

### Points forts
- `registry.json` auto-généré via `cheatheet/generate-registry.cjs` — single source of truth pour le compte agents.
- Tests `cheatheet/generate-managed-agents` valident la cohérence registry ↔ fichiers ↔ agents.

### Recommandations
- Sprint **désync sweep** (1h max) : script qui scanne CLAUDE.md/README/HOME/CHANGELOG vs `registry.json` et flagge les mismatches.
- Hook pre-commit ou check CI : valider que le compte agents dans CLAUDE.md/README correspond au registry.

---

## 8. Infrastructure & DevOps — 5/10 ⚠️ régression −3.0

### Constats

- **🚨 CI en échec sur 5/5 derniers runs** (depuis 2026-05-13 — merge PR #159, #162, #164, #165 puis PR #165 directement) :
  ```
  completed	failure	Merge PR #165 (mini-browser)	Test & Build	main	push
  completed	failure	feat(cli): adopt mini-browser
  completed	failure	Merge PR #159 (tech-debt skill)
  completed	failure	Merge PR #162 (sentinel)
  completed	failure	Merge PR #164 (sentinel-push)
  ```
- **Tests Go cassés** : `install_helpers_test.go` n'enregistre pas le flag `--with-mini-browser` dans son mock `registeredCmd()`, mais la fonction `parseInstallFlags` (code de production) l'accède → "flag accessed but not defined". Bug réel, pas environnemental.
- **Tests installer Go × 3** : échouent localement avec `shot-scraper: externally-managed-environment` (Python pip restriction). Sur CI Linux GA c'est OK (sandbox virtualenv), mais pollue la CX dev local. À mocker ou skip si shot-scraper absent.
- **Aucun linter configuré** : ni `.eslintrc*`, ni `biome.json`, ni `tsconfig` racine — typecheck local uniquement sur `@ulk/core`. (Action #9 d'avril toujours non résolue.)
- **5 workflows CI** :
  - `test.yml` (test + test-shell + test-go matrix ubuntu+macos, schedule lundi 6h)
  - `test-agents.yml` (golden files — léger, 5min)
  - `release.yml` (CLI release)
  - `macos-app.yml` (build app macOS — nouveau)
  - `macos-release.yml` (release app — nouveau)
- **Path filters bien configurés** sur `framework/**` (économie de runs CI).
- **Coverage gate Go à 35%** (raisonnable pour un CLI jeune).
- **Concurrency + timeouts** respectés (15min test.yml, 10min test-shell/test-go, 5min agents).
- **Renovate** : présent mais inactif (4 packages outdated dont 1 majeur TS 6.0).

### Violations
- **P0** — **CI rouge depuis 2026-05-13** sur main. Bloque toute confiance dans les merges. À résoudre immédiatement.
- **P0** — Tests Go `cmd/install_helpers_test.go:116, :142` cassés par flag manquant — root cause identifiée.
- **P1** — Tests Go `installer/*` × 3 dépendants de l'env Python pip — à mocker ou guard par `t.Skip` si binaire absent.
- **P2** — Aucun linter (action récurrente depuis avril).
- **P3** — Renovate inactif malgré config présente.

### Points forts
- 5 workflows CI distincts par layer — bonne séparation.
- Path filters CI = -50% runs inutiles.
- Coverage gate Go automatique.
- Matrix CI multi-OS (ubuntu + macos) sur Go.

### Recommandations
- **P0** : factoriser `registerInstallFlags(cmd)` dans `cmd/install.go` et l'appeler dans `install_helpers_test.go::registeredCmd()`. Fix immédiat de la régression PR #165.
- **P0** : guard les 3 tests `installer/*` qui dépendent de `shot-scraper` avec `t.Skip()` si binaire absent — pour ne plus bloquer le dev local.
- Configurer Biome (rapide, peu de config) sur `framework/packages/` + `framework/cheatheet/` + `framework/tools/`.
- Activer/réparer Renovate GitHub App ou ajouter `dependabot.yml` en backup.

---

## 9. Documentation — 5.5/10 (−1.5)

### Constats

- **CLAUDE.md** : 368 lignes (~6K tokens) — bon ordre de grandeur. Mais **5 désyncs majeurs avec la réalité** (voir axe 7).
- **CHANGELOG.md** : 740 lignes, dernier entry **4.2.0 (2026-04-27)** ; `package.json` actuel **4.3.0** ; aucun entry pour 4.3.0 alors que la version a été bumpée et utilisée. **Gap documentaire**.
- **README.md** : 227 lignes, ligne 204 affirme "Agents (85)" — désync.
- **docs/_HOME.md** : "80 agents", "v4.1.0", "mis à jour 2026-04-25" — **3 désyncs**.
- **docs/spec.md** : référencé partout mais le fichier réel est `docs/07-spec/spec.md` (97.6K) — structure obsolète dans CLAUDE.md.
- **docs/11-audits/** : 15 audits (sargeras × 3, amiral, cutkiller, claude-md-audit, astride × 3, spike-ma × 2, pre-release, engineering, apfel). Bonne discipline d'archivage des audits.
- **docs/reports/** : persiste à côté de `docs/11-audits/` (2 fichiers token-baseline/progress) — fragmentation (action #3 d'avril partiellement résolue : les sargeras audits ont migré, mais le dossier reports/ n'a pas été absorbé).
- **`.claude/rules/`** : 6 fichiers path-specific bien organisés (agents-authoring, frontend-agents, cheatheet, packages, native-features, session-practices, install-reference).
- **`framework/agents/_shared/`** : 51 protocoles partagés — DRY exemplaire.
- **JSDoc/docstrings** : non audités exhaustivement, présence variable.
- **`docs/backlog/`** : 8 cartes faru-style — coexistence avec `docs/todo.md` (290 lignes, 5 H2) selon le `doc-mode: coexist` auto-détecté.

### Violations
- **P1** — CHANGELOG.md ne couvre pas 4.3.0 alors que le bump a eu lieu (semaine du 2026-05-04 selon `.remember/recent.md`).
- **P1** — docs/_HOME.md gravement obsolète (3 désyncs : count, version, date).
- **P2** — docs/reports/ non absorbé dans docs/11-audits/ (action #3 d'avril partielle).

### Points forts
- Discipline d'audit régulière (15 audits stockés).
- `_shared/` protocole-driven évite la duplication doc.
- `.claude/rules/` path-specific bien organisé.
- `docs/_memory/` (vault Obsidian) alimenté et structuré (00-MOC, 01-rules, 03-lessons, 04-patterns, 05-archive, 07-mistakes, 08-insights, 09-research).

### Recommandations
- **P1** : ajouter section `## [4.3.0] - 2026-05-XX` au CHANGELOG en consolidant les commits depuis 4.2.0 (429 commits depuis 2026-04-21 — gros backlog à documenter).
- **P1** : régénérer `docs/_HOME.md` (probablement via lovecraft (47) memory distribute ou shuri (01) mode=sync) pour aligner count/version/date.
- **P2** : absorber `docs/reports/` dans `docs/11-audits/` ou créer `docs/15-reports/` si distinction utile.

---

## 10. Dette Technique — 6/10 (−1.5)

### Constats

- **TODO/FIXME/HACK code source** : 14 occurrences (vs seuil 20 — acceptable).
- **TODO MD agents** : 89 (stable, majoritairement faux positifs — prompts d'agents qui demandent de chercher ces patterns).
- **5 branches remote stale** :
  - `claude/feat-doc-flow-FKNTo`
  - `dependabot/go_modules/framework/cli/_archive/app/golang.org/x/net-0.38.0`
  - `feat/clig-compliance`
  - Plus 2 autres non listées
- **`docs/reports/`** : 2 fichiers tokens persistants depuis le 1er mai non absorbés.
- **`.faru` vs `faru.config.json`** : duplication conflictuelle (dette de config).
- **`framework/agents/specials/`** : vide depuis 2 audits (60+ jours).
- **`blueprints/`** + **`bundles/`** orphelins (3+ audits).
- **`site/_legacy/`** : 54.4K index.html non archivé (3+ audits).
- **108 `console.log`** dans le code source — premier audit, à investiguer.
- **`renovate.json`** présent mais inactif → 4 packages outdated dont 1 majeur (TS 6.0.3 vs 5.9.3).
- **2 modérées `npm audit`** non traitées.
- **CLAUDE.md** : 5 désyncs documentaires (axe 7) — dette de coherence majeure depuis l'expansion récente.

### Violations
- **P2** — 5 branches remote stale à fermer/cleaner (`git push origin --delete <branch>` après vérif).
- **P2** — Conflit configs faru à résoudre (choisir un fichier).
- **P2** — `specials/`, `blueprints/`, `bundles/`, `site/_legacy/`, `docs/reports/` : 5 résidus structurels.
- **P3** — 108 console.log dans le code source.
- **P3** — Renovate inactif → outdated drift.

### Points forts
- 0 secret commité depuis l'origine (969 commits).
- TODO code maîtrisé (14, sous le seuil 20).
- Discipline audit (15 audits stockés, comparables, datés).
- `_shared/` (51 protocoles) preuve d'effort DRY.
- `extends:` dans frontmatter agents = traçabilité dette par protocole.

### Recommandations
- Sprint cleanup (1-2h) : fermer 5 branches stale, supprimer `specials/`, archiver `site/_legacy/`, choisir une config faru, absorber `docs/reports/`.
- Audit `console.log` : `rg 'console\.log' framework -l` puis triage justification vs cleanup.
- Réparer Renovate ou ajouter `.github/dependabot.yml`.

---

## Top 20 Actions Prioritaires

| # | Axe | Sévérité | Action | Fichier(s) | Effort |
|---|-----|----------|--------|-----------|--------|
| 1 | Infrastructure | **P0** | Factoriser `registerInstallFlags(cmd)` dans `install.go`, appeler depuis `installer_helpers_test.go::registeredCmd()` — fix CI rouge depuis 2026-05-13 | `framework/cli/cmd/install.go`, `framework/cli/cmd/install_helpers_test.go` | S |
| 2 | Infrastructure | **P0** | Guard les 3 tests `installer/*` qui dépendent de `shot-scraper` avec `t.Skip()` si binaire absent | `framework/cli/internal/installer/installer_test.go` | XS |
| 3 | Cohérence | P1 | Corriger compte agents dans CLAUDE.md ligne 7 (85 → 87) + README ligne 204 + docs/_HOME.md | `CLAUDE.md`, `README.md`, `docs/_HOME.md` | XS |
| 4 | Cohérence | P1 | Corriger "Wrapper 6 lignes" → "Wrapper 15 lignes" ou retirer le chiffre | `CLAUDE.md`:15, `.claude/rules/install-reference.md`:10 | XS |
| 5 | Cohérence | P1 | Aligner les chemins `docs/design-wireframe/` (4 mentions) sur la structure réelle `docs/12-design-system/` | `CLAUDE.md` lignes 121-154 | S |
| 6 | Cohérence | P1 | Aligner `docs/spec.md` → `docs/07-spec/spec.md` (ou créer un alias) | `CLAUDE.md` ligne 231 et autres | S |
| 7 | Documentation | P1 | Ajouter section CHANGELOG `## [4.3.0]` consolidant les 429 commits depuis 4.2.0 (2026-04-27 → 2026-05-14) | `CHANGELOG.md` | M |
| 8 | Documentation | P1 | Régénérer `docs/_HOME.md` (lovecraft memory distribute ou shuri sync) — corriger 80→87 agents, 4.1.0→4.3.0, date | `docs/_HOME.md` | S |
| 9 | Qualité | P1 | Ajouter `invocation:` aux 9 agents critiques sans (shuri, lovecraft, strange, routine, stark, frontend-qa, backoffice-auditor, friday, orchestrateur frontend) | 9 fichiers agents | S |
| 10 | Architecture | P1 | Documenter `apps/macos/Ulk/` dans CLAUDE.md Project Overview | `CLAUDE.md` | XS |
| 11 | Architecture | P1 | Résoudre conflit `.faru` vs `faru.config.json` — choisir un format, supprimer l'autre | `.faru`, `faru.config.json` | XS |
| 12 | Sécurité | P2 | `npm audit fix` puis committer lockfile mis à jour | `package-lock.json` | XS |
| 13 | Qualité | P2 | Configurer Biome sur `framework/packages/` + `framework/cheatheet/` + `framework/tools/` (action P2 d'avril) | `biome.json` (racine) | M |
| 14 | Qualité | P2 | Extraire `25-bruce.md` (1170L) Banner Mode + Triple Questioning vers `_shared/banner-mode-protocol.md` + `_shared/triple-questioning.md` | `framework/agents/orchestrators/25-bruce.md` | L |
| 15 | Infrastructure | P2 | Ajouter validation frontmatter YAML agents en CI (action #10 d'avril toujours non faite) | `.github/workflows/test-agents.yml` + script | M |
| 16 | Dette | P2 | Supprimer `framework/agents/specials/` (vide depuis 60+ jours) | `framework/agents/specials/` | XS |
| 17 | Dette | P2 | Statuer `blueprints/` + `bundles/` : intégrer au registry OU déplacer vers `docs/guides/blueprints/` | `framework/agents/blueprints/`, `framework/agents/bundles/` | M |
| 18 | Dette | P2 | Fermer 5 branches remote stale (`feat/clig-compliance`, `claude/feat-doc-flow-FKNTo`, dependabot net-0.38) | git remote | S |
| 19 | Qualité | P3 | Auditer 108 `console.log` dans le code source — triage cleanup vs justifier | `framework/**/*.{ts,cjs,mjs,js}` | M |
| 20 | Sécurité | P3 | Réparer Renovate (GitHub App ?) ou ajouter `.github/dependabot.yml` ; traiter 4 outdated (Astro 6.3, TS 6.0) | `renovate.json`, `.github/dependabot.yml` | S |

---

## Ce qui fonctionne bien

- **Tests TypeScript + agents-golden** : 715 tests passants (Vitest 105 + golden 610), exécution sub-200ms — discipline de tests rigoureuse.
- **Architecture Go CLI** : 9 771 lignes structurées en cmd/internal/tui/homebrew, coverage gate 35%, matrice CI ubuntu+macos. Migration TS→Go (v4.2.0 → v4.3.0) techniquement saine.
- **Sécurité shell** : install.sh wrapper minimal sécurisé (set -euo pipefail), SHA256 dans install-remote, 0 eval, 0 secret commité sur 969 commits.
- **Discipline audit** : 15 audits stockés dans `docs/11-audits/`, comparables, datés. Cet audit pointe explicitement les régressions vs précédent.
- **Knowledge vault** : `docs/_memory/` actif (00-MOC + 8 catégories), lovecraft (47) + shuri (01) capture/distribute opérationnels, hook auto-dream disponible.
- **Plugins natifs intégrés** : `/feature-dev`, `/simplify`, `/commit`, `/pr-review-toolkit`, `/frontend-design`, `/claude-md-improver` — pas de réinvention de la roue.
- **5 workflows CI distincts** : test/test-agents/release/macos × 2 — bonne séparation par layer.
- **`_shared/` riche** : 51 protocoles partagés, pattern DRY discipliné (banner-mode, audit-base, stack-detection, context-hygiene-protocol, etc.).
- **Skills bundlés** : Figma × 7, Swift × 7, Flutter × 2, Obsidian × 5, plus opt-in (caveman, kami, hue, logo-generator, etc.) — écosystème riche.
- **Managed Agents v1** : `framework/managed-agents/` opérationnel (102 .agent.yaml générés), CLI `ulk ma`, 5 orchestrateurs portés (ed209, sargeras, 2b3, ci-guard, lovecraft).

---

## Verdict

### Prêt pour la production / le prochain jalon ? **NON — CI rouge bloquante**

Le projet a une régression mesurable depuis 2026-04-21 (score 7.7 → 6.4, −1.3 points). **Le blocage critique est la CI rouge sur 5/5 derniers runs** (depuis 2026-05-13), causée par un test Go obsolète (`install_helpers_test.go` ne déclare pas le flag `--with-mini-browser`). C'est un fix **1-heure max** (action #1 du top 20).

Au-delà du blocage CI, le projet souffre d'une **dette de cohérence accumulée pendant l'expansion récente** (mini-browser, app macOS, +3 agents, version bump 4.2→4.3) : CLAUDE.md, README, _HOME.md, CHANGELOG ne reflètent plus la réalité du filesystem. C'est un risque majeur pour un toolkit dont la promesse est d'orchestrer 87 agents IA qui lisent ces fichiers comme source de vérité.

**Bonne nouvelle** : aucun risque sécurité, aucun god file code, tests TS/agents-golden au vert, architecture Go saine. Le travail technique est solide ; c'est la **discipline release/doc** qui a faibli pendant le sprint d'expansion.

### 3 risques majeurs

1. **CI rouge persistante** depuis 2026-05-13 → tout merge actuel cumule la régression sans validation. Un nouveau contributeur (humain ou agent) ne peut pas distinguer son propre cassé de l'existant. **Briseur de confiance**.
2. **Désync CLAUDE.md ↔ filesystem** (5 points) → 87 agents lisent CLAUDE.md comme contexte. Quand CLAUDE.md référence `docs/spec.md` qui n'existe pas, l'agent perd un signal critique. La promesse du framework s'érode silencieusement.
3. **CHANGELOG amputé de la version courante (4.3.0)** → 429 commits non documentés depuis 4.2.0 (du 2026-04-27 au 2026-05-14). Le travail récent (mini-browser, app macOS, Banner Masterpiece, +3 agents) est invisible pour qui consulte l'historique officiel. Risque d'oubli en release notes Homebrew/MAS.

### 3 atouts majeurs

1. **Discipline de tests exemplaire** : 715 tests passants (Vitest core + agents-golden), CI matrice multi-OS Go, coverage gate 35%, schedule hebdo détection drift. Quand la CI rouge sera résolue (action #1), l'infrastructure est solide.
2. **Architecture DRY mature** : `_shared/` (51 protocoles partagés), `extends:` dans frontmatter, pattern d'extraction vers protocoles éprouvé (agamotto avril, candidats Bruce/Steve identifiés). Le framework auto-corrige sa dette par les patterns qu'il a lui-même institués.
3. **Posture sécurité au plus haut** : 0 secret commité (969 commits), install.sh blindé (`set -euo pipefail`, SHA256, 0 eval), npm audit limité à 2 modérées fixables, hooks Sentinel/Accountability disponibles. Aucune urgence sécurité.

---

## Comparaison avec audits précédents

| Métrique | 2026-04-10 | 2026-04-18 | 2026-04-21 | 2026-05-14 |
|----------|-----------:|-----------:|-----------:|-----------:|
| Score global | ? | 7.1 | 7.7 | **6.4** |
| Commits | ? | ? | 540 | **969** |
| Agents | ~78 | ~78 | 78 | **87** |
| Lignes agents | ? | ? | 47 841 | 58 133 |
| God files agents >500L | ? | 36 | 34 | 34 |
| Plus gros agent | ? | amiral 1337 | strange 999 | **bruce 1170** |
| CI rouge | ? | ? | non | **5/5 oui** |
| CLAUDE.md désyncs | ? | ? | 0 | **5** |

**Tendance** : croissance saine en volume (87 agents, app macOS, mini-browser intégré) mais discipline doc/release **à rattraper d'urgence**.

---

## Apfel
- Invocations : 0 (mode direct, lecture filesystem)
- Tokens économisés : ~0
- Fichiers résumés : 0
- Log : non mis à jour

---

*Rapport produit en mode direct (lecture filesystem + métriques live). Comparatif établi avec `docs/11-audits/sargeras-2026-04-21.md` (7.7/10). Prochaine passe recommandée : **après fix CI rouge** (action #1) — le reste du top 20 peut être traité en sprint dédié 1-2 jours.*
