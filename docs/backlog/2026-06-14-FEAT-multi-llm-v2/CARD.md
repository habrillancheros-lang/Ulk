---
title: Multi-LLM v2 — Gemini natif, modèles locaux, Codex amélioré
type: feature
status: done
completed: 2026-06-21
assigned: tony
description: Extension du support multi-LLM — Gemini via Vertex AI ADC (sans clé API), amélioration du protocole modèles locaux (ollama/apfel), Codex mis à jour, `ulk export` étendu
created: 2026-06-14
edited: 2026-06-14
links:
  - "[[2026-06-14-milestone-v7]]"
priority: high
effort: L
tags: [ulk, v7, multi-llm, gemini, vertex-ai, ollama, codex]
spec: multi-llm-v2
---

# Multi-LLM v2 — Gemini natif, modèles locaux, Codex amélioré

> v6 a posé les bases multi-LLM (export Codex/Gemini/Mistral via `ulk export`).
> v7 approfondit : Gemini tourne via Vertex AI ADC (pas de clé API), les modèles
> locaux ont un protocole renforcé, et les alias de modèles sont mis à jour.

## Contexte

La note de veille « Building with Claude on Google Cloud » (Ivan Nardini, Code w/ Claude 2026)
valide l'approche Vertex AI + ADC comme standard GCP — plus de gestion de clé, isolation
projet, multi-région. C'est le modèle à adopter pour Gemini dans ulk v7.

## Scope

### Gemini natif via Vertex AI
- Authentification via Application Default Credentials (ADC) — `gcloud auth application-default login`
- Supprimer l'exigence `GEMINI_API_KEY` pour les agents ciblant Vertex AI
- Mettre à jour `_shared/multi-provider-protocol.md` avec la section Vertex AI
- Mettre à jour la table des alias modèles dans `CLAUDE.md` (colonne Gemini)

### Modèles locaux (ollama / apfel)
- Revoir `_shared/local-llm-protocol.md` — clarifier les cas d'usage vs cloud
- Documenter `apfel` + `ollama qwen3.6:35b` comme option micro-tâches sans API
- Tester la chaîne haiku-local pour godspeed (00) et gandalf (34)

### Codex
- Vérifier les model IDs Codex dans la table des alias (o3 / gpt-4o / gpt-4o-mini)
- Mettre à jour `ulk export --target codex` si les IDs ont changé

### `ulk export` étendu
- Ajouter `--target vertex` pour générer un `VERTEX.md` + config Gemini ADC
- Mettre à jour `framework/cli/cmd/export.go`

## Tâches

- [ ] Lire `_shared/multi-provider-protocol.md` + `_shared/local-llm-protocol.md`
- [ ] Mettre à jour les alias modèles (CLAUDE.md + protocole)
- [ ] Implémenter `--target vertex` dans `ulk export`
- [ ] Documenter ADC dans `install-reference.md` (section GCP, opt-in)
- [ ] Mettre à jour les tests Go (`framework/cli/cmd/export_test.go`)
- [ ] Régénérer `registry.md`

## Critères de done

- [ ] `ulk export --target vertex` génère `VERTEX.md` valide
- [ ] ADC documenté dans `install-reference.md`
- [ ] Table des alias modèles à jour dans `CLAUDE.md`
- [ ] Tests Go verts
