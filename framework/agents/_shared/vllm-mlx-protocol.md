# vLLM-MLX Protocol — serveur d'inférence Apple Silicon

> Serveur long-running pour les cas d'usage où `ollama` + `apfel` sont limités :
> API Anthropic-compatible (Claude Code en local), throughput batché, multimodal.
> **Opt-in** via `./install.sh --with-vllm-mlx`. Aucun agent ne dépend de sa présence.

## Quand l'utiliser

| Cas | Outil |
|---|---|
| Commit message, classif erreur CI, extraction tags (one-shot CLI) | **ollama** ou **apfel** (rester sur `local-llm-protocol.md`) |
| Session Claude Code 100% locale (mode dégradé / quota atteint) | **vllm-mlx** via `/v1/messages` |
| Plusieurs agents qui frappent un LLM en parallèle | **vllm-mlx** (continuous batching) |
| Embeddings RAG vault `docs/_memory/` (Lovecraft 47) | **vllm-mlx** (`/v1/embeddings`) |
| Vision sur screenshot (visual-auditor 03, agamotto 17, frodo 62) | **vllm-mlx** (Qwen3-VL, Pixtral) |

`vllm-mlx` ne **remplace pas** ollama. Pour une micro-tâche one-shot, démarrer un serveur 30s pour 1 inférence n'a pas de sens. Garder le routage existant.

## Prérequis

- macOS Apple Silicon (M1+). Idéal : M-series ≥ 36 Go RAM unifiée (pour modèles > 7B).
- Python ≥ 3.10, `pip` ou `pipx`.
- Réseau (premier `vllm-mlx serve <model>` télécharge le modèle depuis HF).

## Install

```bash
./install.sh --with-vllm-mlx
# ou manuellement
pip install vllm-mlx
```

Vérification : `vllm-mlx --version`.

## Démarrer un serveur

```bash
# Petit / rapide — code agentique léger
vllm-mlx serve mlx-community/Qwen2.5-Coder-3B-Instruct-4bit

# Moyen — usage général (recommandé V1)
vllm-mlx serve mlx-community/GLM-4.7-Flash-4bit

# Gros — qualité maximum (M ≥ 64 Go uniquement)
vllm-mlx serve mlx-community/Qwen3-30B-A3B-Instruct-4bit --moe-top-k 6
```

Endpoint par défaut : `http://127.0.0.1:8000`.

Flags utiles :
- `--warm-prompts` — précharge les préfixes populaires, ×1.3 à 2.25 TTFT
- `--moe-top-k N` — réduit le nombre d'experts MoE (gain 7-16% débit, perte qualité minime)
- `--ssd-cache-dir <path>` — déverse cache préfixes sur SSD, soulage la RAM

## Routage Claude Code vers le serveur local

```bash
unset ANTHROPIC_API_KEY
export ANTHROPIC_BASE_URL="http://127.0.0.1:8000"
export ANTHROPIC_AUTH_TOKEN="dummy"
claude --model mlx-community/GLM-4.7-Flash-4bit
```

⚠️ **Caveat session ulk** — la session reste sur le modèle MLX choisi : agents complexes (sargeras 45, blackemperor 18) peuvent dégrader. Réserver le mode local à : exploration, audits ciblés, micro-itérations, sessions hors-quota.

## Détection runtime (agents)

```bash
# Dans un agent qui veut tenter le serveur local en priorité
VLLM_MLX_READY=$(curl -sf http://127.0.0.1:8000/v1/models >/dev/null 2>&1 && echo yes || echo no)
```

Ordre de fallback recommandé pour les agents qui peuvent en bénéficier (vision, embeddings, batch) :

```
vllm-mlx (si VLLM_MLX_READY=yes) → Claude (cloud)
```

Pour les agents one-shot CLI (commit message, classif) : **ne pas router via vllm-mlx**. Rester sur `llm_diff` / `llm_file` (ollama/apfel) du `local-llm-protocol.md`.

## Endpoints disponibles

| Endpoint | Usage ulk |
|---|---|
| `POST /v1/chat/completions` (OpenAI-compat) | Scripts maison, intégrations tierces |
| `POST /v1/messages` (Anthropic-compat) | Claude Code en local |
| `POST /v1/embeddings` | RAG `docs/_memory/` (Lovecraft 47) |
| `POST /v1/audio/transcriptions` (Whisper) | Hors scope V1 |
| `POST /v1/audio/speech` (TTS Kokoro) | Hors scope V1 |

## Mémoire — gate

| RAM unifiée | Modèles utilisables |
|---|---|
| 8-16 Go | ❌ vllm-mlx déconseillé — rester sur ollama gemma3:1b |
| 24 Go | ≤ 3B en 4-bit (Qwen2.5-Coder-3B-Instruct-4bit) |
| 36 Go | ≤ 7B en 4-bit, ou 3B en 8-bit |
| 64 Go | ≤ 13B en 4-bit, ou 7B en 8-bit |
| 128 Go | jusqu'à 30B (Qwen3-30B-A3B en 4-bit, ~18 Go) |

## Coexistence

| Outil | Garder | Pourquoi |
|---|---|---|
| `ollama` | ✅ | Cold-start négligeable pour one-shot CLI |
| `apfel` | ✅ | Apple Foundation Model, gratuit, instantané sur fichiers courts |
| `vllm-mlx` | ✅ (opt-in) | Serveur long-running, multimodal, Anthropic-compat |

Aucune des trois CLIs ne se substitue aux autres. Les trois adressent des profils de tâche différents.

## Sécurité

- Serveur local-only par défaut (`127.0.0.1`). **Ne jamais bind sur `0.0.0.0`** sur une machine partagée — vllm-mlx n'a pas d'auth.
- `ANTHROPIC_AUTH_TOKEN=dummy` est cosmétique côté Claude Code. Vrai gate : binding `localhost`.
- Modèles téléchargés depuis HuggingFace : vérifier la source `mlx-community/*` (mainteneurs connus) avant tout modèle tiers.

## Statut

Status : **PROPOSED**, opt-in, non activé par défaut.
Spike : `docs/research/spike-vllm-mlx.md`.
Promotion vers `recommended` après validation Bench 1+2 sur 3 tâches ulk.

## Source

- Repo : https://github.com/waybarrios/vllm-mlx (Apache-2.0)
- Modèles : https://huggingface.co/mlx-community
- Article découverte : https://korben.info/vllm-mlx-serveur-inference-apple-silicon.html
