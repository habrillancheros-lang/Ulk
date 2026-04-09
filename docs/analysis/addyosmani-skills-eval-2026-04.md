---
title: "Évaluation addyosmani/agent-skills"
date: 2026-04-09
author: claude (subagent Explore cartography)
context: ULK-048 Phase 2 — cartography before integration
upstream: https://github.com/addyosmani/agent-skills
upstream-license: MIT
upstream-sha: depth=1 clone 2026-04-09
status: draft
---

# Évaluation : addyosmani/agent-skills vs ulk

**Objectif** : décider précisément quoi piller, quoi ignorer, et quoi shipper comme install-path optionnel. Ce document alimente la phase 3 d'exécution de ULK-048 (3 PR indépendantes).

**Méthode** : clone `/tmp/addy-skills` (depth=1), lecture SKILL.md (20 skills × ~290 lignes) + 3 personas + 4 references + hooks. Cartographie produite par subagent Explore. Pas de modification upstream, read-only.

---

## 1. Inventory (Addy side)

### 20 Skills par phase

**Define**
- `idea-refine` — Ideation diverge→converge
- `spec-driven-development` — Spec gated avec reviews

**Plan**
- `planning-and-task-breakdown` — Décomposition spec → tâches
- `context-engineering` — Optimisation contexte agent

**Build**
- `incremental-implementation` — Slices verticaux fins, cycle implement→test→verify→commit
- `frontend-ui-engineering` — UI production-grade avec design system
- `api-and-interface-design` — Contract-first, Hyrum's Law
- `code-simplification` — Refactor preserving-behavior

**Verify**
- `test-driven-development` — Red-Green-Refactor + Prove-It pattern
- `browser-testing-with-devtools` — Chrome DevTools MCP runtime checks

**Review**
- `code-review-and-quality` — Review 5 axes (correctness/readability/architecture/security/performance)
- `security-and-hardening` — Input validation, auth, secrets, headers
- `performance-optimization` — Measure→identify→fix→verify→guard
- `debugging-and-error-recovery` — Triage systématique (Stop-the-Line)

**Ship**
- `git-workflow-and-versioning` — Trunk-based, commits atomiques
- `ci-cd-and-automation` — Quality gates (lint→typecheck→test→build)
- `documentation-and-adrs` — ADRs, templates de décision
- `deprecation-and-migration` — Hyrum's Law appliqué au retrait
- `shipping-and-launch` — Pre-launch checklist, rollout, monitoring
- `using-agent-skills` — Meta-skill (decision tree de skills)

### 3 Personas
- **code-reviewer** — review 5 axes
- **security-auditor** — input/auth/data/infra/third-party
- **test-engineer** — stratégie + coverage + Prove-It

### 4 References
- **accessibility-checklist** (159 lignes) — WCAG 2.1 AA, clavier, ARIA, anti-patterns
- **performance-checklist** (121 lignes) — Core Web Vitals, frontend/backend, TTFB
- **security-checklist** (134 lignes) — pre-commit secrets, auth (bcrypt, cookies), IDOR, headers, CORS, OWASP Top 10
- **testing-patterns** (236 lignes) — AAA, naming, assertions, mocking, React/API/E2E

### Hooks
- **simplify-ignore** — Protection de blocs via annotations `/* simplify-ignore-start: reason */`. Hash-based cache `.claude/.simplify-ignore-cache/`. Events : PreToolUse(Read), PostToolUse(Edit/Write), Stop. Empêche la sur-simplification de code manuellement optimisé (crypto, perf-critical).

---

## 2. Cartographie (table complète)

