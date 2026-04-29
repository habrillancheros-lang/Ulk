---
title: "Spécification — Token Optimizers (évaluation & intégration)"
type: spec
version: "0.1.0"
date: 2026-04-26
updated: 2026-04-26
status: draft
author: shuri
tags:
  - specification
  - tokens
  - optimization
  - mcp
  - claude-code
spec-parent: docs/spec.md
---

# Spécification — Token Optimizers (évaluation & intégration)

> Document de cadrage : évaluer 10 outils communautaires d'optimisation de tokens et définir lesquels intégrer dans **ulk** (sous quelle forme : agent, hook, skill, doc, MCP, ou rejet).

---

## 1. Contexte et objectifs

### 1.1 Problème

Les sessions Claude Code dérivent en consommation de tokens via plusieurs canaux : sortie verbose, logs CLI, dumps GitHub, fichiers entiers chargés au lieu de symboles, MCP non cachés, docs surdimensionnées. ulk traite déjà partiellement ce problème (CLI-first, sub-agents, context-protocol, `/context-audit`, `gandalf`, `killbill`), mais **n'a pas évalué l'écosystème externe** d'outils dédiés à la frugalité tokens.

### 1.2 Objectif

Évaluer 10 outils tiers, statuer **adopt / adapt / observe / reject** pour chacun, et produire un plan d'intégration ciblé pour ceux retenus.

### 1.3 Critères d'évaluation

| Critère | Description |
|---|---|
| **Gain mesurable** | Réduction tokens vérifiable, sans régression de précision |
| **Coût d'intégration** | Effort install + maintenance pour ulk |
| **Recouvrement** | Doublonne-t-il une capacité ulk existante (gandalf, killbill, context-audit, sub-agents) ? |
| **Stack compatibility** | Markdown / Bash / TypeScript / MCP — pas de runtime exotique imposé |
| **Licence** | MIT/Apache/BSD préférés. AGPL = reject par défaut |
| **Maintenance amont** | Activité GitHub récente, pas de projet abandonné |
| **Surface de risque** | Compression lossy → vérifier qu'on ne perd pas de précision sur les tâches sensibles (security, refactor) |

### 1.4 Hors scope

- Réécriture de gandalf / killbill / context-audit
- Intégration de modèles non-Claude
- Migration vers une autre plateforme

---

## 2. Catalogue des 10 outils

> Pour chaque outil : description, mécanisme, gain annoncé, recouvrement avec ulk, recommandation initiale (à valider par spike).

### 2.1 Caveman Claude

- **Quoi** : system prompt qui force Claude à parler en style "homme des cavernes" (mots simples, télégraphique).
- **Mécanisme** : prompt-only, aucune dépendance.
- **Gain annoncé** : -75% output tokens, sans perte de précision technique.
- **Recouvrement ulk** : partiel — `Claude Token Efficient` (CLAUDE.md concision) couvre déjà la partie output. Caveman pousse plus loin.
- **Risque** : style peut dégrader la lisibilité des PR comments / docs générées.
- **Reco initiale** : **adapt** → exposer comme **mode opt-in** d'un agent (ex. `2b3 --caveman` pour les checkpoints), pas en mode global.
- **Forme dans ulk** : skill `/caveman` + flag `caveman: true` dans le frontmatter agent.

### 2.2 RTK (Rust Token Killer)

