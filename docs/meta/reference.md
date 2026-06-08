---
title: "Référence des agents ulk"
type: reference
category: docs
date: 2026-04-10
tags: [reference, agents, registry]
status: active
---

# Référence des agents ulk

> **71 agents** organisés par catégorie. Source machine-readable : [`agents/registry.json`](../agents/registry.json)
> Régénérer : `node cheatheet/generate-registry.cjs`

## Invocation

Tous les agents s'invoquent via le pattern Claude Code :

```
/ulk:<nom>
```

Ou via le pattern générique pour les orchestrateurs :

```
Task → "Read agents/<fichier>.md then follow its instructions."
```

---

## Orchestrateurs

Agents multi-phase qui coordonnent d'autres agents.

| Agent | Modèle | Invocation | Mission |
|-------|--------|-----------|---------|
| bruce | opus | `/ulk:bruce` | Point d'entrée principal — détecte l'état et orchestre tout |
| blackemperor | opus | `/ulk:blackemperor` | 5 modes : audit, legacy, release, review, ship |
| lovecraft | opus | `/ulk:lovecraft` | Super agent documentation Obsidian |

## Session Workflow

Agents du cycle de travail quotidien.

| Agent | Modèle | Invocation | Mission |
|-------|--------|-----------|---------|
| godspeed | sonnet | `/ulk:godspeed` | Diagnostic : stack, état, prochaine action |
| task-runner | sonnet | `/ulk:task-runner` | Exécute les tâches de docs/todo.md |
| 2b3 | sonnet | `/ulk:2b3` | Checkpoint fin de session |
| robocop | opus | `/ulk:robocop` | Détecte et corrige toutes les erreurs |
| gandalf | sonnet | `/ulk:gandalf` | Surveillance contexte et hygiène session |

## Documentation

Agents qui génèrent et maintiennent la documentation.

| Agent | Modèle | Invocation | Mission |
|-------|--------|-----------|---------|
| shuri | sonnet | `/ulk:shuri` | spec.md → todo.md → sync CLAUDE.md |
| friday | sonnet | `/ulk:friday` | Snapshots contexte + organisation /docs |
| strange | opus | `/ulk:strange` | Reverse doc : reconstitue la doc depuis le code |
| obsidian-vault | sonnet | `/ulk:obsidian-vault` | Transforme /docs en vault Obsidian |

## Audit & Qualité

| Agent | Modèle | Invocation | Mission |
|-------|--------|-----------|---------|
| sargeras | opus | `/ulk:sargeras` | Audit omniscient 10 axes, score, verdict |
| vision | sonnet | `/ulk:vision` | Audit code 8 dimensions + simplification |
| perf-auditor | sonnet | `/ulk:perf-auditor` | Core Web Vitals, bundle, DB |
| a11y-auditor | sonnet | `/ulk:a11y-auditor` | WCAG 2.1/2.2 |
| seo-auditor | sonnet | `/ulk:seo-auditor` | SEO technique + GEO (citations IA) |
| amiral | sonnet | `/ulk:amiral` | Audit généralisabilité (open-source readiness) |
| claude-md-optimizer | sonnet | `/ulk:claude-md-optimizer` | Optimise CLAUDE.md |
| tools-checker | sonnet | `/ulk:tools-checker` | Diagnostic CLI + Skills installés |

## Mobile (iOS / Android)

| Agent | Modèle | Invocation | Mission |
|-------|--------|-----------|---------|
| happy | opus | `/ulk:happy` | Architecte API : audit web → OpenAPI 3.1 → docs/api/ |
| isaac | opus | `/ulk:isaac` | Orchestrateur Apple : docs/api/ → SwiftUI starter kit |
| andreide | opus | `/ulk:andreide` | Orchestrateur Android : docs/api/ → Kotlin/Flutter starter kit |

Workflow mobile : `happy` → `isaac` et/ou `andreide` → `task-runner`

## Sync & Intégrations

| Agent | Modèle | Invocation | Mission |
|-------|--------|-----------|---------|
| bifrost | sonnet | `/ulk:bifrost` | Notion bridge : import/export bidirectionnel |
| brigitte | sonnet | `/ulk:brigitte` | Communications + sync Notion/Linear |

## Spécialistes

| Agent | Modèle | Invocation | Mission |
|-------|--------|-----------|---------|
| tony | opus | `/ulk:tony` | Engineer-in-chief : brief → stack + archi + timing |
| rodin | opus | `/ulk:rodin` | Interlocuteur socratique, anti-chambre d'écho |
| ranma | sonnet | `/ulk:ranma` | Planificateur de migration entre stacks |
| picsou | sonnet | `/ulk:picsou` | Estimation coûts hébergement multi-providers |
| sensei | sonnet | `/ulk:sensei` | Mode apprentissage : explications, diagrammes |
| agamotto | opus | `/ulk:agamotto` | Reverse design system depuis Figma/Pencil |
| astride | sonnet | `/ulk:astride` | Code review sarcastique et pragmatique |

## Stack Analyzers (analyze/)

Analyse approfondie par framework.

| Agent | Invocation | Stack |
|-------|-----------|-------|
| analyze-astro | `/ulk:analyze:astro` | Astro 3-5 |
| analyze-next | `/ulk:analyze:next` | Next.js 13-15 |
| analyze-nuxt | `/ulk:analyze:nuxt` | Nuxt 3-4 |
| analyze-spip | `/ulk:analyze:spip` | SPIP 3-5 |
| analyze-swiftui | `/ulk:analyze:swiftui` | SwiftUI |

## Deploy (deploy/)

Déploiement automatisé multi-providers.

| Agent | Invocation | Plateforme |
|-------|-----------|-----------|
| deploy-vercel | `/ulk:deploy:vercel` | Vercel |
| deploy-netlify | `/ulk:deploy:netlify` | Netlify |
| deploy-cloudflare | `/ulk:deploy:cloudflare` | Cloudflare Pages/Workers |
| deploy-docker | `/ulk:deploy:docker` | Docker |
| deploy-aws | `/ulk:deploy:aws` | AWS (S3, ECS, Lambda) |

## Tests (test/)

| Agent | Invocation | Framework |
|-------|-----------|----------|
| test-unit | `/ulk:test:unit` | Jest, Vitest |
| test-e2e | `/ulk:test:e2e` | Playwright, Cypress |

## Frontend (frontend/)

| Agent | Invocation | Mission |
|-------|-----------|---------|
| frontend-orchestrateur | `/ulk:frontend:orchestrateur` | Coordonne tous les agents frontend |
| brique | `/ulk:frontend:brique` | Figma/HTML → composants shadcn/ui |
| frontend-qa | `/ulk:frontend:frontend-qa` | Audit QA frontend unifié |
| visual-auditor | `/ulk:frontend:visual-auditor` | Audit visuel via Chrome DevTools |
| backoffice-auditor | `/ulk:frontend:backoffice-auditor` | Audit cohérence backoffice |
| svg-analyzer | `/ulk:frontend:svg-analyzer` | Inventaire pages + maquettes SVG |
| pencil-generator | `/ulk:frontend:pencil-generator` | Next.js → fichiers .pen (Pencil) |

## VPS (vps/)

Suite de 16+ agents pour la gestion infrastructure VPS : orchestrateur, audit sécurité, réseau, Docker, CI/CD, monitoring, backups, incidents, migration, compliance. Invocation : `/ulk:vps:<nom>`.

---

*Référence générée depuis [`agents/registry.json`](../agents/registry.json). Pour tout voir : `cat agents/registry.md`*
