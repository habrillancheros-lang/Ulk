---
title: W1 — Protocole TDD (RED-GREEN-REFACTOR)
type: task
status: done
assigned: task-runner
description: Créer _shared/tdd-protocol.md (loi de fer test-first inspirée de Superpowers) et le câbler dans task-runner + prompts sous-agents implémenteurs, avec preuve RED/GREEN obligatoire dans le rapport — résout ULK-049
created: 2026-06-21
edited: 2026-06-21
links:
  - "[[2026-06-21-milestone-superpowers-import]]"
  - "[[2026-06-21-FEAT-superpowers-w2-verification-gate]]"
priority: high
effort: M
tags: [ulk, agents, tdd, testing, discipline, ULK-049]
---

# W1 — Protocole TDD (RED-GREEN-REFACTOR)

**SUPERPOWERS-W1** · [P0] · Tier 1 · résout **ULK-049**

ulk reconnaît lui-même l'absence : `_shared/checklists/testing-patterns.md` →
*« ulk does not yet have a dedicated TDD agent, see ULK-049 »*. task-runner Phase 2.0.5
demande des hypothèses, 2b3 lance les tests existants — mais **rien n'impose d'écrire le
test avant le code**.

## Pourquoi

Superpowers en fait sa loi de fer : `NO PRODUCTION CODE WITHOUT A FAILING TEST FIRST`,
code écrit avant le test → supprimé. C'est le gap le plus impactant sur la qualité du
code produit par ulk.

## Quoi faire

### 1. Créer `framework/agents/_shared/tdd-protocol.md`

Contenu (s'inspirer de `test-driven-development/SKILL.md` de Superpowers, adapté au ton ulk) :

- **La loi de fer** : pas de code de production sans test échouant d'abord.
- **Cycle RED-GREEN-REFACTOR** + diagramme.
- **Exceptions** (à valider avec l'humain) : prototypes jetables, code généré, config.
- **Table de Red Flags** (rationalisations : « juste cette fois », « je teste après »…) —
  appliquer les patterns persuasion de l'epic.
- **Preuve TDD obligatoire** : le rapport doit contenir la commande RED + sa sortie
  d'échec attendue, puis la commande GREEN + sa sortie de succès.
- Classer le protocole `Rigid` (suivre exactement, ne pas adapter la discipline).

### 2. Câbler dans task-runner (04)

`framework/agents/session/04-task-runner.md` — dans la phase build (Phase 2.x), ajouter
`extends: _shared/tdd-protocol.md` et une étape : pour toute feature/bugfix, suivre le
cycle TDD ; produire l'evidence RED/GREEN dans le rapport de tâche.

### 3. Câbler dans le prompt des sous-agents implémenteurs

Là où task-runner dispatche un sous-agent d'implémentation, exiger la section
**TDD Evidence** (RED command + failing output, GREEN command + passing output) — calqué
sur `implementer-prompt.md` de Superpowers.

### 4. Mettre à jour `testing-patterns.md`

Remplacer la note ULK-049 par un renvoi vers `_shared/tdd-protocol.md` (résolu).

## Fichiers concernés

| Fichier | Action |
|---|---|
| `framework/agents/_shared/tdd-protocol.md` | **Créer** |
| `framework/agents/session/04-task-runner.md` | `extends:` + étape build TDD + evidence |
| `framework/agents/_shared/checklists/testing-patterns.md` | Remplacer note ULK-049 par renvoi |
| `CLAUDE.md` | (option) ligne dans `## Verify` ou nouvelle puce si budget OK |

## Critères de done

- [x] `_shared/tdd-protocol.md` créé (loi de fer + cycle + exceptions + Red Flags + evidence)
- [x] task-runner (04) `extends:` le protocole et exige l'evidence RED/GREEN (Phase 2.2)
- [x] Prompt sous-agent implémenteur exige la section TDD Evidence (Phase 2.0)
- [x] `testing-patterns.md` ne référence plus ULK-049 comme ouvert (renvoi vers tdd-protocol)
- [x] `node framework/cheatheet/generate-registry.cjs` régénéré sans erreur
- [x] Golden test de task-runner mis à jour (pattern `tdd-protocol` requis)
- [x] Patterns persuasion (Authority/Commitment/Red-Flags) appliqués + documentés dans agents-authoring.md

## Suite

→ S'enchaîne avec [[2026-06-21-FEAT-superpowers-w2-verification-gate]] (même PR conseillée).
