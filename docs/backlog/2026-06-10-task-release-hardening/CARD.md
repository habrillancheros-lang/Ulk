---
title: Release hardening — self-update VPS, RELEASING.md, CI cloud minimal, supply-chain
type: task
status: wip
priority: high
assigned: Mathieu Drouet
created: 2026-06-10
edited: 2026-06-10
source: "docs/audits/backlog-release-tui-2026-06-10.md § 2 + sargeras-2026-06-10 actions #1, #7, #8, #9"
related: 2026-05-31-OPS-SELF-HOST-BINARIES, 2026-05-31-OPS-RELEASE-LOCAL, 2026-05-31-OPS-REMOVE-GH-WORKFLOWS, scripts/release.sh
description: Corrige les incohérences de la chaîne de release - selfupdate.go hardcode GitHub alors que la distribution officielle est releases.regrets.app ; aucun CI cloud ne garde le repo ; processus de release dispersé sans RELEASING.md ; durcissements supply-chain hérités du re-run sargeras.
---

# Release hardening

> Contexte : la chaîne (release.sh → GoReleaser → GitHub Release + rsync VPS + Homebrew) **fonctionne et a été exercée** (tags jusqu'à v6.0.2 alignés CHANGELOG). Ce qui suit corrige les incohérences, pas la chaîne elle-même.

## Actions

1. **`selfupdate.go` : fallback VPS** — la carte OPS-SELF-HOST-BINARIES promet `releases.regrets.app` ; le CLI hardcode `api.github.com` (`cmd/selfupdate.go:39`). Solution : URL primaire configurable `ULK_RELEASES_URL` (défaut `releases.regrets.app`, index JSON à publier par release.sh) avec fallback GitHub Releases API, checksums conservés sur les deux chemins. Aligne CLI ↔ formule Homebrew.
2. **`docs/RELEASING.md`** — consolider le flux (prérequis tokens, release.sh, GoReleaser, VPS, Homebrew, vérification post-release) aujourd'hui dispersé entre release.sh, .goreleaser.yml et 5 cartes OPS. Inclure la décision site (Pages = site, VPS = binaires) pour stopper l'oscillation documentaire.
3. **CI cloud minimal** (sargeras #1) — `.github/workflows/test.yml` : `go test ./...` + `node --test framework/tests/*.mjs` sur push/PR. Le hook pre-push local est contournable ; un garde-fou serveur est requis depuis la suppression des workflows.
4. **`install.sh` : `git fetch --tags`** avant `git describe` — les clones sans tags (sandbox, shallow) compilent « dev » et rendent `self-update --check` indéterminé.
5. **Supply-chain** (sargeras #7, #8, #9) — pin par SHA les `npx skills add` (`framework/skills-sources.json`, CWE-494) · committer `package-lock.json` + `npm ci` dans deploy-site.yml · câbler `govulncheck` dans le gate pre-push.

## Critères d'acceptation

- [x] `ulk self-update` télécharge depuis `releases.regrets.app` (ou `ULK_RELEASES_URL`), fallback GitHub, checksums vérifiés sur les 2 chemins — `fetchMirrorRelease` + manifests `release.json`/`latest.json` publiés par release.sh, tests httptest
- [x] `docs/RELEASING.md` couvre le flux complet + décision site/binaires (Pages = site, VPS = binaires)
- [x] `test.yml` créé (go test + node --test sur push/PR) — vert à vérifier au premier run CI sur la PR
- [x] Un clone frais sans tags compile avec la vraie version (`git fetch --tags` dans install.sh)
- [ ] **Reste (réseau requis)** : skills-sources pinnées SHA · package-lock committé + `npm ci` dans deploy-site.yml · govulncheck dans le gate pre-push — exécuter depuis une machine avec accès npm/GitHub

## Journal (2026-06-10, bloc 5 de la séquence autonome)

Actions 1-4 livrées (commit `85960d2`). Action 5 (supply-chain) différée : nécessite le réseau sortant (résolution des SHA upstream, npm install pour le lockfile) — non disponible de façon fiable dans l'environnement d'exécution.
