---
paths:
  - "packages/**"
  - "schemas/**"
---

# Packages Rules

## Status Board (`packages/status-board/`)

Zero-dependency CLI dashboard using @ulk/core parsers. No npm install needed.

```bash
node packages/status-board/src/cli.js              # Full dashboard (default)
node packages/status-board/src/cli.js summary       # Compact one-line summary
node packages/status-board/src/cli.js json          # JSON (conforms to schemas/dashboard.schema.json)
node packages/status-board/src/cli.js help           # Usage
node --test packages/status-board/tests/*.test.js   # Run tests
```

Exports: `collectProjectData()`, `computeMetrics()`, `renderDashboard()`, `renderSummary()`, `exportDashboardJSON()`.

## Core Package (`packages/core/`)

Shared TypeScript library:
```bash
cd packages/core && npm install && npm run build
```

Exports: `parseTodoFile()`, `parseSpecFile()`, `GitHubClient`, TypeScript types.

## macOS App (`packages/apple/`)

SwiftUI app (MVVM, NavigationSplitView 3-column). Build: macOS 14.0+, Swift 5.9, Xcode 15+, XcodeGen.

```bash
cd packages/apple && xcodegen generate
xcodebuild -project UlkApp.xcodeproj -scheme UlkApp -destination 'platform=macOS' build
```

Key features: Agent sidebar, favorites, quick commands, chat (claude --print), project tab (todo parser), Agent Teams launcher, session persistence, auto-update.

## Cross-Platform Contract (`schemas/`)

JSON Schema definitions for JS <-> Swift data exchange:
- `todo.schema.json` / `todo-file.schema.json` / `project.schema.json` / `dashboard.schema.json`
