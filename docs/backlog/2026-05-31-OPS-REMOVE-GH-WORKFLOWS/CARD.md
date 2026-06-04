---
title: Phase 4 — Supprimer les workflows GitHub obsolètes
type: ops
status: done
assigned: Mathieu Drouet
description: Nettoyer les workflows GitHub Actions devenus inutiles après migration
created: 2026-05-31
edited: 2026-05-31
links:
  - docs/backlog/2026-05-31-OPS-GITHUB-DEP-REDUCTION-AUDIT/CARD.md
  - docs/backlog/2026-05-31-OPS-MIGRATE-SITE-COOLIFY/CARD.md
  - docs/backlog/2026-05-31-OPS-RELEASE-LOCAL/CARD.md
priority: low
effort: XS
tags: [ulk, ops, github, actions, cleanup]
---

# Phase 4 — Supprimer les workflows GitHub obsolètes

**Parent** : [GitHub Dependency Reduction](docs/backlog/2026-05-31-OPS-GITHUB-DEP-REDUCTION-AUDIT/CARD.md)

Cette phase ne peut commencer qu'après validation des Phases 1, 2 et 3.

## Workflows à traiter

### 1. `release.yml` (Release CLI)
- **Status** : À supprimer uniquement si Phase 2 + 3 validées
- La release se fait désormais via `scripts/release.sh` en local
- Le tag `v*` peut être push sans déclencher d'action (ou on supprime le workflow)

### 2. `test.yml` (Tests + Lint)
- **Status** : À supprimer ou à commenter
- Les tests Go + Biome lint tournent via le Makefile local
- Hook pre-commit pour Biome déjà configuré (`.hooks/pre-commit`)
- Hook pre-push optionnel pour `go test ./...`
- Si on veut garder une CI externe, la migrer vers Gitea/Drone

### 3. `credits.yml` (Credits drift check)
- **Status** : À remplacer par hook pre-commit
- Le check est déjà faisable via `npm run gen:credits:check`
- Ajouter au hook pre-commit existant

### 4. `renovate.json`
- **Status** : À désactiver ou supprimer
- Remplacer par un check manuel périodique ou script cron
- Les hooks pre-commit + `npm outdated` + `go list -u -m all` suffisent

### 5. Autres dépendances GitHub
- **Copilot code review** : plus utilisé si on quitte GitHub
- **Branch protection** : à adapter si la CI ne tourne plus (peut-être supprimer les required checks)

## Étapes

1. Supprimer les fichiers `.github/workflows/release.yml`, `test.yml`, `credits.yml`
2. Supprimer ou commenter `renovate.json`
3. Compléter le hook pre-commit avec :
   - `shellcheck` (déjà)
   - `npm run gen:credits:check`
   - `biome check`
4. Ajouter un hook pre-push optionnel : `go test ./...`
5. Désactiver Copilot PR review dans les settings du repo
6. Mettre à jour la section CI de `CONTRIBUTING.md`

## Critères de succès

- [x] Aucun fichier `.github/workflows/` dans le repo (credits.yml + release.yml + test.yml supprimés)
- [x] Auto-update GitHub supprimé — `dependabot.yml` retiré (équivalent du `renovate.json` cité ; renovate n'existait pas)
- [x] Hook pre-commit couvre : biome + hardcode-check + credits drift check
- [x] `CONTRIBUTING.md` mis à jour (section « CI — checks locaux »)
- [x] `git push` fonctionne sans CI (aucun workflow restant)

## Note d'exécution (2026-06-04)

- **release.yml** : suppression **nécessaire** (pas optionnelle) — `scripts/release.sh`
  (Phase 2) push déjà le tag `v*`, ce qui aurait re-déclenché le workflow → double
  `goreleaser release` sur le même tag = échec. La release est 100 % locale.
- **credits.yml** → portée dans le hook pre-commit (`generate-credits.cjs --check`,
  déterministe). Tourne à chaque commit.
- **dependabot.yml** : la carte citait `renovate.json` (absent) ; le projet utilisait
  dependabot pour les bumps npm hebdo. Supprimé. Les **security alerts** Dependabot
  (settings repo, hors fichier) restent actives.
- **pre-push go test** : non câblé — `npm test` + `go test ./...` restent manuels
  avant push (documenté dans CONTRIBUTING.md). Le choix « Full local » assume ce filet manuel.
- Conservés dans `.github/` : `FUNDING.yml`, `ISSUE_TEMPLATE/` (sans rapport CI).

## Changelog

- 2026-05-31 · mathieu (61) · création
- 2026-06-04 · impl · done — 3 workflows + dependabot supprimés, credits→hook, CONTRIBUTING MAJ
