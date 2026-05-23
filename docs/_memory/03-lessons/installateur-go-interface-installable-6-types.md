---
title: Installateur Go — interface Installable + 6 types concrets
category: lesson
entry_type: Learning
confidence_initial: 65
confidence: 65
date: 2026-05-04
captured_date: 2026-05-23
project: ulk
captured_from: MEMORY.md
status: active
severity: high
tags: [cli-go, install, architecture, modules]
---

La migration install.sh → Go (ULK-265→271) a abouti à une interface `Installable` avec 6 types concrets : `SkillModule`, `HookModule`, `ConfigModule`, `MCPModule`, `ExternalModule`, `BundleModule`.

## Points critiques

- `fsCopyFile` n'a PAS de param `dryRun` — les appelants doivent garder avec `if i.opts.DryRun { continue }`.
- `reg, _ = registry.LoadCLIRegistry()` est intentionnel (fail-soft pour `--impact`).
- `compileAgents()` appelé **avant** `createDirs()` et fail-soft si node absent.
- 43 modules dans `catalog.go`, 98 tests.
