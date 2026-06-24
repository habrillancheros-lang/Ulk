---
title: Dédupliquer la config goreleaser + signer les artefacts
type: chore
status: todo
assigned: ed209
created: 2026-06-24
edited: 2026-06-24
description: Double config goreleaser (.yml + .yaml) et aucune signature d'artefacts (SHA256 seul). Dédupliquer et ajouter cosign signs/sboms.
priority: P3
effort: S
tags: [ulk, security, release, supply-chain, goreleaser]
---

# Dédupliquer la config goreleaser + signer les artefacts

## Contexte

Audit ED-209 du 2026-06-24 (`docs/audits/ed209-2026-06-24.md`, finding CWE-347 🟡). Recoupé par le scan hygiène : les deux fichiers goreleaser pointent vers `ulk.regrets.app` (à arbitrer dans la carte `chore-credits-decommission-residue`).

## Tâches

- [ ] `framework/cli/.goreleaser.yml` + `.goreleaser.yaml` — supprimer le doublon, garder une seule source de vérité (vérifier laquelle est consommée par la CI/release)
- [ ] Ajouter une section `signs:` (cosign) pour signer les artefacts de release
- [ ] Ajouter `sboms:` (SBOM) pour la traçabilité supply-chain
- [ ] Vérifier que `scripts/release.sh` et `dist/config.yaml` pointent vers la config retenue

## Definition of Done

- Une seule config goreleaser dans le repo
- Artefacts de release signés (cosign) + SBOM généré
- Pipeline de release validé sur un dry-run
