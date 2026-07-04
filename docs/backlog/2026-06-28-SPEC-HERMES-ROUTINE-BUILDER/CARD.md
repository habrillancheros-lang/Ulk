---
title: "Routine-Builder — adaptation de routine (53)"
type: spec
status: todo
issue: 262
assigned: Mathieu Drouet
description: Skill Hermes qui convertit n'importe quelle skill en cronjob Hermes. Port quasi gratuit car le cron est natif dans Hermes — quick win P1.
created: 2026-06-28
edited: 2026-06-28
links:
  - docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md
  - docs/research/transposition-ulk-hermes-2026-06-28.md
priority: high
effort: S
tags: [hermes, ulk, transposition, skill, cron, routine, schedule]
---

# Routine-Builder — adaptation de routine (53)

**Épic** : [Adaptation ULK → Hermes](docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md) · **Priorité** : P1
**Source ULK** : routine (53) · **Cible Hermes** : skill `routine-builder` (`skills/autonomous-ai-agents/routine-builder/SKILL.md`)

Routine (53) dans ULK configure des agents récurrents via `/schedule` (cron cloud Anthropic). Chez Hermes, le cron est **natif** au runtime — pas besoin d'un mécanisme externe. Cette skill est donc un port quasi gratuit : elle consiste à générer la configuration cron Hermes à partir d'une description en langage naturel ("tous les lundis à 9h, lance `project-audit` sur `04_DEV/mdr-vault`") et à l'écrire dans `07_Hermes/routines/`. C'est le **quick win** du lot 2 : effort S, valeur maximale (toutes les skills du lot bénéficient du cron).

## Ce qui se transpose proprement
- La logique "quelle skill, quand, sur quel scope" est identique ULK → Hermes
- Le langage naturel → cron expression est trivial pour sonnet
- Les triggers recommandés ULK (godspeed weekly, sargeras monthly, 2b3 daily) se mappent directement sur les skills Hermes équivalentes
- Le fichier de config cron dans `07_Hermes/routines/` sert de source de vérité lisible par l'humain

## Adaptation Hermes
Esquisse du `SKILL.md` :
```yaml
---
name: routine-builder
description: "Convertit une description en langage naturel en configuration cron Hermes et l'écrit dans 07_Hermes/routines/."
version: 1.0.0
platforms: [linux, macos]
metadata:
  hermes:
    tags: [cron, routine, schedule, automation, recurring]
    related_skills: [diagnostic, project-audit, spec-writer, vps-pipeline]
---
```
- **delegate_task** : non — la skill génère la config, c'est le runtime Hermes qui exécute
- **cron** : c'est le sujet de la skill elle-même ; la skill elle-même peut être appelée en cron pour auditer et nettoyer les routines obsolètes
- **Vault** : écriture dans `07_Hermes/routines/<nom>.yaml` + index dans `07_Hermes/routines/README.md`
- **Modèle conseillé** : haiku — conversion langage naturel → cron expression + écriture fichier, pas de raisonnement complexe

## Étapes
1. Écrire `skills/autonomous-ai-agents/routine-builder/SKILL.md`
2. Définir le format de config cron Hermes (schema YAML : `name`, `skill`, `schedule`, `scope`, `params`)
3. Implémenter le parser langage naturel → cron expression (exemples : "tous les lundis" → `0 9 * * 1`)
4. Générer `07_Hermes/routines/<nom>.yaml` + mettre à jour l'index `README.md`
5. Ajouter une commande `list` (affiche les routines actives) et `disable` (commente la routine sans supprimer)
6. Pré-configurer les 4 routines recommandées ULK : `diagnostic` weekly, `project-audit` monthly, `spec-writer` on-demand, `vps-pipeline` daily

## Critères d'acceptation
- [ ] Un brief en langage naturel génère une config YAML valide et exploitable par le runtime Hermes
- [ ] Les 4 routines recommandées sont pré-configurées et documentées dans l'index
- [ ] La commande `list` affiche les routines actives avec leur prochaine exécution prévue
- [ ] La commande `disable` est non-destructive (commente, n'efface pas)
- [ ] Le format YAML est versionné (champ `version:` dans le schema) pour éviter la dérive

## Pièges
- La skill la plus simple du lot, mais critique : si la config cron est malformée, toutes les autres skills automatisées tombent
- Ne pas implémenter de logique de déduplication des crons avant d'avoir le schema final — attendre que `project-audit` et `vps-pipeline` soient stables
- Les expressions cron "humaines" ambiguës ("deux fois par semaine") doivent déclencher une demande de clarification, pas une inférence silencieuse
