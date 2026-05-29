---
title: "Le harness compte plus que le modèle (vibe-check Opus 4.8)"
category: lesson
severity: high
tags: [model-policy, harness, orchestration, opus-4.8, positioning]
project: ulk
date: 2026-05-29
captured_from: video-review-opus-4.8
status: active
---

# Le harness compte plus que le modèle

> *« Ces jours-ci, les modèles sont aussi bons que leur harness. »* — review vibe-check Opus 4.8 (créateur mlv.sh), reprenant Dan Shipper / Every.

## Le constat

Un test comparatif Opus 4.8 vs GPT-5.5 (Codex) sur 4 tâches de code one-shot conclut qu'**Opus 4.8 gagne nettement la qualité** (32,5 vs 26,75) — surtout en génération from-scratch (doc TanStack : 9/5, style soigné, composants séparés). **Pourtant le testeur reste sur GPT/Codex** : non pas pour le modèle, mais parce que **l'orchestrateur (app Codex) est jugé très supérieur** à Claude Code / Claude Desktop comme daily driver.

Autrement dit : à capacité brute supérieure, Opus perd l'adoption à cause de la **couche d'orchestration** (UX, persistance des sessions, fluidité de la boucle observe→act).

## Pourquoi c'est critique pour ulk

**ulk est exactement cette couche de harness** (95 agents, orchestration, hygiène de contexte, routing CLI) au-dessus de Claude Code. La thèse de la lesson valide la raison d'être du projet : **la valeur marginale d'ulk croît quand le modèle nu n'est pas le facteur limitant**. Investir dans l'orchestration (bruce, dynamic workflows, agents persistants, model-policy) a un ROI supérieur à courir après chaque +5 pts de benchmark.

Corollaire de gouvernance : ne pas surindexer la model-policy sur les chiffres de benchmark (SWE-Bench Pro lui-même jugé peu fiable dans la review). Le différenciateur ulk est le harness, pas le choix d'alias `opus`/`sonnet`/`haiku`.

## Signaux secondaires observés (à surveiller, non confirmés)

- **Opus 4.8 lance plus de commandes bash** (souvent inutiles : `printf "Hello"`, `ls`, `cd` répétés) — coût tokens/latence potentiel à monitorer sur les agents opus longs.
- **Régression de verbosité** : commentaires de code superflus réintroduits.
- **Codex suit les instructions trop littéralement** (`onClick` au lieu de `onDoubleClick` parce que le prompt disait « click ») — argument *pour* la formulation précise des prompts d'agents, mais aussi *pour* préférer un modèle qui infère l'intent sur les tâches ambiguës.

## Action

- Continuer à prioriser l'orchestration (workflows dynamiques, agents persistants, `/clear`/`/compact`, routing CLI) comme cœur de valeur ulk.
- Si benchmark d'un comportement Opus 4.8 : mesurer le **volume de commandes bash** des agents opus (signal de waste).
- Ne pas réécrire la model-policy sur un seul vibe-check (n=1, notation auto-jugée par IA) — c'est une orientation stratégique, pas une métrique.
