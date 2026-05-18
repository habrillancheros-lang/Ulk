---
title: Évaluation alekspetrov/navigator — skills & patterns à piquer (ULK-280)
id: ULK-280
status: review
date: 2026-05-16
tags: [skills, community, context-engineering, memory, gandalf, lovecraft]
verdict: "ADOPT-PARTIAL — 5 skills sur 29 + 2 patterns transversaux valent un port vers ulk. Claims marketing (« 92% token savings ») non reproductibles, mais 2 mécaniques absentes d'ulk méritent intégration : confidence scoring sur knowledge graph (lovecraft) + drift detection conversationnelle (gandalf)."
---

# ULK-280 — alekspetrov/navigator

## Résumé

| Métrique | Valeur |
|----------|--------|
| Verdict | ⚠️ **ADOPT-PARTIAL** (5/29 skills + 2 patterns) |
| Type | Claude Code plugin (marketplace) |
| Licence | MIT |
| Popularité | 178 ★ · 8 forks · 52 releases · 301 commits · v6.15.2 |
| Stack | Python 87.2% · Shell 10.2% · TypeScript 1.9% |
| Source | https://github.com/alekspetrov/navigator |
| Install (réf.) | `/plugin marketplace add alekspetrov/navigator` |

## Positionnement vs ulk

Navigator est un plugin Claude Code centré exclusivement sur le **context engineering** (lazy-load doc, checkpoints, ToM). C'est l'intersection ulk×Gandalf×Lovecraft, dans un package plus étroit mais bien packagé.

| Axe | Navigator | ulk |
|---|---|---|
| Surface | Plugin Claude Code (29 skills) | 85 agents + 30+ skills + CLI Go + hooks + accountability + dream |
| Focus | Context engineering pur | Méthodologie full stack PM→ship + design source of truth |
| Mesure | OTel (`/nav:stats`, claim 92%) | Context Manifest + `/context-audit` + accountability JSONL |
| Mémoire | Knowledge graph avec confidence scoring | Vault Obsidian (lovecraft) sans scoring |
| Hygiène | nav-diagnose (drift detection) | Gandalf (rules + score, pas de drift) |

## Claims marketing — analyse critique

| Claim Navigator | Verdict |
|---|---|
| « 92% token savings verified » | ❌ Calcul `(150k − 12k)/150k` = lazy-load vs eager-load. Strawman : personne ne charge 150k upfront par défaut. |
| « 20+ exchanges vs 5-7 elsewhere » | ❌ Unfalsifiable sans protocole (modèle, codebase, init context). |
| « 19 skills » puis « 27 skills » dans le même README | ❌ Incohérence éditoriale (réel : 29 dossiers sous `skills/`). |
| OpenTelemetry instrumenté | ✅ Réel, hygiène rare. |
| 52 releases / 301 commits | ✅ Projet vivant, vélocité élevée. |

**Conclusion** : bonne intuition produit, claims gonflés. Pas un superset, comme prétendu.

## Inventaire des 29 skills

```
backend-endpoint · backend-test · database-migration · frontend-component ·
frontend-test · nav-compact · nav-diagnose · nav-features · nav-graph ·
nav-init · nav-install-multi-claude · nav-loop · nav-marker · nav-multi ·
nav-onboard · nav-profile · nav-release · nav-simplify · nav-skill-creator ·
nav-sop · nav-start · nav-stats · nav-sync-claude · nav-task · nav-upgrade ·
nav-workflow · plugin-slash-command · product-design · visual-regression
```

### À piquer (5)

| # | Skill | Mécanique distinctive | Cible ulk |
|---|---|---|---|
| 1 | **nav-marker** | Checkpoints intra-session + ToM (intent/prefs/corrections capturés). Fichiers `.agent/.context-markers/{ts}_{name}.md`. Complète 2b3 qui ne checkpointe qu'en fin de session. | 2b3 (08), Gandalf (34) |
| 2 | **nav-diagnose** | Drift detection auto sur ≥2 corrections même sujet → alerte + re-anchoring. **C'est ce qui manque à Gandalf** côté qualité conversationnelle (Gandalf vérifie les règles, pas le drift). | Gandalf (34) |
| 3 | **nav-graph** | Knowledge graph avec **confidence decay 1%/sem + boost +5%/usage (cap +25%)** + 4 types mémoire (Pattern/Pitfall/Decision/Learning). Plus rigoureux que le vault lovecraft actuel. | Lovecraft (47), Auto-Dream |
| 4 | **nav-profile** | Préfs user persistantes avec **auto-learn sur corrections** ("No, I meant…", "Actually, prefer…") → règles dans `.agent/.user-profile.json`. Xavier vérifie machine/comptes, pas style/comm. | Xavier (57) ou agent dédié |
| 5 | **nav-loop** | "Run until done" avec **stagnation detection**. Task-runner ulk exécute mais ne détecte pas la boucle morte / progrès nul. | Task-runner (04) |

