# iOS Roadmap — Template P0-P3

> Ce fichier contient le template de roadmap d'implémentation iOS pour les projets générés par Isaac (27).
> Utilisé pour générer `docs/apple-roadmap-YYYYMMDD.md`.

---

## P0 - Fondations

### #SWIFT-001 - Configuration projet Xcode [XS]
- Effort : XS (< 30 min)
- Done : Projet buildable, toutes plateformes cibles
- Fichiers : Package.swift, PrivacyInfo.xcprivacy

### #SWIFT-002 - APIClient et networking [S]
- Effort : S (1-2h)
- Done : Client HTTP async/await, Swift 6 strict concurrency
- Fichiers : APIClient.swift, TokenManager.swift, KeychainManager.swift

### #SWIFT-003 - Authentification [M]
- Effort : M (2-4h)
- Done : Login, register, logout + Keychain
- Fichiers : AuthService.swift, AuthViewModel.swift, LoginView.swift

---

## P1 - Fonctionnalités Coeur (depuis docs/api/)

### #SWIFT-010 - [Feature] Liste [S]
### #SWIFT-011 - [Feature] Détail [S]
### #SWIFT-012 - [Feature] Création / Édition [M]

> Les tâches P1 sont générées dynamiquement depuis `docs/api/` par Isaac.
> Chaque endpoint CRUD dans docs/api/ → une tâche #SWIFT-01X.

---

## P2 - Features Natives (si demandées)

### #SWIFT-020 - Sign in with Apple (SIWA) [S]
### #SWIFT-021 - Push Notifications APNs [S]
### #SWIFT-022 - CloudKit Sync [M]
### #SWIFT-023 - StoreKit 2 achats in-app [M]
### #SWIFT-024 - watchOS Complications [M]
### #SWIFT-025 - Widgets iOS/macOS (WidgetKit) [M]
### #SWIFT-026 - App Intents / Shortcuts [S]
### #SWIFT-027 - Live Activities [M]
### #SWIFT-028 - visionOS Immersive Space [L]

---

## P3 - Déploiement (optionnel, Phase 5 Isaac)

### #SWIFT-030 - TestFlight beta [S]
### #SWIFT-031 - App Store submission [M]
### #SWIFT-032 - Xcode Cloud CI/CD [M]

---

## Notes d'implémentation

- **P0** : toujours généré (fondations obligatoires)
- **P1** : généré depuis `docs/api/` — 1 tâche par feature principale
- **P2** : conditionnel — uniquement si mentionné dans docs/api/ ou demandé explicitement
- **P3** : conditionnel — activé si `"deploy"`, `"TestFlight"`, `"App Store"` dans le prompt
- **Efforts** : XS (<30min), S (1-2h), M (2-4h), L (4-8h), XL (1-2j)
