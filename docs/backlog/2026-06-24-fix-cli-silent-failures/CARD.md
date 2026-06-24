---
title: Corriger les échecs silencieux du CLI (clean, dashboard, status)
type: fix
status: done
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

- [x] `fsRemoveAll` retourne désormais `error` ; `RemoveOrphans` agrège via `errors.Join` et `cmd/clean.go` propage → `ulk clean` sort non-zéro si une suppression échoue (flux d'install marqués `_ =` best-effort explicites)
- [x] `executeAction` retourne `error` ; `/api/action` est synchrone et renvoie `actionResponse{ok,error}` + HTTP 500 sur échec au lieu de `{"ok":true}` systématique
- [x] `Snapshot.StatusOK` ajouté ; `collectSnapshot` ne le met à `true` que si `ulk status --json` réussit ET parse
- [x] `TestRemoveOrphansReportsRemovalError` (parent read-only, skip root/windows) + assertions nil sur les chemins de succès

## Definition of Done

- `ulk clean` retourne un code non-zéro / message si une suppression échoue
- Le dashboard reflète les échecs d'action au lieu de `{"ok":true}` systématique
- `StatusOK` distingue un statut vide d'un statut non chargé
- `go test ./...` vert
