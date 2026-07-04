---
title: Site vitrine/docs ulk — Arcana (Astro 7 + hyperfocale)
type: spec
status: wip
issue: 237
assigned: shuri
description: Recréer le site ulk (décommissionné, PR #212) comme vitrine/docs Astro 7, contenu géré via le plugin privé @izo/hyperfocale, design importé du design system Claude "Ulk — Arcana". Cadrage produit par Obi-Wan (61), reco stack par Tony (50).
created: 2026-06-24
edited: 2026-06-24
priority: high
effort: XL
tags: [ulk, site, astro, design-system, arcana, hyperfocale, vitrine]
---

# Site vitrine/docs ulk — Arcana

> Cadrage produit : Obi-Wan (61) · 2026-06-24 · reco stack : Tony (50)

## Contexte

Le site précédent (`site/`) a été décommissionné le 2026-06-24 (PR #212) — il ne reste qu'une coquille `.DS_Store`. On recrée un site **vitrine/docs** du produit ulk, esthétique **Arcana** (tarot nordique), contenu géré via le plugin galerie privé `@izo/hyperfocale` détourné en CMS file-based.

## Décisions verrouillées

| # | Décision | Détail |
|---|----------|--------|
| 1 | Nature | Vitrine/docs du produit ulk (78 agents, install, CLI, skills) |
| 2 | Stack | Astro 7 nu (PAS Starlight) ; npm ; `site/` hors workspaces npm |
| 3 | Contenu | 2 collections : `agents` via hyperfocale, `docs` en content-collections Astro natives |
| 4 | Plugin | `@izo/hyperfocale` v0.5.0, GitHub Packages privé (`.npmrc` scopé `@izo`) |
| 5 | Séquencement | Patcher le plugin AVANT de bâtir le site (fondation saine, pas de legacy flag) |
| 6 | Design | Design system Claude "Ulk — Arcana" (projectId `d796c799-…`) importé via DesignSync |
| 7 | Roster | **78 agents réels**, recalés depuis `framework/agents/registry.json` (PAS 98) |
| 8 | Déploiement | Coolify + `ulk.regrets.app` (`NODE_AUTH_TOKEN` read:packages au build) |

## ⚠️ Alerte 1 — Roster désynchronisé (78 ≠ 98)

Le brief design (`uploads/CLAUDE-DESIGN-BRIEF.md`, Agathe 2026-06-08) parle de 98 agents / 98 arcanes et liste des agents archivés (Rodin→Benjamin, Killbill→Picsou). **Recaler le mapping 9 sphères → agents depuis `framework/agents/registry.json`** (source vivante), pas depuis le brief. Numérotation arabe 01–78.

## ⚠️ Alerte 2 — Le brief contredit le SKILL.md canonique

**Source de vérité : `SKILL.md` + `readme.md` du DS. Le brief = archive d'intention.** Divergences à respecter (SKILL.md gagne) :

- PAS de runes elder futhark → icônes **Streamline Pixel** (SVG inline, CC BY 4.0, attribuer streamlinehq.com)
- Chiffres **arabes `01–78` en EB Garamond** (pas romains / pas Jacquard)
- Cartes tarot = **objets sombres** (gravure plein cadre sur encre, scrim sombre — jamais fondu clair)
- Logo = **médaillon rond nu** (sceau Vallhund), sans chiffre ni rune
- **PAS D'ORANGE** (`#FF6B1F` banni) ; magenta `#FF00FF` / aqua `#00E5FF` = glow/bordure décorative only (jamais de surface remplie en clair)

## Patch plugin hyperfocale (prérequis bloquant)

Repo : `github.com/izo/hyperfocale-astro-plugins` (privé, branche `main`).

- **Vrai point dur = migration Content Layer** : `src/index.ts` émet `defineCollection({ type:'content' })` legacy v4 (cassé ≥ Astro 6) → passer à `loader: glob(...)`.
- `peerDependencies.astro` : `^6.0.0` → `^6.0.0 || ^7.0.0`.
- Audit prioritaire : slugs hiérarchiques (helpers + routes) — `entry.slug` → `entry.id` en Content Layer.
- Oracle de test : `npm test` (e2e build statique) du repo plugin + un cas non-photo `collectionName:'docs'`.
- Effort : 0,5–1 j (simple) à 2–3 j (si slugs régressent).
- Publier `@izo/hyperfocale@0.6.0` ou pointer `github:izo/…#main` pendant la mise au point.

## Séquence d'exécution

1. **Spec** (Shuri / Faru) — figer décisions + recaler sphères→agents depuis `registry.json`.
2. **Patch plugin** (Content Layer + peerDep) — repo séparé.
3. **Site Astro 7** dans `site/` — import DS Arcana (DesignSync `get_file` : `ui_kits/site/*`, `tokens/*`, `components/*`, `assets/illustrations/*`).
4. **Déploiement** Coolify / `ulk.regrets.app`.

## Références

- Design system : `claude.ai/design/p/d796c799-3e73-486a-a999-9ffb682f5a7f` ("Ulk — Arcana", type DESIGN_SYSTEM, owner Mathieu Drouet)
- Accès DS : MCP `DesignSync` (auth `/design-login`) — méthodes `list_files` / `get_file`
- Plugin : `github.com/izo/hyperfocale-astro-plugins`
- Roster source : `framework/agents/registry.json`
- 9 sphères : Souverains (orchestration) · Oracles (stratégie) · Forgerons (build) · Juges (audit/sécu) · Scribes (doc) · Gardiens (contexte/hygiène) · Messagers (sync/deploy) · Intendants (VPS) · Économes (coûts)
