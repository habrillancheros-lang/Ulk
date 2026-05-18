---
title: "SARGERAS — Audit release 5.0.0"
type: audit
category: audit
date: 2026-05-14
tags: [audit, sargeras, release, 5.0.0]
status: active
previous: docs/11-audits/sargeras-2026-05-14.md
scope: release-5.0.0
delta_base: 1937572
---

# SARGERAS — Audit release 5.0.0 (ulk)

> Date : 2026-05-14 (release-lens) | Commit HEAD : f00558e (979 commits totaux)
> Stack : Markdown (87 agents) + Go (CLI ~10k lignes) + TypeScript (3 workspaces) + Astro 6 (site) + Swift (apps/macos/Ulk, ~2.4k lignes) + Node.js (cheatheet/tools/tests) + Bash (install wrapper 15L)
> Auditeur : Sargeras (Claude Code) — mode orchestré (lentille release 5.0.0)
> Scope : delta `1937572..HEAD` = **35 commits** · 127 fichiers · +5912 / −3829 lignes
> Audit précédent comparé : `docs/11-audits/sargeras-2026-05-14.md` (même jour, lentille générale, score 6.4/10)

---

## Score Global : 7.8 / 10 (+1.4 vs audit précédent — lentille release)

> **Lentille release** : ce score évalue spécifiquement la **production-readiness** du delta `1937572..HEAD` pour un bump majeur 5.0.0. Il est différent du score général parce que la majorité des commits du delta sont **des fixes de stabilisation** (CI verte, Go tests, sentinel, faru compat, frontmatter validation, agentskills.io conformance, P0/P1/P2/P3 WebFetch ban).

| Axe | Score | Δ release | Critiques | A surveiller |
|-----|------:|-----------|-----------|-------------|
| Architecture | 7.5/10 | +1.0 | Pas de breaking arch · `ulk clean` ajouté proprement (clean.go, 108L cmd + 164L internal) | Conflit `.faru` ↔ `faru.config.json` non résolu dans le delta |
| Qualité code | 8.5/10 | +1.0 | Go tests **233 pass / 0 fail** (vs 5 fail dans audit précédent) | 108 console.log (héritage, hors delta) |
| Sécurité | 9/10 | +1.0 | **0 vulnérabilité npm audit** (vs "2 modérées" rapportées 8h plus tôt — résolues) ; 0 secret | Renovate config enrichie (config:recommended + Astro/Biome/Actions groupés) |
| Performance | 8/10 | = | Pas d'impact perf du delta | install.sh wrapper 15L (intentionnel · dispatch top-level cmds) |
| Design System | N/A | = | Méta-toolkit | — |
| UX & Flows | N/A | = | CLI + doc | — |
| Cohérence | 7/10 | +2.0 | Frontmatter validation **CI step ajoutée** (`test-agents.yml`) ; tous agents invocables ont `invocation:` | Version `package.json: 4.3.0` non bumpée — release 5.0.0 demande un bump explicite |
| Infrastructure | 8.5/10 | +3.5 | **CI verte** : Go tests pass, build OK, frontmatter validation CI active | Pas de release tag `v5.0.0-rc1` sur HEAD |
| Documentation | 7.5/10 | +2.0 | `CHANGELOG.md` à jour pour 4.3.0 ; `framework/cli/CHANGELOG.md` mentionne déjà "v5.0.0-dev (arc ULK-265→ULK-271)" | `CHANGELOG.md` racine n'a **pas encore d'entrée 5.0.0** (à créer avant tag) |
| Dette technique | 7/10 | +1.0 | Tech debt mesurée et trackée (TECH_DEBT_AUDIT skill, sargeras audit récurrent) | 89 TODO MD résiduels (faux positifs prompts), 34 god files agents > 500L |

---

## Stack release-relevant

| Élément | Valeur | Statut release |
|---------|--------|----------------|
| Binaire Go `ulk` | go 1.26.2, cobra v1.10.2 | Build OK · `go test ./...` → 233 pass · coverage cmd 60.6%, installer 69.3%, registry 91.1%, config 91.4%, tui 78.6% |
| install.sh wrapper | 15 lignes (Bash) | Conforme à la promesse "15 lignes" ; auto-compile si binaire absent ou sources plus récentes |
| Distribution | goreleaser darwin/linux × amd64/arm64 + Homebrew tap `izo/tap/ulk` | Pas changé dans le delta — stable |
| CI workflows | 5 workflows (`test.yml`, `test-agents.yml`, `release.yml`, `macos-app.yml`, `macos-release.yml`) | Frontmatter validation step **ajoutée** dans `test-agents.yml` (commit 05600f3) |
| Registry | 87 agents (`registry.json` regénéré, `count: 87`) | Cohérent — pas de drift |
| App macOS | apps/macos/Ulk/ (Swift) | Inchangée dans le delta (chore: macos@v15 runner) |

