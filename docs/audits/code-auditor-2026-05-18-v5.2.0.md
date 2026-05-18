---
title: Code Auditor — Release v5.2.0 (pre-release)
date: 2026-05-18
agent: code-auditor (05)
mode: pre-release
target: v5.2.0
baseline: v5.1.1 (ca7a79c, 2026-05-14)
commits: 36
diff: 349 files, +13279 / -1743
tags: [audit, release, v5.2.0, code-quality, pre-release]
verdict: GO-WITH-FIXES
score_global: 8.6/10
---

# Code Auditor — v5.2.0 pre-release

## Verdict global

**8.6/10 — GO-WITH-FIXES** : la base est solide (build clean, tests verts, vet propre, registry à jour, pas de lien `_shared/` cassé). Trois blockers cosmétiques mais **bloquants pour une release publique** : `package.json` désync (5.0.0 → 5.2.0), absence d'entrée `## [5.2.0]` dans `CHANGELOG.md`, et frontmatter incomplet sur 2 agents modifiés.

## Scores par dimension

| Dimension | Score | Statut |
|-----------|-------|--------|
| Go CLI | 9.0/10 | PASS |
| Markdown agents | 8.5/10 | PASS avec mineurs |
| Shell scripts | 8.0/10 | PASS (info-only) |
| Tests JS | 10/10 | PASS |
| Cohérence release | 6.5/10 | **NO-GO sans fix** |

---

## 1. Go CLI — 9.0/10

### Build / Vet / Tests

| Commande | Résultat |
|----------|----------|
| `go build ./...` | PASS (clean, 0 warning) |
| `go vet ./...` | PASS (no issues) |
| `go test ./...` | **PASS — 257 tests, 6 packages, 0 fail** |

### Coverage (6 packages)

| Package | Coverage |
|---------|----------|
| `internal/config` | **91.4 %** |
| `internal/registry` | **91.1 %** |
| `internal/installer` | 68.2 % |
| `cmd` | 56.9 % |
| `tui` | 54.0 % |
| root | 0.0 % (entrypoint, attendu) |

### Couverture des nouveaux fichiers

`framework/cli/cmd/` : 14 sources non-test, 17 fichiers `_test.go` (ratio test:source = **1.21x**, excellent).
Nouveaux fichiers couverts : `clean.go`, `doctor.go`, `install_deps.go`, `ma.go`, `migrate.go`, `rollback.go`, `skills.go` — chacun a un `*_test.go` correspondant ou est exercé par `integration_test.go` / `inproc_*_test.go`.
`framework/cli/tui/` : 14 sources / 5 tests (ratio 0.36, **acceptable** pour TUI Bubbletea — testing UI difficile).
`framework/cli/internal/` : 20 sources / 11 tests (ratio 0.55, **bon**).

### Findings Go

Aucun bloquant. Pas de panic vu, pas de goroutine leak évidente, error handling cohérent (retour `error` partout, pas de `panic()` ajouté dans le diff). Le seul axe d'amélioration est le coverage du package `tui` (54 %), mais c'est un compromis pédagogique acceptable et non bloquant pour une minor release.

---

## 2. Markdown agents — 8.5/10

### Frontmatter validity (sample des 7 agents modifiés clés)

| Agent | model | effort | phase | context_budget | invocation |
|-------|-------|--------|-------|----------------|------------|
| `orchestrators/25-bruce.md` | opus | xhigh | orchestrator | 16000 | ✓ |
| `orchestrators/47-lovecraft.md` | opus | xhigh | orchestrator | 15000 | ✓ |
| `audit/60-agathe.md` | opus | xhigh | review,orchestrator | 10000 | ✓ |
| `audit/62-frodo.md` | opus | xhigh | review | **MANQUANT** | ✓ |
| `frontend/58-stark.md` | opus | xhigh | define | 14000 | ✓ |
| `session/00-godspeed.md` | haiku | low | review | 5000 | ✓ |
| `session/04-task-runner.md` | sonnet | **MANQUANT** | build | 10000 | ✓ |

### Findings Markdown

