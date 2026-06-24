---
title: Durcir self-update (SHA256 fail-closed, TOCTOU, path traversal)
type: fix
status: todo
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

- [ ] `cmd/selfupdate.go:102-104` — CWE-494 : la vérif SHA256 est « fail-open » (checksum absent → warning, install poursuivie) → faire échouer par défaut, sauf flag explicite `--allow-unverified`
- [ ] `cmd/selfupdate.go:125-136` — CWE-367/377 : TOCTOU sur `self+".new"` (nom prévisible) → utiliser `os.CreateTemp` dans le même répertoire
- [ ] `cmd/selfupdate.go:144-164` — CWE-22 : `extractBinary` sans `filepath.Clean`/garde `..` (actuellement mitigé car lecture mémoire) → ajouter la garde pour robustesse future
- [ ] Test couvrant le rejet d'un téléchargement sans checksum (fail-closed)

## Definition of Done

- self-update refuse un binaire sans checksum vérifié (sauf opt-out explicite)
- Fichier temporaire non prévisible (`os.CreateTemp`)
- Garde path traversal dans `extractBinary`
- `go test ./...` vert
