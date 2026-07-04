---
title: "`task-runner` — adaptation de task-runner (04)"
type: spec
status: todo
issue: 266
assigned: Mathieu Drouet
description: Skill Hermes qui lit un backlog de tâches depuis une note vault (frontmatter), exécute tâche par tâche, marque l'avancement in-place, et déclenche checkpoint après chaque tâche complétée. GAP HISTORIQUE #1 — pas d'équivalent Hermes avant cette card.
created: 2026-06-28
edited: 2026-06-28
links:
  - docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md
  - docs/research/transposition-ulk-hermes-2026-06-28.md
priority: high
effort: M
tags: [hermes, ulk, transposition, skill, task-runner, todo, execution]
---

# `task-runner` — adaptation de task-runner (04)

**Épic** : [Adaptation ULK → Hermes](docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md) · **Priorité** : P0
**Source ULK** : task-runner (04) · **Cible Hermes** : skill `task-runner` (`skills/software-development/task-runner/SKILL.md`)

Task-runner (04) est l'agent ULK qui exécute les tâches depuis `docs/todo.md` (kanban Obsidian), les marque progressivement et commit après chaque batch. C'est le GAP HISTORIQUE #1 de Hermes : aucune skill existante ne fait ça. Sans task-runner, Hermes peut planifier mais pas exécuter de façon tracée. Critique pour Mathieu qui gère projets photo, dev Swift et product dans le même vault.

## Ce qui se transpose proprement
- La lecture du backlog depuis un fichier Markdown avec frontmatter map directement sur les notes vault Hermes
- La notion de "une tâche à la fois avec marquage d'avancement" est compatible avec l'approche stateful Hermes
- Le déclenchement de checkpoint après tâche complétée se câble via delegate_task(checkpoint)
- La génération d'un rapport de progression s'écrit dans une note vault dédiée

## Adaptation Hermes
Esquisse du `SKILL.md` :
```yaml
---
name: task-runner
description: "Lit un backlog de tâches dans une note vault (frontmatter tasks[]), exécute séquentiellement, met à jour le statut in-place, déclenche checkpoint via delegate_task après chaque tâche. Rapport de progression dans 07_Hermes."
version: 1.0.0
platforms: [linux, macos]
metadata:
  hermes:
    tags: [task-runner, todo, execution, backlog, progression]
    related_skills: [checkpoint, pipeline, orchestrator-router, vault-memory]
---
```
- **delegate_task** : oui — `delegate_task(checkpoint)` après chaque tâche complétée
- **cron** : optionnel — peut être déclenché par cron pour exécution batch nocturne
- **Vault** : oui — lit les tâches depuis une note projet (ex: `01_PROJETS/<projet>/tasks.md`), écrit le rapport dans `07_Hermes/task-runner-log.md`
- **Modèle conseillé** : sonnet — exécution de tâches variées, bon rapport qualité/coût

## Étapes
1. Définir le schéma de note de tâches compatible (frontmatter: tasks[] avec status/title/description/priority)
2. Implémenter la logique de sélection : prochaine tâche `status: todo` par priorité
3. Exécuter la tâche et écrire le résultat en frontmatter (`status: done`, `completed_at`, `output`)
4. Câbler `delegate_task(checkpoint)` après chaque complétion
5. Générer le rapport de progression (tâches faites / total, durée, erreurs) dans `07_Hermes/task-runner-log.md`
6. Gérer les tâches bloquées (`status: blocked`) avec raison loguée et skip propre

## Critères d'acceptation
- [ ] Lit et exécute une liste de 5 tâches de bout en bout sans intervention
- [ ] Le statut de chaque tâche est mis à jour in-place dans la note vault après exécution
- [ ] checkpoint est bien déclenché via delegate_task après chaque tâche (log vérifiable)
- [ ] Les tâches bloquées sont skippées avec raison loguée, pas crashées
- [ ] Le rapport de progression est lisible dans le vault après la session

## Pièges
- Les tâches doivent être atomiques et idempotentes — la skill ne doit pas décomposer des tâches vagues à la volée (ça, c'est le rôle du pipeline)
- Éviter d'exécuter en parallèle par défaut : la séquentialité garantit la cohérence du vault entre tâches
- Ne pas confondre avec la skill `pipeline` : task-runner exécute des tâches discrètes, pipeline orchestre des phases de workflow
- Le delegate_task(checkpoint) alourdit chaque tâche — prévoir un mode `--no-checkpoint` pour les tâches légères
