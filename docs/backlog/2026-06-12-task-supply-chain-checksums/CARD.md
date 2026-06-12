---
title: Supply-chain — checksums sur les recettes curl|bash du cli-registry
type: task
status: todo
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

- [ ] Schéma cli-registry étendu (champ checksum)
- [ ] 0 entrée pointant vers une branche HEAD flottante
- [ ] Vérification SHA256 câblée dans install_deps.go avant tout `sh -c`
- [ ] Test Go couvrant le rejet sur mismatch
- [ ] `go test ./...` vert