### Patterns transversaux (2)

| # | Pattern | Implémentation ulk |
|---|---|---|
| 6 | **`/nav:stats` — ratio doc loadable / doc effectivement lue** | Accountability JSONL capture déjà Read/Edit ; ajouter numérateur (tokens loadés) / dénominateur (taille fichier complète). Exposable via `/context-audit` + Gandalf. |
| 7 | **Auto-invoke NL (skills detect intent)** | Bruce le fait techniquement, mais sous-vendu côté DX. Documenter dans README + CLAUDE.md : "bruce status" / "go" / "next" suffit, pas besoin de `/ulk:*`. |

### À ignorer (24)

| Skill | Raison |
|---|---|
| backend-endpoint, backend-test, frontend-component, frontend-test, database-migration | Trop génériques — brique, frontend-qa, agamotto couvrent mieux |
| nav-init, nav-start, nav-onboard, nav-upgrade, nav-release, nav-sync-claude, nav-install-multi-claude, nav-multi | Plumbing interne du plugin Navigator |
| nav-skill-creator, plugin-slash-command | Meta (création de skills) — pas applicable |
| nav-simplify | Existe déjà en plugin Anthropic officiel (`/simplify`) |
| product-design, visual-regression | Stark / Agathe / visual-auditor (03) couvrent mieux |
| nav-features, nav-task, nav-workflow, nav-sop, nav-compact, nav-stats | Redondants avec bruce / task-runner / `/context-audit` / accountability |

## Plan d'intégration priorisé

### Phase 1 — Quick wins (effort S)

| # | Action | Fichier(s) cible | Effort |
|---|---|---|---|
| 6 | Ratio doc loadable/lue dans accountability + exposé via `/context-audit` | `framework/tools/accountability-report.sh`, `framework/community-skills/context-audit/` | S |
| 7 | Documenter auto-invoke NL Bruce | `README.md` (top), `framework/agents/orchestrators/25-bruce.md` (intro user-facing), `CLAUDE.md` (section "Agent System") | XS |

### Phase 2 — Mécaniques mémoire (effort M)

| # | Action | Fichier(s) cible | Effort |
|---|---|---|---|
| 3 | Confidence scoring sur vault Lovecraft (decay 1%/sem, boost +5%/usage cap +25%) + 4 types entry | `framework/agents/session/47-lovecraft.md`, `framework/agents/_shared/memory-protocol.md` | M |
| 2 | Drift detection dans Gandalf (≥2 corrections même sujet → alerte) | `framework/agents/audit/34-gandalf.md`, `framework/agents/_shared/context-hygiene-protocol.md` | M |

### Phase 3 — UX & resilience (effort M)

| # | Action | Fichier(s) cible | Effort |
|---|---|---|---|
| 1 | Markers intra-session + ToM | Nouveau `framework/agents/session/XX-marker.md` ou extension 2b3 | M |
| 5 | Stagnation detection dans task-runner | `framework/agents/orchestrators/04-task-runner.md` | M |
| 4 | Auto-learn préférences user (extension Xavier ou nouveau) | `framework/agents/audit/57-xavier.md` ou agent 66 | M |

## Anti-piège

- **Ne pas piquer le vocabulaire marketing** ("Theory of Mind", "92% verified"). Garder des termes mesurables : "préférences user persistantes", "ratio doc loadée/lue", "score confiance mémoire".
- **Ne pas réimplémenter en Python**. ulk = Markdown + Go + Shell + JSON. Adapter, pas copier.
- **Tester avant ADOPT ferme** : installer Navigator sur un repo de test, mesurer `/nav:stats` vs `/context-audit` côté ulk sur la même session.

## Maintenance & licence

- Licence MIT → port libre (créditer dans le SKILL.md de chaque mécanique portée).
- Auteur : `alekspetrov`, 178★ → projet récent, vélocité forte (52 releases) mais maturité non prouvée.
- Risque de dérive marketing → ne pas dépendre du plugin, porter les idées.

## Décision

**ADOPT-PARTIAL** : porter les 2 patterns transversaux (Phase 1) immédiatement, puis évaluer Phase 2 sur la base d'une mesure réelle avant Phase 3.

## Prochaines étapes

1. Phase 1 (cette branche) : ratio doc + doc NL Bruce
2. Phase 2 (branche dédiée `feat/lovecraft-confidence-scoring` + `feat/gandalf-drift-detection`)
3. Phase 3 (post-mesure) : markers, stagnation, profile

## Réouverture si NO-GO

- Si Phase 1 ne produit pas de signal mesurable dans `/context-audit` après 30 jours → archiver Phase 2/3.
- Si Navigator pivot ou ralentit (< 5 commits/mois) → réévaluer pertinence du benchmark.
