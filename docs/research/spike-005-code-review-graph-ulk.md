---
title: SPIKE-005 — Code Review Graph sur ulk monorepo
id: SPIKE-005
status: done
date: 2026-04-30
tags: [tokens, knowledge-graph, tree-sitter, sargeras, spike]
verdict: NOT-APPLICABLE-AGENTS — utile pour CI/code agents uniquement
---

# SPIKE-005 — Code Review Graph × ulk monorepo

## Contexte

Suite à ULK-213 (verdict ADOPT-CONDITIONAL, −8.2× moyen), ce spike mesure l'efficacité réelle
du graph sur le monorepo ulk et compare le contexte fourni à sargeras avant/après.

## Setup

```bash
# Install (Python 3.10+ via pipx)
brew install pipx && pipx install code-review-graph  # → 2.3.2 / Python 3.14.4

# Build index
code-review-graph build
# → 153 files, 982 nodes, 8 143 edges, 9.5 MB SQLite
```

## Composition du repo ulk

| Type | Fichiers | Chars | Tokens estimés | % total |
|------|----------|-------|----------------|---------|
| `.md` (agents, docs) | 673 | 6 011 488 | **1 502 872** | **84 %** |
| `.ts` | 46 | 645 199 | 161 299 | 9 % |
| `.sh` | 25 | 211 883 | 52 970 | 3 % |
| `.js/.mjs/.cjs` | 42 | 120 739 | 30 184 | 2 % |
| `.go` | 30 | 114 588 | 28 647 | 2 % |
| `.py` | 6 | 61 979 | 15 494 | <1 % |
| **Total code** | **149** | **1 154 388** | **288 594** | **16 %** |

## Ce que Tree-sitter indexe

Languages détectés : `bash`, `python`, `go`, `javascript`, `typescript`, `svelte`

**⚠️ Markdown NON indexé structurellement.** Les 673 fichiers `.md` (agents ulk) sont
enregistrés comme nœuds `File` mais sans fonctions/classes extraites.
Le graphe ne peut pas faire de BFS sur des sections ou headers Markdown.

## Benchmarks officiels (code-review-graph eval)

| Repo | Naive tokens | Graph tokens | Gain |
|------|-------------|-------------|------|
| fastapi | 160 994 | 1 381 | **116×** |
| nextjs | 31 801 | 1 370 | **23×** |
| flask | 75 757 | 6 143 | **12×** |
| gin | 45 453 | 1 862 | **24×** |
| httpx | 16 841 | 1 796 | **9×** |
| express (petit) | 682 | 995 | **0.7×** ← pire |

Moyenne mesurée sur repos code-heavy : **−12× à −20×**

## Mesures sur ulk (framework/cli Go)

| Périmètre | Méthode | Tokens |
|-----------|---------|--------|
| 30 fichiers Go CLI (full read) | Flat files | 28 647 |
| Summary `installer.go` seul | Graph BFS | **284** |
| Ratio pour `installer.go` | — | **−100×** |

## Résultat : application à sargeras

Sargeras (45) audite la **qualité des agents** → lit principalement des `.md`.

| Scénario sargeras | Tokens |
|-------------------|--------|
| Full scan 40 agents .md | **104 765** |
| Avec graph (Markdown non indexé) | **104 765** — 0 % de gain |

**Conclusion : code-review-graph n'apporte rien à sargeras sur ce repo.**

## Comparaison avec Token Savior (/symbols LSP)

| Outil | Scope ulk | Gain mesuré | Prérequis |
|-------|-----------|-------------|-----------|
| **code-review-graph** | 16 % du repo (code) | 12–100× sur code | Python 3.10+, 9.5 MB DB |
| **Token Savior (/symbols)** | 84 % du repo (.md, .ts) | −43 à −74 % par fichier | typescript-language-server |
| **RTK proxy** | tous outputs CLI | −60 à −90 % | Go binary |

Token Savior couvre le use-case ulk (fichiers volumineux) bien mieux que code-review-graph.

## Agents bénéficiaires sur ulk

| Agent | Workload | Gain graph | Note |
|-------|----------|------------|------|
| sargeras (45) | agents .md | ❌ 0 % | Markdown non indexé |
| vision (05) | agents .md | ❌ 0 % | idem |
| ci-guard (54) | install.sh, tests .ts | ✅ −10×+ | Idéal |
| robocop (11) | code .ts/.go | ✅ −5×+ | BFS sur erreurs |
| code-graph (63) | AST queries | ✅ −50×+ | Conçu pour ça |

## Verdict révisé

**NOT-APPLICABLE-AGENTS** pour ulk (repo agent-first, 84 % Markdown).

Conditions pour adoption partielle :
1. Activer uniquement pour les agents code-focused (ci-guard, robocop, code-graph)
2. Ne PAS activer pour les audits agent quality (sargeras, vision)
3. Attendre réduction bugs actifs avant déploiement prod

L'agent **code-graph (63)** créé lors de ULK-213 incorpore déjà ce résultat : seuil 50 lignes,
fallback `grep`/`Read` pour fichiers courts, BFS uniquement sur code structuré.

## Recommandation

- ✅ Laisser `.code-review-graph/` gitignored (déjà le cas via `.code-review-graph/`)
- ✅ Installer via `./install.sh --with-code-graph` (opt-in) pour projets code-heavy
- ❌ Ne pas activer en base pour ulk (gain négligeable, overhead build ~30s)
- 📌 Réouvrir si ulk s'étend vers un projet full-stack TypeScript (framework/packages/)
