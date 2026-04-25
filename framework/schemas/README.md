# Ulk JSON Schemas

JSON Schema definitions for data exchange between JavaScript packages.

## Purpose

These schemas serve as the **contract** between:
- `@ulk/core` (TypeScript)
- `@ulk/status-board` (Node.js)
- `@ulk/vscode` (TypeScript)
- `@ulk/nova` (JavaScript)

## Schemas

| Schema | Description |
|--------|-------------|
| `todo.schema.json` | Individual todo item |
| `todo-file.schema.json` | Parsed todo.md file with todos array |
| `spec.schema.json` | Parsed spec.md file with sections |
| `project.schema.json` | Project with repository, stats, health |
| `dashboard.schema.json` | Full dashboard with projects and summary |
| `recettage-item.schema.json` | QA/testing item for Notion (beetlejuice) |
| `recettage-state.schema.json` | Beetlejuice import state file |

## Usage

### TypeScript/JavaScript

The `@ulk/core` package exports TypeScript types that match these schemas:

```typescript
import type { Todo, Project, Dashboard } from '@ulk/core';
```

## Validation

Validate JSON against schemas:

```bash
# Using ajv-cli
npx ajv validate -s schemas/dashboard.schema.json -d data/dashboard.json
```

## Schema Versioning

Schemas follow semantic versioning via the `version` field in the root objects. Breaking changes require major version bump.

Current version: `1.0.0`
