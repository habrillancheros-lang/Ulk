---
title: Durcir l'exécution des commandes d'install (allowlist + SHA256)
type: fix
status: done
assigned: ed209
created: 2026-06-24
edited: 2026-06-24
completed: 2026-06-24
description: bundle.go exécute sh -c sans l'allowlist appliquée par install_deps.go (CWE-78) ; le registre CLI ne couvre que 3 SHA256 sur ~14 recettes curl|sh (A08 supply-chain).
priority: P1
effort: M
tags: [ulk, security, owasp, supply-chain, cli]
---

# Durcir l'exécution des commandes d'install (allowlist + SHA256)

## Contexte

Audit ED-209 du 2026-06-24 (`docs/audits/ed209-2026-06-24.md`, findings **HIGH-1** + **HIGH-2** 🟠). Confirmé par l'avertissement du hook `hardcode-check` sur le pattern `exec.Command("sh","-c",…)`.

Risque borné par l'intégrité du dépôt (pas exploitable à distance) mais durcissement légitime du chemin d'install.

## Tâches

- [x] `internal/installer/bundle.go:79` — ajout garde-fou `InstallCmdAllowed()` avant `runInstallCmd` ; allowlist factorisée dans `installer.InstallCmdAllowed` (exportée)
- [x] `cmd/install_deps.go:125` — remplace la copie locale par `installer.InstallCmdAllowed` ; suppression doublon `allowedInstallers` + `installCmdAllowed`
- [x] Deux tests ajoutés : `TestInstallCmdAllowed` (unit) + `TestBundleModuleAllowlistRejectsDeniedInstaller` (intégration)
- [x] `go test ./...` vert · 236 tests OK
- [ ] `framework/tools/cli-registry.json` — SHA256 pour recettes `curl|sh` : 20 Linux + 1 macOS sans SHA256 (2 déjà couverts : rtk, helm). **Bloquant pratique** : les URLs versionless (curl.md, fly, gcloud…) nécessitent de pinner l'URL par version ET d'un process de mise à jour — effort d'infrastructure distinct ; reporter dans un chore dédié.

## Bilan SHA256 (état 2026-06-24)

| Plateforme | curl\|sh total | avec SHA256 | sans SHA256 |
|---|---|---|---|
| macOS | 1 | 0 | 1 (curl.md) |
| Linux | 20 | 2 (rtk, helm) | 18 |

SHA256 sur URL versionless = cassant à chaque upstream update → valeur nulle sans URL versionnée.

## Definition of Done

- [x] `bundle.go` et `install_deps.go` partagent la même allowlist
- [x] Test de non-régression vert · `go test ./...` OK
- [ ] Couverture SHA256 : reporter dans `chore/sha256-version-pinning` (effort M-L, process CI requis)
