---
title: Refonte site ulk — Le Panthéon
type: feature
priority: medium
status: wip
assigned: Mathieu Drouet
created: 2026-06-08
edited: 2026-06-10
description: Refonte complète du site ulk.regrets.app — présentation des agents comme un panthéon de dieux, double porte d'entrée product builders / outil, fiches deep-linkables, carte des alliances.
---

# Refonte site ulk — Le Panthéon

## Contexte

Le site actuel est un catalogue honnête mais muet. 77 agents (roster post-archivage 2026-06-09) s'abattent d'un coup, pas de récit, pas de « pourquoi ulk ». Rapport produit complet : `docs/reports/obiwan-site-pantheon-2026-06-08.md`.

**Positionnement validé** : ulk est un framework de **product builders**, pas de développeurs. Le site doit parler aux deux — mais c'est le product builder qui ouvre la porte.

## Concept

Présenter les agents comme un **panthéon œcuménique** organisé en **9 Sphères de pouvoir** :

| Sphère | Agents principaux |
|---|---|
| Les Souverains | bruce, blackemperor, thor, loki, lovecraft |
| Les Oracles | obiwan, tony, benjamin, astride |
| Les Forgerons | brique, stark, isaac, andreide, happy, georges |
| Les Juges | sargeras, ed209, vision, harper, harvey, frodo |
| Les Scribes | shuri, strange, agamotto |
| Les Gardiens | gandalf, xavier, godspeed, 2b3 |
| Les Messagers | bifrost, brigitte, deploy-*, routine |
| Les Intendants | 17 agents VPS |
| Les Économes | picsou (56, ex-killbill + audit ex-cutkiller) |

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

- [ ] Champ `sphere` ajouté dans `registry.json` pour les 77 agents
- [ ] Champ `epithet` (épithète courte) dans `registry.json` — copywrting Shuri/Minitel
- [x] Champ `durability` déjà présent ✅
- [x] Champ `sunset_when` déjà présent ✅

## Critères d'acceptation

- [ ] Route `/pantheon/` remplace `/agents/` comme catalogue principal
- [~] Chaque agent a une page `/pantheon/[slug]` deep-linkable — routes `pantheon/index.astro` + `[...slug].astro` créées (2026-06-08→10 : gravures Wikimedia, DA Arcana) ; contenu à finaliser
- [ ] Index filtrable fonctionnel (sphère + modèle + durabilité + recherche)
- [ ] Homepage révisée avec double porte d'entrée
- [ ] Mobile-first, accessible (WCAG AA)
- [ ] Zéro régression sur `/install`, `/docs`, `/skills`, `/cli`
- [ ] Design system validé par Agathe (60) avant implémentation
- [ ] Direction artistique validée par Stark (58) avant implémentation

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

## Journal de sync (2026-06-10 — grooming)

Travail landé depuis la création : routes `/pantheon/` (index + [...slug]), illustrations Wikimedia, DA Arcana dark mode, fix roster 93→77 (lot E sargeras). Restent : champs `sphere`/`epithet` dans le registry (0/77), index filtrable, double porte homepage, mockups `site/public/mockups/pantheon-*.html` corrigés 98→77 dans cette passe.
