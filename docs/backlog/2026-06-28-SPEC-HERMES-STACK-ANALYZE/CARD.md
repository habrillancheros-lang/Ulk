---
title: "stack-analyze — fusion de 5 analyseurs ULK"
type: spec
status: todo
issue: 239
assigned: Mathieu Drouet
description: Skill Hermes unifiée qui inventorie les composants d'un projet selon sa stack détectée (Astro/Next/Nuxt/SPIP/SwiftUI), fusion volontaire de 5 analyseurs ULK.
created: 2026-06-28
edited: 2026-06-28
links:
  - docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md
  - docs/research/transposition-ulk-hermes-2026-06-28.md
priority: low
effort: M
tags: [hermes, ulk, transposition, skill, analyze, stack, inventory]
---

# stack-analyze — fusion de 5 analyseurs ULK

**Épic** : [Adaptation ULK → Hermes](docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md) · **Priorité** : P3
**Source ULK** : `analyze-astro` + `analyze-next` + `analyze-nuxt` + `analyze-spip` + `analyze-swiftui` · **Cible Hermes** : skill `stack-analyze` (`skills/software-development/stack-analyze/SKILL.md`)

Dans ULK, chaque analyseur est dédié à une stack et produit un inventaire (composants, routes, dépendances, patterns utilisés). La fusion en une skill unique `stack-analyze` est une décision volontaire : Hermes auto-détecte la stack et applique le profil d'analyse correspondant. Moins de maintenance (1 `SKILL.md` vs 5), et la détection automatique rend la skill utilisable sans connaître la stack a priori.

## Ce qui se transpose proprement
- Phase de détection stack : `package.json`, `astro.config.*`, `next.config.*`, `nuxt.config.*`, `composer.json` (SPIP), `.xcodeproj`/`Package.swift`
- Inventaire commun : routes, composants/vues, dépendances externes, patterns détectés
- Rapport Markdown structuré par section

## Adaptation Hermes
Esquisse du `SKILL.md` :
```yaml
---
name: stack-analyze
description: "Inventorie les composants d'un projet selon sa stack auto-détectée (Astro, Next.js, Nuxt, SPIP, SwiftUI). Rapport Markdown structuré."
version: 1.0.0
platforms: [linux, macos]
metadata:
  hermes:
    tags: [analyze, stack, inventory, astro, nextjs, nuxt, spip, swiftui]
    related_skills: [github, reverse-doc, doc-repair]
---
```
- **delegate_task** : oui — déléguer l'analyse de chaque sous-répertoire si monorepo
- **cron** : non — à la demande (ex. début de projet ou avant `reverse-doc`)
- **Vault** : écriture dans `Resources/<projet>/stack-inventory.md`
- **Modèle conseillé** : haiku — détection de patterns, pas d'interprétation — sonnet si SwiftUI (AST plus complexe)

## Étapes
1. Écrire la phase de détection stack (ordre : SwiftUI → Astro → Next → Nuxt → SPIP → générique)
2. Implémenter les 5 profils d'inventaire dans des sections du `SKILL.md` (activées selon stack détectée)
3. Définir le format de rapport commun (sections : Stack détectée / Routes / Composants / Dépendances / Patterns / Alertes)
4. Tester sur un projet Astro (site Arcana si disponible) et un projet Next.js
5. Vérifier la cohérence du rapport quand la stack est ambiguë (ex. Next + Astro dans le même monorepo)

## Critères d'acceptation
- [ ] Détection correcte sur au moins 3 stacks différentes
- [ ] Rapport généré en < 30s sur un projet de taille moyenne (< 10k fichiers)
- [ ] Format rapport compatible avec l'entrée de `reverse-doc` (peut être consommé enchaîné)
- [ ] Fallback « stack générique » si aucun profil ne correspond

## Pièges
- SPIP utilise PHP + SQL et un système de templates propriétaire — l'inventaire est très différent des frameworks JS ; ne pas appliquer les patterns Next/Nuxt
- SwiftUI peut coexister avec UIKit dans le même projet — signaler les fichiers mixed sans tenter de les réconcilier
- Un monorepo peut contenir plusieurs stacks : ne pas fusionner les inventaires, les segmenter par workspace
