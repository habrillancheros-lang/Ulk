---
title: Phase 4 — Supprimer les workflows GitHub obsolètes
type: ops
status: todo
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

- [ ] Aucun fichier `.github/workflows/` dans le repo
- [ ] `renovate.json` supprimé
- [ ] Hook pre-commit couvre : shellcheck + credits check + biome
- [ ] Hook pre-push couvre : go test
- [ ] `CONTRIBUTING.md` mis à jour (sans référence aux workflows GH)
- [ ] PRs sans check required bloquant (ou check désactivé)
- [ ] `git push` fonctionne sans CI
