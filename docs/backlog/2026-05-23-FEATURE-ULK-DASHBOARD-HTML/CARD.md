---
title: ulk dashboard --html — Export rapport statique HTML
type: feature
status: done
completed: 2026-05-23
priority: medium
assigned: izo
created: 2026-05-23
edited: 2026-05-23
source: pivot décision 2026-05-23 (companion de la carte TUI)
related: docs/backlog/2026-05-23-FEATURE-ULK-DASHBOARD-TUI/CARD.md, framework/cli/cmd/dashboard.go
description: Flag `--html` sur `ulk dashboard` — génère un rapport HTML self-contained dans ~/.ulk-reports/dashboard-<ts>.html (pas de CDN, pas de serveur).
---

# ulk dashboard --html — Export HTML statique

## Contexte

Companion de la carte TUI (2026-05-23-FEATURE-ULK-DASHBOARD-TUI).
Permet de partager l'état ulk sans terminal : rapport snapshottable, copiable, envoyable.

## Usage

```bash
ulk dashboard --html                         # génère + ouvre dans le navigateur par défaut
ulk dashboard --html --output /tmp/ulk.html  # chemin custom
ulk dashboard --html --no-open               # génère sans ouvrir
```

## Contenu

HTML **self-contained** (aucune dépendance CDN, aucun serveur) :
- CSS inline (palette Catppuccin Mocha, typographie monospace)
- Données JSON embarquées en `<script type="application/json">`
- 5 sections : Overview · Skills · MCPs · CLIs · Modules
- Timestamp de génération
- Badge version ulk

## Sources de données

Identiques au TUI : `ulk status --json` + `ulk doctor --json` + scans filesystem.
Le rendu HTML est un template Go (`html/template`) embarqué via `embed.FS`.

## Architecture

```
framework/cli/cmd/dashboard.go      ← flag --html branch
framework/cli/tui/dashboard/
└── html_export.go                  ← RenderHTML(snapshot DashboardSnapshot) (string, error)
framework/cli/tui/dashboard/
└── templates/dashboard.html.tmpl   ← embed via go:embed
```

## Critères de done

- [ ] `ulk dashboard --html` génère un fichier .html valide
- [ ] Aucune dépendance externe (no CDN)
- [ ] Ouvre automatiquement dans le navigateur (`open` / `xdg-open`)
- [ ] Template embarqué via `go:embed`
- [ ] Test de génération (vérifie que le HTML contient les sections attendues)

## Dépendances

- Carte TUI doit être done (partage `DashboardSnapshot` struct)

## Changelog

- 2026-05-23 · création carte
