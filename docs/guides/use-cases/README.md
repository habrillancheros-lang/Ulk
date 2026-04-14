---
title: Use Cases ulk
description: 38 scénarios concrets d'utilisation des agents ulk, regroupés par domaine
updated: 2026-04-14
version: 1.1.0
---

# Use Cases ulk

Catalogue exhaustif de scénarios concrets d'utilisation du toolkit ulk. Chaque fiche comprend contexte, prérequis, commandes, agents enchaînés, exemple de sortie, variantes et troubleshooting.

## Lecture rapide

Format d'une fiche : contexte → prérequis → étapes → exemple → variantes → troubleshooting. Durée indicative et niveau de complexité indiqués en tête de chaque fiche.

## Index par domaine

### Orchestration

| Ref | Titre | Agent principal |
|-----|-------|-----------------|
| [01](./01-bruce-from-scratch.md) | Démarrer un projet inconnu | `bruce` (25) |
| [02](./02-blackemperor-pre-release.md) | Audit pré-release complet | `blackemperor` (18) |
| [03](./03-lovecraft-memory-loop.md) | Boucle mémoire cross-session | `lovecraft` (47) |

### Frontend

| Ref | Titre | Agent principal |
|-----|-------|-----------------|
| [04](./04-brique-figma-to-code.md) | Figma → React production | `brique` (frontend/01) |
| [05](./05-a11y-audit.md) | Audit WCAG 2.1 AA | `a11y-auditor` (06) |
| [06](./06-perf-auditor.md) | Optimiser Core Web Vitals | `perf-auditor` (07) |
| [07](./07-shadcn-migration.md) | Migration vers shadcn/ui | `shadcn-migrator` (frontend/07) |
| [08](./08-backoffice-auditor.md) | Générer un back-office | `backoffice-auditor` (frontend/04) |
| [09](./09-svg-analyzer.md) | Analyser et refactorer un SVG | `svg-analyzer` (frontend/05) |
| [10](./10-pencil-illustrations.md) | Illustrations hand-drawn | `pencil-generator` (frontend/06) |

### Mobile

| Ref | Titre | Agents |
|-----|-------|--------|
| [11](./11-web-to-ios.md) | Web → iOS/SwiftUI | `happy` (49) + `steve` (27) |
| [12](./12-web-to-flutter.md) | Web → Flutter | `happy` (49) + `fluke` (48) |
| [13](./13-flutter-testing-owasp.md) | Tests + audit OWASP Mobile | skills Flutter |

### Documentation

| Ref | Titre | Agent principal |
|-----|-------|-----------------|
| [14](./14-shuri-spec-to-kanban.md) | Spec → todo Kanban | `shuri` (01) |
| [15](./15-friday-session-capture.md) | Capture de session | `friday` (09) |
| [16](./16-obsidian-vault.md) | Export Obsidian vault | `obsidian-vault` (39) |
| [17](./17-strange-user-docs.md) | Documentation utilisateur | `strange` (16) |

### Audit

| Ref | Titre | Agent principal |
|-----|-------|-----------------|
| [18](./18-sargeras-10-axes.md) | Audit omniscient 10 axes | `sargeras` (45) |
| [19](./19-seo-auditor.md) | Audit SEO technique | `seo-auditor` (32) |
| [20](./20-ed209-security.md) | Audit sécurité | `ed-209` (52) |
| [21](./21-vision-visual-audit.md) | Audit visuel d'interfaces | `vision` (05) |
| [22](./22-amiral-pr-review.md) | Review PR | `amiral` (41) |
| [23](./23-claude-md-optimizer.md) | Scoring CLAUDE.md | `claude-md-optimizer` (42) |
| [24](./24-tools-checker.md) | Diagnostic CLI/Skills/MCP | `tools-checker` (43) |

### Session

| Ref | Titre | Agent principal |
|-----|-------|-----------------|
| [25](./25-godspeed-diagnostic.md) | Diagnostic rapide | `godspeed` (00) |
| [26](./26-2b3-checkpoint.md) | Checkpoint fin de session | `2b3` (08) |
| [27](./27-robocop-errorfix.md) | Fix TypeScript/lint | `robocop` (11) |
| [28](./28-task-runner-feature.md) | Feature M/L/XL | `task-runner` (04) |
| [29](./29-gandalf-hygiene.md) | Hygiène de session | `gandalf` (34) |

### Deploy / VPS

| Ref | Titre | Skill / Agent |
|-----|-------|---------------|
| [30](./30-vercel-deploy.md) | Déploiement Vercel | `cli-deploy-vercel` |
| [31](./31-neon-db-setup.md) | Setup base Neon | `cli-neon` |
| [32](./32-github-pages-auto.md) | Auto-deploy Pages | `.github/workflows` |

### Specials

| Ref | Titre | Agent principal |
|-----|-------|-----------------|
| [33](./33-tony-engineer-in-chief.md) | Brief → stack + archi + timing | `tony` (50) |
| [34](./34-rodin-socratic.md) | Product discovery socratique | `rodin` (46) |
| [35](./35-marketing-maestro.md) | Campagne marketing technique | `marketing-maestro` (36) |

### Cloud Routines

| Ref | Titre | Agents |
|-----|-------|--------|
| [36](./36-routine-architect.md) | Automatiser un agent ULK en Routine cloud | `routine` (53) |
| [37](./37-ci-guard-auto-fix.md) | Auto-fix CI/CD sans intervention humaine | `ci-guard` (54) |
| [38](./38-docs-drift-post-merge.md) | Détection dérive documentaire post-merge | `strange` (16) + `routine` (53) |

## Enchaînements recommandés

- **Nouveau projet :** `bruce` → `tony` → `shuri` → `task-runner`
- **Pré-release :** `sargeras` → `ed-209` → `a11y-auditor` → `perf-auditor` → `2b3`
- **Legacy revival :** `godspeed` → `blackemperor mode=legacy` → `robocop` → `amiral`
- **Web→Mobile :** `happy` → `steve` (iOS) et `fluke` (Flutter) en parallèle
- **Documentation :** `shuri` → `friday` → `obsidian-vault` → `lovecraft memory capture`
- **Cloud Routines :** `routine` (53) → déployer sur `claude.ai/code/routines` → `ci-guard` + `docs-drift` en parallèle

## Conventions des fiches

- Les exemples de commandes sont exécutables tels quels depuis la racine du projet.
- Les sorties sont tronquées pour la lisibilité.
- Les durées indicatives supposent un projet de taille moyenne (10–50k LOC).

## Voir aussi

- [Registre complet des agents](../../registry.md)
- [Protocoles partagés](../../agents/_shared/)
- [CLAUDE.md racine](../../CLAUDE.md)
