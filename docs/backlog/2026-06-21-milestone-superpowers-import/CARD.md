---
title: Epic — Importer les garanties d'exécution de Superpowers
type: milestone
status: done
assigned: bruce
description: Importer dans ulk les forcing-functions de obra/superpowers (TDD, verification gate, review anti-auto-notation, hard-gate spec, handoff sous-agents par fichiers, modèle obligatoire au dispatch, evals comportementaux, bootstrap agent) sans renier la philosophie ulk
created: 2026-06-21
edited: 2026-06-21
links:
  - "[[2026-06-21-FEAT-superpowers-w1-tdd-protocol]]"
  - "[[2026-06-21-FEAT-superpowers-w2-verification-gate]]"
  - "[[2026-06-21-FEAT-superpowers-w3-review-anti-self-grading]]"
  - "[[2026-06-21-FEAT-superpowers-w4-spec-hard-gate]]"
  - "[[2026-06-21-FEAT-superpowers-w5-subagent-handoff-files]]"
  - "[[2026-06-21-FEAT-superpowers-w6-dispatch-model-required]]"
  - "[[2026-06-21-FEAT-superpowers-w7-behavioral-evals]]"
  - "[[2026-06-21-FEAT-superpowers-w8-agent-bootstrap-hook]]"
priority: high
effort: XL
tags: [ulk, agents, methodology, superpowers, discipline, quality]
spec: superpowers-import
---

# Epic — Importer les garanties d'exécution de Superpowers

> Analyse comparée : `docs/research/spike-superpowers.md`.
>
> ulk a plus de surface fonctionnelle (77 agents) ; [Superpowers](https://github.com/obra/superpowers)
> a plus de **garantie d'exécution** (forcing-functions, gates durs, tests
> comportementaux). Cette wave importe les garanties **sans** copier ce qui ferait
> doublon (ulk est déjà supérieur sur durabilité, token economy, multi-LLM, mémoire).

## Principe directeur

Chaque carte importe **une** garantie de Superpowers et la câble dans l'architecture
ulk existante (protocoles `_shared/`, agents pivots, hooks Go). On privilégie :

1. les ajouts **0-token** (règles dans `base-rules.md`, lignes dans protocoles existants) ;
2. l'**opt-in** pour tout ce qui change le flux rapide (hard-gate, bootstrap hook) ;
3. l'alignement avec les obsessions ulk (les handoffs par fichiers servent l'économie token).

## Lecture transverse — persuasion

Avant de rédiger W1/W2/W3, lire `persuasion-principles.md` de Superpowers (étude
Meincke 2025 : conformité 33 %→72 %). Intégrer les patterns Authority / Commitment /
Red-Flags dans `.claude/rules/agents-authoring.md` pour que les gates résistent à la
dérive. (Pas une carte dédiée — c'est une consigne de rédaction pour W1-W3.)

## Cartes de la wave

| # | Carte | Tier | Priorité | Effort |
|---|---|---|---|---|
| W1 | Protocole TDD (RED-GREEN-REFACTOR) — résout ULK-049 · [[2026-06-21-FEAT-superpowers-w1-tdd-protocol]] | 1 | P0 | M |
| W2 | Verification gate anti-auto-mensonge · [[2026-06-21-FEAT-superpowers-w2-verification-gate]] | 1 | P0 | S |
| W3 | Review « ne pas faire confiance au rapport » · [[2026-06-21-FEAT-superpowers-w3-review-anti-self-grading]] | 1 | P0 | S |
| W4 | HARD-GATE spec→code (mode `--strict` opt-in) · [[2026-06-21-FEAT-superpowers-w4-spec-hard-gate]] | 2 | P1 | M |
| W5 | Handoff sous-agents par fichiers · [[2026-06-21-FEAT-superpowers-w5-subagent-handoff-files]] | 2 | P1 | M |
| W6 | Modèle obligatoire au dispatch · [[2026-06-21-FEAT-superpowers-w6-dispatch-model-required]] | 2 | P1 | S |
| W7 | Evals comportementaux des agents discipline-critiques · [[2026-06-21-FEAT-superpowers-w7-behavioral-evals]] | 3 | P2 | L |
| W8 | Hook bootstrap auto-découverte agents (opt-in) · [[2026-06-21-FEAT-superpowers-w8-agent-bootstrap-hook]] | 3 | P2 | M |

## Ordre recommandé

```
W2 + W3 (0-token, immédiat)  →  W1 (TDD, résout ULK-049)  →  W5 + W6 (token/coût)
   →  W4 (gate opt-in)  →  W7 (evals, structurant)  →  W8 (bootstrap, le plus invasif)
```

W2/W3/W1 forment un trio cohérent (qualité + honnêteté du code produit) tenant dans une
seule PR.

## Critères de done (epic)

- [x] Les 8 cartes en `status: done`
- [x] W1 référencée comme résolvant ULK-049 dans `_shared/checklists/testing-patterns.md`
- [x] Aucun gain au prix d'un dépassement du budget CLAUDE.md (CLAUDE.md non modifié — câblage en `_shared/`)
- [x] Tous les ajouts opt-in documentés dans `.claude/rules/install-reference.md` (hard-gate W4 + bootstrap W8)
- [x] `node --test framework/tests/*.mjs` (588 pass / 1 skip live) + `go test ./...` verts
- [x] Patterns persuasion intégrés dans `agents-authoring.md` (§ Rédiger un gate qui résiste à la dérive)
