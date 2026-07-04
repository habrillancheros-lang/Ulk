---
title: Dériver les counts d'agents depuis le registry (anti-dérive)
type: feat
status: done
assigned: Mathieu Drouet
created: 2026-07-04
edited: 2026-07-04
description: Remplacer les counts d'agents maintenus à la main dans la prose (CLAUDE.md, model-policy, releases-index, site…) par des valeurs dérivées/vérifiées depuis registry.json, pour éliminer la dérive récurrente 77→78.
---

# Dériver les counts d'agents depuis le registry (anti-dérive)

## Contexte

Le count d'agents est **écrit à la main** dans une dizaine de fichiers de prose,
alors que `framework/agents/registry.json` en est la source de vérité générée.
Résultat : dérive récurrente. Le fix #221 et son suivi (commits `6b5afe05`,
`8497f85c`, `8827e8cd`) ont dû resynchroniser manuellement 77→78 sur la surface
publique, le roster bruce, la ventilation durabilité et la numérotation.

> Principe *Pragmatic Programmer* violé : **un fait, un propriétaire**. Le count
> doit **dériver** du registry, pas être dupliqué en prose.

## Piège central : « N agents » n'a PAS une seule sémantique

Un garde-fou naïf (« tout `N agents` doit valoir 78 ») est **faux** — il casserait
au moins cinq counts distincts, tous dérivables du registry mais **différents** :

| Sémantique | Valeur actuelle | Dérivation registry |
|---|---|---|
| Roster total | 78 | `.agents | length` |
| Ventilation durabilité | 75 ampli / 2 mixed / 1 comp | `group_by(.durability)` |
| Distribution modèles | 22 opus / 2 haiku / reste sonnet | `group_by(.model)` |
| Prochain ID libre | 81 | `max(.id)` + politique buffer 77–79 |
| **Historique (NE PAS toucher)** | 77, 93, 98… | — (valeurs figées datées) |

Toute solution doit **cibler des emplacements explicitement marqués**, jamais
grepper aveuglément `[0-9]+ agents`.

## Approche recommandée : marqueurs + script check/fix

1. **Marqueurs** dans les fichiers vivants, ex. :
   `<!-- ulk:count:roster -->78<!-- /ulk:count -->` ·
   `<!-- ulk:count:durability -->75 amplificateurs / 2 mixed / 1 compensateur<!-- /ulk:count -->`
   (variante Markdown/HTML selon le fichier ; `.html`, `.md`, frontmatter).
2. **Script** `framework/cheatheet/check-doc-counts.cjs` (dans la lignée de
   `generate-registry.cjs`) :
   - lit `registry.json`, calcule chaque count dérivé
   - **mode vérif** (défaut) : échoue si un marqueur diverge → exit 1 (CI-ready)
   - **mode `--fix`** : réécrit le contenu entre marqueurs
3. **Câblage CI** : ajouter au test node (`framework/tests/`) ou en post-étape de
   `generate-registry.cjs`, pour bloquer la dérive à la source.

## Emplacements vivants recensés (à marquer)

