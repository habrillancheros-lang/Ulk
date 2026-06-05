---
title: Audit amplificateur/compensateur du roster (95 agents + skills)
type: task
status: todo
priority: high
assigned: Mathieu Drouet
created: 2026-06-05
edited: 2026-06-05
source: "Olivier Wulveryck — See, Act, Correct: three levers for working with a code agent (2026-06-04)"
related: framework/agents/_shared/model-policy.md, framework/agents/registry.json, sargeras (45)
description: Classer chaque agent et skill ulk sur l'axe amplificateur vs compensateur (« plus ou moins utile quand le modèle sera 2× plus intelligent ? ») afin d'identifier et planifier la sortie de la dette transitoire — l'échafaudage qui compense les limites actuelles du modèle plutôt que d'amplifier ses capacités.
---

# Audit amplificateur/compensateur du roster

## Contexte

L'article *See, Act, Correct* (O. Wulveryck, 2026-06-04 — issu du talk « Beyond the Basics with Claude Code », Daisy Holman) introduit, en plus du triptyque **SEE / ACT / CORRECT**, un second axe **indépendant** du spectre déclaratif/programmatique : la **durabilité** d'un outil face à l'amélioration du modèle.

| | **Compensateur** (perd de la valeur quand le modèle s'améliore) | **Amplificateur** (gagne de la valeur quand le modèle s'améliore) |
|---|---|---|
| **Déclaratif** | Instruction de 200 lignes listant les fichiers interdits | Description des invariants architecturaux ; ADR injectés en contexte |
| **Programmatique** | Hook forçant un formatage que le futur modèle comprendra nativement | Pre-commit qui lance les tests et ré-injecte les échecs ; scanner sécu qui surface des findings |

> **La question canonique** : *« Sera-t-il plus utile ou inutile quand le modèle sera 2× plus intelligent ? »*
> Réponse « moins utile » → dette transitoire. Réponse « plus utile » → avantage durable.

Ulk = **95 agents + dizaines de skills + bundles CLI**. Une part non négligeable est **compensatoire** : compression télégraphique (`caveman`), `token-efficient`, orchestration verbeuse, prompts d'échafaudage qui contournent le coût/la lenteur/les oublis du modèle. L'article démontre que ces investissements deviennent des béquilles inutiles (cf. les frameworks de query-chaining de 2023 rendus obsolètes par les fenêtres 200K+).

> **Preuve interne que le phénomène nous concerne déjà** : `model-policy.md` a *dû* abaisser le défaut d'effort (Opus 4.7 `xhigh` → 4.8 `high`) — le modèle absorbe l'échafaudage. Aucun audit ulk ne classe aujourd'hui ses propres agents sur cet axe.

## Pourquoi cette tâche

| Question | Réponse |
|----------|---------|
| **Pourquoi maintenant ?** | Chaque génération de modèle érode la valeur des agents compensateurs. Plus on tarde, plus on maintient (et on duplique) de la dette transitoire. Le coût de maintenance d'un roster de 95 agents est réel (cf. matrice Control/Integration de l'article : « chaque boucle construite est une boucle à maintenir »). |
| **Quels risques ?** | (1) Faux positifs : taguer « compensateur » un agent dont la valeur est en réalité l'orchestration (amplificateur). Mitigation : grille explicite + double lecture. (2) Suppression prématurée d'un agent encore utile sur les modèles que les utilisateurs font tourner réellement (Sonnet/Haiku). → l'audit **classe et planifie**, il ne supprime pas dans la même passe. |
| **Impact aval ?** | Roster plus net, moins de tokens de routage, onboarding simplifié, et une **politique de sunset** explicite pour la dette transitoire. Alimente `model-policy.md` et la doc de positionnement. |

## Grille de classification (référence)

Pour chaque agent/skill, deux dimensions :

