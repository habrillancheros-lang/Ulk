---
title: "SPIKE-007 — qi (Query Engine CLI) — RAG local pour vault & specs"
date: 2026-05-14
status: PROPOSED
verdict: TBD
epic: Token Optimizers
debloque: INTG-014 (module `--with-qi`) · TOK-007 (politique RAG local sur vault)
tags: [spike, tokens, rag, sqlite, bm25, vector, local-first]
upstream: https://github.com/itsmostafa/qi
license: MIT
---

# SPIKE-007 — qi (Query Engine CLI)

## Objectif

Mesurer si `qi` — CLI Go local-first (SQLite + BM25 + vector hybride RRF + RAG Q&A) — apporte un gain tokens réel sur 3 scénarios ulk, et décider de son intégration en base (`required` / `recommended` / `opt-in` / `HOLD`).

Cible : les **lectures massives de doc** (`docs/_memory/`, `docs/07-spec/`, `framework/agents/`) qui aujourd'hui passent par `Read` brut + concaténation — coûteux en cache write et input.

---

## Contexte

`qi` (itsmostafa/qi, MIT, v0.8.0 mai 2026, 31 ⭐) expose 4 verbes utiles :

```bash
qi index <path>       # ingère un dossier (chunking par headings/paragraphes)
qi search "<terms>"   # BM25 lexical (offline, zéro provider)
qi query "<terms>"    # hybride BM25 + vecteur (RRF fusion)
qi ask "<question>"   # RAG Q&A avec citations file:offset
```

Stockage : **une SQLite unique** (FTS5 + embeddings). Dédup SHA-256. Smart chunking (headings, code fences, paragraphes). Embeddings via Ollama / LM Studio / OpenAI (optionnel — BM25 marche offline sans provider).

Install : `brew tap itsmostafa/qi && brew install qi` · `go install github.com/itsmostafa/qi@latest`.

