---
title: "Feature: Nettoyage disque automatique (orphaned artifacts, caches, node_modules)"
type: feature
status: todo
assigned: ""
created: 2026-07-05
links:
  - https://github.com/izo/Ulk/issues/284
---

## Description
Utiliser un agent pour libérer de l'espace disque automatiquement — trouver et supprimer les artéfacts orphelins, caches, vieux node_modules, logs de build, etc.

Jusqu'à **178 Go** récupérables selon les retours d'expérience.

## Piste
- Commande `/clean` ou tâche planifiée
- Scan des artéfacts de builds orphelins, caches npm/pip/Docker, vieux node_modules
- Mode dry-run avant suppression

## Source
Mathieu — inspiration 05/07/2026

## Issue GitHub
#284 — https://github.com/izo/Ulk/issues/284
