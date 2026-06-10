---
title: Audit backlog (complétude) · mécanique de release · TUI
type: audit
date: 2026-06-10
method: "2 sous-agents Explore parallèles (release, TUI) + vérifications backlog et contre-vérifications en session principale"
scope: "docs/backlog/ (91 cartes), scripts/release.sh + framework/cli/cmd/selfupdate.go + .github/workflows + GoReleaser, framework/cli/tui/**"
---

# Audit backlog · release · TUI — 2026-06-10

## 1. Backlog — « toutes les cartes sont là ? » : non, 3 trous

- 🟠 **Le re-run sargeras du jour (`sargeras-2026-06-10.md`, 7.6/10, DoD atteint) laisse un Top 10 dont ~8 actions sans carte** : CI cloud minimal (#1), découpage `model.go` 1208L (#3) et `install.go` 864L (#4), exemple mort context-protocol (#5), mockups « 98 agents » (#6), pin SHA `npx skills add` (#7), `package-lock.json` + `npm ci` (#8), `govulncheck` (#9), purge JPG historique (#10). → Couvertes maintenant par les 2 cartes créées ci-dessous + addendum grooming.
- 🟡 **`2026-06-01-SPEC-declarative-workflows` contient un `SPEC.md` satellite** à côté du CARD.md — violation faru « une spec = un dossier = un CARD.md unique ».
- 🟡 **`ULK-180 homebrew-cask` est `done` avec 100 % de ses critères décochés** et zéro trace de code (pas de `.app`/DMG/notarisation/cask) — statut mensonger, à re-statuer (voir § release).
- ✅ Sinon sain : les 3 cartes du jour existent, 5 ouvertes (2 todo de remédiation, 1 wip, 1 blocked, 1 defer — les 2 dernières déjà prises en charge par la carte grooming).

## 2. Mécanique de release

**Chaîne réelle** : `scripts/release.sh vX.Y.Z` → go test → tag → GoReleaser (6 binaires linux/darwin/windows × amd64/arm64 + checksums) → GitHub Release → rsync `releases.regrets.app` (VPS) → formule Homebrew (izo/homebrew-tap). Versionning par git tag injecté en ldflags.

> **Contre-vérification session** : le finding « 0 tag git = aucune release jamais créée » du sous-agent est un **faux positif d'environnement** — `git ls-remote --tags origin` montre la série complète jusqu'à **v6.0.2**, alignée avec CHANGELOG. Les clones sandbox ne récupèrent pas les tags → binaire compilé « dev ». Nuance réelle à traiter : `install.sh` pourrait `git fetch --tags` avant `git describe`.

### Findings valides

- 🔴 **`selfupdate.go:39` hardcode l'API GitHub Releases** (`api.github.com/repos/izo/ulk/releases/latest`) alors que OPS-SELF-HOST-BINARIES (done) promet la distribution via `releases.regrets.app` — la formule Homebrew pointe le VPS, le CLI non. Distribution incohérente : le mode « zéro dépendance GitHub » revendiqué par l'epic n'existe pas pour self-update. Checksums SHA256 par ailleurs ✅.
- 🔴 **ULK-180 (cask macOS)** : done sans implémentation (cf. § backlog). La seule formule réelle est le CLI Go via GoReleaser — la confusion cask app ≠ formula CLI doit être tranchée.
- 🟠 **Site : oscillation Pages → Coolify → Pages.** OPS-MIGRATE-SITE-COOLIFY (done 2026-06-04) est contredite par la remédiation sargeras lot E (commit `0fbe665`, 2026-06-10) qui rétablit GitHub Pages comme cible unique — la carte doit recevoir une note « superseded ». `releases.regrets.app` (binaires) reste sur le VPS, lui.
- 🟠 **Plus aucun CI cloud** : OPS-REMOVE-GH-WORKFLOWS a tout supprimé sauf `deploy-site.yml` ; le gate qualité repose sur un hook pre-push local contournable (= sargeras #1).
- 🟡 Pas de `RELEASING.md` — le processus est dispersé entre release.sh, .goreleaser.yml et 5 cartes OPS. 🟡 update-check.sh : toutes les sous-commandes proposées existent ✅.

## 3. TUI (Bubble Tea)

**Verdict produit : sain.** `go build` + `go test ./...` **verts (7 packages, 120+ tests)**. Les 6 cartes du milestone tui-didactique (J1-J6) sont **conformes au code** : modèle `Pedagogy{Why,Unlocks,Without}`, ~46 modules renseignés + golden test anti-dérive, pédagogie rendue sur les 4 surfaces (progression TUI, `--no-tui`, récap final, wizard drill-down 4 bandes) avec tests d'intégration. TTY-guard présent (CI safe), export HTML self-contained fonctionnel (Catppuccin, zéro CDN).

### Findings

- 🔴 **Le dashboard est aveugle au mode faru** : `tui/dashboard/model.go:1116-1182` (`loadAgents()`) lit uniquement `registry.json` statique — aucune détection de `doc-mode: faru`, aucun parsing de `docs/backlog/*/CARD.md`. Sur ce repo même (faru depuis 2026-05-18), le dashboard n'affiche ni les cartes ni leur statut. Hors périmètre J1-J6 (cartes tenues) mais promesse implicite d'un dashboard « état du projet » non tenue → chantier J7.
- 🟠 **God files** : `dashboard/model.go` 1208L (= sargeras #3), `cmd/install.go` 864L (#4), `tui/wizard.go` 862L, `tui/output.go` 712L, `installer/catalog.go` 811L — testés et fonctionnels, mais au-dessus du seuil de découpe.
- 🟠 Tests manquants : `NO_COLOR` (styles lipgloss inconditionnels), resize dynamique (snapshots figés à width=100), test d'intégration réel `--html` (seul le template est testé).

## Suites données (même jour)

- Carte **`2026-06-10-task-release-hardening`** — selfupdate VPS fallback, RELEASING.md, CI cloud minimal, supply-chain (pin SHA, package-lock, govulncheck), fetch --tags.
- Carte **`2026-06-10-task-tui-phase-2`** — J7 dashboard faru-aware + découpages + tests NO_COLOR/resize/HTML.
- Addendum à **`2026-06-10-task-backlog-grooming-remediation`** — re-statut ULK-180, note superseded sur OPS-MIGRATE-SITE-COOLIFY, SPEC.md satellite, micro-fixes sargeras (#5, #6, #10).
