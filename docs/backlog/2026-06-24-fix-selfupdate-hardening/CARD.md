---
title: Durcir self-update (SHA256 fail-closed, TOCTOU, path traversal)
type: fix
status: done
assigned: ed209
created: 2026-06-24
edited: 2026-06-24
description: selfupdate.go vérifie le SHA256 en fail-open (checksum absent = warning), a un TOCTOU sur un nom de fichier prévisible, et extrait le binaire sans garde path traversal.
priority: P2
effort: M
tags: [ulk, security, owasp, self-update, go]
---

# Durcir self-update (SHA256 fail-closed, TOCTOU, path traversal)

## Contexte

Audit ED-209 du 2026-06-24 (`docs/audits/ed209-2026-06-24.md`, findings 🟡 MOYENNE). `ulk self-update` télécharge un binaire depuis GitHub releases ; ces durcissements réduisent la surface supply-chain.

## Tâches

- [x] `cmd/selfupdate.go` — CWE-494 : vérif SHA256 désormais fail-closed via `verifyChecksum`, opt-out explicite par `--allow-unverified`
- [x] `cmd/selfupdate.go` — CWE-367/377 : staging via `os.CreateTemp` (nom imprévisible) dans le répertoire du binaire, chmod 0755, cleanup `defer`
- [x] `cmd/selfupdate.go` — CWE-22 : `extractBinary` garde `path.Clean` + rejet `..`/absolu, matching sur `path.Base`
- [x] Test fail-closed (`TestVerifyChecksum*`) + test garde traversal (`TestExtractBinarySkipsPathTraversal`)

## Definition of Done

- self-update refuse un binaire sans checksum vérifié (sauf opt-out explicite)
- Fichier temporaire non prévisible (`os.CreateTemp`)
- Garde path traversal dans `extractBinary`
- `go test ./...` vert
