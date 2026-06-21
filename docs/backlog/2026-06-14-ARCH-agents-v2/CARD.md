---
title: Architecture agents v2 — roster, catégories, durabilité
type: architecture
status: done
completed: 2026-06-21
assigned: bruce
description: Refonte du roster agents — nouvelles catégories, re-audit durabilité post-modèle, adoption Context Manifest, numérotation révisée
created: 2026-06-14
edited: 2026-06-14
links:
  - "[[2026-06-14-milestone-v7]]"
priority: high
effort: L
tags: [ulk, v7, agents, roster, durability, architecture]
spec: agents-v2
---

# Architecture agents v2 — roster, catégories, durabilité

> Le roster ulk a grandi organiquement (77 agents, 21 archivés en juin 2026).
> v7 le restructure : catégories formalisées, re-audit durabilité, Context Manifest
> adopté sur tous les agents pivots, numérotation révisée pour éviter les trous.

## Contexte

- Archivage 2026-06-09 : 21 agents archivés, fusions (picsou = ex-killbill + ex-picsou,
  benjamin absorbe rodin). Roster actuel : 77 actifs + 21 archivés.
- Audit durabilité 2026-06-05 : 74 amplificateurs / 2 mixed / 1 compensateur.
  À rejouer à chaque sortie de modèle (Opus 4.8 → Fable 5 en vue).
- Context Manifest (frontmatter `context:`) documenté mais adoption partielle.
- Numérotation actuelle : trous (ex-archivés laissent des IDs libres).

## Scope

### Catégories formalisées
- Définir 6–8 catégories stables (orchestration · diagnostic · engineering · design · ops · data · security · product)
- Tagger chaque agent dans son frontmatter (`category:`)
- Mettre à jour `registry.json` avec le champ `category`
- `ulk dashboard` filtre par catégorie

### Re-audit durabilité (post-Fable 5)
- Rejouer le kata durabilité (`docs/audits/durability-2026-06-05.md` comme référence)
- Classer chaque agent : amplificateur / mixed / compensateur
- Identifier les `sunset_when` non respectés
- Produire `docs/audits/durability-2026-06-14.md`

### Context Manifest — adoption complète
- Ajouter le frontmatter `context:` (budget, dépendances) aux 15 agents pivots
- Spec : `_shared/context-manifest-protocol.md`
- Agents prioritaires : godspeed (00), bruce (25), 2b3 (08), sargeras (45), ed209 (52)

### Numérotation révisée
- Recenser les IDs libres (21 archivés laissent des trous)
- Décider : combler les trous ou réserver une plage (80–99) pour les nouveaux
- Prochain ID disponible : actuellement #77 → clarifier la politique v7+

## Tâches

- [ ] Définir les 6–8 catégories et les documenter dans `_shared/`
- [ ] Tagger tous les agents (`category:` dans frontmatter)
- [ ] Rejouer l'audit durabilité → `docs/audits/durability-2026-06-14.md`
- [ ] Appliquer Context Manifest aux 15 agents pivots
- [ ] Décider politique de numérotation v7+
- [ ] `node generate-registry.cjs` → `registry.json` + `registry.md` régénérés
- [ ] Vérifier golden tests (`agents-golden.test.mjs`)

## Critères de done

- [ ] `registry.json` avec champ `category` sur tous les agents
- [ ] `docs/audits/durability-2026-06-14.md` produit
- [ ] Context Manifest sur 15 agents pivots
- [ ] Golden tests verts
- [ ] Politique numérotation documentée dans `_shared/`
