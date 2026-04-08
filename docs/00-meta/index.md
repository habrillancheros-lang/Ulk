---
title: Index de la documentation
type: meta
category: meta
date: 2026-03-25
updated: 2026-04-08
status: active
author: friday
tags: [index, navigation]
---

# Index de la documentation ulk

> Genere le 2026-03-25 par Friday (09) · MAJ 2026-04-08 (correction des chemins après détection de drift)

---

## Reverse Documentation (docs/)

> Generee par Strange (16) le 2026-03-25 — analyse code-first du projet ulk
> Note : ces fichiers sont à la racine de `docs/`, pas dans un sous-dossier `rewrite/`.

| # | Document | Type | Description |
|---|----------|------|-------------|
| 00 | [Index](../00-index-2026-03-25.md) | meta | Meta-index, methodologie, ecarts detectes |
| 01 | [Cahier des charges](../01-cahier-des-charges-2026-03-25.md) | spec | Specifications fonctionnelles et techniques reconstituees |
| 02 | [Doc technique](../02-doc-technique-2026-03-25.md) | guide | Architecture, modules, stack, flux de donnees |
| 03 | [Guide utilisateur](../03-doc-utilisateur-2026-03-25.md) | guide | Installation, fonctionnalites, depannage |
| 04 | [User Stories](../04-user-stories-2026-03-25.md) | spec | 24 user stories, 12 epics, matrice de couverture |
| 05 | [Glossaire](../05-glossaire-2026-03-25.md) | guide | Termes metier, techniques, abreviations |
| 06 | [Architecture](../06-architecture-2026-03-25.md) | adr | 10 ADR reconstitues, diagrammes, composants |

## Spécification & Tâches

| Document | Description |
|----------|-------------|
| [spec.md](../spec.md) | Spécification maître du projet ulk |
| [todo.md](../todo.md) | Liste de tâches Kanban (Monoboard) |

## Meta (docs/00-meta/)

| Document | Description |
|----------|-------------|
| [conventions.md](conventions.md) | Conventions de documentation (frontmatter, nommage, workflow) |
| [index.md](index.md) | Ce fichier |

## Analyses

| Document | Description |
|----------|-------------|
| [analysis/update-ulk-2026-04.md](../analysis/update-ulk-2026-04.md) | Mise à jour ulk 2026-04 |

## Knowledge Vault (si initialisé)

| Document | Description |
|----------|-------------|
| [_memory/00-MOC.md](../_memory/00-MOC.md) | Map of Content du vault de mémoire Claude |

> Le dossier `_memory/` est créé automatiquement par `lovecraft memory capture` quand un fichier `MEMORY.md` existe à la racine du projet. Voir `agents/_shared/memory-protocol.md`.

---

## Note sur les drifts historiques

Les versions antérieures de cet index référençaient de nombreux documents
(`analyse-coherence.md`, `boris-bible/`, `tokens.md`, etc.) qui n'existent plus
dans le repo. L'index a été nettoyé le 2026-04-08 pour ne refléter que les
documents réellement présents. Si tu trouves d'anciennes références, elles sont
probablement dans l'historique git.