- **`framework/agents/audit/62-frodo.md:3-10`** — `context_budget:` absent du frontmatter (recommandé par `_shared/context-manifest-protocol.md` sur les agents `effort: xhigh`).
- **`framework/agents/session/04-task-runner.md:3-10`** — `effort:` absent (défaut implicite `high` selon `model-policy.md`, mais la déclaration explicite est attendue pour les agents listés comme pilotes du Context Manifest dans `CLAUDE.md`).
- **Liens `_shared/*.md`** — 0 lien cassé sur les 30 agents modifiés audités (scan auto). Tous les fichiers référencés (`base-rules.md`, `phase-grid.md`, `model-policy.md`, `context-hygiene-protocol.md`, etc.) existent.

### Registry cohérence

`node framework/cheatheet/generate-registry.cjs` → **87 agents indexés**, `git status registry.json` propre après régénération. Aucune drift détectée.

---

## 3. Shell scripts — 8.0/10

`shellcheck` exécuté sur `install.sh` + `framework/tools/*.sh` + `framework/tools/hooks/*.sh`. **Aucun finding warning/error**, uniquement des `SC2016 (info)` sur `framework/tools/linear.sh` (lignes 74, 79, 84, 113, 156, 196, 220, 244) et `framework/tools/hooks/rtk-compress.sh:19` — ce sont des **faux positifs intentionnels** : les expressions sont des templates GraphQL ou des heredocs Python passés à `python3 -c`, où l'absence d'expansion est voulue.

`install.sh` est désormais un wrapper de 15 lignes (architecture v6.x) → faible surface d'audit, RAS.

---

## 4. Tests JS — 10/10

`node framework/tests/cheatheet.test.mjs` → **30 tests, 4 suites, 0 fail, 23 s**.

Couvre : `generate-registry.cjs`, `generate-commands.cjs`, `generate-managed-agents.cjs` (incl. `--dry-run`, `--agent <name>`), cohérence `agents/ ↔ commands/ ↔ tools/`, validité `package.json` (semver) et `cli-registry.json`.

---

## 5. Cohérence release — 6.5/10 — **BLOQUANT**

### Blockers identifiés

| # | Finding | Sévérité | Fix |
|---|---------|----------|-----|
| **B1** | `package.json:3` — `"version": "5.0.0"` (devrait être `"5.2.0"`). Désync depuis v5.1.0 minimum. | **BLOCKER** | Bump à `5.2.0` |
| **B2** | `CHANGELOG.md` — pas d'entrée `## [5.2.0]`. Dernière entrée = `## [5.0.0] - 2026-05-14`. Les 36 commits depuis v5.1.1 ne sont nulle part documentés (et v5.1.1 lui-même non plus). | **BLOCKER** | Ajouter `## [5.2.0]` + `## [5.1.1]` |
| **B3** | `framework/agents/audit/62-frodo.md` — `context_budget:` manquant | minor | Ajouter `context_budget: 12000` |
| **B4** | `framework/agents/session/04-task-runner.md` — `effort:` manquant | minor | Ajouter `effort: high` |

### Non-blockers

- `framework/tests/cheatheet.test.mjs` valide `package.json` semver — passera après bump.
- Aucun tag git `v5.1.2` ou `v5.2.0` créé, donc rien à corriger côté tagging.

---

## Top blockers (résumé)

1. **`package.json` 5.0.0 → 5.2.0** (1 ligne)
2. **`CHANGELOG.md`** entrées v5.1.1 + v5.2.0 (les 36 commits doivent être listés)
3. **Frontmatter** : `62-frodo.md` (context_budget) + `04-task-runner.md` (effort)

## Verdict

**GO-WITH-FIXES** — qualité technique du code excellente (build/test/vet/coverage tous PASS), mais une release v5.2.0 publiée sans bump `package.json` ni entrée `CHANGELOG` serait une régression de discipline release pour ulk. Les 4 fixes sont triviaux (< 10 min) et débloquent un GO franc.

Une fois B1+B2+B3+B4 appliqués → **GO 9.2/10**.
