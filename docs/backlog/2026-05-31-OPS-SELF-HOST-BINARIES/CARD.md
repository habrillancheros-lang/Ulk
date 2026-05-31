---
title: Phase 3 — Self-host les binaires Ulk + Homebrew alternatif
type: ops
status: todo
assigned: Mathieu Drouet
description: Héberger les archives de release sur le VPS et modifier la Homebrew formula
created: 2026-05-31
edited: 2026-05-31
links:
  - docs/backlog/2026-05-31-OPS-GITHUB-DEP-REDUCTION-AUDIT/CARD.md
  - docs/backlog/2026-05-31-OPS-RELEASE-LOCAL/CARD.md
priority: low
effort: M
tags: [ulk, ops, self-hosting, homebrew, distribution]
---

# Phase 3 — Self-host les binaires Ulk + Homebrew alternatif

**Parent** : [GitHub Dependency Reduction](docs/backlog/2026-05-31-OPS-GITHUB-DEP-REDUCTION-AUDIT/CARD.md)

Après la [Phase 2](docs/backlog/2026-05-31-OPS-RELEASE-LOCAL/CARD.md) (release locale), les binaires sont uploadés sur GitHub Releases. Cette phase vise à les héberger sur le VPS pour couper le dernier lien fort.

## Options

### Option A — HTTP direct sur le VPS (recommandée)
- Configurer Coolify (ou Nginx) pour servir un répertoire `bin.ulk.sh/`
- Uploader les archives + checksums après `goreleaser release`
- Modifier la Homebrew formula pour pointer vers `https://bin.ulk.sh/ulk_darwin_amd64.tar.gz`
- Avantage : contrôle total, pas de dépendance externe

### Option B — GitHub Releases uniquement (statut quo)
- Minimal, déjà fonctionnel
- Inconvénient : toujours dépendant de GitHub

### Option C — Les deux (hybride)
- Upload sur les deux : GitHub Releases + VPS
- Homebrew pointe vers le VPS en priorité
- Fallback sur GitHub si VPS down

## Étapes (Option A)

1. Créer un sous-domaine `bin.ulk.sh` (ou utiliser un chemin sur le VPS)
2. Configurer Coolify : service statique pour le répertoire des binaires
3. Ajouter une étape dans `scripts/release.sh` : upload des archives vers le VPS (scp ou rsync)
4. Télécharger une release existante, la servir, vérifier que `curl -L` fonctionne
5. Modifier `.goreleaser.yml` ou créer une Homebrew formula alternative

## Homebrew formula alternative

Actuellement dans `izo/homebrew-tap/Formula/ulk.rb` :
```ruby
url "https://github.com/izo/Ulk/releases/download/v6.0.2/ulk_darwin_arm64.tar.gz"
```

Deviendrait :
```ruby
url "https://bin.ulk.sh/v6.0.2/ulk_darwin_arm64.tar.gz"
```

## Pièges

- HTTPS nécessaire pour Homebrew (certificat Let's Encrypt via Coolify/Traefik)
- Les SHA256 dans la formula doivent être mis à jour à chaque release
- Si GoReleaser push automatiquement la formula, il faut modifier le template ou désactiver le push

## Critères de succès

- [ ] `curl -L https://bin.ulk.sh/v6.0.2/ulk_darwin_amd64.tar.gz` fonctionne
- [ ] SHA256 du fichier servi == checksums.txt
- [ ] Homebrew formula modifiée et testée (`brew install ulk`)
- [ ] Script de release automatisé (upload + update formula ou pas)
- [ ] HTTPS opérationnel (certificat valide)
