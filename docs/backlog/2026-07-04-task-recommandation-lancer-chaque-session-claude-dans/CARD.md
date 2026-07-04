---
title: "Recommandation : lancer chaque session Claude dans son propre worktree"
type: task
status: todo
created: 2026-07-04
edited: 2026-07-04
issue: 228
description: "Carte générée depuis GH issue #228."
priority: P2
effort: M
tags: [ulk]
---

# Recommandation : lancer chaque session Claude dans son propre worktree

## Contexte

Généré automatiquement depuis [#228]() par `sync-issues.sh`.

## Contexte
Collision constatée entre sessions Claude lancées sur un même repo. Quand plusieurs sessions agissent sur la même copie de travail, elles interfèrent entre elles (modifications concurrentes, conflits).

## Recommandation
Lancer chaque session Claude sur ce repo dans son propre **worktree git** — c'est précisément à cela que les worktrees servent, et ça évite ce type de collision.

Chaque worktree isole :
- Le répertoire de travail
- La branche courante
- L'index et les fichiers modifiés

tout en partageant le même dépôt `.git` (pas de double clone, pas de surcoût disque).

## Source
Mathieu — recommandation suite à collision de sessions

## Issue liée
Éventuellement liée à un mécanisme CLI / wrapper qui crée automatiquement un worktree avant de lancer une session Claude.

## Tâches

- [ ] Détailler le périmètre

## Definition of Done

- Issue [#228]() résolue et fermée
