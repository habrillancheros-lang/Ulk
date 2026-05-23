---
title: App macOS — vues Dashboard + Modules
type: task
status: done
completed: 2026-05-23
assigned: task-runner
description: Vues Dashboard et Modules pour l'app macOS Wails — lit ~/.ulk/state.json via fsnotify en temps réel
created: 2026-05-18
edited: 2026-05-18
links: []
priority: low
effort: L
tags: [ulk, cli-go, macos, wails, dashboard]
---

# App macOS — vues Dashboard + Modules

**ULK-178** · [P3]

Développer les vues Dashboard et Modules pour l'app macOS (Wails v2).

## Détails techniques

- Lit `~/.ulk/state.json` via `fsnotify` (watch temps réel)
- Vue Dashboard : état général des agents, modules installés, métriques
- Vue Modules : liste des modules avec statut install/update/uninstall
- Architecture Wails v2 (Go backend + frontend web)

## Critères de done

- [ ] Vue Dashboard affiche l'état `~/.ulk/state.json`
- [ ] Vue Modules liste les modules (lit `catalog.go`)
- [ ] `fsnotify` configuré pour mise à jour temps réel
- [ ] Build macOS propre (`.app` signé Developer ID)
- [ ] Tests UI basiques
