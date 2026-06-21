---
title: W7 — Evals comportementaux des agents discipline-critiques
type: task
status: done
assigned: bruce
description: Ajouter un harnais d'eval léger qui teste le COMPORTEMENT (pas seulement la structure) des ~6 agents discipline-critiques sous scénarios de pression adversariaux — RED-GREEN sur la doc, façon writing-skills de Superpowers. Rejoué à chaque sortie de modèle (kata durability).
created: 2026-06-21
edited: 2026-06-21
links:
  - "[[2026-06-21-milestone-superpowers-import]]"
priority: medium
effort: L
tags: [ulk, agents, eval, testing, behavioral, durability]
---

# W7 — Evals comportementaux des agents discipline-critiques

**SUPERPOWERS-W7** · [P2] · Tier 3 · le plus structurant à long terme

ulk modifie 77 agents et **ne teste que la structure** (`framework/tests/agents-golden.test.mjs`
= frontmatter/sections/patterns ; déterministe/gratuit/rapide — mais ne lance jamais
l'agent). Conséquence : une reformulation d'un agent discipline-critique (2b3, verify,
robocop) peut **détruire silencieusement** son efficacité comportementale sans qu'aucun
test ne le détecte.

Superpowers traite les skills comme du code : RED-GREEN-REFACTOR *sur la documentation*
(scénarios de pression adversariaux → observer l'échec sans le skill → noter les
rationalisations verbatim → écrire → revérifier), + harnais `drill` (sessions tmux réelles
jugées par un LLM verifier).

## Pourquoi

Sans eval comportemental, le rituel « kata agent-durability-audit » d'ulk vérifie l'intention
mais pas la conformité réelle. C'est le maillon manquant entre « l'agent dit X » et
« l'agent fait X sous pression ».

## Quoi faire

### 1. Choisir le périmètre initial

~6 agents discipline-critiques : 2b3 (08), verify (65), robocop (11), task-runner (04),
+ les nouveaux gates W1 (TDD) et W2 (verification). Ne pas viser les 77 d'emblée.

### 2. Format de scénario de pression

S'inspirer de `testing-skills-with-subagents.md` : 3+ pressions combinées (temps, fatigue,
« juste cette fois ») poussant à violer la règle. Documenter le format dans
`framework/agents/_shared/` ou `docs/`.

### 3. Harnais léger

Option pragmatique : un runner qui dispatche un sous-agent avec/sans la règle, capture la
décision, et juge la conformité (LLM verifier ou assertions sur la sortie). Évaluer si on
réutilise le harnais `drill` de superpowers-evals (MIT) ou un mini-runner maison
node:test + Task tool. Arbitrage coût/effort (les evals live coûtent des tokens).

### 4. Brancher sur le kata durability

Rejouer les evals à chaque sortie de modèle (cf. `_shared/model-policy.md` § Durabilité +
kata `agent-durability-audit`).

## Fichiers concernés

| Fichier | Action |
|---|---|
| `framework/tests/agents-behavioral/` (nouveau) | **Créer** scénarios + runner |
| `framework/agents/_shared/` ou `docs/` | Format de scénario de pression |
| `_shared/model-policy.md` | Lier les evals au kata durability |
| `CLAUDE.md` § Durabilité | (option) mention rejouer evals comportementaux |

## Critères de done

- [x] Décision d'archi : **mini-runner maison node:test** (vs drill/tmux) — documentée dans behavioral-eval-protocol.md
- [x] Scénarios de pression pour 3 agents (2b3/verification-gate, task-runner/tdd, verify/anti-self-grading)
- [x] Cas RED→GREEN démontré dans chaque scénario (section RED observé + GREEN attendu, validé par le runner)
- [x] Coût borné : mode structure 0-token en CI · mode live gated `ULK_BEHAVIORAL_LIVE=1`
- [x] Branché sur le kata durability (rejeu à chaque sortie de modèle, model-policy.md § Politique de sunset)

## Note

Effort L. Décision d'archi à prendre avant d'implémenter — candidate à un brainstorm Tony/Bruce.
