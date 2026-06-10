---
title: Remédiation audit Sargeras 2026-06-09 (6.1/10)
type: task
priority: medium
status: done
assigned: Mathieu Drouet
created: 2026-06-09
edited: 2026-06-10
description: Résorber les findings P0/P1/P2 de l'audit sargeras du 2026-06-09 — dette de propagation post-archivage 93→77 + gate de test absent
---

# Remédiation audit Sargeras 2026-06-09

## Contexte

Audit omniscient sargeras du 2026-06-09 : **score global 6.1/10 (−1.0 vs 7.1 le 2026-05-26)**. Rapport complet : `docs/audits/sargeras-2026-06-09.md`.

La régression n'est pas une dégradation du code (fondamentaux intacts : 0 `any` TS, 0 `panic` Go, biome clean, 0 dépendance obsolète, sécurité 8.5/10 stable) mais une **dette de propagation** : l'archivage 93→77 agents (epic consolidation-maturité v7, fermée par 6fca722) n'a mis à jour que le pipeline auto-généré (registry.json/md, parfaits) en laissant ~40 références mortes dans le site, le README, les exports multi-LLM et les protocoles de routage `_shared/`. S'ajoute la suppression totale de la CI (`ef8de6f`) sans gate de test de remplacement — les **4 tests actuellement rouges** sont passés inaperçus pendant 42 commits.

**Cause racine** : la doc manuelle recopie les chiffres au lieu de les dériver de `registry.json`. Corriger les occurrences ne suffit pas — il faut les faire générer, sinon le drift reviendra au prochain archivage.

## Scores par axe

| Axe | Score | Δ |
|-----|------:|---|
| Architecture | 7/10 | = |
| Qualité code | 7.5/10 | −0.5 |
| Sécurité | 8.5/10 | = |
| Performance | 6/10 | −2.0 |
| Cohérence | 5/10 | −2.0 |
| Infrastructure | 4/10 | = |
| Documentation | 5/10 | −2.0 |
| Dette technique | 6/10 | −1.0 |

## Critères d'acceptation

### P0 — bloquants

- [x] Gate de test automatisé rétabli : `go test ./...` + `node --test` en pre-push — `scripts/hooks/pre-push` (lot C). ⚠️ Reste local (contournable par `--no-verify`) — recommandation re-audit : re-câbler `test.yml` minimal cloud
- [x] `framework/agents/CLAUDE.md:7,29` : "98 agents" → 77 (lot A, dérivé de registry)

### P1 — tests rouges

- [ ] `framework/tests/cheatheet.test.mjs:234,253` réparés — aucun `.agent.yaml` dans `framework/managed-agents/` : trancher (générer avant assert / skip si opt-in inactif / réparer `generate-managed-agents.cjs`)
- [ ] `framework/packages/status-board/tests/exporter.test.js:44,64` découplés de la donnée live du repo (fixtures dédiées)
- [ ] Script `test` de `@ulk/status-board` robuste au cwd (`npm run test -w` échoue depuis la racine)

### P1 — propagation archivage 93→77

- [ ] Routage `_shared/` purgé des 16 agents archivés : `discovery-protocol.md:127-132`, `phase-grid.md:37,46,47`, `memory-protocol.md` (obsidian-vault 5× → lovecraft), `banner-mode-protocol.md:14`, `context-protocol.md:16,98`, `anthropic-skills-protocol.md:32,37`, `pencil-spec.md:4`, protocoles curl-md/mini-browser/obscura (seo-auditor) — remapper : killbill→picsou (56), rodin→benjamin (64)
- [ ] Site purgé : `site/src/lib/sphere-mapping.ts` (11 mappings morts) + `site/src/lib/agent-icons.ts` (~18 icônes mortes)
- [ ] Comptes d'agents **dérivés de registry.json** (pas corrigés à la main) : `site/src/layouts/BaseLayout.astro:21` + 7 occ. site, `README.md:258,264,272`, `AGENTS.md:5,15`, `GEMINI.md:9,16` + check pre-commit qui échoue sur un compte hardcodé divergent
- [ ] `CLAUDE.md:141` : "prochain #: 76" → 77 (76 = jean-claude, déjà pris)

### P1 — release & deploy

- [ ] `CHANGELOG.md` : entrée `[6.0.2]` (tag du 2026-05-27 sans entrée) + entrée archivage 2026-06-09 + purge des comptes 95/98 dans `[Unreleased]`
- [x] Déploiement site tranché et versionné : **GitHub Pages** (lot E, 2026-06-10) — workflow `.github/workflows/deploy-site.yml` (artifact flow), `site/public/CNAME`, custom domain configuré côté repo, `vercel.json` supprimé, `CLAUDE.md` + guide 32 alignés. ⚠️ 2 actions externes restantes (voir Avancement)
- [ ] Découpage god files Go : `framework/cli/tui/dashboard/model.go` (1208L) + `cmd/install.go` (864L)

### P2

