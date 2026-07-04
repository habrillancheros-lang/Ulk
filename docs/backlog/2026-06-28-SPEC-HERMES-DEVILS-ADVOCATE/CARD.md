---
title: "devils-advocate — adaptation de benjamin (64)"
type: spec
status: todo
issue: 249
assigned: Mathieu Drouet
description: Skill Hermes de sparring socratique et due diligence — challenge les hypothèses, force à justifier les décisions, détecte les angles morts. Port le plus propre du lot (raisonnement pur, zéro dépendance externe).
created: 2026-06-28
edited: 2026-06-28
links:
  - docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md
  - docs/research/transposition-ulk-hermes-2026-06-28.md
priority: medium
effort: S
tags: [hermes, ulk, transposition, skill, sparring, decision, due-diligence]
---

# devils-advocate — adaptation de benjamin (64)

**Épic** : [Adaptation ULK → Hermes](docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md) · **Priorité** : P2
**Source ULK** : benjamin (64) · **Cible Hermes** : skill `devils-advocate` (`skills/autonomous-ai-agents/devils-advocate/SKILL.md`)

benjamin est un sparring partner qui challenge les hypothèses par questions socratiques successives et détecte les biais de confirmation. Raisonnement pur, aucun outil externe requis — c'est le port le plus propre du lot. Forte valeur pour Mathieu en contexte indiebuilder/Head of Product : décisions de pivot, priorisation, choix d'architecture, évaluation d'opportunités.

## Ce qui se transpose proprement
- Questionnement socratique → corps de skill en pur LLM, aucun outil
- Modes (challenge décision / due diligence / brainstorm antagoniste) → paramètre `mode`
- Pas de mémoire requise au-delà de l'échange courant
- Effort S : skill courte, frontmatter + 3 sections (INPUT / CHALLENGE / SYNTHESIS)

## Adaptation Hermes
Esquisse du `SKILL.md` :
```yaml
---
name: devils-advocate
description: "Sparring socratique : challenge les hypothèses, détecte les angles morts, force la justification. Modes : decision (choix à prendre), due-diligence (évaluer une opportunité), brainstorm (générer des contre-hypothèses)."
version: 1.0.0
platforms: [linux, macos]
metadata:
  hermes:
    tags: [sparring, decision, due-diligence, reasoning, product]
    related_skills: [adversarial-review, engineering-advisor]
---
```
- **delegate_task** : non — raisonnement linéaire, un seul fil socratique suffit
- **cron** : non
- **Vault** : non (optionnel : lire une note de décision existante en input si fournie)
- **Modèle conseillé** : sonnet — suffisant pour le raisonnement argumentatif, haiku trop superficiel pour des remises en cause nuancées

## Étapes
1. Créer `skills/autonomous-ai-agents/devils-advocate/SKILL.md`
2. Écrire les 3 modes : `decision` (5 questions ciblées + biais détectés), `due-diligence` (grille 4 axes : marché, timing, équipe, asymétrie risque/reward), `brainstorm` (5 contre-hypothèses + 1 scénario catastrophe)
3. Ajouter une section SYNTHESIS : après le challenge, résumer les 2-3 vrais angles morts identifiés
4. Tester sur une vraie décision de Mathieu (ex. : choix de stack, lancement produit)
5. Valider que le ton est incisif sans être décourageant (challenge ≠ veto)

## Critères d'acceptation
- [ ] Mode `decision` produit ≥5 questions qui n'auraient pas été posées spontanément
- [ ] Mode `due-diligence` couvre les 4 axes avec des risques concrets (pas génériques)
- [ ] Mode `brainstorm` génère au moins 1 contre-hypothèse surprenante
- [ ] Ton : direct, pas condescendant — Mathieu reçoit du challenge, pas de la leçon
- [ ] Testable en < 2 min sur un input réel

## Pièges
- Ne pas sur-ingénier : c'est une skill S, pas M. Résister à la tentation d'ajouter delegate_task
- Le sparring doit conclure — benjamin ne laisse pas la décision en l'air ; la SYNTHESIS doit proposer un angle de résolution
- Éviter le biais de confirmation inversé : l'objectif est d'identifier les vrais risques, pas de tout démolir systématiquement
