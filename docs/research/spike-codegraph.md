---
title: Évaluation codegraph (colbymchenry)
id: ULK-CG1
status: done
date: 2026-05-23
tags: [tokens, knowledge-graph, mcp, tree-sitter, spike]
verdict: ADOPT-CONDITIONAL — alternative supérieure à code-review-graph (pas de Python, auto-sync, 19 langages), mais 0 gain sur le repo ulk (84 % Markdown) et 58 issues ouvertes
source: https://github.com/colbymchenry/codegraph
---

# codegraph (colbymchenry) — audit pour ulk

## Résumé

| Métrique | Valeur |
|----------|--------|
| Verdict | ⚠️ **ADOPT-CONDITIONAL** (candidat au remplacement de `--with-code-graph`) |
| Rôle | Knowledge graph pré-indexé pour agents (query au lieu de scan) |
| Stack | TypeScript + SQLite/FTS5 + Tree-sitter, **runtime Node vendoré** (0 dépendance) |
| Intégration | MCP-native (`codegraph_search` · `_explore` · `_context`) + CLI |
| Prérequis | **Aucun** (one-line install, Node bundlé) — vs Python 3.10+ pour code-review-graph |
| Licence | MIT |
| Maturité | 58 issues ouvertes, numéros ~#350 (dév très actif) |
| Claim | −35 % coût · −59 % tokens · −49 % temps · −70 % tool calls (médiane, 7 repos) |

## Ce que c'est

Même principe que `code-review-graph` (ULK-213, déjà intégré via `--with-code-graph`) :
construire une fois un graphe sémantique de la codebase (Tree-sitter → SQLite/FTS5), puis laisser
l'agent **interroger l'index** (`query`, `context`, `callers`, `impact`) au lieu de relire des fichiers.
Le gain token vient du remplacement des scans répétés par des requêtes ciblées.

```bash
curl -fsSL https://raw.githubusercontent.com/colbymchenry/codegraph/main/install.sh | sh
codegraph install          # configure les agents (Claude Code, Cursor, Codex, opencode, Hermes)
codegraph init -i          # indexe le projet
codegraph serve --mcp      # serveur MCP
```

## Comparaison avec code-review-graph (déjà intégré)

| Axe | code-review-graph (tirth8205) | **codegraph (colbymchenry)** |
|-----|-------------------------------|------------------------------|
| Langage | Python | TypeScript |
| Prérequis | **Python 3.10+ + pipx** | **Aucun** (Node vendoré, `curl \| sh` ou `npx`) |
| Langages indexés | bash/py/go/js/ts/svelte | **19+** (+ Rust, Java, C#, PHP, Ruby, Swift, Kotlin, Dart, Vue…) |
| Framework-aware | ❌ | ✅ routes Django/Flask/Express/NestJS/Laravel/Rails/Spring… |
| Auto-sync | ❌ build manuel (~30 s) | ✅ file watchers OS natifs |
| MCP | 22 tools + 5 prompts | `search`/`explore`/`context` (surface plus mince) |
| Licence | MIT | MIT |
| Issues ouvertes | 66 (bugs critiques) | 58 (install Linux #339, MCP hook Windows #350) |

**Codegraph lève la friction n°1 de code-review-graph** (dépendance Python 3.10+) et ajoute
l'auto-sync + 3× plus de langages + le routing framework-aware. DX nettement supérieure.

## Pertinence pour ulk (rappel SPIKE-005)

⚠️ **Le verdict ulk de SPIKE-005 reste valable et limite l'intérêt sur ce repo précis.**

Le repo ulk est **84 % Markdown** (673 fichiers d'agents). Comme code-review-graph, codegraph
**n'indexe pas structurellement le Markdown** (Tree-sitter extrait fonctions/classes, pas des
sections d'agents). Donc :

| Agent ulk | Workload | Gain attendu |
|-----------|----------|--------------|
| sargeras (45), vision (05) | audit qualité agents `.md` | ❌ ~0 % (Markdown non indexé) |
| ci-guard (54), robocop (11) | code `.ts`/`.go`/`.sh` | ✅ utile |
| code-graph (63) | requêtes AST | ✅ conçu pour ça |

Là où codegraph change la donne : les **projets pilotés par ulk en aval** (apps full-stack TS/Python/Go),
où les 19 langages + framework-aware + auto-sync battent code-review-graph sans imposer Python.

## Sécurité

- `curl | sh` (pattern risqué mais standard) — pas d'`eval` de contenu distant, HTTPS-only, **pas de sudo**, écrit uniquement dans `~/.codegraph/` et `~/.local/bin/`.
- 100 % local, aucune API externe, respecte `.gitignore`.
- Recommandation ulk : installer via `npx @colbymchenry/codegraph` ou inspecter le script avant exécution (règle Sentinel/ed209). Index `~/.codegraph/` / `.codegraph/` à gitignorer.

## Verdict

**ADOPT-CONDITIONAL** — candidat sérieux au **remplacement** de `code-review-graph` derrière le flag `--with-code-graph` (ou ajout d'un `--with-codegraph` parallèle).

Avantages décisifs : zéro prérequis (pas de Python), auto-sync, 19 langages, framework-aware, même licence MIT.

## Conditions d'adoption

1. **Benchmark côté-à-côté** sur un projet code-heavy de taille moyenne (TS ou full-stack, 50–200 fichiers) : mesurer gain tokens réel + qualité du contexte renvoyé vs code-review-graph. Cible : gain ≥ 3× pour justifier le swap.
2. Vérifier que les bugs d'install (Linux #339, MCP hook Windows #350) sont fermés ou contournables avant d'en faire le défaut.
3. **Ne PAS activer en base pour le repo ulk lui-même** (84 % Markdown → ~0 % de gain, cf. SPIKE-005).
4. Si le benchmark confirme : migrer `--with-code-graph` vers codegraph, conserver code-graph (63) comme agent client, garder l'index gitignored.
5. Pertinence maximale pour les agents code (ci-guard, robocop, code-graph) et les **projets aval** ulk full-stack — pas pour les audits qualité-agents (sargeras, vision).
