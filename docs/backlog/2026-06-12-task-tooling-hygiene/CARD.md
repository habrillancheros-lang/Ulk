---
title: Hygiène outillage — biome v2, flag obsidian, hooks, portabilité bash
type: task
status: done
completed: 2026-06-12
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

## Réalisé (2026-06-12)

### Code (audit code §W)
- [x] 🟠 **biome.json v1→v2** — migré (`biome migrate`) ; lint TS opérationnel (commit `abc3e06`)
- [x] 🟠 **9 warnings biome résiduels** — code mort nettoyé : `currentIndent` (generate-registry.cjs), `root`/`invalid`/`computeMetrics` (status-board), imports inutilisés + params `id`/`invocation` (ulk-sdk). `biome check` = 0 warning
- [x] 🟠 **`--without-obsidian-skills`** implémenté dans `cmd/install.go` (symétrique à `--without-faru` : flag + struct + `applyFlags` désactive `obsidian-skills`). Tests `TestApplyFlagsWithoutObsidianSkills` + opt-out par défaut

### Sécurité (audit ed209, MEDIUM)
- [x] 🟡 **refusal-scope.sh** — `agent_name` sanitisé `re.sub(r'[^A-Za-z0-9_-]','',…)[:64]` juste après lecture de `$TMPDIR/ulk-active-agent` (bloque le path traversal du cache)
- [x] 🟡 **sentinel.sh** — détection large `re.search(...SENTINEL_BYPASS=1...)` supprimée (débloquée par `echo "SENTINEL_BYPASS=1" && git push`) ; ne restent que l'env `SENTINEL_BYPASS=1` + le préfixe strict `^SENTINEL_BYPASS=1\s+` (méthode légitime documentée)

### Portabilité
- [x] 🟡 **auto-skill-generate.sh** — garde-fou de version ajouté (`BASH_VERSINFO[0] < 4` → message actionnable + exit 1). bash lit les commandes incrémentalement → le guard s'exécute avant le heredoc fautif. Vérifié : fire propre sous bash 3.2, message « brew install bash »

## Critères de done

- [x] `biome check` passe sur framework/packages + cheatheet (0 warning)
- [x] Flag `--without-obsidian-skills` fonctionnel + testé
- [x] refusal-scope + sentinel durcis, Python compile, hooks toujours fail-safe
- [x] auto-skill-generate.sh : garde-fou bash ≥ 4 (fire propre sous 3.2)
- [x] `go test ./...` vert (356) + node tests verts
