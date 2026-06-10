---
title: Audit & optimisation des descriptions agents/skills (auto-routing)
type: feature
status: done
priority: high
assigned: Mathieu Drouet
created: 2026-05-06
edited: 2026-05-23
completed: 2026-05-23
source: docs/research/video-skills.md (RamZTmlqXCc, point 5)
related: ULK-CM1 (context-manifest), framework/agents/_shared/discovery-protocol.md
description: Réécriture systématique des descriptions frontmatter de 85 agents + ~30 skills internes pour activer l'auto-routing par Claude (intentions naturelles → bonne skill chargée), sur la base de critères mesurables.
---

# Audit & optimisation des descriptions agents/skills

## Contexte

La vidéo skills (`docs/research/video-skills.md`, ts 07:59) insiste sur **la description comme clé du routage** : c'est elle qui détermine si Claude charge spontanément la bonne skill quand l'utilisateur exprime une intention en langage naturel.

État actuel ulk :
- **85 agents** (`framework/agents/registry.json`) ont tous une `description:` frontmatter
- **~30 skills internes** (`framework/community-skills/**/SKILL.md`, `framework/cheatheet/skills/`) ont aussi leur description
- Ces descriptions ont été écrites au fil de l'eau, **sans grille commune ni A/B test de routage**
- Conséquence : aujourd'hui l'utilisateur tape `bruce` ou `/ulk:agents:agathe` explicitement parce que les descriptions ne se déclenchent pas seules sur les intentions

> **Hypothèse Banner** : 30-50% des descriptions actuelles sont sub-optimales pour le routage automatique (manque de mots-clés trigger, formulation trop générique, pas de scoping verbe d'action, pas d'exclusions explicites).

## Pourquoi cette tâche

| Question Banner | Réponse |
|-----------------|---------|
| **Pourquoi maintenant ?** | Capture immédiate post-vidéo. Plus on tarde, plus on ajoute de descriptions sub-optimales (effet boule de neige : nouveaux agents copient le format des anciens). |
| **Quels risques ?** | Réécriture en aveugle qui casse des descriptions qui marchaient. Mitigation : audit AVANT réécriture, scoring 0-10 par description, garde-fou tests de routing. |
| **Impact aval ?** | Une fois optimisé : Bruce moins sollicité explicitement → utilisateur tape *"audit visuel"* → Claude charge agathe sans passer par Bruce. Économie tokens (Bruce overhead 2-5K) + UX. |

## Critères d'une bonne description (référence)

Tirés des guidelines Anthropic + skill `using-superpowers` + vidéo skills :

1. **Use when** — la description commence par un verbe d'action ou "Use when..." pour scoping clair
2. **Trigger keywords** — contient les 3-5 mots-clés que l'utilisateur emploie spontanément (ex: "audit", "review", "fix CI")
3. **Concrete examples** — formes alternatives (`"audit visuel" / "DA review" / "agathe"`) pour matcher synonymes
4. **Negative scoping (skip)** — quand applicable, indique ce que la skill ne fait PAS (évite faux positifs)
5. **Length** — 80-200 caractères. Trop court = ambigu, trop long = pollue le contexte de routage
6. **Single responsibility** — une seule action par description (pas "audit + fix + sync" en un seul agent)

> Modèle de référence : voir la skill `claude-api` du système — `TRIGGER when: ... SKIP: ...`

## Spec d'audit

### Phase 1 — Inventaire (script)

Créer `framework/tools/description-audit.py` qui :
- Liste tous les agents `framework/agents/**/*.md` + skills `framework/community-skills/**/SKILL.md`
- Extrait le frontmatter `description:` de chacun
- Calcule un score 0-10 selon les 6 critères
- Output : `docs/audits/agent-descriptions-<timestamp>.md` (markdown table triée par score)

Heuristiques de scoring proposées :
| Critère | Détection | Points |
|---------|-----------|--------|
| Verbe d'action initial | regex `^(Use|Lance|Audit|Génère|Analyse|...)` | 2 |
| Mots-clés trigger (≥3) | présence dans une whitelist par catégorie | 2 |
| Synonymes/variantes | présence du séparateur `/` ou `OR` | 1 |
| Exclusions explicites | présence de "skip", "do not use" | 1 |
| Longueur OK (80-200 chars) | comptage | 2 |
| Single responsibility | nombre de verbes principaux ≤ 1 | 2 |

