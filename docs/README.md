---
title: Documentation ulk
type: meta
category: meta
date: 2026-01-14
updated: 2026-04-08
status: active
author: human
tags: [readme, documentation]
---

# Documentation ulk

> Documentation centralisée générée et maintenue par les agents ulk.
> Compatible Obsidian (frontmatter YAML, structure prête pour wikilinks).

## Structure réelle

```
docs/
├── 00-meta/                              # Meta-documentation
│   ├── index.md                          # Index général (Friday)
│   └── conventions.md                    # Conventions de doc
├── analysis/                             # Analyses techniques
│   └── update-ulk-2026-04.md
├── 00-index-2026-03-25.md                # Index reverse-doc (Strange)
├── 01-cahier-des-charges-2026-03-25.md   # Cahier des charges
├── 02-doc-technique-2026-03-25.md        # Doc technique
├── 03-doc-utilisateur-2026-03-25.md      # Doc utilisateur
├── 04-user-stories-2026-03-25.md         # User stories
├── 05-glossaire-2026-03-25.md            # Glossaire
├── 06-architecture-2026-03-25.md         # Architecture
├── spec.md                               # Spécification maître
├── todo.md                               # Liste de tâches active (Monoboard)
└── _memory/                              # Vault Knowledge — créé par lovecraft memory capture
    ├── 00-MOC.md
    ├── 01-rules/
    ├── 03-lessons/
    ├── 04-patterns/
    ├── 07-mistakes/
    ├── 08-insights/
    └── 09-research/
```

## Navigation

- **Index reverse-doc** : `00-index-2026-03-25.md`
- **Spécification** : `spec.md`
- **Index général** : `00-meta/index.md`
- **Conventions** : `00-meta/conventions.md`
- **Tâches** : `todo.md`
- **Vault mémoire** (si initialisé) : `_memory/00-MOC.md`

## Knowledge Vault

Le sous-dossier `_memory/` contient le vault de mémoire Claude — créé automatiquement
par `lovecraft memory capture` quand un fichier `MEMORY.md` existe à la racine du projet.
Il cohabite avec le reste de la documentation sans interférer.

Voir : `agents/_shared/memory-protocol.md` pour le format complet.