---

## Métriques release (delta 1937572..HEAD)

| Métrique | Valeur | Contexte release |
|----------|--------|------------------|
| Commits dans le delta | **35** | Brief disait 7 — réalité 35 (merges + fixes inclus) |
| Fichiers modifiés | 127 | Mix code (Go, JS, Swift) + agents + skills + docs |
| Insertions | +5912 | Dont +486L pour `docs/11-audits/sargeras-2026-05-14.md` |
| Deletions | −3829 | Bruce extraction (`25-bruce.md` − ~300L vers `_shared/banner-mode-protocol.md` + `triple-questioning.md`) |
| Net | +2083 | Cohérent avec un release de stabilisation + 1 feature CLI (`ulk clean`) |
| Tests Go CLI | **233 pass / 0 fail** | ✅ Régression précédente (5 fail) résolue par commit ae466fb |
| Frontmatter validation CI | Active depuis 05600f3 | ✅ Prévient régression vue dans l'audit précédent |
| Agents avec `invocation:` manquant | **0** (parmi agents numérotés) | ✅ Résolu vs audit précédent (9 manquants) |
| npm audit (omit dev) | **0 vulnérabilités** | ✅ Résolu vs "2 modérées" 8h plus tôt |
| Context Manifest déployé | 15 agents (+7 dans delta P3 commit 46a7e33) | Adoption progressive saine |
| WebFetch éliminé des `tools:` | 7 agents (P0) | ✅ Migration complète curl.md |

---

## Lentille Release 5.0.0 — Breaking changes audit

### Breaking changes identifiés dans le delta

**Aucun breaking change utilisateur final identifié.** Le delta est composé exclusivement de :

1. **Internes Go (non-API)** : factorisation `parseInstallFlags`, ajout `registeredCmd()` mock, ajout `--with-mini-browser` flag, `ulk clean` nouvelle commande (additive).
2. **Conventions agent (interne au framework)** : retrait `WebFetch` des `tools:`, migration vers `curl.md`, ajout `context_budget`/`loads_files` (frontmatter opt-in, défaut sécurisé).
3. **Skills (SKILL.md)** : conformance à la spec agentskills.io (commit 9100398) — change le **format** des SKILL.md, mais ne casse pas l'API d'invocation (`/skill-name`).
4. **install.sh wrapper** : passe de 6 lignes (mentionné dans CLAUDE.md) à 15 lignes — **comportement utilisateur préservé** (mêmes commandes, dispatch transparent).
5. **Renovate** : enrichi (config:recommended + groupes Astro/Biome/Actions) — config bot, pas d'impact utilisateur.

### Breaking changes attendus pour un 5.0.0 (à arbitrer)

| Question | Statut | Recommandation |
|----------|--------|----------------|
| Le bump 4.3.0 → 5.0.0 est-il justifié sémantiquement ? | **À motiver** | Sans breaking change, semver demande un bump mineur (4.4.0). Si on souhaite signaler le saut **conceptuel** (CLI Go consolidée, agentskills.io conformance, mb adopté primaire, WebFetch banni), un major peut se défendre **éditorialement** mais à documenter en `BREAKING CHANGES` du CHANGELOG. |
| `WebFetch` retiré des `tools:` (7 agents P0) | Breaking si quelqu'un override | Documenter dans CHANGELOG "5.0.0 BREAKING : `WebFetch` n'est plus dans le default tools de 7 agents. Migration : curl.md (CLI) ou opt-in `tools: [..., WebFetch]` local." |
| install.sh 15L (vs 6L documenté) | Documentation | Mettre à jour CLAUDE.md ligne 51 ("install.sh — Wrapper 15 lignes" — déjà corrigé !). ✅ |
| 87 agents (vs 84/85 dans certains docs) | Documentation | Vérifier registry.md, README.md, site/. registry.json à 87 ✅. |
| Conformance SKILL.md → agentskills.io | Format interne, pas d'API | Documenter dans CHANGELOG comme "internal refactor — utilisateurs non impactés sauf si SKILL.md custom forké". |

### Compatibilité ascendante

