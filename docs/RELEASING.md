# RELEASING — chaîne de release ulk

> Consolidé le 2026-06-10 (carte `2026-06-10-task-release-hardening`). Avant : processus dispersé entre `scripts/release.sh`, `.goreleaser.yml` et 5 cartes OPS du 2026-05-31.

## Vue d'ensemble

```
git main propre + tokens (GITHUB_TOKEN, HOMEBREW_TAP_TOKEN)
        │
scripts/release.sh vX.Y.Z
        ├─ go test ./...                       (framework/cli)
        ├─ git tag vX.Y.Z + push
        ├─ GoReleaser : 6 binaires (linux/darwin/windows × amd64/arm64) + checksums.txt
        ├─ GitHub Release (assets + checksums)
        ├─ rsync → vps:/data/ulk-releases/vX.Y.Z/   (releases.regrets.app)
        ├─ release.json + latest.json sur le VPS    (manifests machine, format ghRelease)
        ├─ index.html (landing humaine, scripts/releases-index.html)
        └─ formule Homebrew → izo/homebrew-tap
```

## Décisions structurantes

| Sujet | Décision |
|-------|----------|
| **Site vs binaires** | Le **site** (ulk.regrets.app) est servi par **GitHub Pages** (`.github/workflows/deploy-site.yml`) — décision lot E sargeras 2026-06-10, qui **annule** la migration Coolify du 2026-06-04 (carte OPS-MIGRATE-SITE-COOLIFY `superseded`). Les **binaires** restent sur le **VPS** (`releases.regrets.app`). Ne plus faire osciller. |
| **Distribution self-update** | `ulk self-update` interroge **d'abord le miroir** (`releases.regrets.app/latest.json`, override `ULK_RELEASES_URL`) puis **fallback GitHub Releases API**. Checksums SHA256 vérifiés sur les deux chemins. Manifests publiés par release.sh. |
| **Versionning** | Source de vérité : tags git `vX.Y.Z` (série continue jusqu'à v6.0.2+). Injecté en ldflags `cmd.version` par install.sh (`git fetch --tags` d'abord — les clones sandbox/shallow compilaient « dev ») et GoReleaser. CHANGELOG.md suit Keep a Changelog. |
| **CI** | `.github/workflows/test.yml` : `go test ./...` + `node --test` (archived-refs, cheatheet, agents-golden) sur push main et PR — garde-fou serveur, le hook pre-push local restant contournable. `deploy-site.yml` : déploiement Pages sur push `site/**`. |
| **Homebrew** | Formule **CLI** générée par GoReleaser (`framework/cli/homebrew/ulk.rb.template`) → tap `izo/homebrew-tap`, URLs pointant le miroir. ⚠️ Distinct du **cask app macOS** (ULK-180) — jamais implémenté, re-statué au grooming. |

## Procédure

1. Être sur `main`, arbre propre, `GITHUB_TOKEN` + `HOMEBREW_TAP_TOKEN` exportés, accès ssh `vps`.
2. `scripts/release.sh vX.Y.Z` — le script demande confirmation puis déroule tout (tests → tag → GoReleaser → GitHub → VPS + manifests → Homebrew).
3. Vérifier : `https://releases.regrets.app/vX.Y.Z/` (assets + checksums + release.json) · `latest.json` à la racine · GitHub Release · `brew upgrade ulk`.
4. Smoke test : `ULK_RELEASES_URL=https://releases.regrets.app ulk self-update --check` depuis un binaire antérieur.

Dry-run sans publier : `cd framework/cli && make release-dry` (GoReleaser snapshot).

## Dépannage

- **Binaire local « dev »** : clone sans tags — `git fetch --tags` puis `./install.sh` (fait automatiquement depuis 2026-06-10).
- **Miroir down** : self-update bascule seul sur GitHub ; rien à faire.
- **Rollback binaire** : `ulk rollback` (backup local) ou `ulk self-update --version vX.Y.Z`.
