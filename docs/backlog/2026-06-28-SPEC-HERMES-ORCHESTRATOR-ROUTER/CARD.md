---
title: "`orchestrator-router` — adaptation de bruce (25) + blackemperor (18)"
type: spec
status: todo
issue: 248
assigned: Mathieu Drouet
description: Skill Hermes qui détecte l'intention d'une requête et route vers le bon bundle de skills, avec les 5 modes de blackemperor (audit/legacy/release/review/ship) comme presets préconfigurés. Remplace l'interface interactive par une détection autonome.
created: 2026-06-28
edited: 2026-06-28
links:
  - docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md
  - docs/research/transposition-ulk-hermes-2026-06-28.md
priority: high
effort: L
tags: [hermes, ulk, transposition, skill, router, orchestration, intent]
---

# `orchestrator-router` — adaptation de bruce (25) + blackemperor (18)

**Épic** : [Adaptation ULK → Hermes](docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md) · **Priorité** : P0
**Source ULK** : bruce (25) + blackemperor (18) · **Cible Hermes** : skill `orchestrator-router` (`skills/autonomous-ai-agents/orchestrator-router/SKILL.md`)

Bruce (25) est le point d'entrée universel d'ULK : il auto-détecte l'état du projet via godspeed et orchestre les agents. Blackemperor (18) ajoute 5 modes nommés (audit, legacy, release, review, ship) qui préconfigurent l'orchestration. Dans Hermes, la combinaison donne un routeur autonome : pas de menu interactif, juste une détection d'intention depuis le contexte (note vault, prompt, cron trigger) et une sélection du preset approprié qui lance le bon pipeline via delegate_task.

## Ce qui se transpose proprement
- Les 5 modes de blackemperor deviennent 5 presets YAML dans la config du routeur
- La détection auto d'état de bruce (godspeed) se traduit en lecture des métadonnées du vault (frontmatter notes projet, derniers commits, état pipeline)
- La logique "charge le bon bundle" map directement sur delegate_task avec une liste de skills
- Le concept "point d'entrée unique" est encore plus pertinent pour Hermes autonome (pas d'humain pour choisir)

## Adaptation Hermes
Esquisse du `SKILL.md` :
```yaml
---
name: orchestrator-router
description: "Détecte l'intention (audit/legacy/release/review/ship ou intent libre) et route vers le bundle de skills approprié via delegate_task. Presets issus de blackemperor (18). Premier point d'entrée pour tout workflow Hermes."
version: 1.0.0
platforms: [linux, macos]
metadata:
  hermes:
    tags: [router, orchestration, intent, dispatcher, presets]
    related_skills: [pipeline, task-runner, checkpoint, vault-memory]
---
```
- **delegate_task** : oui — dispatch central vers les bundles de skills selon le preset détecté
- **cron** : non — invoqué par cron natif ou par d'autres skills, mais n'est pas lui-même cron
- **Vault** : oui — lit `07_Hermes/router-presets.md` (config des 5 presets + bundles) et `07_Hermes/project-state.md` pour la détection d'état
- **Modèle conseillé** : sonnet — détection d'intention + dispatch, pas de raisonnement lourd

## Étapes
1. Définir les 5 presets en YAML dans `07_Hermes/router-presets.md` (mode → bundle de skills → pipeline)
2. Implémenter la détection d'intention : mots-clés dans le prompt > frontmatter note courante > état projet > fallback audit
3. Câbler le dispatch via delegate_task vers le pipeline correspondant
4. Ajouter un mode `intent-libre` : si aucun preset ne match, synthétise un bundle ad hoc
5. Gérer le log de décision dans `07_Hermes/router-log.md` (intent détecté, preset choisi, timestamp)
6. Tester les 5 presets + le fallback

## Critères d'acceptation
- [ ] Les 5 presets de blackemperor sont reproduits et fonctionnels
- [ ] La détection d'intention correcte sur 10 prompts de test variés (≥ 8/10)
- [ ] Le dispatch vers pipeline s'effectue via delegate_task sans intervention humaine
- [ ] Le log de décision est écrit dans le vault après chaque routing
- [ ] En l'absence d'intention claire, le preset `audit` est appliqué par défaut (safe)

## Pièges
- Ne pas reproduire le menu interactif de bruce : Hermes est autonome, la détection doit être déterministe
- Éviter une détection trop sensible aux mots-clés — privilégier le contexte vault (frontmatter projet) sur le texte libre
- Le preset `ship` est le plus risqué (déploiements) : ajouter une gate de vérification avant delegate_task
- Les presets doivent être configurables par Mathieu sans toucher au code de la skill (tout dans `router-presets.md`)
