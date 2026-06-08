---
title: Spec — roadmap ulk (risques, phases, hypothèses)
type: spec
status: done
assigned: shuri
description: Risques identifiés, hypothèses, roadmap phases 1-4 (v3.5 → v4.5+)
created: 2026-05-18
edited: 2026-05-18
links:
  - "[[2026-05-18-spec-ulk-core]]"
  - "[[2026-05-18-spec-ulk-agent-system]]"
  - "[[2026-05-18-spec-token-optimizers]]"
priority: medium
effort: M
tags: [spec, ulk, roadmap, risques]
spec: ulk-roadmap
---

# Spec — roadmap ulk

> Condensé de `spec.md` §10-11 (2026-04-29).
> Document complet archivé dans `docs/_archive/07-spec-legacy-2026-05-18/spec.md`.

## 1. Risques identifiés

| Risque | Probabilité | Impact | Mitigation |
|--------|------------|--------|------------|
| Breaking changes Claude Code CLI | Moyen | Élevé | Veille active, mise à jour rapide |
| CLAUDE.md trop volumineux (>200 lignes) | Actif | Moyen | Claude-md-optimizer (42) |
| Fragmentation agents (trop nombreux) | Moyen | Moyen | Roadmap bundles + blueprints |
| Dépendance à opus pour orchestrateurs | Faible | Faible | Sonnet comme fallback |
| Agent Teams instables (experimental) | Élevé | Faible | Activation opt-in, documentation |
| Bridge JS↔Swift non finalisé | Actif | Moyen | Schemas définis, à implémenter |

## 2. Hypothèses

- Claude Code reste le runtime principal
- Les agents Markdown restent le format supporté
- La communauté Claude Code adopte les conventions ulk
- L'auteur maintient un rythme régulier de contributions

## 3. Inconnues

- Roadmap officielle Claude Code (Agent Teams stable ? SDK officiel ?)
- Adoption communautaire (métriques à définir)
- Compatibilité futures versions CLI Anthropic
- Financement / modèle économique (bénévolat)

## 4. Roadmap phases

### Phase 1 — Consolidation (v3.x → v3.5)

| Tâche | Priorité | Effort |
|-------|----------|--------|
| Finaliser packages/core (TypeScript parser, types) | P1 | L |
| Finaliser packages/status-board (dashboard local) | P2 | XL |
| Compléter la couverture de tests | P2 | M |
| Bundle agents thématiques | P2 | M |

### Phase 2 — Bundles et blueprints (v4.0)

| Bundle/Blueprint | Priorité | Effort |
|-----------------|----------|--------|
| Bundle Frontend (brique + frontend-qa + visual-auditor) | P1 | M |
| Bundle Backend (robocop + vision + perf-auditor) | P1 | M |
| Bundle Mobile (isaac + bill + agamotto) | P1 | M |
| Blueprint SaaS (Next.js + Vercel + Neon) | P2 | L |
| Blueprint Mobile (Isaac + Bill workflow complet) | P2 | L |
| Blueprint Legacy Revival (ranma + blackemperor) | P2 | L |

### Phase 3 — SDK et écosystème (v4.5+)

| Tâche | Priorité | Effort |
|-------|----------|--------|
| SDK pour agents custom compatibles ulk | P2 | XL |
| Dashboard local (packages/status-board finalisé) | P2 | XL |
| Bridge JS↔Swift finalisé | P3 | XXL |
| Nested Agent Teams (si Claude Code supporte) | P3 | L |

### Phase 4 — Maturité & Stabilité (v4.2)

#### A — Tests de régression de prompts

| Tâche | Priorité | Effort |
|-------|----------|--------|
| Framework `framework/tests/agents/` + golden files | P1 | M |
| CI job `test-agents` sur PR modifiant agents | P1 | S |

#### B — Budget tokens API Claude

| Tâche | Priorité | Effort |
|-------|----------|--------|
| Hook PreToolUse → `api-usage.jsonl` | P1 | M |
| Skill `/killbill api-budget` | P1 | S |
| Alerte coût estimé dans Bruce Phase 5 | P2 | XS |

#### C — UX Starter Pack

| Tâche | Priorité | Effort |
|-------|----------|--------|
| Mode First Run Bruce — 5 agents exposés, `bruce unlock` | P1 | M |
| Commandes verbes métier (`audit code`, `budget`) | P1 | S |

#### D — Portabilité & Communauté

| Tâche | Priorité | Effort |
|-------|----------|--------|
| Guide portabilité `docs/guides/portability.md` | P2 | M |
| Template "agent en 5 min" + good-first-issue | P2 | S |

#### E — Compatibilité & Conformité

| Tâche | Priorité | Effort |
|-------|----------|--------|
| Flag `--audit-only` — écriture `.ulk-reports/` uniquement | P2 | M |
| CI matrix Linux/Windows dans `test.yml` | P2 | S |
| Schemas JSON rapports structurés + validation ajv | P2 | M |

#### F — Token Optimizers

Voir [[2026-05-18-spec-token-optimizers]] pour roadmap détaillée.

## 5. Scope futur (Out of scope v4.x)

- Interface web de gestion des agents
- Exécution d'agents sans Claude Code
- Bridge JS↔Swift finalisé
- Multi-utilisateur / partage en temps réel
- SDK officiel pour agents custom
