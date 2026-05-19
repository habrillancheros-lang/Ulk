---
title: "SPIKE — vLLM-MLX comme serveur d'inférence local Apple Silicon"
date: 2026-05-19
status: PROPOSED
verdict: ADOPT-CONDITIONAL (sous réserve bench réel)
epic: Local LLM
debloque: protocole `framework/agents/_shared/vllm-mlx-protocol.md` · flag `--with-vllm-mlx`
tags: [spike, local-llm, apple-silicon, mlx, vllm, anthropic-compat]
---

# SPIKE — vLLM-MLX

## Objectif

Mesurer si `vllm-mlx` (waybarrios/vllm-mlx, Apache-2.0) peut **compléter** (pas remplacer) `ollama` + `apfel` dans ulk pour les cas d'usage où les deux outils actuels sont limités :

1. **Sessions Claude Code 100% locales** — endpoint `/v1/messages` compatible Anthropic, donc `ANTHROPIC_BASE_URL=http://127.0.0.1:8000` route Claude Code lui-même sur un modèle MLX.
2. **Throughput agentique batché** — PagedAttention + continuous batching, plusieurs agents ulk qui frappent le serveur en parallèle.
3. **Multimodal natif** — vision (Gemma 3, Qwen3-VL, Pixtral), embeddings, TTS (Kokoro), STT (Whisper).
4. **MCP tool calling** — douzaine de parsers, raisonnement avec extraction `<think>` (Qwen3, DeepSeek-R1).

Ollama reste pertinent pour les micro-tâches one-shot CLI (commit message, classif) — pas de remplacement frontal.

---

## Contexte

Position actuelle dans ulk (`framework/agents/_shared/local-llm-protocol.md`) :

| Tier | Outil | Usage |
|---|---|---|
| 1 | `apfel` (macOS 26+, Apple Foundation Model) | Fichier court < 200 lignes, classification |
| 2 | `ollama gemma3:1b` | Contexte long jusqu'à 128K, commit messages |
| 3 | Claude (API) | Tout le reste |

Limites actuelles :
- Pas d'API OpenAI/Anthropic-compatible côté ollama pour faire tourner Claude Code en local.
- Pas de multimodal (vision/embeddings) côté apfel ni gemma3:1b par défaut.
- Pas de batching efficace pour plusieurs agents simultanés.

---

## Mesure proposée

À exécuter sur **M-series ≥ 36 Go RAM unifiée** (le 30B mange ~18 Go). Cible : M4 Max 128 Go pour matcher les benchmarks upstream.

### Install

```bash
# Install
pip install vllm-mlx  # ou pipx, selon préférence
# Serve (terminal A)
vllm-mlx serve mlx-community/Qwen2.5-Coder-3B-Instruct-4bit
# OU
vllm-mlx serve mlx-community/GLM-4.7-Flash-4bit
```

### Bench 1 — Latence + débit (mono-requête)

Sur 3 tâches ulk réelles, comparer `vllm-mlx` vs `ollama gemma3:1b` :

| Tâche | Fixture | Métriques |
|---|---|---|
| Commit message | `git diff HEAD` sur 1 commit moyen (~80 lignes) | TTFT, tok/s, qualité subjective (1-5) |
| Classification erreur CI | 4 KB de log GitHub Actions | TTFT, exactitude (Build\|Tests\|Lint\|Deps\|Config\|Infra) |
| Extraction tags + effort spec | Description CARD.md (1-2 paragraphes) | TTFT, format YAML valide oui/non |

Référentiel attendu (chiffres upstream M4 Max) :
- Qwen3-0.6B 8-bit : 418 tok/s
- Llama-3.2-3B : 206 tok/s
- Qwen3-30B-A3B : 128 tok/s, RAM ~18 Go

### Bench 2 — Claude Code en local

```bash
unset ANTHROPIC_API_KEY
export ANTHROPIC_BASE_URL="http://127.0.0.1:8000"
export ANTHROPIC_AUTH_TOKEN="dummy"
claude --model mlx-community/GLM-4.7-Flash-4bit
```

