---
title: Dériver les counts d'agents depuis le registry (anti-dérive)
type: feat
status: todo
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

- `scripts/releases-index.html` — surface publique releases.regrets.app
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

## Definition of Done

- [ ] `check-doc-counts.cjs` : dérive roster / durabilité / modèles / prochain-ID depuis registry
- [ ] Mode vérif (exit 1 sur divergence) + mode `--fix`
- [ ] Marqueurs posés sur les emplacements vivants recensés (historique exclu)
- [ ] Câblé en test node CI (échoue si dérive)
- [ ] Golden tests verts + doc du mécanisme dans `framework/agents/CLAUDE.md`
- [ ] `README` / `AGENTS.md` / `GEMINI.md` / site couverts (surfaces publiques)

## Alternatives écartées

- **Grep-and-replace global** : casse les counts historiques et les sous-ensembles (cf. piège).
- **Tout régénérer** (CLAUDE.md via générateur) : trop invasif — CLAUDE.md est
  édité à la main. Les marqueurs sont le compromis chirurgical.
