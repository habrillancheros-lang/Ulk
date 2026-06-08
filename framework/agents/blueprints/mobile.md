---
name: blueprint-mobile
description: |
  Recipe for bootstrapping a cross-platform mobile project (iOS + Android)
  using ulk agents. Covers API design, SwiftUI and Kotlin/Compose starter kits,
  design system reverse engineering, and first TestFlight publish.
type: blueprint
id: ULK-027
stack:
  - iOS / SwiftUI
  - Android / Kotlin + Jetpack Compose
agents-used:
  - ulk:bruce
  - ulk:isaac
  - ulk:bill
  - ulk:agamotto
  - ulk:2b3
---

# Blueprint Mobile (ULK-027)

This recipe walks through bootstrapping a native mobile project from scratch or from an
existing web project. Bruce runs the initial discovery and produces the spec; Isaac (Apple
orchestrator) designs the shared API and generates a compilable SwiftUI starter kit under
`docs/apple-starter-kit/`; Bill (Android orchestrator) reuses Isaac's API design and
produces a Kotlin/Jetpack Compose starter kit; Agamotto reverse-engineers any existing
Figma/Pencil design file into design tokens and component guidelines; and 2b3 ensures
everything is committed and documented before the first TestFlight build goes out.

## Prerequisites

- Xcode 15+ (iOS build + signing)
- Android Studio Hedgehog+ (Kotlin/Compose project)
- `asc` CLI (`npm i -g @bacons/apple-targets` or `brew install asc`) — TestFlight publishing
- `gh` CLI (GitHub integration used by robocop and 2b3)

## Step-by-step workflow

### 1. Discovery + spec

```
/ulk:bruce "nouveau projet mobile [nom]"
```

Bruce runs the Godspeed diagnostic, asks scope questions, then calls shuri to produce
`docs/spec.md` and a prioritised `docs/todo.md` with mobile-specific tasks.

### 2. iOS — API design + SwiftUI starter kit

```
/ulk:isaac
```

Isaac audits the web project (or works from spec.md if greenfield), designs the full
REST/GraphQL API (`docs/api/`), and generates a compilable SwiftUI starter kit
(`docs/apple-starter-kit/`): models, networking layer, auth flow, environment config.

### 3. Android — Kotlin/Compose starter kit

```
/ulk:bill
```

Bill reuses Isaac's `docs/api/` directly, then generates the Android starter kit:
Gradle setup, Retrofit/Ktor client, Compose screens, navigation graph, signing config.

### 4. Design system (optional — if Figma/Pencil file exists)

```
/ulk:agamotto
```

Agamotto extracts design tokens, component inventory and spacing guidelines from the
Figma or Pencil source and writes them to `docs/design-system/`. Both Isaac and Bill
reference this folder for consistent UI implementation.

### 5. Checkpoint before first build

```
/ulk:2b3
```

2b3 verifies all diffs, checks CLAUDE.md conformity, updates todo.md, and commits
everything. Ensures the repo is clean and documented before publishing to TestFlight.

### 6. Publish to TestFlight (iOS)

```bash
asc testflight
```

Uses the `asc` CLI to upload the archived `.ipa` to App Store Connect and distribute
it to internal testers. See the `ulk-cli-asc` skill for full signing and upload details.

## Expected outcome

After running this blueprint you will have:

- A signed, architecture-ready SwiftUI project under `docs/apple-starter-kit/`
- A Kotlin/Compose project ready for Android Studio under `docs/android-starter-kit/`
- A shared API spec in `docs/api/` (OpenAPI or similar)
- An optional design system reference in `docs/design-system/`
- A clean git history with all artefacts committed
- The first iOS build live on TestFlight for internal testing