- **`~/.claude/state.json` schema** : `SchemaVersion: 1` constant (cf. `framework/cli/CHANGELOG.md`). Commande `ulk migrate` idempotente disponible. ✅
- **Hooks** : tous opt-in (`--with-*`), pas de hook activé sans consentement explicite. ✅
- **MCPs** : pas de changement obligatoire ; caveman-shrink reste opt-in. ✅
- **CLAUDE.md projet** : pas de changement format. ✅
- **`framework/agents/` API** : `frontmatter` enrichi, mais les nouveaux champs (`context_budget`, `loads_*`, `permissions`) sont tous **optionnels**. Pas de migration forcée pour les agents tiers. ✅

---

## 1. Architecture & Structure — 7.5/10

### Constats (lentille release)

- **Nouvelle commande `ulk clean`** (commit f00558e) ajoutée proprement : `framework/cli/cmd/clean.go` (108L) + `framework/cli/internal/installer/clean.go` (164L) + `clean_test.go` (163L). Implémentation propre, dry-run par défaut, regen automatique des `framework/commands/` avant comparaison.
- **Bruce extraction** (commit b8cf729) : `25-bruce.md` allégé via extraction vers `_shared/banner-mode-protocol.md` (+68L) et `_shared/triple-questioning.md` (+65L). Bruce passe de 1170L (audit précédent) à 942L (registry confirme). Cible "< 600L" pas encore atteinte mais **progression nette**.
- **`mini-browser` (`mb`) adopté primaire** (commit 4c5919f) : `_shared/mini-browser-protocol.md` ajouté (+255L), `cli-tools-protocol.md` mis à jour. Cohabite proprement avec curl.md (texte) / shot-scraper (visuel) / obscura (parallèle).
- **`docs/11-audits/sargeras-2026-05-14.md`** : audit précédent du même jour préservé en `docs/11-audits/` (chemin alternatif). Cet audit-ci respecte la convention canonique `docs/audits/` (cf. `framework/agents/CLAUDE.md` § "Convention `docs/audits/` vs `docs/reports/`").

### Violations release

- **P2** — Conflit `.faru` (root) ↔ `faru.config.json` (root supprimé dans le delta) : le delta diff montre `faru.config.json` supprimé (`| 7 -`). ✅ Probable résolution implicite, à confirmer.
- **P3** — `docs/11-audits/` (un audit) vs `docs/audits/` (convention canonique) : duplication de chemin. Décider d'un canonique unique avant 5.0.0.

### Points forts release

- Nouvelles fonctionnalités CLI ajoutées sans casser l'existant.
- `_shared/` factorisation continue (Bruce extraction).
- Pas de god file aggravé dans le delta.

### Recommandations release

- Décider du chemin canonique audits : `docs/audits/` (CLAUDE.md ligne 519+) ou `docs/11-audits/` (Obsidian numbering). Cet audit est à `docs/audits/` conformément à la spec agent + au CLAUDE.md.
- Confirmer la suppression de `faru.config.json` (delta montre `-7L` net).

---

## 2. Qualité du code — 8.5/10

### Constats (lentille release)

- **Tests Go CLI** : `cd framework/cli && go test ./...` → **233 pass / 0 fail** sur 6 packages. ✅
- **Couverture Go** : `cmd` 60.6% · `installer` 69.3% · `registry` 91.1% · `config` 91.4% · `tui` 78.6%. `cmd` est le plus bas (logique : beaucoup de glue Cobra), mais reste correct.
- **biome.json** ajouté (commit b8cf729) : Biome 1.9.4 configuré sur `framework/packages` + `framework/cheatheet` (`"lint": "biome check ..."` ajouté à `package.json`). ✅ Résolu vs audit précédent ("Pas de linter configuré").
- **Frontmatter validation CI** : `test-agents.yml` ajoute un step de validation pour les agents numérotés (commit 05600f3). ✅ Prévient la régression "agents sans `invocation:`" vue dans l'audit précédent.
- **WebFetch éliminé** : retiré des `tools:` de 7 agents (P0, commit 0a30469), corps mis à jour sur 18 agents (P1, commit 29325c3), defuddle→curl.md sur 3 agents (P2, commit 474a051), 100% CLI (P3, commit 41d76e6). Migration **complète et propre**.
- **Context Manifest** : déployé sur 7 agents clés (commit 46a7e33), total 15 agents avec `context_budget:` déclaré. Adoption progressive saine.

### Violations release

- **P3** — `cmd` coverage 60.6% est en-deçà des autres packages. Cibler 75%+ pour 5.0.0 ne serait pas un blocker mais une bonne hygiène.

### Points forts release

- **CI verte** : régression Go tests précédente (5 fail) résolue.
- **Linter ajouté** : biome.json + script `lint` dans package.json.
- **Validation CI agents** : nouveau step active.
- **Migration WebFetch→curl.md complète** : P0+P1+P2+P3 tous mergés.

