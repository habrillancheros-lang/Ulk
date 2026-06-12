---
title: Supply-chain — checksums sur les recettes curl|bash du cli-registry
type: task
status: done
completed: 2026-06-12
assigned: ed209
description: Pinner + vérifier par SHA256 les 14 entrées curl|bash de cli-registry.json (SEC-2 audit 2026-06-12). Aligner sur le modèle selfupdate.go.
created: 2026-06-12
edited: 2026-06-12
links: [docs/reports/audit-summary-20260612.md, docs/audits/ed209-20260612.md]
priority: high
effort: M
tags: [ulk, security, supply-chain, audit]
---

# Supply-chain — checksums curl|bash

**SEC-2** · [P1] · 🟠 HIGH (audit 2026-06-12)

14 entrées de `framework/tools/cli-registry.json` (champs `install.linux`/`install.macos`) exécutent des scripts distants via `curl … | bash` **sans vérification de hash** : `rtk`, `curl.md`, `fly`, `docker`, `helm`, `pulumi`, `ollama`, etc. Deux pointent vers des branches HEAD flottantes (`master`, `main`) → cible mouvante.

Le modèle sûr existe déjà dans le repo : `framework/cli/cmd/selfupdate.go` vérifie un SHA256 via `checksums.txt`.

> Note : `install_deps.go` a déjà reçu une allowlist du binaire de tête (SEC-1, commit audit) — c'est une défense partielle qui bloque un registry réécrit mais pas une recette `curl|bash` compromise en amont. Cette carte traite le maillon manquant.

## Reste à faire

1. Étendre le schéma `framework/schemas/cli-registry.schema.json` avec un champ `checksum` (ou `sha256`) optionnel par plateforme
2. Pour chaque recette `curl|bash` : pinner une version/tag fixe (pas de HEAD) + renseigner le hash attendu
3. Implémenter la vérification dans `install_deps.go` : télécharger → vérifier hash → exécuter (refuser si mismatch)
4. Cas des installeurs sans release versionnée → documenter le risque résiduel ou wrapper

## Critères de done

- [x] Schéma cli-registry étendu (champs `macos_sha256`/`linux_sha256`, pattern 64-hex)
- [x] 0 entrée pointant vers une branche HEAD flottante (rtk→v0.42.4, helm→v3.16.4, gitleaks→release v8.30.1 — vérifié 0 restante)
- [x] Vérification SHA256 câblée dans `install_deps.go` avant tout exec (`verifiedInstall` : fetch → SHA256 → pipe stdin vers sh/bash)
- [x] Test Go couvrant le rejet sur mismatch (`TestVerifiedInstallRejectsMismatch` + 11 cas `parseCurlPipe` + happy path + recette non-vérifiable)
- [x] `go test ./...` vert (354 tests, +12)

## Réalisé (2026-06-12)

- **Mécanisme** `verifiedInstall` (`framework/cli/cmd/install_deps.go`) : pour toute recette `curl <url> | sh|bash` dont le registry déclare un SHA256, install-deps télécharge le script lui-même, vérifie le hash, et ne pipe les octets vérifiés vers l'interpréteur (`stdin`) qu'en cas de correspondance. Un script falsifié/tronqué est refusé avant exécution. `parseCurlPipe` rejette les recettes non vérifiables (args après `sh`, chaînes `&&`, `sudo`, fetcher non-curl) plutôt que de retomber sur un exec aveugle.
- **Entrées épinglées** : rtk (tag v0.42.4 + SHA256), helm get-helm-3 (tag v3.16.4 + SHA256). gitleaks : l'ancien `master/scripts/install.sh` renvoyait **404** → remplacé par la release tarball v8.30.1 (URL immuable + `sha256sum -c` inline).
- **Schéma** durci : `install` documente désormais `macos_sha256`/`linux_sha256`.

## Risque résiduel accepté

Les ~11 recettes restantes `curl <vendor>/install.sh | sh` (docker `get.docker.com`, ollama, fly, mise, doppler, gcloud, rclone, ntfy, sentry-cli, node, stripe) pointent vers des scripts vendor **versionnés en continu** : y figer un SHA256 statique casserait l'install au prochain release amont. Elles restent sur le chemin freeform + allowlist du binaire de tête (SEC-1). Le mécanisme `verifiedInstall` est prêt : dès qu'un vendor publie un script à URL immuable + checksum, ajouter le `*_sha256` au registry l'active sans changement de code.
