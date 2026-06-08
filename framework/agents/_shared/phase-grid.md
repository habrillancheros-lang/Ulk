# Phase Grid — Cycle de vie des agents ulk

> Adapté du modèle 6-phases de [addyosmani/agent-skills](https://github.com/addyosmani/agent-skills) (MIT).
> Converge avec ULK-044 (Agent Registry) — champ `phase:` du frontmatter.

## Les 6 phases

| Phase | Verbe | Objectif | Exemples d'activité |
|-------|-------|----------|---------------------|
| **define** | Définir | Ideation, spécification, cadrage | Brief → spec, questions socratiques, stack recommendation |
| **plan** | Planifier | Décomposition, roadmap, stratégie | Spec → todo kanban, migration plan, project decomposition |
| **build** | Construire | Implémentation, génération, transformation | Task execution, UI components, API design, code simplification |
| **verify** | Vérifier | Tests, validation, vérification visuelle | Unit/E2E tests, visual audit, browser testing |
| **review** | Auditer | Qualité, sécurité, performance, a11y | Code audit, SEO audit, perf audit, omniscient audit |
| **ship** | Livrer | Déploiement, communication, checkpoint | Deploy, commit, changelog, sync Notion/Linear |

## Syntaxe frontmatter

```yaml
phase: review                  # Phase unique (cas standard)
phase: build, review           # Multi-phase (max 2-3, séparées par virgule)
```

**Conventions :**
- La première phase listée est la **phase primaire** (usage principal)
- Max 3 phases par agent — au-delà, c'est un orchestrateur (`phase: orchestrator`)
- Les orchestrateurs multi-modes utilisent `phase: orchestrator` (bruce, blackemperor, lovecraft)
- Les agents de diagnostic/monitoring utilisent leur phase d'action : `review` pour godspeed, gandalf

## Cartographie des agents

### define — Ideation & Specification

| Agent | Description |
|-------|-------------|
| **tony (50)** | Analyse brief → recommande stack, architecture, timing |
| **rodin (46)** | Sparring socratique, anti-chambre d'echo |
| **shuri (01)** | `phase: define, plan` — mode spec: questions → spec.md |
| **astride (40)** | Feedback non-conventionnel (snobisme de combat) |

### plan — Decomposition & Strategy

| Agent | Description |
|-------|-------------|
| **shuri (01)** | `phase: define, plan` — mode todo: spec → kanban |
| **ranma (31)** | Plan de migration technologique |
| **project-decomposer (35)** | Brief → prompts d'implémentation séquentiels |
| **picsou (26)** | Estimation coûts hébergement (plan budgétaire) |

### build — Implementation & Generation

| Agent | Description |
|-------|-------------|
| **task-runner (04)** | Exécute tâches todo.md une par une |
| **brique (15/01)** | Figma → composants shadcn/ui |
| **happy (49)** | Conçoit API REST/GraphQL complète |
| **isaac (27)** | Starter kit SwiftUI (iOS/macOS/visionOS) |
| **andreide (48)** | Starter kit Kotlin/Flutter (Android) |
| **pencil-generator (15/06)** | Génère fichiers .pen depuis Next.js |
| **svg-analyzer (15/05)** | Analyse + génère SVGs via Shad2SVG |

### verify — Testing & Validation

| Agent | Description |
|-------|-------------|
| **test-unit (12/unit)** | Configure + génère tests unitaires |
| **test-e2e (12/e2e)** | Configure + exécute tests E2E |
| **visual-auditor (15/03)** | Audit visuel via Chrome DevTools |
| **frontend-qa (15/02)** | `phase: verify, review` — QA frontend 3 modes |

### review — Quality Gates & Audits

| Agent | Description |
|-------|-------------|
| **sargeras (45)** | Audit omniscient 10 axes |
| **vision (05)** | `phase: review, build` — audit code + simplification |
| **a11y-auditor (06)** | Audit accessibilité WCAG 2.1/2.2 |
| **perf-auditor (07)** | Audit performance frontend/backend |
| **robocop (11)** | Détection + correction erreurs |
| **seo-auditor (32)** | Audit SEO + GEO |
| **amiral (41)** | Audit de généralisabilité (open-source readiness) |
| **claude-md-optimizer (42)** | Audit + optimisation CLAUDE.md |
| **backoffice-auditor (15/04)** | Audit UX back-office |
| **shadcn-migrator (15/07)** | Audit + migration shadcn/ui |
| **godspeed (00)** | Diagnostic rapide (état projet) |
| **gandalf (34)** | Monitoring contexte + hygiène session |
| **agamotto (17)** | Reverse design system |

### ship — Deployment & Communication

| Agent | Description |
|-------|-------------|
| **2b3 (08)** | Checkpoint fin de session (verify + commit) |
| **deploy-vercel (11-deploy)** | Déploie sur Vercel |
| **deploy-netlify (11-deploy)** | Déploie sur Netlify |
| **deploy-cloudflare (11-deploy)** | Déploie sur Cloudflare |
| **deploy-aws (11-deploy)** | Déploie sur AWS |
| **deploy-docker (11-deploy)** | Déploie via Docker |
| **brigitte (24)** | Communication + sync Notion/Linear |
| **marketing-maestro (36)** | Optimisation marketing/CRO |

### orchestrator — Multi-phase Orchestrators

| Agent | Description |
|-------|-------------|
| **bruce (25)** | Product Manager — orchestre toutes les phases |
| **blackemperor (18)** | 5 modes (audit, legacy, release, review, ship) |
| **lovecraft (47)** | Hub documentation Obsidian (6 modes) |
| **frontend-orchestrateur (15/00)** | Route vers sous-agents frontend |

### Hors-grille (utilitaires, documentation, apprentissage)

| Agent | Phase | Description |
|-------|-------|-------------|
| **friday (09)** | `ship` | Gestion docs/context.md + /docs |
| **strange (16)** | `review` | Reverse documentation |
| **bifrost (21)** | `ship` | Pont Notion bidirectionnel |
| **obsidian-vault (39)** | `ship` | Conversion docs → vault Obsidian |
| **sensei (38)** | `define` | Mode apprentissage / explications |
| **tools-checker (43)** | `review` | Diagnostic CLI + Skills |

### Stack analyzers (10-analyze/)

Tous en phase **review** — analysent un projet existant :

| Agent | Stack |
|-------|-------|
| **analyze-astro** | Astro 3.x/4.x/5.x |
| **analyze-nuxt** | Nuxt 3.x/4.x |
| **analyze-next** | Next.js 13/14/15 |
| **analyze-spip** | SPIP 3.x/4.x |
| **analyze-swiftui** | SwiftUI iOS/macOS/visionOS |

### VPS agents (agents-vps/)

Phase assignée selon rôle :

| Agent | Phase |
|-------|-------|
| **vps-orchestrateur (00)** | `orchestrator` |
| **vps-audit (01)** | `review` |
| **vps-securite (02)** | `review` |
| **vps-reseau (03)** | `build` |
| **vps-docker (04)** | `build` |
| **vps-deploiement (05)** | `ship` |
| **vps-cicd (06)** | `ship` |
| **vps-monitoring (07)** | `verify` |
| **vps-backups (08)** | `ship` |
| **vps-couts (09)** | `plan` |
| **vps-incidents (10)** | `review` |
| **vps-migration (11)** | `plan` |
| **vps-documentation (12)** | `ship` |
| **vps-compliance (13)** | `review` |
| **vps-cleanup (14)** | `ship` |
| **vps-environnements (15)** | `build` |
| **vps-installateur (16)** | `build` |

## Utilisation par les orchestrateurs

Les orchestrateurs (bruce, blackemperor) peuvent utiliser `phase:` pour :

1. **Routing intelligent** — recommander les agents pertinents selon la phase du projet
2. **Discovery** — `cheatheet/generate-registry.js` indexe le champ pour `agents/registry.json`
3. **Filtrage** — "montre-moi les agents de la phase review" → filtre registry par phase

## Relation avec ULK-044

Ce document est la source de vérité pour le champ `phase:` jusqu'à ce que ULK-044 génère `agents/registry.json`. À ce moment, le registry auto-généré inclura `phase` parmi les champs étendus du frontmatter (avec `triggers`, `inputs`, `outputs`, `stack`, `cost`).
