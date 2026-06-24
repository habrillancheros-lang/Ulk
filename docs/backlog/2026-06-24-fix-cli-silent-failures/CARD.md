---
title: Corriger les échecs silencieux du CLI (clean, dashboard, status)
type: fix
status: todo
assigned: vision
created: 2026-06-24
edited: 2026-06-24
description: Plusieurs chemins du CLI avalent des erreurs (os.RemoveAll, cmd.Run, json.Unmarshal) → ulk clean et le dashboard rapportent un succès même en cas d'échec.
priority: P2
effort: S
tags: [ulk, code-quality, error-handling, go, cli]
---

# Corriger les échecs silencieux du CLI

## Contexte

Audit vision (05) du 2026-06-24 (`docs/audits/vision-2026-06-24.md`, findings **W3** + **W4** 🟠 + **S4** 🟡). Pattern transverse : des erreurs sont avalées, donnant un faux signal de succès.

## Tâches

- [ ] `framework/cli/internal/installer/clean.go:37` + `helpers.go:106` — `RemoveOrphans`/`fsRemoveAll` avalent `os.RemoveAll` → propager l'erreur pour que `ulk clean` reflète les échecs de suppression
- [ ] `framework/cli/tui/dashboard/server.go:259,263,271` — actions mutatives (`install_cli`/`update_ulk`/`toggle_module`) via `_ = cmd.Run()` ; `/api/action` répond `{"ok":true}` avant exécution (goroutine) → remonter le vrai statut d'exécution à l'UI
- [ ] `framework/cli/tui/dashboard/html.go:51` — `_ = json.Unmarshal(out, &snap.Status)` laisse un statut à zéro silencieux si `ulk status` échoue → ajouter un flag `StatusOK`
- [ ] Tests couvrant le chemin d'erreur de `ulk clean`

## Definition of Done

- `ulk clean` retourne un code non-zéro / message si une suppression échoue
- Le dashboard reflète les échecs d'action au lieu de `{"ok":true}` systématique
- `StatusOK` distingue un statut vide d'un statut non chargé
- `go test ./...` vert