1. **Position amplificateur ↔ compensateur** (échelle −2 … +2)
   - `+2` amplificateur fort : exploite une capacité que le modèle fait *mieux* en s'améliorant (planification, arbitrage, jugement, vérification structurée). Ex. attendus : `verify` (65), `harvey` (73), `ed209` (52), `sentinel`.
   - `0` neutre / mixte.
   - `−2` compensateur fort : contourne une limite actuelle (tokens, oubli, format). Candidats à examiner : `caveman-output`, `token-efficient`, `caveman-shrink`, parties d'orchestration verbeuse.
2. **Axe déclaratif ↔ programmatique** (pour situer le type de dette).

Sortie : un quadrant par item + verdict `KEEP` / `WATCH` / `SUNSET-CANDIDATE`.

## Spec d'audit

### Phase 1 — Inventaire scoré
- Parcourir `framework/agents/registry.json` (95 agents) + skills internes (`framework/community-skills/**/SKILL.md`, `framework/cheatheet/skills/`).
- Pour chacun : raison d'être en une ligne → réponse à la question canonique → score amplificateur (−2…+2) + axe déclaratif/programmatique + verdict.
- Output : `docs/audits/agent-amplifier-<timestamp>.md` (table triée du plus compensateur au plus amplificateur).

### Phase 2 — Cluster & politique
- Regrouper les `SUNSET-CANDIDATE` et `WATCH`.
- Pour chaque cluster compensateur : noter la **condition d'invalidation** (« à retirer quand le modèle X fait Y nativement ») — l'article insiste : un cadre robuste a des conditions d'invalidation explicites.
- Décider : retrait, fusion, ou conservation gated par modèle (utile sur Haiku/Sonnet, inutile sur Opus).

### Phase 3 — Câblage
- Ajouter une section « Amplificateur vs compensateur » à `framework/agents/_shared/model-policy.md` avec la grille + les conditions d'invalidation.
- Tag optionnel dans le frontmatter agent : `durability: amplifier|compensatory|mixed`.
- Hint d'invocation : `sargeras` (45) peut consommer cette grille comme 11e axe d'audit.

## Critères d'acceptation

- [ ] Rapport `docs/audits/agent-amplifier-<timestamp>.md` couvrant 100% des agents du registry + skills internes ulk-authored
- [ ] Chaque item a : score −2…+2, axe déclaratif/programmatique, verdict KEEP/WATCH/SUNSET-CANDIDATE
- [ ] Liste des SUNSET-CANDIDATE avec condition d'invalidation explicite
- [ ] Section « Amplificateur vs compensateur » ajoutée à `model-policy.md`
- [ ] (Optionnel) frontmatter `durability:` sur les 10 agents les plus clairement classés

## Agents impliqués

| Agent | Rôle |
|-------|------|
| **sargeras (45)** | Maître d'œuvre — l'audit s'intègre naturellement à sa logique multi-axes |
| **rodin (46)** sparring | Challenger les classements limites (éviter le biais « tout garder ») |
| **shuri (01)** mode=sync | MAJ `model-policy.md` + propagation registry |
| **2b3 (08)** | Checkpoint + commit par lot |

## Estimation effort

- Phase 1 (inventaire scoré) : 2-3h (peut être splitté par dossier d'agents)
- Phase 2 (politique) : 1h
- Phase 3 (câblage doc) : 1h

**Total : ~4-5h**, splittable par lot d'agents.

## Notes

> Le piège n'est pas de surcompenser — c'est de surcompenser **sans le savoir**. La valeur de cet audit n'est pas la suppression immédiate (risquée : nos utilisateurs tournent aussi sur Sonnet/Haiku où la compensation reste utile) mais la **visibilité** : savoir lesquels de nos 95 agents sont une dette qui s'amortit toute seule à mesure que le modèle progresse.

## Changelog

- 2026-06-05 · claude · création depuis lecture de l'article See/Act/Correct (axe amplificateur/compensateur)
