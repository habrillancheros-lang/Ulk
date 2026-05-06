# Ulk.app — Companion macOS

App SwiftUI native qui fournit un **installateur GUI** et un **dashboard** pour le framework `ulk`.
Wrappe le CLI Go (`framework/cli/`) via `Process`. Auto-update via Sparkle.

> Spec complète : `docs/backlog/2026-05-06-FEATURE-MACOS-COMPANION-APP/CARD.md`

## Statut

**v0.2 — projet Xcode + parsing JSON typé + premier toggle fonctionnel.**
Pas encore signé/notarié (cible v0.3).

## Structure

```
Ulk/
├── UlkApp.swift              @main · route Installer ↔ Dashboard via SystemState
├── Models/
│   ├── SystemState.swift     ObservableObject + SystemSnapshot
│   ├── InstallOption.swift   catalog des 30+ flags --with-*
│   └── UlkReports.swift      types Codable miroir du contrat JSON Go
├── Services/
│   ├── UlkBridge.swift       Process wrapper + parsing JSON status/doctor/check
│   ├── RegistryLoader.swift  lit framework/tools/cli-registry.json + agents/registry.json
│   └── UpdateChecker.swift   stub Sparkle (à câbler v0.3)
├── Scenes/
│   ├── Installer/            WelcomeView · OptionsView · InstallProgressView
│   └── Dashboard/            DashboardShell + 4 onglets (Skills · MCPs · CLIs · Config)
└── Resources/                Assets.xcassets · Info.plist · Ulk.entitlements
```

## Projet Xcode

Le `Ulk.xcodeproj` est **généré** depuis [`project.yml`](./project.yml) via [XcodeGen](https://github.com/yonaskolb/XcodeGen).
Il n'est **pas committé** (gitignored) — la source de vérité est `project.yml` (~80 lignes,
diffable). Avantages :

- Pas de conflits sur `project.pbxproj` (format UUID-laced, illisible)
- Synchronisation automatique avec l'arborescence sources
- Identique CI ↔ local

### Générer le projet

```bash
cd apps/macos/Ulk
brew install xcodegen        # une fois
xcodegen generate            # crée Ulk.xcodeproj
open Ulk.xcodeproj
```

### Build & run (dev local, non signé)

```bash
xcodegen generate
xcodebuild -project Ulk.xcodeproj -scheme Ulk -configuration Debug \
  CODE_SIGNING_ALLOWED=NO build
open build/Debug/Ulk.app
```

Prérequis : macOS 14+ · Xcode 16+ · Swift 5.10+ · `brew install xcodegen`.

### Tests

```bash
# Sur le projet Xcode (recommandé)
xcodegen generate
xcodebuild -project Ulk.xcodeproj -scheme Ulk test

# Ou via SwiftPM (UlkCore library uniquement, pas l'app)
swift test --parallel
```

## Contrat JSON Go ↔ Swift

Les modèles `StatusReport`, `DoctorReport`, `CheckReport`
(`Ulk/Models/UlkReports.swift`) miroirent le JSON émis par :

- `ulk status --json`
- `ulk doctor --json`
- `ulk check --json`

Le contrat est verrouillé côté Go par `framework/cli/cmd/json_contract_test.go`.
**Toute évolution du shape doit toucher les deux côtés en même temps**,
sinon les tests Go OU le décodage Swift cassent.

## Localisation du CLI ulk

Au lancement, `UlkBridge` cherche `bin/ulk` dans cet ordre :
1. `~/.ulk/bin/ulk` (install ulk-managed)
2. `/usr/local/bin/ulk` (install global)
3. `/opt/homebrew/bin/ulk` (Apple Silicon Homebrew)
4. `$ULK_REPO_PATH/bin/ulk` (env var pour dev)
5. PATH fallback (`which ulk`)

Si aucun trouvé : Installer démarre en mode **bootstrap** (clone repo + premier build Go).

## Sign + notarize (release v0.3)

```bash
# 1. signer
codesign --deep --force --options runtime \
  --sign "Developer ID Application: <Team>" \
  --entitlements Ulk/Resources/Ulk.entitlements \
  build/Release/Ulk.app

# 2. notariser
xcrun notarytool submit Ulk.dmg --keychain-profile "AC_PASSWORD" --wait
xcrun stapler staple Ulk.dmg

# 3. publier (CI : .github/workflows/macos-release.yml — TODO v0.3)
```

## Roadmap

Voir `docs/backlog/2026-05-06-FEATURE-MACOS-COMPANION-APP/CARD.md` § Roadmap.