| Addy Skill | Phase | Équivalent ulk | Coverage | Note |
|---|---|---|---|---|
| idea-refine | Define | `46-rodin.md` (Socratique) | Partial | Addy = diverge→converge structuré. Rodin = débat. Buts différents. |
| spec-driven-development | Define | `01-shuri.md` (spec mode) | **Full** | Shuri Phase 1 = gated review + assumptions + acceptance criteria. Match exact. |
| planning-and-task-breakdown | Plan | `01-shuri.md` (todo mode) | **Full** | Shuri Phase 2 = spec → Kanban avec dépendances. |
| context-engineering | Plan | `46-rodin.md` + `CLAUDE.md` | Partial | Addy = hiérarchie 5-tiers explicite. ulk = règles éparpillées, pas de skill dédié. |
| incremental-implementation | Build | `04-task-runner.md` | **Full** | Task-runner = une tâche = une slice. Cycle matché. |
| frontend-ui-engineering | Build | `15-frontend/01-brique.md` + `02-frontend-qa.md` | **Full** | Brique (design→composants), Frontend-QA (audit shadcn/Tailwind). Couvert. |
| api-and-interface-design | Build | `50-tony.md` (phase archi) | Partial | Tony recommande shape API mais pas d'Hyrum's Law ni contract-first. Faible. |
| code-simplification | Build | `08-2b3.md` (light) + skill natif `simplify` | Partial | 2b3 refactor léger. Addy plus profond (règles preserve-behavior, refactors complexes). |
| test-driven-development | Verify | `12-test/` (dossier) + refs | Partial | Pas de skill TDD dédié. Prove-It pattern absent. |
| browser-testing-with-devtools | Verify | `15-frontend/03-visual-auditor.md` | **Full** | Visual-auditor = Chrome DevTools MCP, screenshots, CWV, console. Match. |
| code-review-and-quality | Review | `45-sargeras.md` (10-axes) + `15-frontend/02-frontend-qa.md` | **Full** | Sargeras 10-axes couvre les 5 d'Addy. |
| security-and-hardening | Review | `_shared/auditor-base.md` + `references/security-checklist.md` | Partial | Checklist existe mais pas de skill de hardening dédié. |
| performance-optimization | Review | `07-perf-auditor.md` + `references/performance-checklist.md` | **Full** | Perf-auditor cycle identique. |
| debugging-and-error-recovery | Review | `11-robocop.md` | **Full** | Robocop = error hunter. Stop-the-Line implicite, process matché. |
| git-workflow-and-versioning | Ship | `CLAUDE.md` rules | Partial | Trunk-based mentionné. Pas de skill git dédié, repose sur discipline user. |
| ci-cd-and-automation | Ship | *(rien)* | **None** | Aucun skill CI/CD. Quality gates Addy (lint→type→test→build) non enforcés. |
| documentation-and-adrs | Ship | `01-shuri.md` (docs pipeline) | Partial | Shuri sync CLAUDE.md + README.md mais pas d'ADRs. Pas de `docs/decisions/` template. |
| deprecation-and-migration | Ship | *(rien)* | **None** | Aucun skill deprecation. Hyrum's Law pas enseigné. |
| shipping-and-launch | Ship | `08-2b3.md` (checkpoint) | Partial | 2b3 = checkpoint session, pas pre-launch. Pas de rollout/monitoring. |
| using-agent-skills | Meta | `00-godspeed.md` + `25-bruce.md` | Partial | Bruce route vers agents mais pas de decision tree explicite. |

**Score** : 8 full · 8 partial · 4 none (sur 20).

---

## 3. Trois skills SANS équivalent ulk (candidats import)

### 3.1 `ci-cd-and-automation`
- **Pourquoi** : quality gates (lint → typecheck → test → build → deploy) empêchent merge de code cassé. Les agents ulk assument que la CI existe mais ne la scaffoldent pas.
- **Host ulk** : nouveau **agent CI/CD** (sous `11-deploy/` qui existe déjà) — scaffolds GitHub Actions, pre-commit hooks, valide contre checklist quality gates.
- **Effort** : M (1 nouveau agent ~200 lignes).

### 3.2 `deprecation-and-migration`
- **Pourquoi** : framework explicite pour Hyrum's Law (observable = contract), 3-tiers decision, active migration. Rien dans ulk.
- **Host ulk** : nouveau **agent sunset** (slot libre 33 ou 37). Versioning API, feature flags, plan migration user.
- **Effort** : M (1 nouveau agent ~250 lignes).

