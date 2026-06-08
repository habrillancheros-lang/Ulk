---
title: Intégrer Apple FoundationModels dans l'app Wails
type: task
status: cancelled
assigned: task-runner
description: Appel Swift natif (sans subprocess apfel) pour micro-tâches in-app — modèle 3B on-device, latence ~200ms vs 800ms apfel subprocess
created: 2026-05-18
edited: 2026-05-18
links: []
priority: medium
effort: S
tags: [ulk, apple, macos, foundation-models, wails]
---

# Intégrer Apple FoundationModels dans l'app Wails

**APPLE-002** · [P2]

Appel Swift natif (sans subprocess `apfel`) au modèle on-device Apple FoundationModels pour les micro-tâches in-app. Latence estimée ~200ms vs ~800ms apfel subprocess.

Référence : `docs/research/apple-frameworks-spike.md` (APPLE-002).

## Détails techniques

- Imports conditionnels macOS 26+
- Modèle 3B on-device
- Pas de dépendance réseau pour les micro-tâches
- Pas d'intégration CGo côté Go CLI (décision spike ULK-177)

## Critères de done

- [ ] Wrapper Swift FoundationModels créé
- [ ] Import conditionnel macOS 26+ vérifié
- [ ] Benchmark latence mesuré (cible < 300ms)
- [ ] Intégration dans l'app Wails testée (ULK-178 doit être avancé)
- [ ] Micro-tâche in-app démontrée (classification, extraction tags, etc.)
