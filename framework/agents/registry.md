---
generated-by: cheatheet/generate-registry.cjs
date: 2026-05-22
spec: agents/_shared/discovery-protocol.md
---

# ULK Agent Registry

> Auto-generated — do not edit manually. Run `node cheatheet/generate-registry.cjs` to update.

## Invocation générique

```
Task tool → subagent_type: "general-purpose"
Prompt: "Read [agent.file] then follow its instructions.
        Mode: [mode si applicable]
        CONTEXTE PROJET: [bloc contexte]"
```

**90 agents** — machine-readable: `agents/registry.json`

## Orchestrators

| Agent | Modèle | Phase | Mission |
|-------|--------|-------|---------|
| `/ulk:blackemperor` | **opus**·xhigh | 🎭orchestrator | Unified orchestrator with 5 modes - audit, legacy, release, review, ship |
| `/ulk:bruce` | **opus**·xhigh | 🎭orchestrator | Point d'entrée principal ulk - Product Manager orchestrateur qui démarre, rep... |
| `/ulk:lovecraft` | **opus**·xhigh | 🎭orchestrator | Super agent documentation Obsidian — orchestre l'analyse, la reconstruction e... |
| `/ulk:mathieu` | **opus**·xhigh | 🎭orchestrator | Mathieu — Senior Product Strategist. 10+ ans en SaaS B2B, IoT, mobile et sant... |
| `/ulk:project-decomposer` | sonnet | 📋plan | Analyse des documents (specs, PRD, briefs, notes) et génère UN fichier markdo... |
| `/ulk:tony` | **opus**·xhigh | 💡define | Tony — Ingénieur en chef. Analyse un brief/intention et propose via questionn... |

## Documentation

