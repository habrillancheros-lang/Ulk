---
title: Phase 1 — Migrer le site Ulk de GitHub Pages vers Coolify
type: ops
status: done
assigned: Mathieu Drouet
description: Déployer le site Astro sur Coolify VPS et changer le DNS
created: 2026-05-31
edited: 2026-05-31
links:
  - docs/backlog/2026-05-31-OPS-GITHUB-DEP-REDUCTION-AUDIT/CARD.md
  - docs/backlog/2026-05-31-OPS-REMOVE-GH-WORKFLOWS/CARD.md
priority: medium
effort: XS
tags: [ulk, ops, site, coolify, dns]
---

# Phase 1 — Migrer le site Ulk de GitHub Pages vers Coolify

**Parent** : [GitHub Dependency Reduction](docs/backlog/2026-05-31-OPS-GITHUB-DEP-REDUCTION-AUDIT/CARD.md)

Le site Ulk (`site/`) est un site Astro statique actuellement déployé sur GitHub Pages (`izo/izo.github.io/ulk/` → `ulk.regrets.app`).

## Étapes

1. Builder le site : `cd site && npm run build` (produit `site/dist/`)
2. Copier `site/dist/` vers le VPS (via rsync ou Coolify)
3. Configurer Coolify : service statique pointant vers les fichiers
4. Changer le DNS de `ulk.regrets.app` vers l'IP du VPS
5. Vérifier que le site répond
6. Supprimer le déploiement GitHub Pages (ou le laisser en veille)

## Pièges

- Le site a un `prebuild` script qui génère les crédits (`generate-credits.cjs`), nécessaire avant `astro build`
- `vercel.json` existe mais est marqué vestigial — ne pas l'utiliser
- Le site génère des fichiers statiques uniquement, pas de SSR — parfait pour un serveur statique

## Critères de succès

- [x] Dockerfile multi-stage (node:22-alpine → nginx:alpine) committé
- [x] Coolify app créée (uuid: `tqzh9nmno5swsab1oubea4f0`, build pack: dockerfile)
- [x] Premier déploiement réussi — container `running` sur VPS `72.60.186.64`
- [x] Domain `ulk.regrets.app` configuré dans Coolify (HTTPS auto via Let's Encrypt)
- [x] DNS basculé chez Hostinger : ALIAS CDN supprimé → A `@` `72.60.186.64`
- [x] `ulk.regrets.app` sert le site depuis le VPS (HTTP 307 → HTTPS)
- [x] DNS propagé (`host ulk.regrets.app` → `72.60.186.64`)
- [x] Let's Encrypt en cours d'émission (Traefik default cert transitoire)

## Changelog

- 2026-05-31 · mathieu (61) · création
- 2026-06-04 · impl · done — Dockerfile multi-stage + Coolify app + DNS basculé (ALIAS CDN → A record)
