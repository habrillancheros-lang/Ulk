---
title: "apple-dev — adaptation de isaac (27) + happy (49)"
type: spec
status: todo
issue: 244
assigned: Mathieu Drouet
description: Skill Hermes qui génère un starter kit Swift 6 / SwiftUI compilable (iOS/macOS/watchOS) et conçoit des API REST/GraphQL adaptées. Fusion isaac + happy, forte valeur pour Mathieu qui code en Swift.
created: 2026-06-28
edited: 2026-06-28
links:
  - docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md
  - docs/research/transposition-ulk-hermes-2026-06-28.md
priority: medium
effort: L
tags: [hermes, ulk, transposition, skill, swift, swiftui, apple, api]
---

# apple-dev — adaptation de isaac (27) + happy (49)

**Épic** : [Adaptation ULK → Hermes](docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md) · **Priorité** : P2
**Source ULK** : isaac (27, orchestrateur Apple) + happy (49, design d'API REST/GraphQL) · **Cible Hermes** : skill `apple-dev` (`skills/apple/apple-dev/SKILL.md`)

isaac orchestre la génération d'un starter kit Swift compilable (Swift 6, async/await, SwiftUI, multi-plateforme) et persiste les décisions d'API, de plateforme et de signing. happy conçoit les contrats API (REST ou GraphQL) en amont du code. Mathieu code en Swift — c'est la skill à la plus forte valeur pratique du lot. Hermes a déjà une catégorie `skills/apple`, ce qui valide le placement.

## Ce qui se transpose proprement
- Génération starter kit Swift 6 / SwiftUI → bloc de code directement exécutable
- Décisions persistées (plateforme cible, signing, API choisi) → vault `apple-dev-decisions.md`
- Design API (happy) → section API CONTRACT avant la génération du code client
- Multi-plateforme (iOS / macOS / watchOS) → paramètre `platforms`
- delegate_task pour paralléliser génération côté app + génération contrat API

## Adaptation Hermes
Esquisse du `SKILL.md` :
```yaml
---
name: apple-dev
description: "Génère un starter kit Swift 6 / SwiftUI compilable (iOS/macOS/watchOS) avec contrat API REST ou GraphQL. Persiste les décisions dans le vault. Fusion isaac (27) + happy (49)."
version: 1.0.0
platforms: [macos]
metadata:
  hermes:
    tags: [swift, swiftui, apple, ios, macos, watchos, api, rest, graphql]
    related_skills: [engineering-advisor, autonomous-ai-agents]
---
```
- **delegate_task** : OUI — paralléliser `api-contract` (design du contrat API) + `app-scaffold` (génération du starter kit SwiftUI). Les deux sous-tâches sont indépendantes ; la tâche principale assemble et vérifie la cohérence.
- **cron** : non
- **Vault** : OUI (lecture + écriture) — lire `apple-dev-decisions.md` (plateforme cible, signing team, API base URL, patterns retenus) ; écrire les nouvelles décisions en fin de session
- **Modèle conseillé** : sonnet — génération de code Swift structuré ; opus si le projet implique une architecture complexe (multi-target, SPM packages imbriqués, concurrence avancée)

## Étapes
1. Créer `skills/apple/apple-dev/SKILL.md` avec le frontmatter ci-dessus
2. Section QUESTIONNAIRE : plateforme(s) cible, Swift version (6 par défaut), UI framework (SwiftUI par défaut), API style (REST/GraphQL/aucun), authentification (OAuth2/Sign in with Apple/none), features demandées
3. Sous-tâche `api-contract` : génère un contrat OpenAPI 3.1 (REST) ou schema GraphQL avec types Swift dérivés
4. Sous-tâche `app-scaffold` : génère la structure de projet XCode (Package.swift ou .xcodeproj), AppEntry, NavigationStack, modèles Codable, NetworkLayer async/await, previews SwiftUI
5. Section ASSEMBLY : coller les deux outputs, vérifier cohérence des types entre contrat API et modèles Swift
6. Écrire les décisions dans le vault `apple-dev-decisions.md`
7. Tester : générer un starter kit pour une app iOS + API REST simple (ex. : todo app avec authentification)

## Critères d'acceptation
- [ ] Starter kit Swift 6 : compile sans erreur sur Xcode 16+ (vérifier `swift build`)
- [ ] SwiftUI previews fonctionnelles pour ≥2 écrans
- [ ] Contrat API cohérent avec les modèles Swift générés (types identiques, pas de désynchronisation)
- [ ] Vault `apple-dev-decisions.md` mis à jour après la génération
- [ ] Lecture vault évite de re-demander plateforme + signing à chaque run
- [ ] Code Swift 6 : pas de warnings `Sendable`, pas d'accès MainActor manquant

## Pièges
- Swift 6 strict concurrency : les modèles Codable doivent être `Sendable`, les appels réseau dans des `Task` isolées — ne pas générer du Swift 5 avec un flag Swift 6
- happy génère le contrat API indépendamment du client — la sous-tâche `api-contract` ne doit pas présupposer la structure Swift ; c'est l'ASSEMBLY qui fait le pont
- `platforms: [macos]` uniquement dans le frontmatter Hermes (macOS requis pour Xcode) — mais le starter kit généré peut cibler iOS/watchOS
- Effort L justifié : deux sous-tâches + assembly + vault — ne pas rogner sur la section ASSEMBLY qui est la valeur ajoutée de la fusion isaac+happy