### Recommandations release

- Tag release `v5.0.0-rc1` immédiat techniquement possible côté qualité.
- Documenter la conformance agentskills.io dans CHANGELOG (commit 9100398) comme item majeur du release.

---

## 3. Sécurité — 9/10

### Constats (lentille release)

- **`npm audit --omit dev`** : **0 vulnérabilités** (vs "2 modérées" dans audit précédent ce matin). Le delta a vraisemblablement absorbé un `npm audit fix` ou un bump transitif via Renovate.
- **`renovate.json` enrichi** (commit 3ea278d) : `config:recommended` + `:dependencyDashboard` + `:semanticCommits` + schedule lundi 9h + groupes (Astro, Biome, GitHub Actions, @types/*) + TypeScript major sous approbation. Hygiène mature.
- **0 secret commité** sur toute la surface (rg `password|secret|api_key|token` excluant exemples, tests, lockfiles, env.example).
- **`install.sh` wrapper 15L** : `set -euo pipefail`, `exec` final, pas d'`eval`, pas de `wget|sh`. ✅
- **Sentinel hook** corrigé (3 commits fix : c8af245, ae3fdbc, 44fc262) : `SENTINEL_BYPASS=1` détecté inline + prefix ; ne bloque pas hors projets ulk ; `/ulk:xavier` invocation invalide corrigée. Solide pour pre-push/pre-deploy.

### Violations release

- Aucune P0/P1/P2.
- **P3** — Aucune signature GPG ni provenance attestée sur les binaires goreleaser. Pour un major 5.0.0 distribué via Homebrew, considérer SLSA L2+ ou signature.

### Points forts release

- Hygiène secrets parfaite sur 979 commits.
- Sentinel hardened dans le delta.
- Renovate config mature.
- 0 vulnérabilités npm.

### Recommandations release

- Considérer signature des artefacts goreleaser pour 5.0.0 (cosign ou GPG).
- Activer GitHub Dependabot **en plus** de Renovate ? Redondant — Renovate suffit.

---

## 4. Performance — 8/10

### Constats (lentille release)

- **Aucun impact perf** mesurable du delta.
- **install.sh wrapper** : 15L Bash, compile Go conditionnellement (`if [ ! -x bin/ulk ] || [ -n "$NEWEST_SRC" ]`). Le check `find -newer` est rapide même sur des arbres profonds.
- **Go build** : `go build -o /tmp/ulk-test ./framework/cli/` → success en quelques secondes.
- **`mb` (mini-browser)** : adopté primaire — pour usage agent navigateur stateful, gain perf attendu vs alternatives (Puppeteer/Playwright/chrome-devtools-mcp).
- **`shot-scraper enabledByDefault: true`** (commit 5080d8b) : activé par défaut, install d'office. À surveiller en CI si install temps allongé.

### Violations release

- Aucune.

### Recommandations release

- Mesurer le temps d'install ulk de base sur Linux CI (post-changements shot-scraper default + mb).

---

## 5. Cohérence — 7/10

### Constats (lentille release)

- **`framework/cli/CHANGELOG.md`** : mentionne déjà `v5.0.0-dev (arc ULK-265 → ULK-271 + GO-001..GO-011)`. La CLI Go a son propre cycle de version (`schema 1`, `ulk migrate`).
- **`CHANGELOG.md` racine** : dernière entrée `[4.3.0] - 2026-05-14`. **Pas d'entrée 5.0.0 préparée**. ⚠️ À créer avant tag.
- **`package.json`** : `"version": "4.3.0"` (root). Non bumpée vers 5.0.0. ⚠️ À bumper avant release.
- **Versions à propager** lors du bump 5.0.0 :
  - `package.json` (root)
  - `site/package.json` (workspace)
  - `framework/packages/*/package.json` (3 workspaces : core, status-board, ulk-sdk)
  - `apps/macos/Ulk/Package.swift` (Swift PM)
  - `framework/cli/Makefile` ou tag goreleaser
- **Frontmatter validation CI** active : prévient les régressions de cohérence agent. ✅
- **Documentation alignée** : CLAUDE.md mentionne désormais "15 lignes" pour install.sh (auparavant "6 lignes" — corrigé dans le delta).

### Violations release

- **P0** — `package.json` non bumpé vers 5.0.0 (toujours 4.3.0). **Blocker tag** si release nommée 5.0.0.
- **P0** — `CHANGELOG.md` racine sans entrée `[5.0.0] - 2026-05-14`. **Blocker tag** documentaire.
- **P2** — Audit dupliqué : `docs/11-audits/sargeras-2026-05-14.md` + `docs/audits/sargeras-2026-05-14.md` (le présent fichier). Décider d'un canonique.

### Points forts release

- Frontmatter validation CI ajoutée — la cohérence agents est désormais enforced.
- Migration agentskills.io appliquée systématiquement sur toutes les SKILL.md.

### Recommandations release

- **Avant tag** : bumper toutes les versions (package.json racine + workspaces + Swift Package + CHANGELOG.md entrée 5.0.0).
- **Avant tag** : décider d'un chemin canonique pour les audits (`docs/audits/` est conforme à `framework/agents/CLAUDE.md`).

---

## 6. Infrastructure & DevOps — 8.5/10

### Constats (lentille release)

- **CI verte** : Go tests pass (233/233), build OK. Régression précédente (5 fail) résolue par `ae466fb` + `8f345a3` (`with-caveman-shrink` + `with-curl-md` enregistrés dans `registeredCmd()` mock + `ProgressTool` câblé).
- **5 workflows actifs** : `test.yml`, `test-agents.yml` (frontmatter validation ajoutée), `release.yml`, `macos-app.yml`, `macos-release.yml`.
- **Renovate enrichi** : config:recommended + dependencyDashboard + groupes Astro/Biome/Actions, auto-merge @types/* et Actions minor/patch.
- **Goreleaser** : darwin + linux × amd64 + arm64 (`.tar.gz`), homebrew tap `izo/homebrew-ulk`. Pas changé dans le delta — stable et prêt pour tag.
- **`ulk doctor`**, **`ulk self-update`**, **`ulk migrate`**, **`ulk completion`** : tous documentés dans `framework/cli/CHANGELOG.md` v5.0.0-dev. Tests d'intégration `cmd/integration_test.go` (7 scénarios E2E).

### Violations release

- **P3** — Pas de release `v5.0.0-rc1` taggée. Goreleaser triggered on tag — sans tag, pas de binaires 5.0.0.

### Points forts release

- Infrastructure release-ready : tag → goreleaser → homebrew → install.sh wrapper → ulk install. Pipeline complet.
- CI multiplateforme (ubuntu + macos) + 5 workflows distincts.

### Recommandations release

- **Tag `v5.0.0-rc1`** une fois les P0 cohérence (version bumps + CHANGELOG entrée) résolus.
- Tester goreleaser avec `--snapshot` localement avant tag de release.

---

## 7. Documentation — 7.5/10

### Constats (lentille release)

- **`CHANGELOG.md` racine** : entrée [4.3.0] - 2026-05-14 complète et détaillée (Added/Changed/Fixed). Inclut tous les changements **majeurs** : agents #61-64, app macOS, Managed Agents, Auto Dream, curl.md, mb, Obscura, shot-scraper default, caveman-shrink, tech-debt, agentskills.io, Context Mode, Accountability, Sentinel, Bruce Banner Mode.
- **MAIS** : aucune entrée `[5.0.0] - 2026-05-14` préparée alors que la cible est 5.0.0.
- **`framework/cli/CHANGELOG.md`** : référence déjà `v5.0.0-dev (arc ULK-265 → ULK-271 + GO-001..GO-011)`.
- **`framework/agents/CLAUDE.md`** : mentionne explicitement la séparation `docs/audits/` (récurrents) vs `docs/reports/` (ponctuels). Conformité respectée par cet audit.
- **`MIGRATION.md` (framework/cli/)** : présent — guide de migration utilisateur (state.json schema).
- **`docs/11-audits/sargeras-2026-05-14.md`** : audit précédent du jour (lentille générale, 486L) — référencé dans le frontmatter `previous` du présent rapport.

### Violations release

- **P0** — Pas d'entrée `[5.0.0]` dans `CHANGELOG.md` racine. **Blocker release-tag** (cf. axe Cohérence).
- **P2** — Pas de "BREAKING CHANGES" documentés explicitement, alors que 5.0.0 mérite une section (même si chaque breaking est mineur, l'agrégation justifie le major).

### Points forts release

- CHANGELOG racine 4.3.0 exhaustif et bien structuré.
- CLI CHANGELOG décrit déjà l'arc 5.0.0-dev.
- MIGRATION.md disponible.

### Recommandations release

- **Créer l'entrée `[5.0.0] - 2026-05-14`** dans `CHANGELOG.md` avec sections :
  - `### Breaking Changes` (WebFetch retiré des tools default · SKILL.md spec change · install.sh wrapper · 87 agents)
  - `### Added` (ulk clean · Context Manifest · mb primary · curl.md primary · Renovate enrichi · biome.json · frontmatter validation CI)
  - `### Changed` (Bruce extraction · SKILL.md → agentskills.io · agents 35 fixes)
  - `### Fixed` (Go tests · sentinel · faru compat · install_helpers_test)
  - `### Migration` (rappel `ulk migrate` + opt-in WebFetch local)

---

## 8. Dette technique — 7/10

### Constats (lentille release)

- **TECH_DEBT_AUDIT skill** disponible (`--with-tech-debt-skill`, ksimback MIT) — complémentaire à sargeras.
- **God files agents > 500L** : 34 (stable vs audit précédent). Bruce extraction réduit `25-bruce.md` de 1170 → 942L mais reste 34 god files globaux.
- **89 TODO MD** : héritage, faux positifs (mots-clés dans prompts d'agents).
- **TODO/FIXME code** : 14 (acceptable, non aggravé par le delta).
- **Branches stale** : 5 (non audité dans le delta).

### Violations release

- **P2** — 34 god files agents > 500L : pas un blocker release mais à roadmaper pour 5.x.
- **P3** — `_legacy/` (site) : non archivé (héritage).

### Points forts release

- Dette mesurée et trackée régulièrement (sargeras audit + tech-debt-audit skill).
- Pas d'aggravation dette dans le delta — au contraire, Bruce extraction est une réduction.

### Recommandations release

- Roadmap 5.1.x : extraire les sections protocolaires de `shuri (01)`, `steve (27)`, `gandalf (34)`, `lovecraft (47)` vers `_shared/`.

---

## Top 10 Actions Prioritaires (release-lens)

| # | Axe | Sévérité | Action | Fichier(s) | Effort |
|---|-----|----------|--------|-----------|--------|
| 1 | Cohérence | **P0** | Bumper version `4.3.0` → `5.0.0` | `package.json` racine + workspaces (`site/package.json`, `framework/packages/*/package.json`) + `apps/macos/Ulk/Package.swift` | S |
| 2 | Documentation | **P0** | Créer entrée `[5.0.0] - 2026-05-14` dans `CHANGELOG.md` racine avec section `Breaking Changes` | `CHANGELOG.md` | S |
| 3 | Documentation | P1 | Documenter le retrait `WebFetch` des `tools:` (7 agents) comme breaking change explicite | `CHANGELOG.md` § Breaking | XS |
| 4 | Cohérence | P1 | Décider du chemin canonique audits (`docs/audits/` recommandé · CLAUDE.md `framework/agents/CLAUDE.md` ligne 519) | `docs/` | XS |
| 5 | Infrastructure | P1 | Tag `v5.0.0-rc1` après P0 résolus → trigger goreleaser | `git tag` | XS |
| 6 | Architecture | P2 | Confirmer suppression `faru.config.json` (le delta montre `-7L`) | racine | XS |
| 7 | Sécurité | P2 | Considérer signature GPG/cosign des binaires goreleaser pour 5.0.0 | `.goreleaser.yml` | M |
| 8 | Qualité code | P3 | Cibler 75%+ coverage Go `cmd` (60.6% actuel) | `framework/cli/cmd/*_test.go` | M |
| 9 | Dette | P3 | Roadmaper extraction protocolaire (shuri, steve, gandalf, lovecraft) pour 5.1.x | `framework/agents/` | L |
| 10 | Documentation | P3 | Migration guide utilisateur pour 4.x → 5.x (en plus de `MIGRATION.md` CLI) | `docs/guides/migration-5.0.0.md` | M |

---

## Ce qui fonctionne bien (delta release)

1. **CI complète et verte** : 5 workflows, frontmatter validation CI ajoutée, Go tests 233/233.
2. **Migration WebFetch→curl.md disciplinée** : 4 commits P0/P1/P2/P3 distincts, traçables, complets.
3. **Bruce extraction** : preuve que la factorisation `_shared/` continue.
4. **agentskills.io conformance** : alignement sur le standard upstream, valeur long-terme.
5. **`ulk clean`** : feature additive bien implémentée (test coverage 163L pour 164L code).
6. **Renovate enrichi** : automatisation deps mature.
7. **biome.json ajouté** : linter présent (P2 d'audit précédent résolu).
8. **0 vulnérabilité npm audit** (vs 2 modérées 8h plus tôt).
9. **Context Manifest progressif** : 15 agents équipés (dont 7 nouveaux dans le delta), opt-in propre.
10. **Sentinel hardened** : 3 fixes successifs, robuste pour pre-push/pre-deploy.

---

## Verdict release 5.0.0

### 1. Le projet est-il prêt pour la production / le tag 5.0.0 ?

**OUI — sous réserve de résolution de 2 blockers P0 documentaires** :

1. **Bumper les versions** (`package.json` racine + workspaces + `apps/macos/Ulk/Package.swift`) de `4.3.0` → `5.0.0`.
2. **Créer l'entrée `[5.0.0] - 2026-05-14`** dans `CHANGELOG.md` racine avec section `Breaking Changes` explicite.

Une fois ces 2 actions XS/S faites (effort < 1h cumulé), le projet est **techniquement** prêt pour `git tag v5.0.0` → goreleaser → homebrew. Le delta `1937572..HEAD` est un release de stabilisation + fonctionnalités additives, sans breaking change utilisateur final. Le saut majeur 5.0.0 est défendable **éditorialement** comme jalon (CLI Go consolidée, mb/curl.md adoptés primaires, WebFetch banni, agentskills.io, Auto Dream stable, Context Manifest, Bruce Banner Mode) plutôt que comme rupture API.

### 2. Les 3 risques majeurs

1. **Cohérence version** : si tag 5.0.0 sans bump `package.json`, `npm version` / `npm publish` / Homebrew formula auto-détectent un mismatch potentiel.
2. **Breaking caché — `WebFetch` retiré** : un utilisateur qui dépendait du `WebFetch` par défaut sur picsou/shuri/etc. verra ses scripts péter silencieusement. **Doit être documenté en gras dans BREAKING CHANGES** avec workaround (`tools: [..., WebFetch]` override local).
3. **Documentation 5.0.0 absente** : sans CHANGELOG entrée, les utilisateurs Homebrew (`brew upgrade ulk`) ne sauront pas ce qui change.

### 3. Les 3 atouts majeurs

1. **CI verte + frontmatter validation CI** : prévient durablement les régressions agents.
2. **Migration WebFetch→curl.md complète et propre** : modèle d'exécution pour futures migrations CLI.
3. **Stabilisation generalisée** : sentinel/faru/Go tests/install_helpers tous fixés dans le delta — base saine pour 5.x.

---

## Comparaison avec audits précédents

| Audit | Date | Score global | Verdict |
|-------|------|-------------:|---------|
| `docs/11-audits/sargeras-2026-04-10.md` | 2026-04-10 | (non chargé) | — |
| `docs/11-audits/sargeras-2026-04-18.md` | 2026-04-18 | (non chargé) | — |
| `docs/11-audits/sargeras-2026-04-21.md` | 2026-04-21 | 7.7/10 | Base de comparaison |
| `docs/11-audits/sargeras-2026-05-14.md` | 2026-05-14 (matin, lentille générale) | 6.4/10 (−1.3) | CI rouge, 5 fail Go, 9 agents sans invocation, 2 vulnerabilities npm |
| **`docs/audits/sargeras-2026-05-14.md`** (ce rapport) | 2026-05-14 (release-lens) | **7.8/10 (+1.4)** | Delta 1937572..HEAD a résolu les régressions, prêt 5.0.0 sous réserve P0 documentaires |

**Interprétation** : l'audit du matin (6.4/10) a déclenché les fixes (35 commits du delta). Cet audit confirme la résolution. La lentille release explique le saut +1.4 — on évalue spécifiquement la fitness for tag, pas l'état global cumulé du repo.

---

## Annexes

### A. Commits clés du delta (35 commits, ordre récent → ancien)

```
f00558e feat(cli): add `ulk clean` command to remove orphaned files
41d76e6 fix(agents): 100% CLI — picsou(26) WebSearch→curl.md + retrait tools:
46a7e33 feat(agents): P3 — Context Manifest sur 7 agents clés
474a051 fix(agents): P2 — defuddle→curl.md sur shuri/gandalf/lovecraft
29325c3 fix(agents): P1 — corps WebFetch→curl.md + obsidian-doc-protocol sur 18 agents
0a30469 fix(agents): P0 — retirer WebFetch de tools: (7 agents)
3ea278d fix(residuals): design-source-protocol scope note + Renovate monorepo config
b8cf729 feat(quality): A+B+C+D — Biome, Bruce extraction, branches, deps
05600f3 ci(agents): add frontmatter validation step for all numbered agents
ae466fb fix(ci): P0 Go tests verts + P1 doc desyncs corrigés
ad6c079 Merge pull request #165 from izo/claude/study-mini-browser-cli-fA16l
4c5919f feat(cli): adopt mini-browser (mb) as primary required browser CLI
6aa230e chore: drop unintended go module drift after report update
4119549 chore: complete merge-conflict resolution cycle
bade61f Merge origin/main and resolve install flag test conflict
f63b244 Merge pull request #162 from izo/claude/fix-sentinel-pre-push-OuPb4
5e38534 Merge pull request #164 from izo/claude/fix-sentinel-push-error-aOP9A
8f345a3 fix(test): ajouter with-caveman-shrink et with-curl-md dans registeredCmd
e2de45c fix(test): câbler ProgressTool dans captureCtx — TestBundleModuleDryRunSkipsExec
44fc262 fix(sentinel): SENTINEL_BYPASS=1 prefix ignoré + invocation /ulk:xavier invalide
0b38ffd Merge pull request #163 from izo/claude/faru-compat-agents
ae3fdbc fix(sentinel): ne pas bloquer hors projets ulk (pas de .ulk/config.json)
8068291 fix(agents): faru full compatibility — spec alignment + agents wiring
c8af245 fix(sentinel): detect SENTINEL_BYPASS=1 inline in command string
9100398 feat(skills): conform all SKILL.md to agentskills.io specification
324d6e1 docs(rules): add skills-authoring.md — agentskills.io spec compliance guide
9e057f3 feat(skills): conform all SKILL.md to agentskills.io specification
db1dc2c chore: drop unintended go module drift
ec1ce20 chore: finalize conflict-resolution and validation status
b00eef0 Merge origin/main and resolve PR conflicts
9b10d60 Merge pull request #142 from izo/claude/shot-scraper-always-on
094aacb fix: pip3 install in cli-tools-protocol (align with installer)
5080d8b feat: shot-scraper enabled by default — universal web capture CLI
1f5e493 Potential fix for pull request finding
d7aafd8 feat(skills): add /tech-debt-audit skill (ksimback, MIT, opt-in)
```

### B. Versions à propager pour tag 5.0.0

```bash
# Root + workspaces
sed -i '' 's/"version": "4.3.0"/"version": "5.0.0"/' package.json
sed -i '' 's/"version": "4.3.0"/"version": "5.0.0"/' site/package.json
for pkg in framework/packages/*/package.json; do
  sed -i '' 's/"version": "4.3.0"/"version": "5.0.0"/' "$pkg" 2>/dev/null
done
# Swift Package
# (apps/macos/Ulk/Package.swift — vérifier ligne version)

# Tag
git add -A && git commit -m "chore(release): bump version to 5.0.0"
git tag -a v5.0.0 -m "Release 5.0.0 — CLI Go consolidée, mb/curl.md primaires, agentskills.io"
git push origin main --tags
```

### C. Squelette CHANGELOG.md `[5.0.0]`

```markdown
## [5.0.0] - 2026-05-14

### Breaking Changes

- **`WebFetch` retiré des `tools:` par défaut** sur 7 agents (P0, picsou(26), …).
  Migration : `curl.md` est désormais le premier réflexe pour URL→Markdown.
  Workaround si vous override : ajouter `tools: [..., WebFetch]` dans votre agent local.
- **SKILL.md conformance agentskills.io** : format `<!-- agentskills:meta -->` enforced.
  Si vous forkez une SKILL.md, ré-aligner sur la spec : voir `.claude/rules/skills-authoring.md`.
- **`install.sh` wrapper Go** : 15 lignes, compile/dispatch vers `ulk install`.
  Comportement utilisateur préservé — les commandes `./install.sh --with-*` continuent de fonctionner.

### Added
- `ulk clean` : nettoyage des fichiers orphelins après renaming agents/skills.
- `mini-browser` (`mb`) adopté CLI navigateur primaire (activé par défaut).
- `curl.md` adopté CLI URL→Markdown primaire (activé par défaut).
- `shot-scraper` activé par défaut (universal web capture).
- Frontmatter validation CI step dans `test-agents.yml`.
- `biome.json` + script `lint` dans `package.json` racine.
- Context Manifest déployé sur 7 nouveaux agents (15 au total).

### Changed
- Bruce (25) extraction protocolaire vers `_shared/banner-mode-protocol.md` + `triple-questioning.md`.
- Renovate config enrichie (config:recommended + groupes Astro/Biome/Actions).

### Fixed
- Tests Go CLI (`TestParseInstallFlagsDefaults`, `TestParseInstallFlagsBoolsPropagate`) : 233/233 pass.
- Sentinel hook : `SENTINEL_BYPASS=1` détecté inline + prefix ; ne bloque pas hors projets ulk.
- Faru compatibility : spec alignment + agents wiring complet.

### Migration

```bash
brew upgrade ulk            # ou ./install.sh
ulk migrate                  # idempotent — met à jour state.json schema
```
```

---

*Audit produit par sargeras (45) le 2026-05-14 — release-lens 5.0.0 sur delta `1937572..HEAD`.*
