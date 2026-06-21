---
title: Refonte site ulk — Le Panthéon
type: feature
status: done
assigned: Mathieu Drouet
created: 2026-06-08
edited: 2026-06-21
description: Refonte complète du site ulk.regrets.app — présentation des agents comme un panthéon de dieux, double porte d'entrée product builders / outil, fiches deep-linkables, carte des alliances.
---

# Refonte site ulk — Le Panthéon

## Contexte

Le site actuel est un catalogue honnête mais muet. 98 agents s'abattent d'un coup, pas de récit, pas de « pourquoi ulk ». Rapport produit complet : `docs/reports/obiwan-site-pantheon-2026-06-08.md`.

**Positionnement validé** : ulk est un framework de **product builders**, pas de développeurs. Le site doit parler aux deux — mais c'est le product builder qui ouvre la porte.

## Concept

Présenter les agents comme un **panthéon œcuménique** organisé en **9 Sphères de pouvoir** :

| Sphère | Agents principaux |
|---|---|
| Les Souverains | bruce, blackemperor, thor, loki, lovecraft |
| Les Oracles | obiwan, tony, rodin, benjamin, astride |
| Les Forgerons | brique, stark, isaac, andreide, happy, georges |
| Les Juges | sargeras, ed209, vision, harper, harvey, frodo |
| Les Scribes | shuri, strange, friday, agamotto |
| Les Gardiens | gandalf, xavier, godspeed, 2b3 |
| Les Messagers | bifrost, brigitte, deploy-*, routine |
| Les Intendants | 17 agents VPS |
| Les Économes | picsou, killbill, cutkiller |

## Paris UX/UI (4, par priorité)

### P1 — Fiches deep-linkables `/pantheon/[slug]`
- Tuer la modale JS actuelle (`/agents` → modal)
- Route Astro `/pantheon/[...slug].astro` par agent
- Structure : épithète · sphère · rang · modèle · rituels d'invocation · alliances
- Deep-linkable, SEO-indexable, partageable

### P2 — Double porte d'entrée (homepage)
- **Explorer le Panthéon** → vue narrative, sphères, dieux majeurs
- **Trouver un outil** → index filtrable (sphère · modèle · durabilité · recherche full-text)
- Double lecture systématique : « Les Juges » / « Audit & Sécurité »

### P3 — Couche durabilité (données existantes)
- Exploiter le champ `durability` du registry
- Marquer éternels (90 amplificateurs) vs mortels (4 compensateurs)
- Afficher `sunset_when` sur les mortels → argument de confiance radical

### P4 — Carte des alliances (graphe relationnel, opt-in)
- Visualiser les `handoffs` entre agents comme alliances divines
- SVG progressif, pas sur le chemin critique
- L'index filtrable reste le filet de sécurité

## Données requises

- [x] Champ `sphere` ajouté dans `registry.json` pour les 77 agents
- [x] Champ `epithet` (épithète courte) dans `registry.json`
- [x] Champ `durability` déjà présent ✅
- [x] Champ `sunset_when` déjà présent ✅

## Critères d'acceptation

- [x] Route `/pantheon/` — catalogue narratif principal
- [x] Chaque agent a une page `/pantheon/[slug]` deep-linkable
- [x] Index filtrable fonctionnel (sphère + modèle + durabilité + recherche full-text)
- [x] Homepage révisée avec double porte d'entrée (Explorer Le Panthéon / Chercher un outil)
- [x] Mobile-first, accessible (WCAG AA — 0 violation critique/serious, audit 2026-06-21)
- [x] Zéro régression sur `/install`, `/docs`, `/skills`, `/cli` (build 254 pages ✅)
- [x] Design system validé par Agathe (60)
- [x] Direction artistique validée par Stark (58)

## Dépendances

- `docs/reports/obiwan-site-pantheon-2026-06-08.md` — rapport produit
- Direction artistique Agathe (60) → `docs/design.md` mis à jour
- Design system Stark (58) → tokens, palette, typographie panthéon
- Copy épithètes — Shuri (01) + Minitel (67)

## Estimation

- **P1 + P2 + P3** : 2–3 sprints (fondations + double porte + durabilité)
- **P4** (carte des alliances) : sprint séparé, opt-in

## Stack

Astro 6 SSG · TypeScript · CSS tokens · SVG inline · Zéro framework réactif sur chemin critique