Tâches test :
1. `Read` un fichier de 200 lignes + résumer
2. Lancer `gandalf` (agent simple, lectures + une mutation)
3. Lancer `2b3` (agent checkpoint complet)

Métriques : *latence vs Claude cloud, qualité output (1-5), nombre de retours en arrière nécessaires*.

### Bench 3 — Multimodal (optionnel, hors V1 ulk)

`vllm-mlx serve mlx-community/Qwen2.5-VL-7B-Instruct-4bit` + screenshot ulk → comparer vs Claude vision sur une tâche `visual-auditor` typique.

---

## Verdict prévisionnel

**ADOPT-CONDITIONAL** — opt-in (`--with-vllm-mlx`), pas activé par défaut, pas de remplacement d'ollama.

Conditions de promotion vers `required` :
- Bench 1 : ≥ 80% qualité subjective vs Claude cloud sur les 3 tâches.
- Bench 2 : Claude Code local complète une session `gandalf` sans erreur protocolaire.
- Mémoire : le modèle 3B/4-bit tient sous 12 Go RAM sur M-series 36 Go.

Si Bench 2 valide la compatibilité Anthropic stricte, c'est un débloqueur **structurel** pour ulk : sessions agent gratuites pour les utilisateurs Apple Silicon, mode "dégradé local" pour les quotas API atteints.

---

## Risques

| Risque | Impact | Mitigation |
|---|---|---|
| Endpoint `/v1/messages` partiellement compatible (manque streaming events, tool_use blocks) | Claude Code casse mid-session | Tester Bench 2 strict, documenter les sous-modèles fiables |
| Modèle 4-bit dégrade trop la qualité pour agentique multi-step | Sessions inutilisables | Tester aussi 8-bit, documenter le seuil acceptable |
| RAM unifiée saturée → swap → freeze macOS | Bloqueur sur Mac < 36 Go | Hard-cap : refuser modèles > 7B sur RAM < 36 Go (gate dans le wrapper) |
| Démarrage serveur long (cold load 30B ~30s) | Friction one-shot | Serveur long-running, daemon launchd optionnel |
| Stack expérimentale (vLLM MLX backend récent) | Régression breaking | Pinner la version, opt-in flag |

---

## Intégration ulk si ADOPT

1. **CLI registry** — `framework/tools/cli-registry.json` : entrée `vllm-mlx`, priority `optional`, category `ai`.
2. **Protocole** — `framework/agents/_shared/vllm-mlx-protocol.md` : démarrage, env vars Anthropic-compat, ordre de fallback, modèles recommandés.
3. **Flag d'install** — `./install.sh --with-vllm-mlx` : `pip install vllm-mlx` + message d'aide pour servir un modèle.
4. **Skill `/local-claude`** (V2, hors scope spike) : pose les 3 env vars Anthropic en un coup pour ré-attacher Claude Code au serveur local.
5. **Hints d'invocation V2** — `visual-auditor` (03), `agamotto` (17), `frodo` (62), `lovecraft` (47, embeddings RAG).
6. **Update** `local-llm-protocol.md` — ajouter tier "serveur long-running" au-dessus de la hiérarchie one-shot existante.

---

## Hors scope

- Auto-démarrage daemon (launchd plist) — laissé à l'utilisateur en V1.
- Sélection automatique du modèle selon la tâche — V2.
- Bench RAG embeddings vs `apfel` / Ollama embeddings — spike séparé si Bench 1+2 valident.
- Lemonade SDK (équivalent AMD Ryzen AI) — projet distinct, repointer si demande utilisateur PC.

---

## Source

- Repo : https://github.com/waybarrios/vllm-mlx (Apache-2.0)
- Article : https://korben.info/vllm-mlx-serveur-inference-apple-silicon.html (Korben, 2026-05-19)
- Modèles MLX : https://huggingface.co/mlx-community
