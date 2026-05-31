---
title: Phase 2 — Release locale via GoReleaser
type: ops
status: todo
assigned: Mathieu Drouet
description: Rendre la release Ulk exécutable en local sans GitHub Actions
created: 2026-05-31
edited: 2026-05-31
links:
  - docs/backlog/2026-05-31-OPS-GITHUB-DEP-REDUCTION-AUDIT/CARD.md
priority: medium
effort: S
tags: [ulk, ops, release, goreleaser, go]
---

# Phase 2 — Release locale via GoReleaser

**Parent** : [GitHub Dependency Reduction](docs/backlog/2026-05-31-OPS-GITHUB-DEP-REDUCTION-AUDIT/CARD.md)

Actuellement le workflow `release.yml` est déclenché par un tag `v*` push. Il faut pouvoir faire la même chose en local.

## Analyse

Le workflow fait :
1. `actions/checkout@v6` + `setup-go` → local déjà fait
2. `go test ./...` → `make test`
3. `goreleaser release --clean` → idem en local

Ce que GoReleaser fait (d'après `.goreleaser.yml`) :
- Build 6 binaires (linux/darwin/windows × amd64/arm64)
- Crée les archives `.tar.gz` / `.zip`
- Génère `checksums.txt`
- **Publie** la GitHub Release (via `GITHUB_TOKEN`)
- **Push** la Homebrew formula (via `HOMEBREW_TAP_TOKEN`)

## Étapes

1. Vérifier que GoReleaser CLI est installé localement
2. Créer un script `scripts/release.sh` qui :
   - Vérifie qu'on est sur `main` et propre
   - Vérifie que `GITHUB_TOKEN` et `HOMEBREW_TAP_TOKEN` sont set
   - Lance `git tag v$VERSION && git push origin v$VERSION`
   - Exécute `goreleaser release --clean`
3. Tester avec `goreleaser release --snapshot --clean` (déjà supporté par `make release-dry`)

## Amélioration possible

- Ajouter une option `--skip-publish` pour build sans publier (utile pour dev)
- Ajouter `make release` avec validation automatique

## Critères de succès

- [ ] `goreleaser` installé en local (ou installable via Go)
- [ ] `make release` fonctionne = `goreleaser release --clean`
- [ ] La GitHub Release est créée avec les bons artefacts
- [ ] `make release-dry` (snapshot) fonctionne sans side-effect
- [ ] Script `scripts/release.sh` versionné