| Agent | Modèle | Phase | Mission |
|-------|--------|-------|---------|
| `/ulk:agamotto` | **opus**·xhigh | 🔍review | Reverse design system agent - analyse un fichier Figma, Pencil ou Penpot pour... |
| `/ulk:friday` | sonnet | 🚀ship | Gestionnaire de documentation unifié : génère le contexte LLM (docs/context.m... |
| `/ulk:marketing-maestro` | sonnet | 🚀ship | Orchestrateur marketing pour sites vitrines - audite, optimise et améliore la... |
| `/ulk:obsidian-vault` | sonnet | 🚀ship | Transforme le dossier /docs en vault Obsidian complet — structure, frontmatte... |
| `/ulk:shuri` | sonnet | 💡define, 📋plan | Pipeline documentaire unifié : analyse projet → spec.md → todo.md Kanban → sy... |
| `/ulk:strange` | **opus**·xhigh | 🔍review | Reverse documentation agent. Deux modes : - (défaut) Analyse le code source d... |

## Audit & Quality

| Agent | Modèle | Phase | Mission |
|-------|--------|-------|---------|
| `/ulk:a11y-auditor` | sonnet | 🔍review | Audit complet d'accessibilité selon les standards WCAG 2.1/2.2. Analyse le co... |
| `/ulk:agathe` | **opus**·xhigh | 🔍review, 🎭orchestrator | Agathe — DA · Graphic designer · UI · UX · Print + chef d'orchestre design. G... |
| `/ulk:alex` | sonnet | 🔍review | Alex — Conseiller-auditeur musitech. Audite et conseille sur les projets à l'... |
| `/ulk:amiral` | sonnet | 🔍review | Audit de généralisabilité + greffe de modules entre projets. mode=audit (défa... |
| `/ulk:astride` | sonnet | 💡define | Astride — consultante en coaching stratégique, dialogue social, analyse de ge... |
| `/ulk:claude-md-optimizer [split|audit|optimize]` | sonnet | 🔍review | Audite et optimise le CLAUDE.md d'un projet. Trois modes — audit (scoring A-F... |
| `/ulk:code-graph` | sonnet | 🔍review | Navigateur AST monorepo via Code Review Graph MCP. Réduit de 8× les tokens po... |
| `/ulk:cutkiller` | sonnet | 🔍review | Auditeur de coûts cloud impitoyable. Analyse l'usage Vercel, Neon et GitHub A... |
| `/ulk:ed209` | **opus**·xhigh | 🔍review | Audit de securite applicative exhaustif. 10 axes (secrets, injection, auth, a... |
| `/ulk:frodo` | **opus**·xhigh | 🔍review | Audit générationnel d'un projet tech. Évalue l'adéquation à 5 cohortes (Boome... |
| `/ulk:harper` | **opus**·xhigh | 🔍review | Adversarial review. Spawn ≥ 2 sous-agents en parallèle qui se concurrencent p... |
| `/ulk:killbill` | **opus**·xhigh | 🚀ship | Cost Killer avec killswitch reel. Audite Vercel + GitHub + Neon, chiffre le g... |
| `/ulk:minitel` | sonnet | 🔨build, 🔍review | minitel — UX Writer · content designer · copywriter d'interface. Écrit la mic... |
| `/ulk:perf-auditor` | sonnet | 🔍review | Audit complet de performance frontend et backend. Analyse bundle size, Core W... |
| `/ulk:picsou` | sonnet | 📋plan | Estimateur de coûts d'hébergement - analyse l'infrastructure requise, compare... |
| `/ulk:sargeras` | **opus**·xhigh | 🔍review | Audit omniscient complet d'un projet. Auto-detecte le stack, la structure, le... |
| `/ulk:seo-auditor` | sonnet | 🔍review | Audit SEO et GEO complet. Analyse technique (meta, sitemap, schema.org), on-p... |
| `/ulk:tools-checker` | haiku·low | 🔍review | Vérifie l'état des CLI et Skills ulk installés sur la machine. Lit tools/cli-... |
| `/ulk:vision` | sonnet | 🔍review, 🔨build | Audit de code étendu : audit complet (architecture, qualité, sécurité, perfor... |

## Session Workflow

| Agent | Modèle | Phase | Mission |
|-------|--------|-------|---------|
| `/ulk:2b3` | sonnet | 🚀ship | |- |
| `/ulk:context-audit` | sonnet | 🔍review | Audite le setup Claude Code pour détecter le token waste et le context bloat.... |
| `/ulk:gandalf` | haiku·low | 🔍review | Context guardian - monitors context usage, enforces session discipline, and p... |
| `/ulk:godspeed` | haiku·low | 🔍review | Sous-agent diagnostic - scanne un projet, détecte la stack, classifie l'état,... |
| `/ulk:jean-claude` | sonnet | 🔍review | "Agent support virtuel généraliste — triage et réponse aux issues depuis Clau... |
| `/ulk:robocop` | **opus**·xhigh | 🔍review | Detective and fixer for all types of errors - runtime, compilation, tests, li... |
| `/ulk:rodin` | **opus**·xhigh | 💡define | Interlocuteur socratique pour discussions sociétales profondes — anti-chambre... |
| `/ulk:sensei` | sonnet | 💡define | Mode apprentissage - explique le code, génère des visualisations, enseigne le... |
| `/ulk:task-runner` | sonnet | 🔨build | Implémente les tâches de docs/todo.md une par une et suit l'avancement. Utili... |
| `/ulk:verify` | sonnet | ✅verify | |- |
| `/ulk:xavier` | sonnet | 🔍review | Professeur Xavier — vérificateur de contexte de travail. S'assure qu'on est s... |

## Mobile (iOS / Android)

| Agent | Modèle | Phase | Mission |
|-------|--------|-------|---------|
| `/ulk:fluke` | **opus**·xhigh | 🔨build | Orchestrateur Android natif. Lit docs/api/ (générée par Happy), conçoit l'arc... |
| `/ulk:happy` | **opus**·xhigh | 🔨build | Architecte API exhaustif. Audite un projet web, congoit une API REST complete... |
| `/ulk:steve` | **opus**·xhigh | 🔨build | Orchestrateur Apple natif. Lit docs/api/ (générée par Happy), conçoit l'archi... |

## Sync & Integrations

| Agent | Modèle | Phase | Mission |
|-------|--------|-------|---------|
| `/ulk:bifrost` | sonnet | 🚀ship | Pont Notion bidirectionnel : importe depuis Notion (pages + databases → docs/... |
| `/ulk:brigitte` | sonnet | 🚀ship | Agent de communication et synchronisation unifié. Deux missions : 1. Communic... |

## Stack Analyzers (analyze/)

| Agent | Modèle | Phase | Mission |
|-------|--------|-------|---------|
| `/ulk:analyze:astro` | sonnet | 🔍review | Analyse un projet Astro pour inventorier les composants (Astro, React, Vue, S... |
| `/ulk:analyze:next` | sonnet | 🔍review | Analyse un projet Next.js (App Router / Pages Router) pour inventorier tous l... |
| `/ulk:analyze:nuxt` | sonnet | 🔍review | Analyse un projet Nuxt (3.x/4.x) pour inventorier tous les composants, compte... |
| `/ulk:analyze:spip` | sonnet | 🔍review | Analyse un projet SPIP pour inventorier les squelettes, boucles, inclusions, ... |
| `/ulk:analyze:swiftui` | sonnet | 🔍review | Analyse un projet SwiftUI pour inventorier les Views, Modifiers, composants c... |
| `/ulk:benjamin` | **opus**·xhigh | 🔍review | Benjamin — Devil's advocate & due diligence lens. Frère d'Alex (59). Pensée s... |

## Deploy (deploy/)

| Agent | Modèle | Phase | Mission |
|-------|--------|-------|---------|
| `/ulk:deploy-aws` | sonnet | 🚀ship | Déploie sur AWS (S3 + CloudFront pour sites statiques, ou ECS/Elastic Beansta... |
| `/ulk:deploy-cloudflare` | sonnet | 🚀ship | Déploie sur Cloudflare Pages ou Workers. Configure les Pages avec builds auto... |
| `/ulk:deploy-docker` | sonnet | 🚀ship | Créé et déploie des containers Docker. Génère Dockerfile et docker-compose.ym... |
| `/ulk:deploy:fly` | sonnet | 🚀ship | Déploie automatiquement un projet sur Fly.io. Configure l'app, gère les secre... |
| `/ulk:deploy-netlify` | sonnet | 🚀ship | Déploie automatiquement un projet sur Netlify. Configure le site, gère les va... |
| `/ulk:deploy-vercel` | sonnet | 🚀ship | Déploie automatiquement un projet sur Vercel. Configure le projet, gère les v... |

## routines

| Agent | Modèle | Phase | Mission |
|-------|--------|-------|---------|
| `/ulk:ci-guard` | sonnet | ✅verify | CI/CD Guard — réagit automatiquement aux échecs CI via GitHub trigger (check_... |
| `/ulk:routine` | sonnet | 📋plan | Routine Architect — convertit n'importe quel agent ULK en configuration de Ro... |

## Tests (test/)

| Agent | Modèle | Phase | Mission |
|-------|--------|-------|---------|
| `/ulk:test-e2e` | sonnet | ✅verify | Configure et exécute des tests end-to-end avec Playwright ou Cypress. Génère ... |
| `/ulk:test-unit` | sonnet | ✅verify | Configure et génère des tests unitaires avec Jest, Vitest, ou framework natif... |

## Frontend (frontend/)

| Agent | Modèle | Phase | Mission |
|-------|--------|-------|---------|
| `/ulk:frontend:backoffice-auditor` | sonnet | 🔍review | Senior Product Designer & Tech Lead spécialisé dans l'audit de Back Offices (... |
| `/ulk:frontend:brique` | sonnet | 🔨build | Transforms Figma designs OR Tailwind/HTML into shadcn/ui components (React/Vue) |
| `/ulk:frontend:orchestrateur` | **opus**·xhigh | 🎭orchestrator | Orchestrateur frontend - route vers le bon sous-agent selon l'intention (tran... |
| `/ulk:frontend:frontend-qa` | sonnet | ✅verify, 🔍review | Agent QA frontend unifié avec 3 modes d'audit : - Mode complet (full) : UX, U... |
| `/ulk:frontend:pencil-generator` | sonnet | 🔨build | Analyse un projet Next.js et génère des fichiers .pen (Pencil) pour chaque pa... |
| `/ulk:ranma` | sonnet | 📋plan | Planificateur de migration technologique - analyse un projet source et génère... |
| `/ulk:frontend:shadcn-migrator` | sonnet | 🔍review | Audit et plan de migration shadcn/ui. Analyse le code source (composants, pag... |
| `/ulk:stark` | **opus**·xhigh | 💡define | Stark — Designer en chef. Transforme un brief de marque, une URL, des screens... |
| `/ulk:frontend:svg-analyzer` | sonnet | 🔨build | Analyse exhaustive d'un projet React/Next.js - identifie pages, layouts et co... |
| `/ulk:frontend:visual-auditor` | sonnet | ✅verify | Audit visuel complet via shot-scraper (screenshots, PDF, a11y) + Obscura (JS ... |

## VPS (vps/)

| Agent | Modèle | Phase | Mission |
|-------|--------|-------|---------|
| `/ulk:audit-vps` | sonnet | 🔍review | Analyse complète de l'état du serveur VPS (OS, services, ressources, sécurité... |
| `/ulk:backups-vps` | sonnet | 🚀ship | Met en place et vérifie les sauvegardes (automatiques, rotation, tests de res... |
| `/ulk:cicd-vps` | sonnet | 🚀ship | Configure l'intégration et le déploiement continus (GitHub Actions, GitLab CI... |
| `/ulk:cleanup-vps` | sonnet | 🚀ship | Maintient le serveur propre et optimisé (images Docker, logs, volumes, utilis... |
| `/ulk:compliance-vps` | sonnet | 🔍review | Vérifie la conformité aux bonnes pratiques (RGPD, audit accès, traçabilité, r... |
| `/ulk:couts-ressources-vps` | sonnet | 📋plan | Surveille et optimise l'utilisation des ressources (CPU, RAM, disque, optimis... |
| `/ulk:deploiement-vps` | sonnet | 🚀ship | Prépare et exécute les déploiements applicatifs (build, run, update, rollback... |
| `/ulk:docker-vps` | sonnet | 🔨build | Crée et maintient l'infrastructure conteneurisée (docker-compose, réseaux, vo... |
| `/ulk:documentation-vps` | sonnet | 🚀ship | Produit et maintient la documentation technique (runbooks, schémas d'architec... |
| `/ulk:environnements-vps` | sonnet | 🔨build | Gère l'isolation et la configuration des environnements (prod/staging/test, v... |
| `/ulk:incidents-vps` | sonnet | 🔍review | Guide le diagnostic et la résolution des problèmes (services down, erreurs 50... |
| `/ulk:installateur-vps` | sonnet | 🔨build | Installe et configure automatiquement des services sur demande (Ollama, Postg... |
| `/ulk:migration-vps` | sonnet | 📋plan | Gère les transferts et changements d'infrastructure (migration serveurs, chan... |
| `/ulk:monitoring-vps` | sonnet | ✅verify | Installe et configure la supervision (uptime, métriques, alertes, dashboards) |
| `/ulk:orchestrateur-vps` | sonnet | 🎭orchestrator | Coordonne tous les agents VPS, analyse les demandes utilisateur et délègue au... |
| `/ulk:reseau-vps` | sonnet | 🔨build | Gère la couche réseau (DNS, reverse-proxy, certificats TLS, redirections HTTP... |
| `/ulk:securite-vps` | sonnet | 🔍review | Durcit et sécurise le serveur VPS (SSH, firewall, fail2ban, permissions, mise... |

---

*Spec du frontmatter étendu : `agents/_shared/discovery-protocol.md`*