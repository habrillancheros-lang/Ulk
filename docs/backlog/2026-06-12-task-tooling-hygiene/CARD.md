---
title: Hygiène outillage — biome v2, flag obsidian, hooks, portabilité bash
type: task
status: todo
assigned: robocop
description: Warnings non bloquants de l'audit 2026-06-12 — biome v1→v2, flag --without-obsidian-skills non implémenté, durcissements sentinel/refusal-scope, portabilité bash 3.2 d'auto-skill-generate.sh.
created: 2026-06-12
edited: 2026-06-12
links: [docs/audits/code-20260612.md, docs/audits/ed209-20260612.md]
priority: low
effort: S
tags: [ulk, tooling, lint, hooks, portability]
---

# Hygiène outillage — warnings audit 2026-06-12

**TOOL-followup** · [P2/P3]

## Reste à faire

### Code (audit code §W)
- [ ] 🟠 **biome.json désynchronisé v1→v2** — lint TS entièrement cassé (`organizeImports` + `files.ignore` invalides en Biome v2). `npx biome migrate --write` suffit
- [ ] 🟠 **`--without-obsidian-skills` documenté mais non implémenté** dans `cmd/install.go` — flag ignoré silencieusement. L'implémenter ou retirer de la doc

### Sécurité (audit ed209, MEDIUM)
- [ ] 🟡 **refusal-scope.sh:135** — sanitiser `agent_name` lu depuis `$TMPDIR/ulk-active-agent` : `re.sub(r'[^a-zA-Z0-9_-]','',agent_name)[:64]` (path traversal cache)
- [ ] 🟡 **sentinel.sh:58** — supprimer la détection regex inline de `SENTINEL_BYPASS=1` (contournable par toute commande contenant la string) ; garder uniquement `os.environ.get("SENTINEL_BYPASS")=="1"`

### Portabilité
- [ ] 🟡 **auto-skill-generate.sh** — les heredocs `$(cat <<EOF)` ne parsent pas sous **bash 3.2** (macOS stock) : `unexpected EOF`. Le script ne tourne que sous bash 4+/5+. Refactorer en variables intermédiaires ou exiger bash ≥ 4 explicitement (`#!/usr/bin/env bash` + check version). Découvert lors du fix SEC-3 (2026-06-12)

## Critères de done

- [ ] `npm run lint` (biome) passe sur framework/packages + cheatheet
- [ ] Flag `--without-obsidian-skills` fonctionnel OU retiré de install-reference.md
- [ ] refusal-scope + sentinel durcis, hooks toujours fail-safe
- [ ] auto-skill-generate.sh exécutable sous bash 3.2 OU garde-fou de version