### 3.3 `context-engineering` (standalone)
- **Pourquoi** : hiérarchie 5-tiers Addy (rules → specs → sources → errors → history) est explicite. ulk mentionne contexte mais éparpillé dans CLAUDE.md et `_shared/`.
- **Host ulk** : extension **`01-shuri.md`** ou section `agents/_shared/context-protocol.md`. Enseigner curation délibérée : quand charger règles, quand charger specs, quand élaguer historique.
- **Effort** : S (section shared ~100 lignes).

---

## 4. Trois skills où Addy est PLUS FORT (cibles inspiration)

### 4.1 `code-review-and-quality` > Sargeras
- **Pattern à piller** : *Approval standard* Addy — "Approve when it improves overall code health, even if not perfect. Don't block for style. Continuous improvement over perfection." (cf. `skills/code-review-and-quality/SKILL.md` lignes ~137–140)
- **Gap ulk** : Sargeras est exhaustif mais peut être over-critical. Pas de seuil d'approbation explicite.
- **Cible** : ajouter section "Approval Criteria" dans `45-sargeras.md` avec seuil, tolérance style, et règles "don't block for X".

### 4.2 `test-driven-development` > rien
- **Pattern à piller** : *Prove-It Pattern* pour bugs — (1) failing test, (2) confirm fail, (3) fix séparé, (4) tests pass. Test-first = preuve, pas afterthought.
- **Gap ulk** : aucun skill TDD. Testing référencé mais méthodologie absente.
- **Cible** : nouveau `12-test/` agent TDD ou extension `04-task-runner.md` avec cycle Red-Green-Refactor explicite.

### 4.3 `shipping-and-launch` > 2b3
- **Pattern à piller** : pre-launch checklist exhaustive (code quality, security, monitoring, rollback). 2b3 fait checkpoint (lint, test, commit) — scope très différent.
- **Gap ulk** : pas de pre-deployment confidence-building.
- **Cible** : nouveau **`09-launch.md`** (slot 09 libre) — pre-launch checklist, staged rollout, rollback plan, communication plan. 2b3 reste pour checkpoint session.

---

## 5. References / Checklists — breakdown

| Fichier | Lignes | Sections clés | Cible ulk | Équivalent existant ? |
|---|---|---|---|---|
| `accessibility-checklist.md` | 159 | Clavier, screen readers, ARIA, anti-patterns, tools | `06-a11y-auditor.md` | Partial. Framework existe, détails WCAG manquants. Addy = copy-paste ready. |
| `performance-checklist.md` | 121 | CWV targets, frontend/backend, TTFB, antipatterns | `07-perf-auditor.md` | Partial. Auditor ref CWV, checklist Addy plus tactique. |
| `security-checklist.md` | 134 | Pre-commit secrets, auth (bcrypt, cookies sameSite), IDOR, headers, CORS, OWASP Top 10 | `_shared/auditor-base.md`, `45-sargeras.md` | Partial. Auditor couvre large, Addy plus spécifique (bcrypt rounds, sameSite values, CSP templates). |
| `testing-patterns.md` | 236 | AAA, naming, assertions, mocking, React/API/E2E, anti-patterns | `12-test/` + `04-task-runner.md` | **Aucun**. Pas d'équivalent. **High-value import**. |

**Recommandation** : importer les 4 comme `agents/_shared/checklists/` dans ulk. Crédit Addy Osmani dans header de chaque fichier + `site/credits.md`. Les auditors existants les référencent via `see: _shared/checklists/xxx.md`.

---

## 6. Hooks — verdict

**Faut-il copier le hook `simplify-ignore` ?**

**Oui, avec caveats.**

**Rationale** :
- Résout un vrai problème : protéger le code perf-critical, manuellement tuné, ou intentionnellement complexe contre l'over-simplification. Utile pour crypto, compression, inline optim.
- ulk a déjà skill natif `simplify` + 2b3 light refactor. Mécanisme "don't touch" éviterait faux positifs.
- Implémentation solide : content-hash `shasum`, 3 events (PreToolUse Read + PostToolUse Edit/Write + Stop), cache `.claude/.simplify-ignore-cache/`.

**Caveats** :
- Requiert `jq`, `shasum`/`sha1sum`, Bash 3.2+ — vérifier dans `tools/check-tools.sh`.
- Limitations connues (single-line blocks, commentaires non standards) acceptables pour v1.
- À importer comme hook **optionnel** dans `.claude/hooks-examples/simplify-ignore.json` + doc dans `_shared/hooks-guide.md`. Pattern `--with-simplify-hook` dans `install.sh`.

