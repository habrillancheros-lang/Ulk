---
title: Ulk.app — companion macOS (Installer + Dashboard) du framework
type: feature
status: in-progress
priority: P2
assigned: izo
created: 2026-05-06
edited: 2026-05-06
source: conversation 2026-05-06 (demande utilisateur)
related: framework/cli/, install.sh, framework/agents/_shared/managed-agents-protocol.md
description: App SwiftUI macOS qui fournit (1) un installateur GUI au premier lancement et (2) un dashboard quatre-onglets pour gérer skills, MCPs, CLIs et settings. Bridge sur le CLI Go ulk via Process. Auto-update via Sparkle.
---

# Ulk.app — Compagnon macOS du framework ulk

## Contexte

Aujourd'hui ulk s'installe et se gère **uniquement en CLI** (`./install.sh`, `ulk install`, `ulk status`, `ulk doctor`, etc.). C'est puissant pour devs aguerris mais :

- **Friction d'onboarding** : nouvel utilisateur doit lire `install-reference.md` (160+ lignes) pour comprendre les 30+ flags `--with-*`.
- **Pas de visibilité d'état** : il faut lancer `ulk status` à la main pour savoir quels skills/MCPs/CLIs sont installés et à jour.
- **Maintenance manuelle** : rien n'avertit quand le framework, une skill bundlée, ou une CLI required (`rtk`, `notesmd-cli`, `defuddle`, `pandoc`, `shot-scraper`) a une nouvelle version.

L'app **Ulk.app** comble ces trois manques sans réimplémenter la logique : elle est une **UI native** sur le CLI Go existant.

## Décisions arrêtées (conversation 2026-05-06)

| Sujet | Choix | Justification |
|-------|-------|---------------|
| Forme | App fenêtrée (pas menu bar) | Onboarding + dashboard riche incompatibles avec menu bar discret |
| Stack | SwiftUI native macOS 14+ | Cohérent avec skills `swift-*` bundlées · zero web runtime · signing/notarization standard |
| Distribution | DMG signé+notarié hors App Store | Sandbox App Store bloquerait `~/.claude` et `/usr/local/bin` |
| Onglets dashboard | 4 (Skills · MCPs · CLIs · Config) + recherche globale | Granularité claire, parité avec sections de `CLAUDE.md` |
| Scope v1 | Lecture + actions de base (install/uninstall/update/toggle) | Édition `settings.json`, viewer accountability, statut Cloud Routines/Managed Agents → v1.1 |
| Auto-update | Sparkle (appcast GitHub releases) | Standard macOS, signed, zero infra |
| Source de vérité | `framework/cli/` (Go) | Une seule logique d'install — l'app wrappe via `Process` |

## Architecture

```
apps/macos/Ulk/                       ← nouveau dossier
├── Ulk.xcodeproj/                    ← projet Xcode
├── Ulk/
│   ├── UlkApp.swift                  ← @main, route Installer | Dashboard
│   ├── Models/
│   │   ├── SystemState.swift         ← lit ~/.claude, framework/, bin/ulk
│   │   ├── InstallOption.swift       ← mappe les 30+ flags --with-*
│   │   ├── Skill.swift · MCP.swift · CLITool.swift
│   ├── Services/
│   │   ├── UlkBridge.swift           ← exécute bin/ulk via Process, parse JSON
│   │   ├── RegistryLoader.swift      ← lit framework/tools/cli-registry.json + agents/registry.json
│   │   ├── UpdateChecker.swift       ← Sparkle wrapper
│   ├── Scenes/
│   │   ├── Installer/
│   │   │   ├── WelcomeView.swift
│   │   │   ├── OptionsView.swift     ← toggles --with-* groupés par catégorie
│   │   │   ├── InstallProgressView.swift  ← stream logs ligne par ligne
│   │   ├── Dashboard/
│   │   │   ├── DashboardShell.swift  ← TabView + SearchField global
│   │   │   ├── SkillsTab.swift       ← bundlées + opt-in + community
│   │   │   ├── MCPsTab.swift         ← github · figma · linear · notion · …
│   │   │   ├── CLIsTab.swift         ← required vs recommended vs optional
│   │   │   ├── ConfigTab.swift       ← settings.json viewer + flags actifs
│   ├── Resources/
│   │   ├── Assets.xcassets
│   │   └── Info.plist
├── Tests/
│   └── UlkTests/                     ← XCTest, mocks UlkBridge
└── README.md                         ← build, sign, notarize, release
```

