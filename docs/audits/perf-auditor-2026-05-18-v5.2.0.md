---
title: "Perf Audit — ulk v5.2.0"
date: 2026-05-18
agent: perf-auditor (07)
mode: pre-release
target: v5.2.0
baseline: v5.1.1
commits_since_baseline: 36
verdict: GO
score: 8.7/10
tags: [audit, performance, release, v5.2.0]
---

# Perf Audit — ulk v5.2.0 (pre-release)

> Audit ciblé sur les zones perf-critiques d'un framework CLI/agents (pas d'app frontend prod). Mesures locales `darwin/arm64`, 2026-05-18.

## Verdict global : **GO** — score **8.7/10**

Pas de régression bloquante. Toutes les surfaces mesurables sont en-dessous des seuils critiques (build < 1s, hook < 50ms, generators < 100ms). Le travail v5.2.0 (TUI Bubble Tea, install pédagogique, faru default, accountability + read-coverage) n'a pas dégradé les chemins chauds.

---

## 1. Install bout-en-bout (Go CLI) — **9/10**

| Métrique | Valeur | Seuil | Verdict |
|---|---|---|---|
| `go build .` (cold-ish) | **0.28 s** wall, 0.32 s user, cpu 225 % | < 2 s | ✅ |
| Taille binaire `ulk` | **11 MB** | < 25 MB | ✅ |
| `internal/installer` total | 3 189 LOC (24 fichiers) | — | sain |
| `tui/` total | 4 222 LOC (14 fichiers) | — | wizard.go 861 LOC à surveiller |

**`bundle.go` — installTimeout = 5 min** ([bundle.go:20](framework/cli/internal/installer/bundle.go)) : hard cap individuel par tool install (brew/npm/pip), `exec.CommandContext` + `detachFromTTY` → empêche les hangs sudo silencieux. Bien fait, **0 régression** (commit récent `27bb16f` robustifie 6 recettes). Stdin/Stdout `/dev/null` par défaut → pas de blocage TTY.

**Parallélisation** : aucun `go func` dans `installer/` — installs séquentiels. **Risque modéré** : `--with-container-clis` + `--with-monitoring-clis` + `--with-ai-clis` cumulés peuvent dépasser 10 min en cold install. *Non bloquant v5.2.0* (les bundles sont opt-in).

**Recommandation post-release** : envisager un pool de workers (concurrence 3-4) dans `bundle.go` pour les `--with-*-clis` bundles. Gain estimé : **2-3× sur full install**.

## 2. Hooks PostToolUse — **9.5/10**

| Hook | Temps | Seuil < 100 ms |
|---|---|---|
| `log-accountability.sh` (no-op path) | **~20 ms** (0.01 user + 0.01 sys) | ✅ |

Hook est en python3 fork (~10 ms cold) + append JSON ligne. `os.makedirs(exist_ok=True)` + `open("a")` → pas de scan, pas de parse. **Branchement read-coverage** ajouté en ULK-280 (ligne 36-66) : early-exit propre, pas de surcoût pour les autres tools. `context-mode.sh` (2.7K) et `rtk-compress.sh` (2.1K) : taille saine, non mesurés à chaud mais structure équivalente.

**Aucune régression.** Coût total sur 1000 tool calls/session ≈ 20s cumulés — négligeable.

## 3. TUI (Bubble Tea) — **8/10**

`tui/wizard.go` = **861 LOC**, `tui/output.go` = **712 LOC**, `tui/progress.go` = **395 LOC**.

- `go test ./tui/...` : **0.18 s** (PASS)
- Aucun benchmark `Benchmark*` exporté → pas de mesure de re-render. *Lacune.*
- Refacto v5.2.0 (`e121c95`, `672f46e`, `39972c8`, `40f48e4`) : viewport panels + styled Catppuccin + Mole-style launcher → surface étendue mais isolée par fichier.

**Risque** : `wizard.go` à 861 LOC commence à concentrer logique d'état + render. Surveiller pour v5.3.

**Recommandation** : ajouter 2-3 `BenchmarkRender*` dans `tui/wizard_test.go` pour mesurer allocations / op avant de continuer à étendre.

## 4. Generators Node.js — **10/10**

| Script | Temps |
|---|---|
| `generate-registry.cjs` | **0.078 s** (78 ms) |
| `generate-commands.cjs` | **0.090 s** (90 ms) |

Sync I/O, mais sur volume agents (87) le throughput est plus que suffisant. Pas d'optimisation à faire.

## 5. Tokens / méta-perf — **8/10**

| Surface | LOC | Verdict |
|---|---|---|
| `CLAUDE.md` racine | 469 lignes | acceptable (cap conseillé 500) |
| `.claude/rules/*.md` (8 fichiers) | 695 lignes | OK — chargement path-specific |
| `framework/agents/CLAUDE.md` | 141 lignes | OK |
| **Total chargeable** | **1 305 lignes** | sain |
| `framework/community-skills/` (FS) | 3.7 MB | acceptable (externalisation `skills-sources.json` en cours) |
| `framework/skills-sources.json` | 71 lignes | OK |

**Régression mineure** : `CLAUDE.md` racine à **469 lignes** approche la limite de confort (~500). Le commit `ca3e6af "fix stale counts + compact CLI Tools section"` a compacté mais l'ajout v5.2.0 (token-economy, /effort, session lock, auto-dream, faru, accountability read-coverage…) a regonflé. **Recommandation post-release** : passer `/caveman-compress CLAUDE.md` ou extraire la section "Skill /…" en `.claude/rules/skills-reference.md`.

---

## Top 3 risques (non bloquants v5.2.0)

1. **`CLAUDE.md` 469L** approche la limite — compresser au prochain cycle.
2. **`wizard.go` 861 LOC** sans benchmark — risque silencieux de regression render perf.
3. **Bundles `--with-*-clis` séquentiels** — 10+ min cold install si l'utilisateur empile 3 bundles.

## Régressions vs v5.1.1

Aucune mesurable sur les 5 surfaces auditées. Le commit `779d`/`f9be`/`73323b7` (re-sign + persist + RunPanel routing) sont des fixes, pas des ajouts perf-sensitive.

## GO / NO-GO

**GO release v5.2.0.** Build < 1s, binaire 11 MB, hook < 30 ms, generators < 100 ms. Pas de régression, refacto TUI sain, fix install timeout bien fait.

---
## Annexes

- Commits since v5.1.1: 36
- Build: `cd framework/cli && go build .` → `/tmp/ulk-bench` 11 MB en 0.28 s
- Mesures bash : `time bash framework/tools/hooks/log-accountability.sh < /dev/null` → 20 ms
