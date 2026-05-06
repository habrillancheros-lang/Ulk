# Ulk.app — Companion macOS

App SwiftUI native qui fournit un **installateur GUI** et un **dashboard** pour le framework `ulk`.
Wrappe le CLI Go (`framework/cli/`) via `Process`. Auto-update via Sparkle.

> Spec complète : `docs/backlog/2026-05-06-FEATURE-MACOS-COMPANION-APP/CARD.md`

## Statut

**v0.1 — squelette compilable**. UI seulement, exec réelle du CLI partielle. Pas encore signé/notarié.

## Structure

```
Ulk/
├── UlkApp.swift              @main · route Installer ↔ Dashboard via SystemState
├── Models/                   types Codable (SystemState, InstallOption, Skill, MCP, CLITool)
├── Services/
│   ├── UlkBridge.swift       Process wrapper sur bin/ulk
│   ├── RegistryLoader.swift  lit framework/tools/cli-registry.json + agents/registry.json
│   └── UpdateChecker.swift   stub Sparkle (à câbler v0.3)
├── Scenes/
│   ├── Installer/            WelcomeView · OptionsView · InstallProgressView
│   └── Dashboard/            DashboardShell + 4 onglets (Skills · MCPs · CLIs · Config)
└── Resources/                Assets.xcassets · Info.plist
```

## Build (dev local, non signé)

```bash
cd apps/macos/Ulk
xcodebuild -project Ulk.xcodeproj -scheme Ulk -configuration Debug build
open build/Debug/Ulk.app
```

Prérequis : macOS 14+ · Xcode 16+ · Swift 5.10+.

## Localisation du CLI ulk

Au lancement, `UlkBridge` cherche `bin/ulk` dans cet ordre :
1. `~/.ulk/bin/ulk` (install ulk-managed)
2. `/usr/local/bin/ulk` (install global)
3. `$ULK_REPO_PATH/bin/ulk` (env var pour dev)
4. PATH fallback (`which ulk`)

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

## Tests

```bash
xcodebuild -project Ulk.xcodeproj -scheme UlkTests test
```

## Roadmap

Voir `docs/backlog/2026-05-06-FEATURE-MACOS-COMPANION-APP/CARD.md` § Roadmap.
