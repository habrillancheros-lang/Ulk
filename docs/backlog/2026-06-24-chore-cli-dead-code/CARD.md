---
title: Supprimer le code mort CLI + ajouter deadcode en CI
type: chore
status: done
assigned: vision
created: 2026-06-24
edited: 2026-06-24
description: ~28 fonctions mortes dans le CLI Go (migration Build*Content non soldée, exports no-op). Nettoyer et prévenir la récurrence via deadcode en CI.
priority: P2
effort: S
tags: [ulk, code-quality, dead-code, go, cli]
---

# Supprimer le code mort CLI + ajouter deadcode en CI

## Contexte

Audit vision (05) du 2026-06-24 (`docs/audits/vision-2026-06-24.md`, findings **W1** + **W2** 🟠). `deadcode` confirme 28 fonctions inatteignables, séquelles de deux migrations non nettoyées.

## Tâches

- [x] `tui/output.go` — 18 helpers `Print*` inatteignables supprimés (réécriture, fonctions vivantes `Build*Content`/`PrintUpdate*`/`PrintClean*` préservées) + style orphelin `styleOutCmd` retiré
- [x] `cmd/export.go` — **décision : supprimer** (pas ressusciter). `buildAgentsMD`/`buildGeminiMD`/`groupByCategory` retirés ; `exportCodex`/`exportGemini` restent no-op (AGENTS.md/GEMINI.md maintenus à la main, comme leur commentaire l'indique ; l'export Codex passe par `.codex/agents/*.toml`). `buildVertexMD` reste vivant (génère réellement VERTEX.md)
- [x] +3 résiduels retirés : `printRegistryImpact` (status.go), `ProgressPrinter.SubStep` (progress.go), `writeJSON` (hooks_test.go) → **24 fonctions supprimées**
- [x] `deadcode -test ./...` = **0** ; gate câblé dans `scripts/hooks/pre-push` (+ copie `.git/hooks/`)
- [x] `go test ./...` vert (365)

> **Décision documentée** : 5 fonctions restent signalées par `deadcode ./...` *sans* `-test` (`printProgress`, `ByFlag`, `wrapText`, `wrapToLines`, `RenderCheckResult`) — mais chacune a un test unitaire comme unique appelant. Plutôt que détruire du code testé, le gate utilise la forme correcte `deadcode -test ./...` (qui ne faux-positive pas sur les helpers sous test) et ces 5 sont **conservés**. Candidats à un nettoyage ultérieur (func + test) si l'on veut zéro résidu strict.

## Definition of Done

- `deadcode ./...` ne signale plus de fonction morte dans `framework/cli/`
- `deadcode` câblé en CI/pre-commit
- Tests Go verts (358+)
