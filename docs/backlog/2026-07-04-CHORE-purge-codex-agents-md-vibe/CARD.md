---
title: W2 — Purge Codex CLI · AGENTS.md devient le fichier contexte Vibe
type: chore
status: done
completed: 2026-07-04
issue: 240
assigned: task-runner
description: Retirer le support OpenAI Codex CLI (cible export, mappings, limite 32 KiB) et réattribuer AGENTS.md comme fichier contexte Mistral Vibe — Vibe lit AGENTS.md à la racine quand le folder est trusté.
created: 2026-07-04
edited: 2026-07-04
links:
  - "[[2026-07-04-milestone-vibe-wave]]"
  - "[[2026-07-04-CHORE-purge-gemini-vertex]]"
priority: high
effort: S
tags: [purge, codex, agents-md, vibe, export, vibe-wave]
---

# W2 — Purge Codex CLI · AGENTS.md → Vibe

Point clé de l'analyse vidéo : **Mistral Vibe lit `AGENTS.md` à la racine**
(standard partagé), uniquement quand le dossier est trusté. `AGENTS.md` ne
disparaît donc pas avec Codex — il **change de propriétaire** et devient le
fichier contexte officiel Vibe du repo.

## Périmètre

### CLI Go

- [x] `cmd/export.go` — retirer le case `codex` + `exportCodex` (déjà no-op :
      AGENTS.md maintenu à la main) ; `--target all` = alias de `vibe` (ou le
      retirer si W3 est passé avant)
- [x] `cmd/export_test.go` — adapter
- [x] `go test ./...` vert

### AGENTS.md — réattribution (maintenu à la main, comme aujourd'hui)

- [x] Header : « Compatible avec : **Mistral Vibe** » — retirer Codex CLI et Gemini
- [x] Retirer toute contrainte spécifique Codex (limite 32 KiB, discovery `~/.codex/`)
- [x] Ajouter l'encart **trusted folder** : « Vibe ne lit ce fichier que si le
      dossier est trusté (`vibe` → trust prompt). Sans trust : aucun contexte projet. »
- [x] Vérifier que les markers `<!-- ulk:count:* -->` restent intacts
      (`check-doc-counts.cjs` garde AGENTS.md dans sa liste — ne pas l'en retirer)
- [x] Pointer les sous-agents vers `.vibe/agents/*.toml` (plus `.gemini/agents/`)

### Documentation vivante

- [x] `CLAUDE.md` (racine) § Multi-LLM Support — retirer colonne Codex (o3/gpt-4o)
- [x] `README.md`, `site/src/content/docs/cli.md` — sweep `codex`
- [x] `framework/cheatheet/lib/parse-agent.cjs` l.31 — commentaire
      « Other adapters (Cursor, Codex, …) » → reformuler
- [x] `_shared/managed-agents-protocol.md` + autres `_shared/` — sweep
      (`grep -rn -i "codex" framework/agents/_shared/ --include="*.md"`)
- [x] `agents/audit/73-harvey.md` — le mode **cross** utilise `codex exec` comme
      reviewer B : **ne pas retirer ici**, le re-câblage vers `vibe -p` est fait
      en W5 (dépendance explicite)

## Garde-fous — ne PAS toucher

- `docs/_inbox/agents-Melvynx/skills/codex-environment/` et autres `_inbox/` — matière première tierce, jamais réécrite
- `docs/_archive/`, `docs/audits/`, CHANGELOG — historique figé
- Skill `/skill-manager` (mention Codex dans sa doc amont) — skill vendorée tierce, réévaluer à la prochaine sync amont seulement

## Critères de done

- [x] `ulk export --target codex` → erreur explicite « target retiré »
- [x] `AGENTS.md` ne mentionne plus ni Codex ni Gemini ; encart trusted folder présent
- [x] `grep -rn -i "codex" framework/cli/ CLAUDE.md README.md site/src/ AGENTS.md` → vide
- [x] harvey (73) toujours fonctionnel en mode panel (cross re-câblé en W5)
- [x] `go test ./...` + `check-doc-counts.cjs` verts
