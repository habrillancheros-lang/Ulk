---
title: "adversarial-review — adaptation de harper (38) + harvey (jury)"
type: spec
status: todo
issue: 268
assigned: Mathieu Drouet
description: Skill Hermes qui spawn ≥2 sous-agents concurrents via delegate_task pour challenger un livrable — mode réfutation ou jury 2 juges indépendants. Fusion harper + harvey en une seule skill.
created: 2026-06-28
edited: 2026-06-28
links:
  - docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md
  - docs/research/transposition-ulk-hermes-2026-06-28.md
priority: medium
effort: M
tags: [hermes, ulk, transposition, skill, review, adversarial, jury]
---

# adversarial-review — adaptation de harper (38) + harvey (jury)

**Épic** : [Adaptation ULK → Hermes](docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md) · **Priorité** : P2
**Source ULK** : harper (38) + harvey (jury 2 juges) · **Cible Hermes** : skill `adversarial-review` (`skills/software-development/adversarial-review/SKILL.md`)

harper réfute un plan/code en cherchant activement ce qui ne va pas. harvey orchestre deux juges indépendants qui scorent le même livrable puis synthétisent. Les deux convergent vers un même pattern Hermes : lancer ≥2 sous-agents en parallèle avec des perspectives antagonistes, puis agréger. C'est l'usage canonique de `delegate_task` — la fusion est naturelle.

## Ce qui se transpose proprement
- Concurrence des points de vue → `delegate_task` parallèle ≥2 sous-agents
- Persona antagoniste (harper) + grille de scoring (harvey) → paramètre `mode: refute|jury`
- Synthèse finale après agrégation des verdicts → corps principal de la skill
- Pas de dépendance vault ni de scheduling

## Adaptation Hermes
Esquisse du `SKILL.md` :
```yaml
---
name: adversarial-review
description: "Review adversariale d'un livrable : mode refute (≥2 réfutants concurrents) ou jury (2 juges indépendants qui scorent puis synthétisent). Usage canonique de delegate_task."
version: 1.0.0
platforms: [linux, macos]
metadata:
  hermes:
    tags: [review, adversarial, jury, delegate, quality]
    related_skills: [devils-advocate, engineering-advisor]
---
```
- **delegate_task** : OUI — cœur de la skill. Sous-tâches parallèles : `agent_a: "réfute/juge le livrable sous angle X"` + `agent_b: "réfute/juge le livrable sous angle Y"`. Agrégation en fin de skill.
- **cron** : non
- **Vault** : non (lecture du livrable en input, pas d'écriture vault)
- **Modèle conseillé** : sonnet — bon rapport qualité/coût pour des revues argumentatives structurées

## Étapes
1. Créer `skills/software-development/adversarial-review/SKILL.md` avec le frontmatter ci-dessus
2. Écrire le corps : section INPUT (livrable + mode), section DELEGATE (2 sous-tâches parallèles), section SYNTHESIS (agréger verdicts, verdict final)
3. Définir la grille de scoring pour le mode `jury` (clarté, robustesse, risques, score /10)
4. Tester mode `refute` sur une spec courte, puis mode `jury` sur un PR summary
5. Valider que `delegate_task` lance bien les 2 agents en parallèle et que la synthèse est cohérente

## Critères d'acceptation
- [ ] `delegate_task` lance ≥2 sous-agents en parallèle sans attendre le premier pour lancer le second
- [ ] Mode `refute` : chaque agent cherche activement à invalider, pas à nuancer
- [ ] Mode `jury` : score /10 par dimension + verdict consolidé
- [ ] Synthèse finale intègre les deux verdicts et tranche
- [ ] Test sur une spec réelle de Mathieu validé

## Pièges
- Ne pas confondre "nuancer" et "réfuter" — harper est brutal, pas poli ; le prompt des sous-agents doit l'être aussi
- delegate_task attend tous les résultats avant la synthèse — s'assurer que les deux sous-tâches ont des prompts indépendants (pas de référence croisée)
- Fusionner harvey + harper sans perdre la grille de scoring de harvey (qui est la valeur ajoutée vs une simple contre-lecture)
