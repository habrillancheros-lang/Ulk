# Ulk.app — Companion macOS

App SwiftUI native qui fournit un **installateur GUI** et un **dashboard** pour le framework `ulk`.
Wrappe le CLI Go (`framework/cli/`) via `Process`. Auto-update via Sparkle.

> Spec complète : `docs/backlog/2026-05-06-FEATURE-MACOS-COMPANION-APP/CARD.md`

## Statut

**v0.4 — feature complete.** Toggles fonctionnels sur les 4 onglets, viewer d'audit
trail, notifications natives macOS, Sparkle auto-update branché, pipeline release
CI prêt — il manque juste les 7 secrets GitHub pour cut une release publique.

## Structure

```
Ulk/
├── UlkApp.swift              @main · route Installer ↔ Dashboard via SystemState
├── Models/
│   ├── SystemState.swift          ObservableObject + SystemSnapshot
│   ├── InstallOption.swift        catalog des 30+ flags --with-*
│   ├── UlkReports.swift           types Codable miroir du contrat JSON Go
│   └── AccountabilityEntry.swift  parser .ulk-reports/accountability.jsonl
├── Services/
│   ├── UlkBridge.swift            Process wrapper : install/status/doctor/check + MCPs + CLI install + skill remove
│   ├── RegistryLoader.swift       lit framework/tools/cli-registry.json + agents/registry.json
│   ├── UpdateChecker.swift        Sparkle 2.x facade (SPUStandardUpdaterController)
│   └── NotificationCenter.swift   AppNotifications.notify (UNUserNotificationCenter)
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

## Auto-update (Sparkle 2.x)

L'app embarque [Sparkle 2.6+](https://sparkle-project.org) (SPM dep dans `project.yml`).
`UpdateChecker` est une façade SwiftUI au-dessus de `SPUStandardUpdaterController` —
le badge dans la sidebar montre l'état (idle / checking / update available /
downloading / ready to install / failed).

L'appcast vit à **https://ulk.regrets.app/appcast.xml** (déployé depuis `site/public/appcast.xml`).
Le workflow CI ouvre une PR automatique pour le mettre à jour à chaque release.

## Release pipeline

Tag `macos-v*` (ex `macos-v0.3.0`) → `.github/workflows/macos-release.yml` fait tout :
build Release → sign → DMG → notarize → staple → sign Sparkle → publish GitHub
release → ouvre une PR avec le nouvel appcast pour le site.

### Secrets GitHub à configurer une fois (Settings → Secrets and variables → Actions)

| Secret | Comment l'obtenir |
|--------|-------------------|
| `APPLE_TEAM_ID` | Apple Developer Portal → Membership (10 chars, ex `ABCD123456`) |
| `APPLE_SIGNING_IDENTITY` | `security find-identity -v -p codesigning` → copier la ligne complète : `"Developer ID Application: Prénom Nom (TeamID)"` |
| `APPLE_CERTIFICATE_BASE64` | Exporter le certif Developer ID (Keychain Access → clic-droit → Export en `.p12`), puis : `base64 -i cert.p12 \| pbcopy` |
| `APPLE_CERTIFICATE_PASSWORD` | Mot de passe choisi à l'export du `.p12` |
| `APPLE_NOTARY_APPLE_ID` | Email Apple ID utilisé pour le compte développeur |
| `APPLE_NOTARY_APP_SPECIFIC_PASSWORD` | Créer sur https://appleid.apple.com → "App-Specific Passwords" |
| `SPARKLE_PRIVATE_KEY` | Générer une fois (voir ci-dessous), puis : `base64 -i ed25519_priv.pem \| pbcopy` |

### Générer la paire EdDSA Sparkle (une fois)

Sparkle inclut un outil `generate_keys` (téléchargeable depuis sparkle-project.org) :

```bash
# Une fois le SPM résolu, l'outil est dans DerivedData :
SPARKLE_BIN=$(find ~/Library/Developer/Xcode/DerivedData -name generate_keys -type f | head -1)
"$SPARKLE_BIN"
# Output : "A Sparkle ed25519 private key was generated and stored in your keychain.
#  Public key (paste this into your Info.plist SUPublicEDKey):
#  Y2hpY2tlbi1raWV2LWltLW5vdC1yZWFsLW9idnk=..."
```

1. Copier la clé publique dans `apps/macos/Ulk/Ulk/Resources/Info.plist` à la place
   du placeholder `REPLACE_WITH_REAL_PUBLIC_KEY_BEFORE_RELEASE`
2. Exporter la clé privée du keychain (Keychain Access → "Sparkle Private Key" →
   File → Export Items → `.pem`)
3. Sauver la clé privée dans 1Password ET dans le secret GitHub `SPARKLE_PRIVATE_KEY`
   (jamais commitée — `ed25519_priv.pem` est dans `.gitignore`)

### Couper une release

```bash
git checkout main && git pull
git tag macos-v0.3.0
git push origin macos-v0.3.0
# Le workflow démarre automatiquement (~10 minutes pour la notarisation).
```

### Release locale (sans CI)

Pour cas exceptionnel (CI down, debug release pipeline) :

```bash
export APPLE_TEAM_ID="ABCD123456"
export APPLE_SIGNING_IDENTITY="Developer ID Application: Prénom Nom (ABCD123456)"
export APPLE_NOTARY_PROFILE="ulk-notarize"  # créé une fois via notarytool store-credentials
export SPARKLE_PRIVATE_KEY_FILE="$HOME/.config/ulk/sparkle_priv.pem"

cd apps/macos/Ulk
./scripts/sign-and-notarize.sh 0.3.0
./scripts/generate-appcast.sh 0.3.0 build/Ulk-0.3.0.dmg
# Upload DMG manuellement, commit appcast.xml
```

## Roadmap

Voir `docs/backlog/2026-05-06-FEATURE-MACOS-COMPANION-APP/CARD.md` § Roadmap.
