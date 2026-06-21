---
title: W4 — HARD-GATE spec→code (mode strict opt-in)
type: task
status: todo
assigned: bruce
description: Ajouter un mode opt-in qui refuse le passage en build si aucun CARD.md de spec approuvé n'existe — calqué sur le <HARD-GATE> du brainstorming de Superpowers, sans casser le flux rapide ulk
created: 2026-06-21
edited: 2026-06-21
links:
  - "[[2026-06-21-milestone-superpowers-import]]"
priority: high
effort: M
tags: [ulk, agents, bruce, spec, gate, faru]
---

# W4 — HARD-GATE spec→code (mode strict opt-in)

**SUPERPOWERS-W4** · [P1] · Tier 2

Chez ulk, le flux spec→code est **recommandé** (shuri → task-runner → 2b3) mais le verify
de bruce est *non-bloquant en mode checkpoint* (« on signale, on ne bloque pas »). Rien
n'empêche de coder sans spec. Superpowers : `<HARD-GATE>` interdit toute implémentation
avant approbation, *même pour un todo-list*.

## Pourquoi

Le gate dur évite le travail jeté sur les hypothèses non examinées. Mais ulk valorise
aussi la rapidité → le gate doit être **opt-in** pour ne pas casser les sessions rapides.

## Quoi faire

### 1. Mécanisme de gate opt-in

Deux options à arbitrer (Tony/Bruce) :

- **A — flag de session** : `bruce --strict` / variable, qui refuse de passer en phase
  build si aucun CARD.md `status: todo|wip` approuvé n'existe pour la tâche.
- **B — frontmatter agent** : `gate: spec-required` sur task-runner, activable par projet
  via `CLAUDE.md`.

Recommandation : **B** (déclaratif, par projet, cohérent avec faru), avec A en surcharge
ponctuelle.

### 2. Détection « spec approuvée »

Définir ce qui compte comme approuvé en mode faru : un CARD.md de `type: spec` lié, ou un
champ `approved: true` / `status` dédié. S'appuyer sur `faru-protocol.md`.

### 3. Message de refus pédagogique

Quand le gate bloque : expliquer (pas juste refuser) + proposer `shuri` pour générer la
spec. Appliquer la dégradation gracieuse de `base-rules.md`.

## Fichiers concernés

| Fichier | Action |
|---|---|
| `framework/agents/orchestrators/25-bruce.md` | Phase orientation : honorer le gate |
| `framework/agents/session/04-task-runner.md` | Frontmatter `gate:` + refus build sans spec |
| `framework/agents/_shared/faru-protocol.md` | Définir « spec approuvée » |
| `.claude/rules/install-reference.md` | Documenter l'opt-in |

## Critères de done

- [ ] Mécanisme opt-in choisi (A/B) et implémenté
- [ ] Définition « spec approuvée » en mode faru
- [ ] Refus pédagogique (explique + propose shuri), pas un simple blocage
- [ ] Flux rapide intact quand le gate n'est pas activé (défaut = off)
- [ ] Documenté dans `install-reference.md`
- [ ] Golden tests des agents touchés mis à jour
