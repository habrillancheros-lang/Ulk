---
title: "`pipeline` — adaptation de bruce (25) + concept pipeline ULK"
type: spec
status: todo
issue: 241
assigned: Mathieu Drouet
description: Skill Hermes qui orchestre l'exécution d'un projet en phases séquentielles DEFINE→PLAN→BUILD→VERIFY→REVIEW→SHIP, chaque phase chargeant un bundle de skills via delegate_task. Adaptation du pipeline structurant de bruce (25) en skill autonome stateful.
created: 2026-06-28
edited: 2026-06-28
links:
  - docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md
  - docs/research/transposition-ulk-hermes-2026-06-28.md
priority: high
effort: L
tags: [hermes, ulk, transposition, skill, pipeline, orchestration, phases]
---

# `pipeline` — adaptation de bruce (25) + concept pipeline ULK

**Épic** : [Adaptation ULK → Hermes](docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md) · **Priorité** : P0
**Source ULK** : bruce (25) + concept DEFINE→PLAN→BUILD→VERIFY→REVIEW→SHIP · **Cible Hermes** : skill `pipeline` (`skills/autonomous-ai-agents/pipeline/SKILL.md`)

Bruce (25) est l'orchestrateur principal d'ULK : il détecte l'état du projet et enchaîne les agents dans le bon ordre selon des phases prédéfinies. Dans Hermes, cette logique devient une skill stateful qui charge des bundles de skills par phase, écrit l'état courant dans `07_Hermes/pipeline-state.md`, et reprend là où elle s'est arrêtée. C'est la colonne vertébrale de tout workflow autonome multi-step pour Mathieu (projets photo, dev, product).

## Ce qui se transpose proprement
- Le découpage en 6 phases est directement mappable à des blocs delegate_task séquentiels
- La notion de "bundle par phase" (ex: DEFINE=[spec-writer, engineering-advisor]) se traduit en liste de skills appelées en parallèle dans chaque phase
- La persistance d'état dans le vault remplace la mémoire de session ULK
- Le concept de "skip si déjà fait" (idempotence par phase) est natif Hermes via frontmatter de la note d'état

## Adaptation Hermes
Esquisse du `SKILL.md` :
```yaml
---
name: pipeline
description: "Orchestre un workflow projet en phases séquentielles (DEFINE→PLAN→BUILD→VERIFY→REVIEW→SHIP), chaque phase chargeant un bundle de skills via delegate_task. État persisté dans 07_Hermes."
version: 1.0.0
platforms: [linux, macos]
metadata:
  hermes:
    tags: [pipeline, orchestration, phases, workflow, autonome]
    related_skills: [orchestrator-router, task-runner, checkpoint, vault-memory]
---
```
- **delegate_task** : oui — chaque phase lance ses skills en parallèle (ex: `delegate_task([spec-writer, engineering-advisor])` pour DEFINE)
- **cron** : non — déclenché à la demande ou par orchestrator-router
- **Vault** : oui — lit la config du pipeline dans `07_Hermes/pipeline-config.md`, écrit l'état courant dans `07_Hermes/pipeline-state.md` (frontmatter: phase_actuelle, phases_completes, erreurs)
- **Modèle conseillé** : sonnet — décisions d'orchestration de complexité moyenne, volume d'appels élevé

## Étapes
1. Définir le schéma de `pipeline-config.md` (frontmatter: project, phases avec leurs bundles de skills)
2. Définir le schéma de `pipeline-state.md` (frontmatter: phase_actuelle, phases_completes[], started_at, updated_at, errors[])
3. Implémenter la logique de lecture config + reprise depuis l'état
4. Câbler les delegate_task pour chaque phase (séquentiel inter-phases, parallèle intra-phase)
5. Écrire les critères de passage de phase (output attendu de chaque skill)
6. Tester sur un projet minimal 3 phases

## Critères d'acceptation
- [ ] Un pipeline DEFINE→BUILD→SHIP s'exécute de bout en bout sans intervention
- [ ] Si interrompu, reprend à la phase suivante non complétée au prochain appel
- [ ] L'état est lisible dans `07_Hermes/pipeline-state.md` après chaque phase
- [ ] Les skills d'une même phase s'exécutent bien en parallèle via delegate_task
- [ ] Les erreurs d'une phase sont loguées sans bloquer les phases suivantes (mode resilient)

## Pièges
- Ne pas confondre la séquentialité inter-phases et le parallélisme intra-phase : deux niveaux distincts
- L'état doit survivre à un crash Hermes (écriture atomique dans le vault avant chaque transition)
- Éviter un pipeline trop générique qui se retrouve à tout faire : laisser orchestrator-router choisir le pipeline adapté
- La reprise "depuis la phase courante" implique que les phases sont idempotentes — vérifier ça pour chaque skill appelée
