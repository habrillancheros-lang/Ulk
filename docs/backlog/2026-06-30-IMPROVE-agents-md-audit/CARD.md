---
title: AGENTS.md — Audit et correctifs
type: improve
status: todo
issue: 235
assigned: Mathieu Drouet
created: 2026-06-30
edited: 2026-06-30
description: Corriger les bugs et faiblesses identifiés dans AGENTS.md après audit critique
---

# AGENTS.md — Audit et correctifs

## Contexte

Audit du fichier AGENTS.md (system prompt AIDD) révèle un bug bloquant, une section mémoire mal conçue, et plusieurs tensions dans les règles.

## Problèmes identifiés

### Bug bloquant
- `{current_date}` et `{current_timezone}` dans le header sont des variables non résolues. Fichier statique = affichage littéral des accolades. Nécessite soit une substitution à la build, soit une réécriture sans variables.
- "On the first message of a conversation" est fragile : les modèles ne trackent pas fiablement leur position dans la conversation.

### Memory Management — 3 défauts
1. Bloc `<aidd_project_memory>` vide => `ls` + lecture de tous les fichiers à chaque session, sans limite de taille ni de nombre
2. `ls -1tr` = oldest first. Pour de la mémoire contextuelle, newest first (`ls -1t`) est plus pertinent
3. "external/\* when user asks" vs "internal/\* when task needs it" : distinction non définie dans le fichier

### Tensions non résolues dans les règles
- "When unsure say 'I don't know'" + "Solve your own issues first" : ordre de priorité manquant
- "Touch only what the task needs" + "leave the code cleaner" : scope creep déguisé sans périmètre défini
- "Expensive task: ask one sharp question" : "expensive" non défini (tokens ? temps ? risque ?)

### Ce qui manque
- Pas de requirement test/vérification avant de ship
- "Name by intention, not mechanism" : bon principe mais inutilisable sans exemple
- Pas de règle de résolution de conflit entre sections

## Critères d'acceptation

- [ ] Variables `{current_date}` et `{current_timezone}` remplacées ou système de substitution documenté
- [ ] Memory Management : limite de fichiers, tri newest-first, définition external/internal
- [ ] Ordre de priorité explicite : "try first, escalate if blocked after X"
- [ ] "Leave cleaner" restreint à "dans le périmètre direct du changement"
- [ ] "Expensive" défini (ex: > 30min estimé, ou modification > 5 fichiers)
- [ ] Un exemple concret ajouté à "Name by intention, not mechanism"
- [ ] Règle ajoutée : vérifier/tester avant de ship

## Ce qui est bon (à conserver)

- Anti-sycophancy avec exemples concrets
- "Answer first: result before reason"
- "Evidence over assertion"
- "Fan out independent subtasks to parallel subagents"
- "Before adding any rule, check whether an existing one covers it"
- Exception prose pour actions irréversibles
