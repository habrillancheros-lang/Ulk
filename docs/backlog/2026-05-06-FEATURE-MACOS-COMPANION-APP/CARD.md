---
title: Ulk.app — companion macOS (Installer + Dashboard) du framework
type: feature
status: done
completed: 2026-05-23
priority: medium
assigned: izo
created: 2026-05-06
edited: 2026-05-06
source: conversation 2026-05-06 (demande utilisateur)
related: framework/cli/, install.sh, framework/agents/_shared/managed-agents-protocol.md, framework/cli/cmd/json_contract_test.go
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

### v0.1 — squelette ✅ mergée (PR #143, 2026-05-06)
- [x] Carte spec
- [x] Branche `claude/macos-ulk-companion-app-BCKPe`
- [x] Squelette `apps/macos/Ulk/` (Package.swift + sources Swift compilables)
- [x] `UlkBridge` skeleton (install/status streaming, sans parsing complet)
- [x] Welcome + Options + InstallProgress scenes (UI + exec réelle)
- [x] Dashboard 4 tabs (UI seule, scan filesystem)
- [x] README build/sign/notarize
- [x] PR draft

### v0.2 — Xcode + parsing JSON typé + premier toggle (cette branche)
- [x] **Projet Xcode** via XcodeGen (`project.yml`, généré, gitignored)
- [x] **Contrat JSON Go ↔ Swift** : 3 tests Go (`json_contract_test.go`) verrouillent le shape de `ulk status/doctor/check --json` ; modèles Swift miroir (`UlkReports.swift`)
- [x] **UlkBridge typé** : `status() → StatusReport`, `doctorReport() → DoctorReport`, `check() → CheckReport` (parsing JSON, plus de regex)
- [x] **SystemSnapshot** consomme directement `StatusReport` (modules, version, installed)
- [x] **1er toggle fonctionnel** : suppression skill community/opt-in via FileManager + alert SwiftUI de confirmation
- [x] **CI macOS-app.yml** : 2 jobs (SPM build/test + XcodeGen+xcodebuild)
- [x] **Tests Swift** : 5 tests `UlkReportsTests` (shapes installed/non-installed, doctor sain/avec issues, check found/missing)

### v0.4 — feature complete (cette branche)
- [x] **Toggle MCPs** : `claude mcp list/remove` via UlkBridge ; `MCPsTab` corbeille fonctionnelle + alert SwiftUI + reload auto + notification
- [x] **CLIs install** : bouton `arrow.down.circle` sur les outils manquants → dispatch `brew/npm/pip` depuis `cli-registry.json` (clé `install.macos`) ; panneau de logs streaming en bas de l'onglet ; notification fin d'install
- [x] **Accountability viewer** : sous-section "Activity" dans l'onglet Config (segmented picker Settings / Activity) ; lit `.ulk-reports/accountability.jsonl`, parse JSONL avec `AccountabilityEntry` Codable, affiche timeline (200 plus récents)
- [x] **Native notifications** : `AppNotifications.notify(title:body:)` au-dessus de UNUserNotificationCenter ; auth lazy ; déclenchée sur fin d'install (succès + échec), suppression skill/MCP, install CLI réussi
- [x] **Settings tab** amélioré : bouton "Open in editor" (NSWorkspace), bouton Reload, badge `valid/invalid JSON` (validation `JSONSerialization.jsonObject`)

### v0.5+ — extras restants
- Recherche globale (cmd+F) avec highlight des matches
- Onglet Cloud Routines + Managed Agents (lecture `.ulk/managed-agents/ids.json`)
- Édition `settings.json` directe avec validation JSON Schema (`framework/schemas/`)

### v0.3 — Sparkle 2.x + release pipeline (cette branche)
- [x] **Sparkle 2.6+** ajouté en SPM dep dans `project.yml`
- [x] **`UpdateChecker`** réécrit comme façade SwiftUI au-dessus de
      `SPUStandardUpdaterController` + `SPUUpdaterDelegate` (nouvelles cases
      `downloading(progress)` / `readyToInstall(version)`)
- [x] **`DashboardShell`** sidebar : nouveaux états Sparkle visibles (download
      progress + restart-to-install)
- [x] **`scripts/sign-and-notarize.sh`** : pipeline locale complète (xcodebuild
      archive → export → DMG → notarytool wait → stapler → sign Sparkle)
- [x] **`scripts/generate-appcast.sh`** : append d'un `<item>` à
      `site/public/appcast.xml` (Python pour parsing XML safe)
- [x] **`.github/workflows/macos-release.yml`** : trigger sur tag `macos-v*`,
      import certif depuis secret base64, store notary credentials, run pipeline,
      publish GitHub release (DMG + signature + appcast snapshot), ouvre une PR
      automatique pour le site avec le nouvel appcast
- [x] **`site/public/appcast.xml`** : feed initial, hosté sur ulk.regrets.app
      (Astro static)
- [x] **README** : runbook complet avec les 7 GitHub Secrets requis et les
      étapes de génération de la paire EdDSA Sparkle

### v0.4+ — extras (post-MVP, ex-v1.0)
- Éditeur `settings.json` avec validation JSON Schema (réutiliser `framework/schemas/`)
- Viewer `.ulk-reports/accountability.jsonl` (timeline)
- Onglet Cloud Routines + Managed Agents (statut sessions)
- Toggles MCPs/CLIs (cf v0.2.1)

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
- 2026-05-06 · v0.1 mergée (PR #143)
- 2026-05-06 · v0.2 · XcodeGen + contrat JSON typé Go↔Swift + 1er toggle fonctionnel (skill remove) · mergée (PR #147)
- 2026-05-06 · v0.3 · Sparkle 2.x + pipeline release CI signé+notarié + appcast hosté sur ulk.regrets.app · mergée (PR #148)
- 2026-05-06 · v0.4 · feature complete : MCPs toggle + CLIs install + accountability viewer + notifications natives + settings JSON validation
