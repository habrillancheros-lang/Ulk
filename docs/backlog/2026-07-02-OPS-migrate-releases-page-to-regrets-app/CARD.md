---
title: "Migrer la page de releases + hosting vers le repo regrets.app"
type: ops
status: todo
issue: 236
assigned: Mathieu Drouet
created: 2026-07-02
edited: 2026-07-02
description: Découpler la landing page releases.regrets.app (source + assets + déploiement) d'ulk vers un repo dédié regrets.app — elle héberge désormais plusieurs produits (ulk, Grismantel).
---

# Migrer la page de releases + hosting vers le repo regrets.app

## Contexte

La page `https://releases.regrets.app/` a été créée dans le repo **ulk** (`scripts/releases-index.html`),
déployée par `scripts/release.sh` (§ « Upload to VPS ») via `ssh vps` sur `/data/ulk-releases/`
(conteneur `ulk-releases-server`, image `nginx:stable-alpine`, bind-mount, **hors Coolify**).

Depuis 2026-07-02 elle n'héberge plus seulement ulk : une carte **Grismantel** (DMG Developer ID +
appcast Sparkle EdDSA, servis sous `/grismantel/`) y a été ajoutée, ainsi qu'un asset police
self-hosted (`scripts/releases-assets/geist-pixel.woff2`). La page dépasse donc le périmètre ulk.

## Problème

- **Couplage** : le cycle de vie d'une page multi-produits est piloté par les releases *ulk*
  (la page n'est régénérée qu'au `ulk release`). Ajouter/bumper un produit non-ulk (ex. Grismantel)
  oblige à toucher le repo ulk et à attendre/forcer un déploiement ulk.
- **Placeholder** : `__VERSION__` est templaté pour ulk uniquement ; les autres cartes (Grismantel)
  portent une version **codée en dur** à bumper manuellement.
- **SPOF hors-repo** : le rendu vivant est sur le VPS ; seul ulk en versionne la source.

## Cible

Repo dédié **`regrets.app`** (déjà pressenti — cf `~/Dev/Astro/regrets-app`) portant :

- la source de la landing (`releases-index.html` ou équivalent Astro/statique) ;
- les assets (`geist-pixel.woff2`, favicons…) ;
- le script de déploiement `ssh vps → /data/ulk-releases/` (repris de `ulk/scripts/release.sh`) ;
- un modèle de carte par produit (version, description, fichiers) découplé des releases ulk.

## Critères d'acceptation

- [ ] Source de la page + assets + déploiement vivent dans le repo `regrets.app`
- [ ] `ulk release` **ne régénère plus** `index.html` (retirer le bloc landing de `ulk/scripts/release.sh`) ; ulk ne pousse plus que ses binaires sous `/__VERSION__/`
- [ ] Chaque produit (ulk, Grismantel, …) a sa carte avec sa propre version, bumpable indépendamment
- [ ] Le déploiement de la page est idempotent et documenté dans `regrets.app`
- [ ] Aucune régression : `releases.regrets.app` sert toujours ulk + Grismantel + le font

## Notes

- Deploy actuel : `ssh vps "cat > /data/ulk-releases/index.html"` + `rsync` du font sous `/data/ulk-releases/fonts/`.
- Tant que la migration n'est pas faite, éditer la page = éditer `ulk/scripts/releases-index.html` puis `ulk release` (ou pousser manuellement). Voir `ulk/scripts/RELEASES-PAGE.md`.
