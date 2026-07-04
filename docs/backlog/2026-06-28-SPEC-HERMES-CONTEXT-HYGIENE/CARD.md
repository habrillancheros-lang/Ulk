---
title: "Context Hygiene — adaptation de gandalf (34)"
type: spec
status: todo
issue: 261
assigned: Mathieu Drouet
description: Surveille l'usage du contexte dans les sessions Hermes, applique la discipline de session (alerte à 50%, blocage à 80%). Port de gandalf (34) en skill autonome légère.
created: 2026-06-28
edited: 2026-06-28
links:
  - docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md
  - docs/research/transposition-ulk-hermes-2026-06-28.md
priority: medium
effort: S
tags: [hermes, ulk, transposition, skill, context, hygiene, session]
---

# Context Hygiene — adaptation de gandalf (34)

**Épic** : [Adaptation ULK → Hermes](docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md) · **Priorité** : P2
**Source ULK** : gandalf (34) · **Cible Hermes** : skill `context-hygiene` (`skills/autonomous-ai-agents/context-hygiene/SKILL.md`)

Gandalf est le gardien de la santé du contexte dans ULK : haiku léger, il émet un score 0-100, détecte la dérive, et rappelle les 5 règles d'hygiène de session. Hermes n'a pas de sessions continues au sens LLM (pas de fenêtre de contexte glissante visible), mais le concept se transpose : éviter l'accumulation de fichiers temporaires, les boucles de delegate_task non terminées, les vaults trop larges. La skill devient un gardien de l'état opérationnel d'Hermes.

## Ce qui se transpose proprement
- Diagnostic rapide : score 0-100 basé sur des indicateurs observables (fichiers tmp, tasks pendantes, vault size)
- Règles "alerte / bloque" remappées sur seuils Hermes (ex. > 50 tasks pendantes = alerte, > 100 = bloque)
- Rapport haiku minimaliste (format télégraphique, 0 bruit)
- Invocation à la demande ou via cron quotidien

## Adaptation Hermes
Esquisse du `SKILL.md` :
```yaml
---
name: context-hygiene
description: "Audite l'état opérationnel d'Hermes : tasks pendantes, fichiers tmp, vault health. Émet un score 0-100 et des recommandations."
version: 1.0.0
platforms: [linux, macos]
metadata:
  hermes:
    tags: [context, hygiene, session, health, audit]
    related_skills: [github, vault-manager]
---
```
- **delegate_task** : non — skill de diagnostic, s'exécute directement
- **cron** : oui — cron quotidien (ex. `0 9 * * *`) pour un rapport de santé matinal
- **Vault** : lecture — comptage tasks pendantes, fichiers tmp, taille vault `mdr-vault`
- **Modèle conseillé** : haiku — diagnostic léger, 0 besoin de raisonnement complexe

## Étapes
1. Définir les 5 indicateurs Hermes équivalents aux 5 règles ULK (tasks bloquées, tmp non nettoyés, vault size, skills orphelines, crons échoués)
2. Écrire la logique de scoring (seuils configurables en frontmatter)
3. Implémenter le rapport haiku (< 10 lignes, score + top 3 alertes)
4. Ajouter le cron quotidien avec escalade (log vault si score < 50)
5. Tester sur `mdr-vault` réel

## Critères d'acceptation
- [ ] Score 0-100 calculable à partir de l'état du vault et des tasks Hermes
- [ ] Rapport émis en < 5 secondes (haiku)
- [ ] Cron configuré et testé sur schedule quotidien
- [ ] Seuils d'alerte (50%) et de blocage (80%) documentés et testables

## Pièges
- Ne pas tenter de surveiller une "fenêtre de contexte" LLM inexistante côté Hermes — redéfinir les indicateurs sur l'état opérationnel (tasks, vault, logs)
- Éviter les dépendances sur des outils externes non installés (rester sur lecture fichiers vault)

---
