---
title: Dédupliquer la config goreleaser + signer les artefacts
type: chore
status: done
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

- [x] **`.goreleaser.yaml` supprimé** — vérité terrain via `gh release view` : la release publiée a 6 assets `ulk_<os>_<arch>.tar.gz/.zip` (underscore, + windows) → produits par `.yml` (goreleaser charge `.yml` avant `.yaml`). Le `.yaml` était régressif (3 binaires, naming tiret, sans windows) → aurait **cassé self-update** s'il prenait le dessus. On garde `.yml`.
- [x] `signs:` cosign (sign-blob keyless sur `checksums.txt`) ajouté à `.goreleaser.yml`
- [x] `sboms:` (syft, par archive) ajouté
- [x] `scripts/release.sh` : skip gracieux `--skip=sign,sbom` si cosign/syft absents (pas de régression du flux local). `dist/config.yaml` = généré/gitignoré (pas une source).
- [x] Dry-run `goreleaser build --snapshot --clean` : **6 binaires OK**, config `valid`.

## Definition of Done

- Une seule config goreleaser dans le repo ✓
- Artefacts de release signés (cosign) + SBOM généré ✓ (config en place ; s'active dès `brew install cosign syft`, sinon skip propre)
- Pipeline de release validé sur un dry-run ✓ (6 binaires)

> **Follow-up (hors scope)** : `goreleaser check` échoue sur la déprécation `brews` (préexistante — goreleaser veut migrer `brews` → format Cask). À traiter dans une carte dédiée avant qu'une future version de goreleaser ne retire la clé (risque : casser le tap Homebrew). Non touché ici pour ne pas risquer la formule en place.
> **Note signature** : keyless cosign nécessite un fournisseur OIDC (CI). En release locale (`release.sh`), prévoir une clé cosign ou migrer la release vers CI — décision infra à arbitrer.
