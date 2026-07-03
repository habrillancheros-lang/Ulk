---
title: Homebrew Cask izo/tap/ulk-app
type: task
status: done
completed: 2026-05-23
assigned: task-runner
description: Formule Cask Homebrew pour l'app macOS ulk — brew install --cask izo/tap/ulk-app, signing Developer ID + notarisation
created: 2026-05-18
edited: 2026-05-18
links: []
priority: low
effort: M
tags: [ulk, cli-go, macos, infra, homebrew]
---

# Homebrew Cask izo/tap/ulk-app

**ULK-180** · [P3]

Créer et publier une formule Homebrew Cask pour distribuer l'app macOS ulk.

## Détails techniques

- Tap : `izo/tap`
- Commande : `brew install --cask izo/tap/ulk-app`
- Signing : Developer ID Application
- Notarisation : `xcrun notarytool` ou `asc notarization`
- CI : upload de l'asset `.dmg` via GitHub Actions

## Critères de done

- [ ] `.app` signé avec Developer ID Application
- [ ] Notarisation réussie (`xcrun notarytool`)
- [ ] DMG créé et uploadé sur GitHub Releases
- [ ] Formule Cask créée dans `izo/homebrew-tap`
- [ ] `brew install --cask izo/tap/ulk-app` fonctionne
- [ ] CI GitHub Actions automatise build + sign + notarise + release
- [ ] Dépend de ULK-178 + ULK-179