Plugin Claude Code : `/plugin marketplace add itsmostafa/qi` puis `/plugin install qi` (orthogonal à l'usage CLI direct par les agents).

**Positionnement vs stack ulk** (terrain libre, pas de doublon frontal) :

| Outil | Domaine | Doublon avec qi ? |
|---|---|---|
| `curl.md` | URL → Markdown | ❌ (réseau vs local) |
| `defuddle` | HTML local → Markdown | ❌ (extraction vs index) |
| `symbols` (skill LSP) | Code TS/JS ciblé | Partiel (qi plus généraliste) |
| `grep`/`ripgrep` | Lexical pur | Partiel (qi ajoute sémantique) |
| Context Mode (hook) | Cache outputs verbose post-tool | ❌ (output vs corpus) |
| `notesmd-cli search` | Recherche vault Obsidian | Partiel (qi ajoute vector + RAG) |
| `tech-debt-audit` | Audit cité | ❌ (audit vs retrieval) |

→ Le **trou** que `qi` peut combler : RAG sémantique local sur `docs/_memory/` + specs longues + corpus agents.

---

## Mesure

POC sur `docs/_memory/` (vault Knowledge Loop) + `framework/agents/` (87 agents) + `docs/07-spec/`.

### Setup

```bash
# Install
brew tap itsmostafa/qi && brew install qi
qi doctor                              # diagnostic

# Index (BM25 only — offline, baseline)
qi index docs/_memory/ --collection memory
qi index framework/agents/ --collection agents
qi index docs/07-spec/ --collection spec

# Index (+ vector — via Ollama local, déjà bundlé ulk)
OLLAMA_MODEL=qwen3.6:35b-a3b-mlx-bf16 \
  qi index docs/_memory/ --collection memory-v --embed ollama
```

### 3 scénarios à benchmarker

| # | Scénario | Baseline ulk | Avec qi | Métrique |
|---|---|---|---|---|
| 1 | **lovecraft (47) surface** — "qu'a-t-on décidé sur l'auto-dream ?" | `Read` récursif `docs/_memory/` (~30 fichiers, ~40K tokens cache write) | `qi ask "auto-dream decisions" --collection memory` (synthèse + 3-5 citations, ~2K tokens) | Δ tokens, Δ latence, qualité réponse (0-5) |
| 2 | **sargeras (45) audit** — repérer agents avec `effort: xhigh` mal calibrés | `Read` 20 agents (~50K tokens) | `qi query "effort xhigh model opus" --collection agents` + Read ciblés | Δ tokens cache write |
| 3 | **strange (16) reverse-doc** — extraire les decisions architecturales | Scan `docs/07-spec/` + `docs/09-research/` (~80K tokens) | `qi ask "architectural decisions 2026" --collection spec` | Δ tokens, exhaustivité (recall vs gold set) |

### Mesure

Tokens cache write / input : via `ccusage` ou `claude /context` avant/après chaque scénario.
Latence : `time qi ask …` vs équivalent agent (start → réponse).
Qualité : note 0-5 par scénario (présence des citations, exactitude factuelle vs ground truth).

### Critères de décision

| Verdict | Conditions |
|---|---|
| **ADOPT** (`required`) | Gain tokens ≥ 50% sur 3/3 scénarios · latence ≤ baseline · qualité ≥ 4/5 · install < 30s |
| **ADOPT-CONDITIONAL** (`recommended`, opt-in `--with-qi`) | Gain ≥ 30% sur 2/3 · qualité ≥ 3.5/5 · install acceptable |
| **HOLD** | Gain < 30% · ou doublon clair avec `notesmd-cli search` + `grep` · ou index trop coûteux à maintenir |
| **REJECT** | Hallucinations sur RAG · index désync majeur · binaire instable |

---

## Risques

1. **Énième binaire** dans une stack qui en a déjà ~15 (curl.md, mb, obscura, shot-scraper, rtk, apfel, ollama, notesmd-cli, faru, defuddle, pandoc…). Charge cognitive utilisateur.
2. **Maintenance d'index** : vault `docs/_memory/` mute à chaque `lovecraft capture` + `auto-dream`. Stratégie de réindexation à définir (hook PostToolUse `Edit|Write` sur `docs/_memory/**` → `qi index --incremental` ?).
3. **Embeddings = appel LLM** : si Ollama tombe, fallback BM25 only. À documenter dans le protocole.
4. **Doublon `notesmd-cli search`** : ce dernier fait déjà du full-text vault Obsidian sans index. À comparer côte-à-côte sur scénario 1.
5. **Maturité v0.8.0 / 31 ⭐** : pas encore mainstream. Risque de breaking change avant v1.0. Locker la version dans `framework/tools/cli-registry.json` si adopté.
6. **Plugin Claude Code marketplace** : usage skill vs CLI à clarifier — ulk privilégie la CLI directe (cf. règle CLI > MCP).

---

## Coût d'installation

- Binaire Go ~15 MB (Homebrew formula upstream).
- SQLite : déjà présent macOS/Linux.
- Embeddings provider : Ollama déjà bundlé ulk (optionnel).
- Index initial vault ulk (~150 fichiers Markdown) : estimé < 10s BM25, ~30s avec embeddings Ollama.

---

## Intégration ulk envisagée (si ADOPT)

```bash
./install.sh --with-qi    # installe qi + crée .ulk/qi/ (index gitignored)
```

- **Registry CLI** : `framework/tools/cli-registry.json` → priority `recommended` (ADOPT-CONDITIONAL) ou `required` (ADOPT).
- **Protocole agent** : `framework/agents/_shared/qi-protocol.md` — quand utiliser `qi ask` vs `Read` direct vs `notesmd-cli search` vs `symbols`.
- **Agents hints** : lovecraft (47), sargeras (45), strange (16), mathieu (61), godspeed (00).
- **Réindexation auto** : hook PostToolUse sur `Edit|Write` ciblant `docs/_memory/**` + `docs/07-spec/**` → `qi index --incremental --collection $C` (background, `& disown`).
- **CLAUDE.md** : entrée dans la section "CLI Tools" + mention dans "Memory" et "Knowledge Vault Loop".

---

## Décision

Verdict initial : **TBD** — bench à exécuter sur les 3 scénarios.

Owner : à assigner (proposer lovecraft 47 + tools-checker 43 en duo).

ETA POC : 1 session (~2h) — install + index + 3 bench + analyse.

---

## Suite

1. Brancher `qi` dans une worktree dédiée (`isolation: worktree`).
2. Constituer le gold set (réponses attendues pour les 3 scénarios — extrait manuel de `docs/_memory/`).
3. Bench → table de résultats.
4. Mettre à jour ce spike avec `verdict: ADOPT|ADOPT-CONDITIONAL|HOLD|REJECT` + numéros mesurés.
5. Si ADOPT* : créer INTG-014 + TOK-007 dans `docs/todo.md`.
