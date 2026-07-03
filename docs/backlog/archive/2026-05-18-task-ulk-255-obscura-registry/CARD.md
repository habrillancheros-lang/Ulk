---
title: Ajouter obscura au registry en statut WATCH
type: task
status: done
assigned: task-runner
completed: 2026-05-23
description: Ajouter obscura (navigateur headless Rust, CDP-compatible) au cli-registry.json en statut WATCH — pas de flag install.sh ni CLAUDE.md
created: 2026-05-18
edited: 2026-05-18
links: []
priority: low
effort: XS
tags: [ulk, registry, browser, watch]
---

# Ajouter obscura au registry en statut WATCH

**ULK-255** · [P3]

Ajouter [`h4ckf0r0day/obscura`](https://github.com/h4ckf0r0day/obscura) (9 100⭐, Apache 2.0) au registry `framework/tools/cli-registry.json` en statut WATCH.

## Caractéristiques obscura

- Navigateur headless Rust, CDP-compatible (Puppeteer/Playwright sans Chrome)
- 70 MB, ~85 ms de chargement page
- Stealth mode anti-fingerprinting intégré
- v0.1.1 (21 commits au moment du spike)
- Dual-use — réévaluer à v0.3+ ou si agent scraping/e2e ajouté

## JSON à insérer dans cli-registry.json

```json
{
  "id": "obscura",
  "name": "Obscura Headless Browser",
  "command": "obscura",
  "check": "obscura --version",
  "install": {
    "macos": "cargo install obscura",
    "linux": "cargo install obscura",
    "note": "Navigateur headless Rust CDP-compatible. Stealth mode anti-fingerprinting intégré — dual-use, réévaluer à v0.3+ ou si un agent scraping/e2e est ajouté."
  },
  "priority": "watch",
  "category": "browser",
  "required_by": [],
  "examples": ["obscura fetch https://example.com", "obscura scrape https://example.com", "obscura serve"]
}
```

## Critères de done

- [x] Déjà dans `cli-registry.json` lignes 2968-2994 — en `priority: required` (mieux que WATCH, adopté 2026-05-07)
- [x] Flag `--with-obscura` dans install.sh (opt-in)
- [-] CLAUDE.md mentionne obscura (statut required, pas WATCH) — cohérent avec l'adoption
