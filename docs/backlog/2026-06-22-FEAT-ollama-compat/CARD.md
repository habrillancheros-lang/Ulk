---
title: Ollama-compat — cible d'export locale + couche micro-tâches Qwen3
type: feature
status: backlog
assigned: tony
description: Évaluer et cadrer la compatibilité Ollama d'ulk — Ollama comme 5ᵉ cible d'export (`ulk export --target ollama`, API OpenAI-compatible) limitée aux agents non-orchestrateurs, + modernisation de la couche micro-tâches locale (gemma3:1b → Qwen3) et correction de la discordance doc↔code
created: 2026-06-22
edited: 2026-06-22
links:
  - "[[2026-06-14-FEAT-multi-llm-v2]]"
priority: medium
effort: M
tags: [ulk, multi-llm, ollama, open-source, qwen3, local-llm, export]
spec: ollama-compat
---

# Ollama-compat — cible d'export locale + couche micro-tâches Qwen3

> Évaluation 2026-06-22 (lecture seule). ulk a deux relations distinctes avec les
> modèles non-Claude qu'il faut séparer : (A) l'**export multi-provider** (Codex/
> Gemini/Mistral/Vertex), où Ollama **n'est pas** une cible ; (B) la **délégation
> micro-tâches locale**, où Ollama existe déjà mais seulement pour des tâches
> jetables (commit msg, classification CI, triage). « Rendre ulk compatible Ollama »
> = deux opportunités très différentes, pas une.

## Contexte

État des lieux (file:line) :

- **Export** : `framework/cli/cmd/export.go` + `_shared/multi-provider-protocol.md:61`
  mappent `opus/sonnet/haiku` vers les modèles cibles de 4 providers. **Ollama absent.**
- **Micro-tâches** : `_shared/local-llm-protocol.md` + `framework/tools/llm-local.sh`
  délèguent à `apfel` (Apple Silicon) ou `ollama gemma3:1b` — 0 token Claude.
- **Discordance doc↔code** : `CLAUDE.md:73` et `local-llm-protocol.md` annoncent
  `qwen3.6:35b-a3b-mlx-bf16`, mais l'implémentation réelle (`llm-local.sh`, godspeed,
  2b3, sargeras, ed209, README) utilise `gemma3:1b`. À aligner indépendamment.

Contrainte structurante : ulk repose massivement sur le **tool calling** et
l'**orchestration de sous-agents** (Task tool, dispatch `model:` obligatoire, 16
sous-agents //). Le tool calling local reste **inégal** et il n'existe pas de Task
tool natif côté Ollama → l'orchestration profonde (cœur de bruce/blackemperor) ne
se transpose pas. La cible Ollama doit donc être **partielle**.

## Modèles recommandés (juin 2026)

Standardiser sur la famille **Qwen3-Coder** : critère décisif = fiabilité du tool
calling local (plus faible taux de « dropped tool calls » / JSON invalide), dont
dépend tout ulk. Un modèle « plus intelligent » mais qui rate ses appels d'outils
est inutilisable pour des agents.

| Rôle ulk | Modèle Ollama | Justification |
|---|---|---|
| opus (orchestration, audits lourds) | DeepSeek V4-Pro (MIT, 1M ctx) ou GLM-5.2 | Têtes de classement open ; ⚠️ poids serveur, pas laptop |
| sonnet (audits ciblés, tâches structurées) | **Qwen3-Coder-Next 30B MoE (3,3B actifs)** | ~70 % SWE-bench, ~16-24 Go, RL agentique multi-étapes — défaut pragmatique |
| haiku (diagnostic, JSON/tableau) | Qwen3 8B / Qwen3-Coder 3B | Léger, rapide |
| micro-tâches (remplace gemma3:1b) | Qwen3 (petit) | Tool calling le plus fiable en local |

## Scope

### Quick win — couche micro-tâches (couche B)
- Corriger la discordance `qwen3.6:35b…` vs `gemma3:1b` partout (doc + code)
- Passer la couche micro-tâches sur Qwen3 (gain fiabilité tool calling)

### Phase 1 — Ollama comme cible d'export (couche A)
- Ajouter `ulk export --target ollama` (symétrique aux 4 fonctions existantes),
  via l'API OpenAI-compatible d'Ollama
- Table de mapping : `opus→qwen3-coder:30b` (ou deepseek-v4 si serveur) /
  `sonnet→qwen3-coder:30b` / `haiku→qwen3:8b`
- **Limiter explicitement** la cible aux agents non-orchestrateurs (godspeed, 2b3,
  task-runner, robocop, verify, ed209 en mode audit) tant que le tool calling local
  n'égale pas Claude
- Nouveau protocole `_shared/ollama-provider-protocol.md`

### Phase 2 — install + détection matériel
- Flag d'install `--with-ollama` + détection VRAM → proposer la bonne taille de modèle
- Positionner Ollama comme tier « offline / souverain » (air-gapped, données sensibles,
  coût zéro batch overnight thor/loki), pas comme remplaçant de la session principale

## Tâches

- [ ] Corriger la discordance gemma3:1b ↔ qwen3.6 (CLAUDE.md, local-llm-protocol.md, README)
- [ ] Migrer la couche micro-tâches `llm-local.sh` sur Qwen3
- [ ] Rédiger `_shared/ollama-provider-protocol.md`
- [ ] Implémenter `exportOllama()` dans `framework/cli/cmd/export.go`
- [ ] Étendre la table d'alias (`multi-provider-protocol.md` + `CLAUDE.md`)
- [ ] Tests Go (`framework/cli/cmd/export_test.go`)
- [ ] Documenter `--with-ollama` dans `install-reference.md`
- [ ] Régénérer `registry.md`

## Critères de done

- [ ] Discordance doc↔code résolue (un seul modèle micro-tâches référencé partout)
- [ ] `ulk export --target ollama` génère une config valide pour les agents éligibles
- [ ] Périmètre orchestrateurs exclu explicitement documenté
- [ ] Famille de modèles + tiers documentés dans le protocole
- [ ] Tests Go verts

## Risques / Open questions

- Tool calling local insuffisant pour les orchestrateurs → cible volontairement partielle
- Pas de Task tool natif Ollama → l'orchestration multi-agents ne se transpose pas
- Choix opus-tier (DeepSeek V4-Pro / GLM-5.2) gated par le matériel serveur disponible
