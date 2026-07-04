---
title: Wave — Vibe · ulk 100% Claude Code + Mistral Vibe
type: milestone
status: done
completed: 2026-07-04
issue: 260
assigned: bruce
description: Recentrer la portabilité multi-LLM d'ulk sur un seul provider secondaire — Mistral Vibe (souverain, AGENTS.md + skills standard, free tier généreux). Gemini CLI, Vertex AI et Codex CLI sortent du périmètre.
created: 2026-07-04
edited: 2026-07-04
links:
  - "[[2026-07-04-CHORE-purge-gemini-vertex]]"
  - "[[2026-07-04-CHORE-purge-codex-agents-md-vibe]]"
  - "[[2026-07-04-FEAT-export-vibe-v2]]"
  - "[[2026-07-04-TASK-vibe-protocol-rewrite]]"
  - "[[2026-07-04-FEAT-vibe-runtime-parity]]"
priority: high
effort: XL
tags: [ulk, vibe, mistral, multi-llm, souverainete, purge, export]
---

# Wave — Vibe · ulk 100% Claude Code + Mistral Vibe

> Déclencheur : analyse vidéo terrain « Mistral Vibe sur une vraie codebase »
> (test CLI + modèles locaux Ollama + Devstral vs Medium 3.5, feature shippée en prod).
> Décision produit : **ulk = 100% Claude Code (primaire) + Mistral Vibe (secondaire unique)**.
> Codex CLI, Gemini CLI et Vertex AI sortent du périmètre de portabilité V6.

## Synthèse de l'analyse vidéo (2026-07-04)

| Observation | Implication ulk |
|---|---|
| Vibe = rebranding Mistral : *Vibe* (super app) · *Vibe for Code* (CLI + extensions IDE + Vibe Code cloud) | Cibler le **CLI** en priorité (même surface que Claude Code) |
| Discovery : lit `AGENTS.md` à la racine — **uniquement si le folder est trusté** (+ bug suspecté de lecture) | `AGENTS.md` devient le fichier contexte **Vibe** ; hint « trust folder » à l'export (W2, W5) |
| Sous-agents = configs **TOML** `.vibe/agents/<name>.toml` (prompt, tools, permissions, rôles) | Générer les TOML depuis `registry.json` au lieu de copies manuelles (W3) |
| Skills : **standard supporté** tel quel · MCP : connecteurs classiques | Les skills ulk sont réutilisables sous Vibe — à vérifier + documenter (W5) |
| Mode programmatique : `vibe -p "<prompt>"` + `--output json` (parsable, validable) | Parité automatisation : routines, harvey mode cross, n8n (W5) |
| Plans stockés dans `.vibe/plans/<timestamp>.md` | Ajouter au `.gitignore` (W5) |
| Modèles : Medium 3.5 = frontière (thinking low→max) · Small suit · **Devstral 2 déprécié** (~1 mois) · Voxtral (voix) · OCR 4 | Rafraîchir le mapping modèles — retirer Devstral, `opus/fable → mistral-medium-3-5` (W3) |
| Modèles locaux (Ollama, M4 Max 64 Go) : plan ~2 min, trop lents pour le quotidien | Pas de cible locale dans le protocole — mention « non recommandé » seulement |
| Pricing : free tier très généreux · Pro 15 $ · Team 25 $ | Argument souveraineté/coût dans le README — pas d'impact code |
| Limites constatées : tool calling moins mature (re-exploration LS après plan), hallucinations (lien GitHub réécrit, édite X au lieu de LinkedIn), implémentation ~5 min pour une petite feature | Section « attentes & limites » dans `vibe-protocol.md` (W4) |
| Commandes retenues : `/clear` `/compact` `/resume` rewind, `!` background (retiré de CC, maintenu chez Vibe), Ctrl+O transcript, Ctrl+R voix, token display | Mapping outils/commandes dans le protocole (W4) |

## Décision produit

1. **Claude Code reste la plateforme primaire** — source canonique `framework/agents/**`, rien ne change.
2. **Mistral Vibe devient l'unique cible d'export** — souverain (FR/UE), standards partagés
   (`AGENTS.md`, skills, MCP), free tier qui rend le dogfooding gratuit.
3. **Codex CLI, Gemini CLI, Vertex AI sortent** — 3 cibles maintenues pour zéro usage mesuré,
   chacune avec son fichier contexte, son mapping et ses tests. Règle d'or du roster appliquée
   aux **systèmes** : la soustraction est le mode par défaut (cf. DEFER de SPEC-declarative-workflows).

## Garde-fous de purge (ne PAS toucher)

- `_shared/gcp-protocol.md` + google-cloud-skills — **Google Cloud ≠ Gemini CLI** (IAM, BigQuery, Cloud Run restent pertinents pour les projets utilisateurs).
- Skill `logo-generator` (`GEMINI_API_KEY`) — API d'**image generation**, pas un CLI de code. Décision dans W1 (garder par défaut).
- `docs/_archive/`, `docs/audits/`, `docs/_inbox/`, `docs/research/` — historique figé, jamais réécrit.
- `docs/Building with Claude on Google Cloud.md` — Claude **sur** Vertex (hébergement), hors périmètre.

## Cartes de la wave

| # | Carte | Type | Effort | Résumé |
|---|---|---|---|---|
| W1 | [[2026-07-04-CHORE-purge-gemini-vertex]] | chore | M | Retirer Gemini CLI + Vertex AI : export.go, GEMINI.md, `.gemini/`, VERTEX.md, gcloud ADC, tables de mapping |
| W2 | [[2026-07-04-CHORE-purge-codex-agents-md-vibe]] | chore | S | Retirer Codex CLI ; réattribuer `AGENTS.md` comme fichier contexte Vibe |
| W3 | [[2026-07-04-FEAT-export-vibe-v2]] | feat | L | `ulk export --target vibe` : générateur TOML depuis registry.json, mapping modèles à jour |
| W4 | [[2026-07-04-TASK-vibe-protocol-rewrite]] | task | M | `multi-provider-protocol.md` → `vibe-protocol.md` mono-provider + sweep des références |
| W5 | [[2026-07-04-FEAT-vibe-runtime-parity]] | feat | M | Parité runtime : skills, `.vibe/plans/`, trusted folder, mode programmatique JSON, harvey cross → vibe |

## Ordre d'exécution

`W1 → W2` (purges, indépendantes) → `W4` (le protocole spécifie) → `W3` (l'export implémente) → `W5` (parité runtime).

## Critères de done (wave)

- [x] `grep -ri "gemini\|codex\|vertex"` sur les surfaces vivantes (CLI, agents/_shared, CLAUDE.md, README, site) ne retourne que les exclusions listées dans les garde-fous
- [x] `ulk export --target vibe` génère `.vibe/agents/*.toml` depuis registry.json (idempotent)
- [x] `AGENTS.md` = fichier contexte Mistral Vibe, maintenu à la main, garde `ulk:count` markers
- [x] `_shared/vibe-protocol.md` existe, `multi-provider-protocol.md` supprimé, zéro référence orpheline
- [x] `cd framework/cli && go test ./...` vert · `node --test framework/tests/` vert · `node framework/cheatheet/check-doc-counts.cjs` vert
- [x] Progression trackée dans `vibe-milestones.md`
