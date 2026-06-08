---
title: Intégrer Apple Vision framework dans Wails
type: task
status: cancelled
assigned: task-runner
description: Wrapper Swift pour Wails — OCR screenshots Figma, analyse a11y dashboard (~100 LOC Swift), imports conditionnels macOS 26+
created: 2026-05-18
edited: 2026-05-18
links: []
priority: medium
effort: M
tags: [ulk, apple, macos, vision, wails]
---

# Intégrer Apple Vision framework dans Wails

**APPLE-001** · [P2]

Wrapper Swift pour l'app Wails (ULK-178+) permettant d'utiliser Apple Vision pour l'OCR de screenshots Figma et l'analyse du dashboard d'accessibilité.

Référence : `docs/research/apple-frameworks-spike.md` (APPLE-001).

## Détails techniques

- ~100 LOC wrapper Swift
- Imports conditionnels macOS 26+
- Pas d'intégration CGo côté Go CLI (décision spike ULK-177)
- Use cases : OCR screenshots Figma, analyse a11y dashboard

## Critères de done

- [ ] Wrapper Swift créé (`apps/macos/Ulk/VisionWrapper.swift` ou équivalent)
- [ ] Import conditionnel macOS 26+ vérifié
- [ ] Intégration dans l'app Wails testée (ULK-178 doit être avancé)
- [ ] OCR sur screenshot Figma fonctionnel
- [ ] Tests unitaires Swift ajoutés
