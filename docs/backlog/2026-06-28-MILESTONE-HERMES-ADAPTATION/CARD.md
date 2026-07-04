---
title: "Épic — Adaptation du framework ULK vers Hermes Agent"
type: milestone
status: todo
issue: 255
assigned: Mathieu Drouet
description: Porter l'ossature ULK (pipeline, orchestration, task-runner, mémoire-vault) vers le modèle skills + delegate_task + cron de Hermes Agent. 27 cards de couverture.
created: 2026-06-28
edited: 2026-06-28
links:
  - docs/research/transposition-ulk-hermes-2026-06-28.md
priority: high
effort: XXL
tags: [hermes, ulk, transposition, adaptation, epic]
---

# Épic — Adaptation du framework ULK → Hermes Agent

> **Audit fondateur** : [transposition-ulk-hermes-2026-06-28](docs/research/transposition-ulk-hermes-2026-06-28.md)

Adapter ULK (78 agents Claude Code) au modèle d'exécution de **Hermes Agent** (skills `SKILL.md` + `delegate_task` + `cron`, opérant sur le vault Obsidian `mdr-vault`). Sur 78 agents : **27 cards** d'adaptation (PORT / ADAPT / MERGE), 51 SKIP (hors domaine vault/dev-perso — voir audit §4).

## Principe directeur

Adapter ≠ cloner. On transpose l'**ossature** (pipeline, routeur, task-runner, checkpoint) et la **mémoire-vault** (où Hermes a un avantage natif). On écarte le frontend / deploy / mobile-Android / tests (aucune app web à builder dans un vault).

## Traductions de primitives

| ULK | Hermes |
|---|---|
| Agent (`.md` invocable) | Skill (`SKILL.md`) |
| Bruce (orchestrateur) | Skill router + `delegate_task` |
| Task tool | `delegate_task` |
| `/schedule` / routine | `cron` (natif) |
| Mémoire `agent-memory-local/` | Vault PARA (`07_Hermes`) |
| CARD.md (Faru) | Note Markdown frontmatter |

## Cards rattachées (27)

### P0 — Ossature
- [ ] [PIPELINE](docs/backlog/2026-06-28-SPEC-HERMES-PIPELINE/CARD.md) — L
- [ ] [ORCHESTRATOR-ROUTER](docs/backlog/2026-06-28-SPEC-HERMES-ORCHESTRATOR-ROUTER/CARD.md) — L
- [ ] [TASK-RUNNER](docs/backlog/2026-06-28-SPEC-HERMES-TASK-RUNNER/CARD.md) — M
- [ ] [CHECKPOINT](docs/backlog/2026-06-28-SPEC-HERMES-CHECKPOINT/CARD.md) — M
- [ ] [VAULT-MEMORY](docs/backlog/2026-06-28-SPEC-HERMES-VAULT-MEMORY/CARD.md) — L

### P1 — Cœur opérationnel
- [ ] [DIAGNOSTIC](docs/backlog/2026-06-28-SPEC-HERMES-DIAGNOSTIC/CARD.md) — S
- [ ] [FIX-ERRORS](docs/backlog/2026-06-28-SPEC-HERMES-FIX-ERRORS/CARD.md) — M
- [ ] [SPEC-WRITER](docs/backlog/2026-06-28-SPEC-HERMES-SPEC-WRITER/CARD.md) — M
- [ ] [PROJECT-AUDIT](docs/backlog/2026-06-28-SPEC-HERMES-PROJECT-AUDIT/CARD.md) — M
- [ ] [ROUTINE-BUILDER](docs/backlog/2026-06-28-SPEC-HERMES-ROUTINE-BUILDER/CARD.md) — S
- [ ] [VPS-PIPELINE](docs/backlog/2026-06-28-SPEC-HERMES-VPS-PIPELINE/CARD.md) — M

### P2 — Qualité & extension
- [ ] [CONTEXT-HYGIENE](docs/backlog/2026-06-28-SPEC-HERMES-CONTEXT-HYGIENE/CARD.md) — S
- [ ] [CI-FIX](docs/backlog/2026-06-28-SPEC-HERMES-CI-FIX/CARD.md) — M
- [ ] [VERIFY-CONFORMANCE](docs/backlog/2026-06-28-SPEC-HERMES-VERIFY-CONFORMANCE/CARD.md) — M
- [ ] [CODE-AUDIT](docs/backlog/2026-06-28-SPEC-HERMES-CODE-AUDIT/CARD.md) — M
- [ ] [SECURITY-AUDIT](docs/backlog/2026-06-28-SPEC-HERMES-SECURITY-AUDIT/CARD.md) — M
- [ ] [ADVERSARIAL-REVIEW](docs/backlog/2026-06-28-SPEC-HERMES-ADVERSARIAL-REVIEW/CARD.md) — M
- [ ] [DEVILS-ADVOCATE](docs/backlog/2026-06-28-SPEC-HERMES-DEVILS-ADVOCATE/CARD.md) — S
- [ ] [ENGINEERING-ADVISOR](docs/backlog/2026-06-28-SPEC-HERMES-ENGINEERING-ADVISOR/CARD.md) — M
- [ ] [APPLE-DEV](docs/backlog/2026-06-28-SPEC-HERMES-APPLE-DEV/CARD.md) — L
- [ ] [OVERNIGHT-EXEC](docs/backlog/2026-06-28-SPEC-HERMES-OVERNIGHT-EXEC/CARD.md) — M

### P3 — Confort & niche
- [ ] [DOC-REPAIR](docs/backlog/2026-06-28-SPEC-HERMES-DOC-REPAIR/CARD.md) — S
- [ ] [HARDCODE-SCAN](docs/backlog/2026-06-28-SPEC-HERMES-HARDCODE-SCAN/CARD.md) — S
- [ ] [COST-AUDIT](docs/backlog/2026-06-28-SPEC-HERMES-COST-AUDIT/CARD.md) — S
- [ ] [REVERSE-DOC](docs/backlog/2026-06-28-SPEC-HERMES-REVERSE-DOC/CARD.md) — M
- [ ] [STACK-ANALYZE](docs/backlog/2026-06-28-SPEC-HERMES-STACK-ANALYZE/CARD.md) — M
- [ ] [SYNC-EXTERNAL](docs/backlog/2026-06-28-SPEC-HERMES-SYNC-EXTERNAL/CARD.md) — M

## Ordre conseillé

`vault-memory` + `task-runner` + `checkpoint` (utilité quotidienne immédiate) → `orchestrator-router` + `pipeline` (ossature) → reste par priorité. Quick wins cron-first : `routine-builder`, `diagnostic`, `checkpoint`.

## Critères d'acceptation (épic)

- [ ] Chaque card P0/P1 a un `SKILL.md` Hermes esquissé (frontmatter + sections).
- [ ] Triptyque P0 `vault-memory`/`task-runner`/`checkpoint` implémenté et testé sur `mdr-vault`.
- [ ] Modèle d'orchestration validé (Sonnet 4+/Opus, pas DeepSeek Flash).
- [ ] Transposition 2026-05-31 archivée comme superseded.
