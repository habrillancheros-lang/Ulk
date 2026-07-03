---
title: Support des Artifacts Claude Code dans les agents
type: task
status: done
completed: 2026-07-03
assigned: task-runner
description: Câbler la capacité native Claude Code « Artifacts » (pages web live/versionnées/partageables) dans les agents à livrables — protocole partagé + héritage base-rules + hints par agent
created: 2026-07-03
edited: 2026-07-03
links:
  - https://claude.com/blog/artifacts-in-claude-code
  - https://code.claude.com/docs/en/artifacts
priority: medium
effort: S
tags: [ulk, agents, native-features, artifacts, output]
---

# Support des Artifacts Claude Code dans les agents

Claude Code (annonce 2026-06-18) publie le travail d'une session comme **artifact** : page web
*live, versionnée, partageable dans l'org* construite depuis le contexte complet de la session
(outil `Artifact`). Beta Team/Enterprise, aucun install. On veut que les agents à livrables la
**proposent** — sans en faire un remplacement du Markdown versionné (source de vérité repo).

## Décision d'archi (WHY)

- **Pas un nouvel agent, pas un nouveau système.** Artifacts est une capacité *native* du harness ;
  ulk la *documente et l'oriente*, il ne la ré-implémente pas (cf. règle d'or gouvernance roster +
  précédent Dynamic Workflows : surveiller/orienter, ne pas dupliquer).
- **Vérité repo = Markdown en git.** Un artifact est une vue partageable *par-dessus* ; specs
  (`docs/backlog/*/CARD.md`), audits (`docs/audits/*.md`), design (`docs/design.md`) restent la
  source. L'artifact vient en plus, jamais à la place.
- **Wiring via héritage, pas édition de 10 corps d'agent.** Le protocole est référencé depuis
  `base-rules.md` (hérité par tous les agents) + ajouté à `extends:` des agents à livrables — même
  patron que `anthropic-skills-protocol` (awareness globale + hints de priorité).
- **Coexistence explicite** : `visual-explainer` (HTML local offline) · `web-artifacts-builder` /
  `artifact-design` (authoring du HTML) · natif `Artifact` (hébergé/partagé org).
- **Sécurité** : publier = action sortante → confirmation avant 1ʳᵉ publication, jamais de
  secrets/tokens/hostnames internes (cohérent banner-mode § Sécurité, permissions-protocol).

## Changements

- [x] `framework/agents/_shared/artifacts-protocol.md` — protocole canonique (quoi, dispo, outil
      `Artifact`, décision *quand proposer*, table hints par agent, coexistence, sécurité, workflow)
- [x] `_shared/base-rules.md` — section « Artifacts Claude Code » (héritée par tous les agents)
- [x] `extends: _shared/artifacts-protocol.md` sur : ed209 (52), sargeras (45), 2b3 (08),
      robocop (11), bruce (25), obiwan (61), picsou (56), verify (65), stark (58), strange (16)
- [x] `framework/agents/CLAUDE.md` — ligne table des protocoles partagés
- [x] `CLAUDE.md` (racine) — section `## Artifacts (Claude Code natif)` bornée
- [x] `.claude/rules/native-features.md` — entrée Artifacts (dispo + positionnement ulk)
- [x] `registry.json` + `registry.md` + `commands/` régénérés

## Critères de done

- [x] `node --test framework/tests/agents-golden.test.mjs` — vert (552 tests)
- [x] `node --test framework/tests/cheatheet.test.mjs` — vert (30 tests)
- [x] Registry régénéré (78 agents) sans collision
