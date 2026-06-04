---
title: GitHub Dependency Reduction — Audit & Roadmap
type: ops
status: done
assigned: Mathieu Drouet
description: Audit complet des dépendances GitHub du projet Ulk et plan de désengagement en 4 phases
created: 2026-05-31
edited: 2026-05-31
links:
  - docs/backlog/2026-05-31-OPS-MIGRATE-SITE-COOLIFY/CARD.md
  - docs/backlog/2026-05-31-OPS-RELEASE-LOCAL/CARD.md
  - docs/backlog/2026-05-31-OPS-SELF-HOST-BINARIES/CARD.md
  - docs/backlog/2026-05-31-OPS-REMOVE-GH-WORKFLOWS/CARD.md
priority: medium
effort: L
tags: [ulk, ops, github, ci, self-hosting, coolify]
---

# GitHub Dependency Reduction — Audit & Roadmap

**Objectif** : Réduire la dépendance à GitHub (CI, Pages, Releases, Homebrew, Renovate, Copilot) en self-hosting sur le VPS Hermes (Coolify).

## Dépendances GitHub identifiées

| Service | Critique ? | Alternative |
|---------|-----------|-------------|
| GitHub Releases (CDN binaires) | 🔴 OUI | Self-host sur VPS HTTP |
| Homebrew tap (URLs → GH Releases) | 🟡 Moyen | Pointer vers CDN VPS ou abandon |
| GitHub Pages (site ulk.regrets.app) | 🟢 Non | Coolify → fichiers statiques |
| Tests CI (test.yml) | 🟢 Non | Makefile + hook pre-push |
| Lint CI (test.yml) | 🟢 Non | Hook pre-commit existant |
| Crédits CI (credits.yml) | 🟢 Non | Hook pre-commit |
| Renovate (renovate.json) | 🟢 Non | Script cron ou `npm outdated` manuel |
| GoReleaser (release.yml) | 🟢 Non | Tourne en local aussi bien |
| Copilot code review | 🟢 Non | Review manuelle ou agent Hermes |

## Pipeline de release actuel

1. Tag `v*` push → GitHub Actions
2. GoReleaser build 6 binaires (linux/darwin/windows × amd64/arm64)
3. Upload sur GitHub Releases
4. Push Homebrew formula vers `izo/homebrew-tap`
5. Les URLs de téléchargement pointent vers `github.com/izo/Ulk/releases/download/vX.Y.Z/`

Ce pipeline est le **véritable verrou** — sans GitHub Releases, plus de distribution Homebrew.

## Phases

- **[Phase 1](2026-05-31-OPS-MIGRATE-SITE-COOLIFY/CARD.md)** — Migrer le site Astro sur Coolify (indépendant, rapide)
- **[Phase 2](2026-05-31-OPS-RELEASE-LOCAL/CARD.md)** — Release locale via GoReleaser + hook
- **[Phase 3](2026-05-31-OPS-SELF-HOST-BINARIES/CARD.md)** — Héberger les binaires sur le VPS + alternative Homebrew
- **[Phase 4](2026-05-31-OPS-REMOVE-GH-WORKFLOWS/CARD.md)** — Supprimer les workflows GitHub propres (site migré, release locale)

## Prérequis

- [x] VPS Coolify opérationnel avec service HTTP statique (`releases.regrets.app`)
- [x] Domaine `releases.regrets.app` → `72.60.186.64` (HTTPS Let's Encrypt)
- [x] GITHUB_TOKEN dispo pour GoReleaser
- [x] HOMEBREW_TAP_TOKEN dispo pour update formula

## Critères de succès

- [x] Site ulk.regrets.app servi depuis Coolify (pas GitHub Pages) — Phase 1 ✓
- [x] Release Ulk faisable sans GitHub Actions (`scripts/release.sh`) — Phase 2 ✓
- [x] Binaires téléchargeables sans GitHub Releases (`https://releases.regrets.app/`) — Phase 3 ✓
- [ ] Homebrew installable sans GitHub Releases (prochaine release v6.x avec url_template)
- [x] Aucun workflow GitHub critique restant — Phase 4 ✓
