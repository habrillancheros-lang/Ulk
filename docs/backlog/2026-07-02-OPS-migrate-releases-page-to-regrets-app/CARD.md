---
title: "Migrer la page de releases + hosting vers le repo regrets.app"
type: ops
status: done
issue: 236
assigned: Mathieu Drouet
created: 2026-07-02
edited: 2026-07-04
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

- [x] Source de la page + assets + déploiement vivent dans le repo `regrets.app`
- [x] `ulk release` **ne régénère plus** `index.html` (retirer le bloc landing de `ulk/scripts/release.sh`) ; ulk ne pousse plus que ses binaires sous `/__VERSION__/`
- [x] Chaque produit (ulk, Grismantel, …) a sa carte avec sa propre version, bumpable indépendamment
- [x] Le déploiement de la page est idempotent et documenté dans `regrets.app`
- [x] Aucune régression : `releases.regrets.app` sert toujours ulk + Grismantel + le font

## Notes

- **2026-07-04 — migration exécutée et déployée** (go utilisateur, deploy inclus) :
  - `regrets.app` : commit `a8e34ba` (branche `feat/releases-landing`) — `releases/`
    avec `index.template.html` (placeholders `__<PRODUIT>_VERSION__` /
    `__<PRODUIT>_VERSION_BARE__`), `versions.env` (ULK v7.2.0, Grismantel v1.1.0),
    `deploy.sh` idempotent (`--dry-run` validé), `assets/geist-pixel.woff2`, `README.md`.
  - `ulk` : bloc landing retiré de `scripts/release.sh` (+ rappel bump post-release),
    `releases-index.html` + `releases-assets/` supprimés, `RELEASES-PAGE.md` → tombstone,
    `check-doc-counts.cjs` ne cible plus la page.
  - Marqueur `ulk:count:roster` retiré du template migré (il n'était resynchronisé que
    par ulk) — description ulk rendue intemporelle.
- **2026-07-04 — non-régression vérifiée live** : `feat/releases-landing` mergée dans
  `main` de regrets.app (`14bfb15`, poussée), `deploy.sh` exécuté. Page servie :
  ulk v7.2.0 (badge + 4 liens binaires), Grismantel v1.1.0 (DMG 200, appcast 200),
  police `/fonts/geist-pixel.woff2` 200, `/v7.2.0/checksums.txt` 200, aucun
  placeholder actif non rendu (les 2 restants sont dans le bloc commenté « Nouveau
  produit »).
- Deploy historique (avant migration) : `ssh vps "cat > /data/ulk-releases/index.html"` +
  `rsync` du font sous `/data/ulk-releases/fonts/`.
