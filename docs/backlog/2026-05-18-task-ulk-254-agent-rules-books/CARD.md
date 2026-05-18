---
title: Intégrer ciembor/agent-rules-books
type: task
status: todo
assigned: task-runner
description: 13 livres fondamentaux (Clean Code, DDD, DDIA…) transcrits en règles MUST/SHOULD/MUST NOT — variantes mini path-scoped sur framework/agents et framework/packages
created: 2026-05-18
edited: 2026-05-18
links: []
priority: medium
effort: S
tags: [ulk, rules, community, quality]
---

# Intégrer ciembor/agent-rules-books

**ULK-254** · [P2]

Intégrer [`ciembor/agent-rules-books`](https://github.com/ciembor/agent-rules-books) (765⭐, MIT) — 13 livres fondamentaux transcrits en règles MUST/SHOULD/MUST NOT avec 3 variantes (mini/nano/full).

## Livres prioritaires (variante `mini`)

Clean Code · Clean Architecture · Refactoring · Pragmatic Programmer · DDD + Distilled + Implementing DDD · DDIA · Code Complete · PoEAA · A Philosophy of Software Design · Release It! · Working Effectively with Legacy Code

## Fichiers à créer/modifier

- [ ] `.claude/rules/books/clean-architecture-mini.md`
- [ ] `.claude/rules/books/ddd-distilled-mini.md`
- [ ] `.claude/rules/books/pragmatic-programmer-mini.md`
- [ ] `.claude/rules/books/clean-code-mini.md`
- [ ] `.claude/rules/books/release-it-mini.md`
- [ ] `framework/cli/` — flag `--with-engineering-rules` + `_install_engineering_rules()` copiant vers `.claude/rules/books/`
- [ ] `install-reference.md` + `CLAUDE.md`

## Contraintes

- **Ne PAS charger `full` globalement** — `mini` seulement, `full` en référence uniquement
- Path-scoped : s'applique à `framework/agents/**` + `framework/packages/**`

## Critères de done

- [ ] 5 livres mini copiés dans `.claude/rules/books/`
- [ ] Flag `--with-engineering-rules` fonctionnel
- [ ] Path-scoping vérifié (pas de chargement global)
- [ ] Mention dans install-reference.md + CLAUDE.md