- [ ] Sécurité supply-chain : pinner `npx skills add` (SHA ou checksums dans `skills-sources.json`) — `internal/installer/catalog.go:562,634`, `cmd/skills.go:86,92` (CWE-494)
- [ ] `catalog.go:504` : `curl|bash` curl.md → `npm install -g curl.md`
- [ ] `site/public/illustrations/raw/*.jpg` (~30M, intendants.jpg 22.7M) sortis de git (git-lfs ou externe) — `.git` à 201M
- [ ] `package.json:3` bump 6.0.2 ; `CLAUDE.md:15` "15 lignes" → 21 (récidive 2026-05-26) ; CLAUDE.md dégraissé sous 2 500 tokens (3 269 actuels)
- [ ] `.env.example` créé (HOMEBREW_TAP_TOKEN, ULK_VERSION)
- [x] 4 branches stale supprimées (2026-06-10) après vérification des commits uniques : `V6` + `trusting-edison` (0 commit unique), `skills-specification-review` (1) + `audit-content-documentation` (7, traduction FR du site du 2026-05-14) supprimées sur décision utilisateur — perte assumée, le site a été refondu depuis (Panthéon)

### P3 (opportuniste)

- [ ] `package-lock.json` dé-ignoré (`.gitignore:28`)
- [ ] `.goreleaser.yml:40` description "85 agents" corrigée
- [ ] `govulncheck ./...` ajouté au gate restauré
- [ ] TODO stub `framework/managed-agents/triggers/routines/lovecraft-daily.ts:109` résolu

## Avancement — session 2026-06-09 (lots A→D + F partiel)

### ✅ Fait

