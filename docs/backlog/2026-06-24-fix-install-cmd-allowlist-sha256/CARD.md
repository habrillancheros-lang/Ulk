---
title: Durcir l'exécution des commandes d'install (allowlist + SHA256)
type: fix
status: todo
assigned: ed209
created: 2026-06-24
edited: 2026-06-24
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

- [ ] `internal/installer/bundle.go:123` — `runInstallCmd` exécute `sh -c installCmd` **sans** l'allowlist `installCmdAllowed()` que `cmd/install_deps.go:135` applique pourtant → factoriser le garde-fou dans une fonction partagée appelée par les deux chemins
- [ ] `framework/tools/cli-registry.json` — compléter les champs `*_sha256` manquants (actuellement 3 / ~14) pour que `verifiedInstall` soit forcé au lieu du fallback `sh -c` non vérifié
- [ ] Ajouter un test couvrant le rejet d'une commande hors allowlist dans `bundle.go`
- [ ] Vérifier qu'aucune recette ne retombe silencieusement sur le chemin non vérifié

## Definition of Done

- `bundle.go` et `install_deps.go` partagent la même allowlist
- Couverture SHA256 maximisée dans `cli-registry.json` (idéalement 100% des recettes `curl|sh`)
- Test de non-régression vert · `go test ./...` OK
