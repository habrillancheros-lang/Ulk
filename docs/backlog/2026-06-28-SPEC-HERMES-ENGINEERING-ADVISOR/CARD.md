---
title: "engineering-advisor — adaptation de tony (50)"
type: spec
status: todo
issue: 250
assigned: Mathieu Drouet
description: Skill Hermes qui analyse un brief ou un codebase existant et recommande stack + architecture via questionnaire structuré, puis délègue la rédaction de spec à une sous-tâche.
created: 2026-06-28
edited: 2026-06-28
links:
  - docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md
  - docs/research/transposition-ulk-hermes-2026-06-28.md
priority: medium
effort: M
tags: [hermes, ulk, transposition, skill, stack, architecture, advisor]
---

# engineering-advisor — adaptation de tony (50)

**Épic** : [Adaptation ULK → Hermes](docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md) · **Priorité** : P2
**Source ULK** : tony (50) · **Cible Hermes** : skill `engineering-advisor` (`skills/software-development/engineering-advisor/SKILL.md`)

tony orchestre un questionnaire structuré (from-scratch ou audit/migration), recommande stack et architecture, puis passe la main à shuri pour la spec. Dans Hermes, ce handoff vers la spec devient une `delegate_task` vers une sous-tâche de rédaction. tony mémorise les stacks préférées de Mathieu — dans Hermes, ce contexte vit dans le vault (note `engineering-preferences.md`).

## Ce qui se transpose proprement
- Questionnaire structuré (2 modes) → corps de skill, pur LLM
- Recommandation stack argumentée → section DECISION avec trade-offs
- Handoff vers spec writer → `delegate_task` vers une sous-tâche `spec-draft`
- Mémoire stacks préférées → lecture note vault optionnelle en INPUT

## Adaptation Hermes
Esquisse du `SKILL.md` :
```yaml
---
name: engineering-advisor
description: "Recommande stack et architecture via questionnaire (mode from-scratch ou audit/migration). Délègue la rédaction de spec via delegate_task. Lit les préférences stack depuis le vault si disponibles."
version: 1.0.0
platforms: [linux, macos]
metadata:
  hermes:
    tags: [stack, architecture, advisor, questionnaire, spec]
    related_skills: [devils-advocate, adversarial-review, apple-dev]
---
```
- **delegate_task** : OUI — après la recommandation, déléguer `spec-draft` avec le contexte stack+contraintes pour produire un document de spec structuré
- **cron** : non
- **Vault** : OUI (lecture) — lire `engineering-preferences.md` si présent (stacks favorites, contraintes récurrentes de Mathieu) pour personnaliser les recommandations sans re-poser les mêmes questions
- **Modèle conseillé** : sonnet — questionnaire + raisonnement trade-offs ; opus uniquement si le projet est très complexe (migration legacy, contraintes réglementaires)

## Étapes
1. Créer `skills/software-development/engineering-advisor/SKILL.md`
2. Écrire le questionnaire mode `from-scratch` (7 questions : domaine, scale cible, équipe, contraintes budget/hosting, timeline, intégrations clés, préférences tech)
3. Écrire le questionnaire mode `audit` (5 questions : stack actuelle, douleurs, objectif migration, budget refacto, contraintes de migration)
4. Section DECISION : stack recommandée + 2 alternatives + matrice trade-offs (complexité / coût / time-to-market / maintenabilité)
5. `delegate_task` vers sous-tâche `spec-draft` : passer la décision + contexte en input
6. Créer note vault `engineering-preferences.md` (template vide, à remplir par Mathieu au fil des sessions)
7. Tester sur un brief réel (from-scratch) et une migration réelle (audit)

## Critères d'acceptation
- [ ] Questionnaire `from-scratch` : ≤7 questions, chacune avec exemples de réponses
- [ ] Questionnaire `audit` : couvre la douleur actuelle ET l'objectif, pas seulement le code
- [ ] Matrice trade-offs lisible (tableau 3 colonnes max)
- [ ] `delegate_task` spec-draft produit un document utilisable sans édition manuelle
- [ ] Lecture vault `engineering-preferences.md` évite de re-poser les questions récurrentes (Swift côté Apple, Cloudflare Workers pour les edges, etc.)

## Pièges
- tony a une mémoire persistante des stacks choisies — dans Hermes, si le vault n'est pas lu en INPUT, on perd ce contexte. Rendre la lecture vault explicite, pas optionnelle.
- Ne pas dupliquer la logique de spec-draft dans la skill principale : la délégation doit être propre (input bien défini, output structuré)
- Le mode `audit` est souvent sous-utilisé — s'assurer que le questionnaire pousse sur les douleurs ressenties, pas seulement sur le stack technique
