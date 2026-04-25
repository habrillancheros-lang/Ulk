---
paths:
  - "framework/packages/**"
  - "framework/schemas/**"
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

## Cross-Platform Contract (`schemas/`)

JSON Schema definitions for JS <-> Swift data exchange:
- `todo.schema.json` / `todo-file.schema.json` / `project.schema.json` / `dashboard.schema.json`