- ~~`scripts/releases-index.html`~~ — migré vers le repo `regrets.app` le 2026-07-04 (#236) ; le count `ulk:count:roster` en a été retiré (description intemporelle), plus de surface à marquer
- `CLAUDE.md` (racine) — § Overview · § Durabilité (ventilation) · site vitrine (fiches) · numérotation `prochain #`
- `framework/agents/CLAUDE.md` — « 78 specialized » · registry note
- `framework/agents/_shared/model-policy.md` — §220 distribution · §222 roster · § distribution modèles (`opus (22)`, `haiku (2)`)
- `framework/agents/_shared/behavioral-eval-protocol.md` — roster total
- `README.md` · `AGENTS.md` · `GEMINI.md` — surfaces multi-LLM
- `site/src/content/docs/*` — demarrage, concepts-spheres, workflow
- Roster bruce (`25-bruce.md`) → déjà régénéré via `generate-commands.cjs`, à
  basculer sur marqueur pour rester dérivé

> ⚠️ Exclure par construction : `CHANGELOG.md`, `docs/audits/*`, `docs/research/*`,
> `model-policy.md:78` (chantier daté). Ces counts sont des **faits historiques**.

## Résolution (2026-07-04)

Mécanisme anti-dérive livré et opérationnel. `check-doc-counts.cjs` dérive
roster / durabilité / modèles / next-id du registry et vérifie 19 marqueurs
atomiques ; cycle détection→`--fix` prouvé ; test node (7 cas) câblé au hook
pre-push ; suite complète 589/589.

**Décision de conception** : marqueurs **atomiques** (un nombre = un marqueur)
plutôt que par phrase → un seul script sert FR/EN/HTML sans connaître la prose
autour. `AGENTS.md`/`GEMINI.md` **retirés de TARGETS** : ce sont des **générés**
(`ulk export`) — les marquer serait écrasé ; leur count doit être dérivé dans le
générateur d'export (suivi séparé).

## Definition of Done

- [x] `check-doc-counts.cjs` : dérive roster / durabilité / modèles / next-id depuis registry
- [x] Mode vérif (exit 1 sur divergence) + mode `--fix` (cycle prouvé)
- [x] 19 marqueurs posés sur les emplacements vivants (historique + générés exclus)
- [x] Câblé au hook pre-push (`scripts/hooks/pre-push`) — échoue si dérive
- [x] Tests verts (589/589) + doc dans `framework/agents/CLAUDE.md` + Essential Commands
- [x] `README.md` couvert (surface publique manuelle)

## Reste — extensions (suivi optionnel)

- **Site Astro — corps Markdown** : ✅ **fait** (2026-07-04) — 4 marqueurs sur
  `concepts-spheres.md`, `workflow.md`, `demarrage.md` (2). Build Astro validé
  (98 pages) : les HTML-comments sont préservés mais invisibles au rendu.
- **Site Astro — `.astro`** : ✅ **fait** (2026-07-04) — 9 counts dérivés via
  `import registry from '@registry'` → `${registry.count}` (strings TS/attributs) et
  `{registry.count}` (templates), sur `Base.astro`, `index.astro`, `install.astro`
  (×4), `docs/index.astro`, `pantheon/index.astro` (×2). Build validé (98 pages),
  HTML de sortie propre (aucun artefact, count piloté par le registry au build).
- **Frontmatter YAML `.md`** : ✅ **fait** (2026-07-04) — `concepts-spheres.md:3`
  (`description:`) reformulé sans nombre (ni marqueur ni `@registry` en YAML).
- **Multi-LLM `AGENTS.md` / `GEMINI.md`** : ✅ **fait** (2026-07-04). ⚠️ **Diagnostic
  initial corrigé** : ces fichiers ne sont **pas générés** — `exportCodex`/`exportGemini`
  (`export.go`) sont des **no-op** (« maintained manually »). Traités comme prose
  manuelle : marqueur `roster` sur la ligne descriptive, count retiré des blocs
  d'arborescence (marqueur visible en code-block). `VERTEX.md`, lui, est bien généré
  et **dérive déjà** le count du registry (`buildVertexMD`, test
  `TestBuildVertexMD_AgentCountReflectsRegistry`).

## Couverture finale (2026-07-04)

Toutes les surfaces de count vivantes sont gardées :
- **25 marqueurs** `ulk:count` vérifiés par `check-doc-counts` (repo + site docs + AGENTS/GEMINI), gate pre-push.
- **9 dérivations `@registry`** au build (site `.astro`).
- **`VERTEX.md`** dérivé nativement (Go).
- Retraits ciblés là où ni marqueur ni dérivation ne s'appliquent (frontmatter YAML, arborescences).
- Historique daté (CHANGELOG, `docs/audits/*`) préservé.

## Alternatives écartées

- **Grep-and-replace global** : casse les counts historiques et les sous-ensembles (cf. piège).
- **Tout régénérer** (CLAUDE.md via générateur) : trop invasif — CLAUDE.md est
  édité à la main. Les marqueurs sont le compromis chirurgical.