---

## 7. Risques & gotchas

1. **Licence & attribution** : upstream MIT. Pillage de patterns OK, crédit Addy Osmani requis dans `site/credits.md` + header des fichiers importés. Pas de copie de code, seulement process/checklists/principes.

2. **Collisions de naming** : les deux systèmes utilisent "code-review", "security", "performance", "testing". ulk numéroté (`45-sargeras`), pas de collision fonctionnelle mais les docs doivent être claires sur le système référencé.

3. **Persona vs agent mismatch** : personas Addy = rôles Claude légers (instructions seules). Agents ulk = custom commands avec tools. Emprunter le framework, pas les définitions de rôle directement.

4. **Skill discovery tree manquant** : `using-agent-skills` d'Addy a un flowchart (idea-refine? → spec? → planning? → incremental? → test?). Bruce orchestre mais pas de decision tree explicite. À documenter dans `_shared/agent-router.md` ou intégrer à ULK-044 (Agent Registry auto-généré).

5. **Maintenance burden** : 3 nouveaux skills (CI/CD, deprecation, context) + 4 checklists + hook simplify-ignore ≈ ~200 lignes doc + ~100 lignes tooling. Gérable mais nécessite ownership. Assigner à Tony (50) ou Shuri (01).

---

## 8. Plan phase 3 révisé (après cartographie)

Le plan initial (3 PR) reste valide mais s'affine :

**PR #1 — Import checklists** (effort S)
- Créer `agents/_shared/checklists/{accessibility,performance,security,testing-patterns}.md`
- Headers avec crédit Addy Osmani + lien upstream
- Modifier `06-a11y-auditor.md`, `07-perf-auditor.md`, `45-sargeras.md` pour référencer via `see: _shared/checklists/xxx.md`
- Entrée `site/credits.md`

**PR #2 — Pattern 6-phases + champ `phase:`** (effort M, converge avec ULK-044)
- Ajouter champ `phase: define|plan|build|verify|review|ship` au frontmatter de tous les agents (extension ULK-044 Agent Registry)
- Nouveau doc `site/phases.md` mappant les 45+ agents sur la grille 6 phases
- README.md section "Phases" avec lien

**PR #3 — Skill `simplify` renforcé + hook optionnel** (effort S)
- Enrichir skill natif `simplify` avec heuristiques Addy (dead code, over-abstraction, premature optim, approval standard "good enough")
- Copier hook `simplify-ignore.sh` dans `.claude/hooks-examples/simplify-ignore.json` + doc `_shared/hooks-guide.md`
- Flag `--with-simplify-hook` dans `install.sh`
- Vérifier dépendances (`jq`, `shasum`) dans `tools/check-tools.sh`

**PR #4 — OPTIONNEL — Install path** (effort XS, si user OK)
- Flag `--with-addy-skills` dans `install.sh` (pattern `--with-community-skills` existant, ligne 406)
- Exécute `claude plugin marketplace add addyosmani/agent-skills` si CLI `claude` dispo, sinon instructions manuelles
- Pas de vendoring

**NE PAS inclure en phase 3** (reporté à ULK-049+) :
- Nouveaux agents CI/CD et deprecation (effort M chacun, mérite tickets séparés)
- Skill context-engineering standalone (converge avec `_shared/context-protocol.md`, à traiter avec ULK-044)
- Agent `09-launch.md` (nouveau slot, effort M, ticket séparé)

---

## 9. Questions ouvertes

1. **Addy `using-agent-skills` decision tree** vs Bruce orchestrator — faut-il que Bruce intègre ce pattern ou que le registry (ULK-044) le génère automatiquement ?
2. **Contract-first API** (Hyrum's Law) — est-ce qu'on enrichit Tony (50) ou on crée un nouvel agent api-design ?
3. **TDD** — extension de `04-task-runner.md` (mode TDD) ou nouvel agent dans `12-test/` ?

À trancher avant phase 3. Rodin (46) socratique est bien adapté pour ces questions.