**Lot A — comptes dérivés de registry.json (P0+P1)**
- `framework/agents/CLAUDE.md` (P0), root `CLAUDE.md` (#77 + install.sh 21L), `README.md`, `AGENTS.md`, `GEMINI.md`, site (4 fichiers), `model-policy.md` (en-tête + table opus recalée 22), `credits-manual.json`, `releases-index.html`, `ulk-schema.svg` → tous à 77.
- **Garde-fou** : `ulk agents stats` réconcilie désormais 6 cibles (+ GEMINI.md + README.md) ; nouveau test Go `TestReconcileTargetsMatchRegistry` (échoue sur drift). Réconciliation 6/6 OK.

**Lot B — 4 tests rouges (P1)**
- `cheatheet.test.mjs` : hook `before` génère les `.agent.yaml` gitignorés avant assert. 30/30.
- `status-board/exporter.test.js` : fixtures déterministes (`tests/fixtures`) au lieu du repo live. 17/17.
- script `test` de `@ulk/status-board` : glob `tests/*.test.js` (cwd-robuste).

**Lot C — gate de test (P0)**
- `scripts/hooks/pre-push` : `go test` + `node --test` (generators, golden, core, status-board) ; `prepare` chmod le hook. Gate vert.

**Lot D — propagation archivage (P1)**
- `sphere-mapping.ts` : 21 mappings morts retirés, 2 remaps (56-killbill→56-picsou, 63→76-jean-claude). 0 mort.
- `agent-icons.ts` : 18 icônes mortes retirées (picsou 56 conservé). tsc OK.
- `_shared/*.md` (16 fichiers) : routage purgé des 16 archivés, chaîne de délégation `obsidian-vault→lovecraft` réparée, model-policy opus recalé 22.

**Lot F — partiel**
- `CHANGELOG.md` : entrée `[6.0.2]` + entrée archivage 2026-06-09 + comptes 95/98 purgés de `[Unreleased]`. ✅
- `package.json` 6.0.2 · `.goreleaser.yml` "85"→77. ✅
- Sécu : `catalog.go` curl.md `curl|bash`→`npm install -g` (CWE-494). ✅
- `.env.example` créé (HOMEBREW_TAP_TOKEN, ULK_VERSION, GEMINI/OPENAI/RESEND…). ✅

### ⏸️ Différé (avec raison)

- **God files Go** (`model.go` 1208L, `install.go` 864L — P1, effort L) : touche le TUI dashboard **sans couverture de test UI** → refacto à faire en session dédiée + test manuel, pas en fin de contexte.
- **Assets raw** `site/public/illustrations/raw/*.jpg` (P2) : ce sont les **sources** des duotones. `git rm` perdrait l'art source → besoin d'une destination (git-lfs / externe) à décider. Non destructif. (Shrink `.git` = filter-repo, dangereux.)
- **Branches stale distantes** (P2) : `git push origin --delete` est outward → confirmation requise (sentinel bloque de toute façon).
- **npx skills SHA-pinning** (P2, catalog.go:562,634 + skills.go) : décision de maintenance per-skill (checksums dans skills-sources.json) à arbitrer.
- **package-lock.json dé-ignoré** (P3) : change le comportement de build, valeur moindre.
- **Lot E — déploiement site** : ✅ tranché **GitHub Pages** (2026-06-10). Découverte en chemin : `ulk.regrets.app` était en réalité servi par le **VPS Coolify** (nginx, DNS A → 72.60.186.64), avec un déploiement **stale du 4 juin** (l'auto-deploy ne suivait plus les pushes) — aucune des 3 sources documentées n'était la vraie. Fait côté repo : workflow `deploy-site.yml` (artifact flow, paths `site/**`), `site/public/CNAME`, custom domain posé via API, `vercel.json` supprimé, CLAUDE.md + guide 32 alignés. **2 actions externes restantes (utilisateur)** :
  1. **DNS registrar** (`regrets.app`) : faire pointer `ulk.regrets.app` vers GitHub Pages (CNAME `izo.github.io.` recommandé) au lieu de l'A record `72.60.186.64` — la vérification HTTPS Pages se fera alors automatiquement.
  2. **Coolify (VPS)** : arrêter/supprimer l'app qui sert le site (le Dockerfile racine devient self-host de secours — conservé, non destructif). `releases.regrets.app` n'est pas concerné.
- `ulk-schema.svg` mémoire « 7 → 9 agents » corrigé au passage ; reste un fichier visuel mono-ligne (faible enjeu factuel).

### État tests
go test 7/7 · cheatheet 30/30 · agents-golden 544/544 · @ulk/core 105/105 · status-board 17/17 · biome 42 fichiers clean · réconciliation 6/6.

## Avancement — session 2026-06-10 (re-audit, DoD validé)

**Re-run sargeras (2026-06-10)** : rapport `docs/audits/sargeras-2026-06-10.md`.

| Critère DoD | Cible | Réel | Verdict |
|---|---|---|---|
| Score global | ≥ 7/10 | **7.6/10** (+1.5 vs 6.1) | ✅ |
| Tests rouges | 0 | 0 (go 342 · cheatheet 30/30 · golden 544/544 · core 105/105 · status-board 17/17 · reconcile go) | ✅ |
| Hardcoded drift (surfaces vivantes) | 0 | 0 | ✅ |

**Carte fermée — DoD atteint au sens fort.**

### Précisions du re-audit
- Les « 3 refs hardcodées résiduelles » du snapshot godspeed ne sont **pas** des drifts de surface vivante : `pantheon-arcana.html:702` + `pantheon-da.html:535` = mockups orphelins (non référencés dans `site/src`, absents de `site/dist` → jamais déployés) ; `credits.json:1962` = item changelog v6.0.0 figé (l'éditer falsifierait l'historique). Toutes les cibles gardées par `TestReconcileTargetsMatchRegistry` + le site src live sont à 77.
- **Faux positifs rtk détectés** : `rg "98 agents"` vide et « biome 2 errors » étaient des artefacts du proxy rtk-rewrite, contredits par les commandes directes (biome → clean, 42 fichiers). Leçon d'audit : ne pas se fier au rtk-rewrite pour les assertions de conformité.

### Sous-scores re-audit
Archi 7 · Qualité 9 · Sécu 8.5 · Perf 6.5 · Cohérence 8 · Infra 7 · Doc 7.5 · Dette 7.5 (Design/UX = N/A).
Remontés vs 6.1 : Cohérence 5→8, Infra 4→7, Doc 5→7.5, Qualité 7.5→9, Dette 6→7.5. Seul axe actif < 7 : Performance 6.5 (lockfile gitignored, `.git` lourd).

### Dette résiduelle reportée (hors DoD — non bloquante)
Reste ouverte comme dette traçable, à reprendre en session dédiée :
- **P1** — refacto god files Go (`model.go` 1208L, `install.go` 864L) — différé assumé (manque couverture test UI).
- **P1** — re-câbler un `test.yml` cloud (gate actuel purement local, contournable par `--no-verify` non loggué) — recommandation #1 du re-audit.
- **P2** — assets raw `site/public/illustrations/raw/*.jpg` (~30M) hors git (git-lfs/externe) ; SHA-pinning `npx skills add` (CWE-494).
- **P2** — CLAUDE.md ~3205 tok vs budget < 2500.
- **P3** — `context-protocol.md:77` cite `subagent_type: "code-auditor"` (agent fusionné dans vision) — seule vraie ref morte résiduelle.

### Actions externes (utilisateur) — lot E, toujours en attente
1. DNS registrar (`regrets.app`) : `ulk.regrets.app` → CNAME `izo.github.io.` (actuellement A `72.60.186.64`).
2. Coolify VPS : arrêter/supprimer l'app qui sert le site stale.

## Definition of done

Re-run sargeras → score ≥ 7/10, 0 test rouge, 0 compte d'agents hardcodé divergent de registry.json. ✅ **ATTEINT 2026-06-10 (7.6/10)**.

## Références

- Rapport : `docs/audits/sargeras-2026-06-09.md`
- Audit précédent : `docs/audits/sargeras-2026-05-26.md`
- Rapports archivage : `docs/audits/archivage-roster-2026-06-09.md` + `archivage-justifications-2026-06-09.md`
- Commits clés : `ef8de6f` (suppression CI), `6fca722` (fermeture epic v7), `30efa83` (archivage roster)
