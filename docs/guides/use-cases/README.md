---
title: Use Cases ulk
description: 39 scénarios concrets d'utilisation des agents ulk, regroupés par domaine
updated: 2026-04-27
version: 1.2.0
---

# Use Cases ulk

Catalogue exhaustif de scénarios concrets d'utilisation du toolkit ulk. Chaque fiche comprend contexte, prérequis, commandes, agents enchaînés, exemple de sortie, variantes et troubleshooting.

## Lecture rapide

Format d'une fiche : contexte → prérequis → étapes → exemple → variantes → troubleshooting. Durée indicative et niveau de complexité indiqués en tête de chaque fiche.

## Index par domaine

### Orchestration

| Ref | Titre | Agent principal |
|-----|-------|-----------------|
| [01](/docs/guides/use-cases/01-bruce-from-scratch) | Démarrer un projet inconnu | `bruce` (25) |
| [02](/docs/guides/use-cases/02-blackemperor-pre-release) | Audit pré-release complet | `blackemperor` (18) |
| [03](/docs/guides/use-cases/03-lovecraft-memory-loop) | Boucle mémoire cross-session | `lovecraft` (47) |

### Frontend

| Ref | Titre | Agent principal |
|-----|-------|-----------------|
| [04](/docs/guides/use-cases/04-brique-figma-to-code) | Figma → React production | `brique` (frontend/01) |
| [05](/docs/guides/use-cases/05-a11y-audit) | Audit WCAG 2.1 AA | `a11y-auditor` (06) |
| [06](/docs/guides/use-cases/06-perf-auditor) | Optimiser Core Web Vitals | `perf-auditor` (07) |
| [07](/docs/guides/use-cases/07-shadcn-migration) | Migration vers shadcn/ui | `shadcn-migrator` (frontend/07) |
| [08](/docs/guides/use-cases/08-backoffice-auditor) | Générer un back-office | `backoffice-auditor` (frontend/04) |
| [09](/docs/guides/use-cases/09-svg-analyzer) | Analyser et refactorer un SVG | `svg-analyzer` (frontend/05) |
| [10](/docs/guides/use-cases/10-pencil-illustrations) | Illustrations hand-drawn | `pencil-generator` (frontend/06) |

### Mobile

| Ref | Titre | Agents |
|-----|-------|--------|
| [11](/docs/guides/use-cases/11-web-to-ios) | Web → iOS/SwiftUI | `happy` (49) + `isaac` (27) |
| [12](/docs/guides/use-cases/12-web-to-flutter) | Web → Flutter | `happy` (49) + `andreide` (48) |
| [13](/docs/guides/use-cases/13-flutter-testing-owasp) | Tests + audit OWASP Mobile | skills Flutter |

### Documentation

| Ref | Titre | Agent principal |
|-----|-------|-----------------|
| [14](/docs/guides/use-cases/14-shuri-spec-to-kanban) | Spec → todo Kanban | `shuri` (01) |
| [15](/docs/guides/use-cases/15-friday-session-capture) | Capture de session | `friday` (09) |
| [16](/docs/guides/use-cases/16-obsidian-vault) | Export Obsidian vault | `obsidian-vault` (39) |
| [17](/docs/guides/use-cases/17-strange-user-docs) | Documentation utilisateur | `strange` (16) |

### Audit

| Ref | Titre | Agent principal |
|-----|-------|-----------------|
| [18](/docs/guides/use-cases/18-sargeras-10-axes) | Audit omniscient 10 axes | `sargeras` (45) |
| [19](/docs/guides/use-cases/19-seo-auditor) | Audit SEO technique | `seo-auditor` (32) |
| [20](/docs/guides/use-cases/20-ed209-security) | Audit sécurité | `ed-209` (52) |
| [21](/docs/guides/use-cases/21-vision-visual-audit) | Audit visuel d'interfaces | `vision` (05) |
| [39](/docs/guides/use-cases/39-frodo-generational) | Audit générationnel (5 cohortes × 5 dimensions) | `frodo` (62) |
| [22](/docs/guides/use-cases/22-amiral-pr-review) | Review PR | `amiral` (41) |
| [23](/docs/guides/use-cases/23-claude-md-optimizer) | Scoring CLAUDE.md | `claude-md-optimizer` (42) |
| [24](/docs/guides/use-cases/24-tools-checker) | Diagnostic CLI/Skills/MCP | `tools-checker` (43) |

### Session

| Ref | Titre | Agent principal |
|-----|-------|-----------------|
| [25](/docs/guides/use-cases/25-godspeed-diagnostic) | Diagnostic rapide | `godspeed` (00) |
| [26](/docs/guides/use-cases/26-2b3-checkpoint) | Checkpoint fin de session | `2b3` (08) |
| [27](/docs/guides/use-cases/27-robocop-errorfix) | Fix TypeScript/lint | `robocop` (11) |
| [28](/docs/guides/use-cases/28-task-runner-feature) | Feature M/L/XL | `task-runner` (04) |
| [29](/docs/guides/use-cases/29-gandalf-hygiene) | Hygiène de session | `gandalf` (34) |

### Deploy / VPS

| Ref | Titre | Skill / Agent |
|-----|-------|---------------|
| [30](/docs/guides/use-cases/30-vercel-deploy) | Déploiement Vercel | `cli-deploy-vercel` |
| [31](/docs/guides/use-cases/31-neon-db-setup) | Setup base Neon | `cli-neon` |
| [32](/docs/guides/use-cases/32-github-pages-auto) | Auto-deploy Pages | `.github/workflows` |

### Specials

| Ref | Titre | Agent principal |
|-----|-------|-----------------|
| [33](/docs/guides/use-cases/33-tony-engineer-in-chief) | Brief → stack + archi + timing | `tony` (50) |
| [34](/docs/guides/use-cases/34-rodin-socratic) | Product discovery socratique | `rodin` (46) |
| [35](/docs/guides/use-cases/35-marketing-maestro) | Campagne marketing technique | `marketing-maestro` (36) |

### Cloud Routines

| Ref | Titre | Agents |
|-----|-------|--------|
| [36](/docs/guides/use-cases/36-routine-architect) | Automatiser un agent ULK en Routine cloud | `routine` (53) |
| [37](/docs/guides/use-cases/37-ci-guard-auto-fix) | Auto-fix CI/CD sans intervention humaine | `ci-guard` (54) |
| [38](/docs/guides/use-cases/38-docs-drift-post-merge) | Détection dérive documentaire post-merge | `strange` (16) + `routine` (53) |

## Enchaînements recommandés

- **Nouveau projet :** `bruce` → `tony` → `shuri` → `task-runner`
- **Pré-release :** `sargeras` → `ed-209` → `a11y-auditor` → `perf-auditor` → `2b3`
- **Legacy revival :** `godspeed` → `blackemperor mode=legacy` → `robocop` → `amiral`
- **Web→Mobile :** `happy` → `isaac` (iOS) et `andreide` (Flutter) en parallèle
- **Documentation :** `shuri` → `friday` → `obsidian-vault` → `lovecraft memory capture`
- **Cloud Routines :** `routine` (53) → déployer sur `claude.ai/code/routines` → `ci-guard` + `docs-drift` en parallèle

## Conventions des fiches

- Les exemples de commandes sont exécutables tels quels depuis la racine du projet.
- Les sorties sont tronquées pour la lisibilité.
- Les durées indicatives supposent un projet de taille moyenne (10–50k LOC).

## Voir aussi

- [Registre complet des agents](/agents)
- [Documentation](/docs)
