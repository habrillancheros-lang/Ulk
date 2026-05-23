---
title: App macOS — actions Install/Update/Uninstall
type: task
status: done
completed: 2026-05-23
assigned: task-runner
description: Actions Install/Update/Uninstall dans l'app macOS Wails — appelle internal/* Go directement, pas le CLI
created: 2026-05-18
edited: 2026-05-18
links: []
priority: low
effort: L
tags: [ulk, cli-go, macos, wails]
---

# App macOS — actions Install/Update/Uninstall

**ULK-179** · [P3]

Implémenter les actions Install, Update et Uninstall dans l'app macOS Wails. Doit appeler les packages `internal/*` Go directement (pas le CLI) pour éviter les sous-processus.

## Détails techniques

- Appels directs aux packages Go `internal/installer`, `internal/modules`, etc.
- Pas de subprocess CLI (pas de `exec.Command("ulk", "install")`)
- Progression en temps réel dans l'UI (channel Go → frontend)
- Gestion des erreurs avec feedback utilisateur

## Critères de done

- [ ] Action Install déclenche `installer.Run()` en goroutine
- [ ] Action Update déclenche la mise à jour d'un module sélectionné
- [ ] Action Uninstall avec confirmation utilisateur
- [ ] Progression temps réel affichée dans l'UI
- [ ] Dépend de ULK-178 (vues)