- **Quoi** : binaire Rust qui compresse la sortie terminal avant qu'elle n'atteigne le contexte Claude.
- **Mécanisme** : proxy CLI (`rtk proxy <cmd>`) ou pipe shell (`cmd | rtk`) — strip de couleurs, dédup lignes, troncature intelligente, regroupement.
- **Gain annoncé** : -60 à -90% par session.
- **Recouvrement ulk** : **fort** avec `Context Mode` (SQLite) et la règle CLI-first.
- **Risque** : binaire externe = dépendance install supplémentaire, perte d'info sur logs structurés (JSON).
- **Décision (2026-04-27)** : **adopt** — validé par mainteneur (izo). Inclus dans l'install de base ulk (priority `required` dans `cli-registry.json`).
- **Forme dans ulk** : recommandé dans `cli-registry.json` (install via `brew install rtk` ou `curl … | sh`). Invocation par les agents via `rtk proxy <cmd>` pour les commandes verbose. Hook PostToolUse de réécriture transparente : à concevoir en suivi (limites actuelles du protocole hooks Claude Code pour la modification d'output).

### 2.3 Code Review Graph

- **Quoi** : knowledge graph d'une codebase via Tree-sitter, requêtable par Claude.
- **Mécanisme** : indexation AST locale, expose une interface (probablement MCP) pour navigation symbolique.
- **Gain annoncé** : 739K → 15K tokens sur un monorepo (-98%).
- **Recouvrement ulk** : moyen — `Token Savior` (2.10) couvre une partie (navigation symbolique). `Claude Context Zilliz` (2.8) couvre l'autre (recherche hybride).
- **Risque** : indexation initiale coûteuse, à régénérer sur changements lourds.
- **Reco initiale** : **adapt** → étudier comme **moteur sous-jacent** d'un futur agent `code-graph` ou comme MCP à brancher sur les agents d'audit (vision, sargeras).
- **Forme dans ulk** : MCP optionnel + agent navigateur dédié.

### 2.4 Context Mode

- **Quoi** : sandbox des outputs (logs, appels GitHub) dans SQLite, query-able sur demande.
- **Mécanisme** : intercepte les retours d'outils, stocke en local, renvoie un pointeur compact à Claude.
- **Gain annoncé** : -98% sur logs et appels GitHub.
- **Recouvrement ulk** : faible — c'est exactement ce qui manque à ulk côté logs CI / GitHub MCP.
- **Risque** : ajout d'une couche entre les MCP et Claude → debug plus complexe.
- **Reco initiale** : **adopt** (priorité haute) — high-leverage sur le pain point ulk #1 (CI logs + GitHub MCP).
- **Forme dans ulk** : intégration via hook PostToolUse + skill `/context-mode query <id>`.

### 2.5 Claude Token Optimizer

- **Quoi** : prompts de setup qui condensent les docs (ex. `CLAUDE.md`) à l'install.
- **Mécanisme** : LLM pass de compression sur les docs de référence.
- **Gain annoncé** : 11K → 1.3K tokens sur la doc projet.
- **Recouvrement ulk** : **direct** — c'est le rôle du plugin `claude-md-improver` déjà référencé dans `plugins-protocol.md`.
- **Reco initiale** : **reject** (doublon) — sauf si benchmark démontre un gain supérieur à `claude-md-improver`.
- **Action** : benchmark comparatif `claude-md-improver` vs Claude Token Optimizer sur 3 `CLAUDE.md` de projets pilotes.

### 2.6 Token Optimizer (ghost tokens)

- **Quoi** : audit qui traque les "tokens fantômes" (whitespace, encodage, blocks invisibles).
- **Mécanisme** : analyse statique des fichiers chargés en contexte.
- **Gain annoncé** : variable, surtout sur projets bloatés.
- **Recouvrement ulk** : partiel avec `/context-audit` (skill existante, score 0-100).
- **Reco initiale** : **adapt** → intégrer la logique de détection ghost tokens dans `/context-audit` (extension, pas remplacement).
- **Forme dans ulk** : nouvelle section dans `~/.claude/skills/context-audit/`.

### 2.7 Token Optimizer MCP

- **Quoi** : couche de cache agressif sur tous les outils MCP utilisés par Claude.
- **Mécanisme** : MCP wrapper qui mémorise les réponses (key = signature de l'appel) et renvoie le cache si possible.
- **Gain annoncé** : -95%+ sur appels MCP redondants.
- **Recouvrement ulk** : nul — capacité absente d'ulk.
- **Risque** : cache stale (ex. `list_pull_requests` qui change toutes les minutes) → besoin TTL configurable et invalidation.
- **Reco initiale** : **adopt** (priorité haute) — gain énorme sur les agents qui boucle (godspeed, sargeras, ed209).
- **Forme dans ulk** : `--with-mcp-cache` dans `install.sh` + doc TTL par MCP.

### 2.8 Claude Context (Zilliz)

- **Quoi** : recherche vectorielle hybride (BM25 + dense) sur la codebase entière.
- **Mécanisme** : Milvus/Zilliz local + indexation embeddings.
- **Gain annoncé** : -40% coût session, codebase entière "context-able".
- **Recouvrement ulk** : moyen avec `Code Review Graph` (2.3) et `Token Savior` (2.10) — approches concurrentes.
- **Risque** : infra locale (Milvus) = lourde. Dépendance à un service Zilliz cloud = coût + privacy.
- **Reco initiale** : **observe** — trop d'infra pour le ROI sur projets ulk-typed (taille moyenne). Pertinent uniquement pour monorepos > 100K LOC.
- **Forme dans ulk** : non intégré dans le core, mais documenté comme option avancée dans `guides/large-codebase.md` (à créer).

### 2.9 Claude Token Efficient

- **Quoi** : un `CLAUDE.md` template qui impose concision, zero code change.
- **Mécanisme** : pure documentation / instructions LLM.
- **Gain annoncé** : variable, dépend du baseline.
- **Recouvrement ulk** : **fort** avec section "Tone and style" du CLAUDE.md projet et avec `Caveman Claude` (2.1).
- **Reco initiale** : **adapt** → extraire les meilleures heuristiques et les fusionner dans le bloc concision du `CLAUDE.md` ulk + dans `claude-md-improver`.
- **Forme dans ulk** : update de `CLAUDE.md` + référence dans `framework/agents/_shared/base-rules.md`.

### 2.10 Token Savior

- **Quoi** : navigation par symboles (fonctions, classes) au lieu de fichiers entiers, avec mémoire persistante.
- **Mécanisme** : LSP + cache local de symboles + entrée standardisée pour Claude.
- **Gain annoncé** : -97% par session, mémoire persistante.
- **Recouvrement ulk** : moyen avec `Code Review Graph` (2.3). Token Savior est plus léger (LSP-based) et plus aligné avec la philosophie ulk (CLI-first).
- **Reco initiale** : **adopt** (priorité moyenne) — choisir entre Token Savior et Code Review Graph après spike comparatif.
- **Forme dans ulk** : MCP optionnel + skill `/symbols` + prompt template pour les agents code-heavy.

---

## 3. Synthèse — décisions par défaut (à valider par spikes)

| # | Outil | Décision | Forme | Priorité |
|---|---|---|---|---|
| 2.4 | Context Mode | **adopt** | Hook PostToolUse + skill | P0 |
| 2.7 | Token Optimizer MCP | **adopt** | Wrapper MCP + flag install | P0 |
| 2.10 | Token Savior | **adopt** | MCP + skill `/symbols` | P1 |
| 2.1 | Caveman Claude | **adapt** | Skill `/caveman` opt-in | P1 |
| 2.6 | Ghost Tokens | **adapt** | Extension `/context-audit` | P1 |
| 2.9 | Claude Token Efficient | **adapt** | Update CLAUDE.md + base-rules | P1 |
| 2.3 | Code Review Graph | **adapt** | MCP optionnel + agent dédié | P2 |
| 2.2 | RTK | **adopt** (2026-04-27) | CLI required dans registry · invocation `rtk proxy <cmd>` | P1 |
| 2.8 | Claude Context (Zilliz) | **observe** | Doc guide large-codebase | P3 |
| 2.5 | Claude Token Optimizer | **reject (doublon)** | Benchmark vs claude-md-improver | — |

---

## 4. Plan d'intégration

### Phase 1 — Spikes (1 sprint)

Pour chaque outil **adopt** ou **adapt** : spike de 4-8h pour confirmer le gain et la maintenabilité.

Critères de validation par spike :
- Gain reproduit sur un projet ulk-typed (au moins 50% du gain annoncé)
- Pas de régression sur la précision (vérification manuelle sur 3 prompts repère)
- Install < 5 minutes
- Licence compatible

### Phase 2 — Intégration P0 (Context Mode + Token Optimizer MCP)

Livrables :
- Hook PostToolUse `context-mode.sh` (intercept logs CI / GitHub MCP → SQLite local)
- Skill `/context-mode <query>` pour rappeler un output stocké
- Wrapper MCP cache (`--with-mcp-cache`) avec TTL par serveur (configurable dans `~/.claude/settings.json`)
- Doc `framework/agents/_shared/token-optimizers-protocol.md`

### Phase 3 — Intégration P1

- Skill `/caveman` (mode opt-in)
- Extension `/context-audit` ghost tokens
- Update CLAUDE.md + `base-rules.md` (concision)
- Skill `/symbols` (Token Savior)

### Phase 4 — Intégration P2

- MCP Code Review Graph (optionnel) + agent `code-graph` (numéro 61)
- ~~Décision finale RTK vs bash wrapper~~ — tranché 2026-04-27 : RTK adopté (cf. §2.2)

### Phase 5 — Documentation

- Guide `docs/guides/token-optimization.md` recensant tous les leviers ulk
- Section dédiée dans `docs/spec.md` § Phase 4 (Maturité & Stabilité)

---

## 5. Risques & atténuation

| Risque | Atténuation |
|---|---|
| Compression lossy → réponse imprécise | Spikes systématiques + tests de régression de prompts (Phase A todo principal) |
| Cache MCP stale | TTL configurable + invalidation explicite via skill |
| Multiplication des leviers → complexité | Doc unique `token-optimizers-protocol.md` + invocation orchestrée par gandalf |
| Dépendances natives (Rust, Milvus) | Toutes opt-in via flags `--with-*` ; jamais imposées |
| Doublon avec capacités ulk existantes | Décisions explicites dans § 3 (reject/adapt) |

---

## 6. Métriques de succès

- **Tokens / session** : baseline mesurée par `killbill api-budget` avant intégration vs après
- **Coût $ / session** : -30% minimum sur sessions agents-heavy (sargeras, ed209, godspeed)
- **Health score** (`/context-audit`) : +15 points minimum
- **Adoption** : ≥ 3 des 7 outils retenus utilisés en production interne sous 1 mois

---

## 7. Références

- `framework/agents/_shared/context-hygiene-protocol.md` (4 règles existantes)
- `framework/agents/_shared/plugins-protocol.md` (claude-md-improver)
- `~/.claude/skills/context-audit/` (skill existante)
- Agent `gandalf` (34) — health check
- Agent `killbill` (56) — coût + killswitch
- Skill `/context-audit` — score 0-100

---

## 8. Décisions ouvertes

1. Token Savior **vs** Code Review Graph : un seul agent navigateur ou les deux complémentaires ?
2. Cache MCP : TTL par défaut (suggestion : 5 min lecture, 0 écriture) ?
3. Caveman mode : invocation par flag agent ou skill globale ?
4. ~~Spike RTK : avant ou après benchmark bash wrapper ?~~ — tranché 2026-04-27 : RTK adopté en base sans spike préalable (validation mainteneur).

> Décisions à trancher en revue de spec avec mainteneur (izo) avant Phase 1.