### Bridge CLI → Swift

Une seule classe `UlkBridge` ; chaque commande renvoie `AsyncThrowingStream<String, Error>` (logs ligne par ligne) ou `Result<T, BridgeError>` (état parsé).

```swift
actor UlkBridge {
    func install(options: [InstallOption]) -> AsyncThrowingStream<String, Error>
    func status() async throws -> SystemSnapshot
    func doctor() async throws -> DoctorReport
    func selfUpdate() -> AsyncThrowingStream<String, Error>
    func uninstall(scope: UninstallScope) -> AsyncThrowingStream<String, Error>
}
```

Sources de vérité **lues** par `RegistryLoader` (zero duplication) :
- `framework/tools/cli-registry.json` → onglet CLIs
- `framework/agents/registry.json` → infos agents (sidebar + recherche)
- `framework/community-skills/*/SKILL.md` → onglet Skills
- `~/.claude/settings.json` + `~/.claude/skills/*` → état installé
- `~/.claude/.mcp.json` (et équivalent global) → onglet MCPs

### Auto-update

- **App elle-même** : Sparkle 2.x, appcast hébergé sur `https://ulk.regrets.app/appcast.xml` (Pages déjà déployé).
- **Framework + skills + CLIs** : `UpdateChecker` poll quotidien `git fetch` côté repo cloné + GitHub releases API ; affiche un badge dans l'onglet concerné ; bouton "Update" appelle `ulk self-update` ou `ulk install-deps`.

## Roadmap

### v0.1 — squelette (cette branche)
- [x] Carte spec
- [x] Branche `claude/macos-ulk-companion-app-BCKPe`
- [ ] Squelette `apps/macos/Ulk/` (Xcode project + sources Swift compilables)
- [ ] `UlkBridge` skeleton (install/status, sans parsing complet)
- [ ] Welcome + Options + InstallProgress scenes (UI seule, exec réelle)
- [ ] Dashboard 4 tabs (UI seule, données mockées via fallback)
- [ ] README build/sign/notarize
- [ ] PR draft

### v0.2 — wiring complet
- Parsing JSON `ulk status --json`, `ulk doctor --json` (à ajouter côté CLI Go si manque)
- Toggle skills/MCPs/CLIs réels avec confirmation + dry-run
- Recherche globale (cmd+F) avec highlight
- Notifications natives macOS sur fin d'install/update

### v0.3 — Sparkle + release pipeline
- Intégration Sparkle (HMAC EdDSA signing key)
- GitHub Action : build → sign → notarize → publish DMG → update appcast.xml
- Release `v0.3.0`

### v1.0 — extras (post-MVP)
- Éditeur `settings.json` avec validation JSON Schema (réutiliser `framework/schemas/`)
- Viewer `.ulk-reports/accountability.jsonl` (timeline)
- Onglet Cloud Routines + Managed Agents (statut sessions)

## Risques & questions ouvertes

| Risque | Mitigation |
|--------|------------|
| Apple Developer signing (~$99/an) | Confirmer avec utilisateur avant release publique. Build local non signé OK pour dev. |
| `Process` execve `bin/ulk` depuis app sandboxed | App **non-sandboxed** (DMG hors App Store) — confirmé dans table décisions. |
| Divergence UI ↔ CLI quand de nouveaux flags `--with-*` apparaissent | `RegistryLoader` lit `cli-registry.json` dynamiquement ; toute nouvelle CLI required apparaît auto. Pour les flags `--with-*` : générer un manifest depuis `framework/cli/cmd/install.go` (TODO côté Go). |
| Sparkle key management | Stocker private key hors repo (1Password / Keychain). Public key embeddée dans Info.plist. |

## Liens

- CLI : `framework/cli/`
- Skills bundlées : `framework/community-skills/`
- Doc install : `.claude/rules/install-reference.md`
- Schemas réutilisables : `framework/schemas/`
- Site (host appcast) : `site/` → https://ulk.regrets.app

## Changelog

- 2026-05-06 · scaffold · création carte + branche + squelette SwiftUI v0.1