### Phase 2 — Réécriture

Pour chaque description scorée < 7/10 :
1. Réécrire selon les 6 critères
2. Logger l'ancien + nouveau dans `docs/audits/agent-descriptions-rewrite-log.md`
3. Tagger en commit avec ticket `ULK-DESC-<NNN>`

Lots de réécriture :
- **Lot A** : orchestrateurs critiques (bruce, godspeed, shuri, 2b3, robocop) — 5 agents, baseline qualité
- **Lot B** : audits + spécialistes (sargeras, ed209, vision, agathe, mathieu, frodo, killbill, …) — ~20 agents
- **Lot C** : reste des agents internes — ~60 agents
- **Lot D** : skills internes ulk (`community-skills/`) — ~30 skills

### Phase 3 — Mesure

Tests de routage manuels (pas d'A/B Claude possible localement) :
- 20 phrases utilisateurs naturelles de la table d'intentions Bruce (`agents/25-bruce.md`)
- Pour chacune, vérifier dans une session vierge si Claude propose la bonne skill **sans** que Bruce intervienne explicitement
- Score baseline (avant) vs après réécriture
- Cible : taux de matching ≥ 80% (vs estimé ~30-50% actuel)

Document de mesure : `docs/audits/agent-descriptions-routing-test.md`

### Phase 4 — Doc + propagation

- Mettre à jour `framework/agents/_shared/discovery-protocol.md` avec les 6 critères + scoring
- Ajouter section "Description guidelines" dans `framework/agents/_shared/agents-authoring.md`
- Hook PreEdit (`.claude/rules/agents-authoring.md`) : warn si description ajoutée < 80 chars ou sans verbe d'action

## Critères d'acceptation

- [x] Script `framework/tools/description-audit.py` créé et passe sur les 85 agents + ~30 skills
- [x] Rapport baseline `docs/audits/agent-descriptions-baseline.md` généré (table avec scores 0-10)
- [x] Lot A réécrit (5 orchestrateurs critiques) — ces 5 servent de modèle
- [x] Lot B réécrit (20 spécialistes audit/conseil)
- [x] Lot C réécrit (60 agents internes)
- [x] Lot D réécrit (30 skills internes, focus ulk-authored)
- [x] Test routing : 20 intentions, score ≥ 80% → 20/20 ✅
- [x] `_shared/discovery-protocol.md` mis à jour avec section "Description guidelines"
- [x] `.claude/rules/agents-authoring.md` mis à jour avec template de description
- [ ] (Optionnel) hook lint `.claude/hooks-examples/description-lint.json`

## Agents impliqués

| Agent | Rôle |
|-------|------|
| **claude-md-optimizer (42)** | Maître d'œuvre — extension de son scope aux frontmatter agents |
| **shuri (01)** mode=sync | Met à jour `discovery-protocol.md`, `agents-authoring.md` |
| **2b3 (08)** | Checkpoint après chaque lot (commits structurés `feat(agents): rewrite descriptions Lot A/B/C/D`) |
| **rodin (46)** sparring (optionnel) | Challenger sur les 6 critères avant de figer |

## Estimation effort

- Phase 1 (script + baseline) : 1h
- Phase 2 lots A-D : 3-4h cumulées (réécriture + relecture)
- Phase 3 mesure : 1h
- Phase 4 doc : 30 min

**Total : 5-6h** sur ~2 sessions ulk (peut être splitté par lot).

## Dépendances

- Aucune dépendance technique externe
- Bloquant pour : routing automatique amélioré (UX) · réduction overhead Bruce · onboarding nouveaux agents (template propre)

## Notes Banner

> Le risque réel n'est pas la réécriture — c'est l'absence de **grille mesurable**. Sans les 6 critères et le test de 20 intentions, on tombe dans la subjectivité et on ne saura jamais si l'effort a payé. Le script d'audit est non-négociable : il doit exister AVANT toute réécriture pour fixer la baseline.

## Changelog

- 2026-05-06 · bruce · création spec depuis gap analyse vidéo skills
- 2026-05-23 · claude · Phase 1-4 complètes : script audit, baseline 5.6→6.7/10, 125 items, Lots A-D réécrits, test 20/20, protocoles mis à jour, registry régénéré (90 agents)
