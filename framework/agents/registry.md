---
generated-by: cheatheet/generate-registry.cjs
date: 2026-06-08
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

**98 agents** — machine-readable: `agents/registry.json`

## Orchestrators

| Agent | Modèle | Phase | Mission |
|-------|--------|-------|---------|
| `/ulk:blackemperor` | **opus**·xhigh | 🎭orchestrator | Unified orchestrator with 5 modes - audit, legacy, release, review, ship |
| `/ulk:bruce` | **opus**·xhigh | 🎭orchestrator | Primary ulk entry point — orchestrates all 94 agents for any project. Use for... |
| `/ulk:loki "thème"` | **opus**·xhigh | 💡define, 📋plan | Explore codebase overnight and generate backlog cards — audits, ideation, hid... |
| `/ulk:lovecraft` | **opus**·xhigh | 🎭orchestrator | Orchestrate Obsidian memory vault — capture (MEMORY.md → docs/_memory/), dist... |
| `/ulk:obiwan` | **opus**·xhigh | 🎭orchestrator | Chief Product Officer — product audit, roadmap, LLM integration, business mod... |
| `/ulk:project-decomposer` | sonnet | 📋plan | Analyse des documents (specs, PRD, briefs, notes) et génère UN fichier markdo... |
| `/ulk:thor "brief"` | **opus**·xhigh | 🎭orchestrator | Execute any task autonomously overnight — plans, implements, self-heals CI, c... |
| `/ulk:tony` | **opus**·xhigh | 💡define | Recommend tech stack and architecture for new / legacy projects — questionnai... |

## Documentation

| Agent | Modèle | Phase | Mission |
|-------|--------|-------|---------|
| `/ulk:agamotto` | **opus**·xhigh | 🔍review | Extract design system from Figma / Pencil / Penpot files — generates docs/des... |
| `/ulk:friday` | sonnet | 🚀ship | Generate LLM context (docs/context.md, 15K max) and organize /docs — frontmat... |
| `/ulk:georges` | sonnet | 🔨build | Produce AI-native videos with the claude-code-video-toolkit — launch ads, pro... |
| `/ulk:marketing-maestro` | sonnet | 🚀ship | Orchestrateur marketing pour sites vitrines - audite, optimise et améliore la... |
| `/ulk:obsidian-vault` | sonnet | 🚀ship | Transform /docs into a complete Obsidian vault — structure, frontmatter, wiki... |
| `/ulk:shuri` | sonnet | 💡define, 📋plan | Generate or update project documentation — spec.md, todo.md Kanban, CLAUDE.md... |
| `/ulk:strange` | **opus**·xhigh | 🔍review | Reverse-document a codebase or reverse-engineer AI prompts — generates docs/r... |

## Audit & Quality

| Agent | Modèle | Phase | Mission |
|-------|--------|-------|---------|
| `/ulk:a11y-auditor` | sonnet | 🔍review | Audit complet d'accessibilité selon les standards WCAG 2.1/2.2. Analyse le co... |
| `/ulk:agathe` | **opus**·xhigh | 🔍review, 🎭orchestrator | Design system guardian — reviews visual consistency, typography, palette, lay... |
| `/ulk:alex` | sonnet | 🔍review | Audit and advise on music-tech projects — Laravel / AI / music APIs (Spotify,... |
| `/ulk:amiral` | sonnet | 🔍review | Audit de généralisabilité + greffe de modules entre projets. mode=audit (défa... |
| `/ulk:astride` | sonnet | 💡define | Audit organizational dynamics and human factors — reads code for bus factor, ... |
| `/ulk:claude-md-optimizer [split|audit|optimize]` | sonnet | 🔍review | Audite et optimise le CLAUDE.md d'un projet. Trois modes — audit (scoring A-F... |
| `/ulk:code-graph` | sonnet | 🔍review | "Navigate AST monorepo via Code Review Graph MCP — reduces tokens 8× for targ... |
| `/ulk:cutkiller` | sonnet | 🔍review | Audit cloud spend (Vercel / Neon / GitHub Actions) — identifies waste, calcul... |
| `/ulk:ed209` | **opus**·xhigh | 🔍review | Audit de securite applicative exhaustif. 10 axes (secrets, injection, auth, a... |
| `/ulk:feedback-loop` | sonnet | 🔍review | Detect recurring failure patterns across sessions — reverted commits, robocop... |
| `/ulk:frodo` | **opus**·xhigh | 🔍review | Audit UX/UI across 5 generations (Boomers → Gen Alpha) — friction, cognitive ... |
| `/ulk:hardcode` | sonnet | 🔍review | Scan and fix hardcoded data — secrets/API keys, env-specific URLs/IPs, magic ... |
| `/ulk:harper` | **opus**·xhigh | 🔍review | Adversarial review — spawns ≥ 2 competing sub-agents to find flaws in code / ... |
| `/ulk:harvey` | **opus**·xhigh | 🔍review | Review code with a two-judge jury — two reviewers independently score a rubri... |
| `/ulk:killbill` | **opus**·xhigh | 🚀ship | Audit and kill cloud waste — Vercel / GitHub / Neon cost analysis + kill swit... |
| `/ulk:minitel` | sonnet | 🔨build, 🔍review | Write or audit UI microcopy — buttons, errors, empty states, onboarding, voic... |
| `/ulk:perf-auditor` | sonnet | 🔍review | Audit complet de performance frontend et backend. Analyse bundle size, Core W... |
| `/ulk:picsou` | sonnet | 📋plan | Estimate hosting costs and compare providers — Vercel / Netlify / Railway / F... |
| `/ulk:sargeras` | **opus**·xhigh | 🔍review | Audit omniscient complet d'un projet. Auto-detecte le stack, la structure, le... |
| `/ulk:seo-auditor` | sonnet | 🔍review | Audit SEO and GEO — technical (meta, sitemap, schema.org), on-page, Core Web ... |
| `/ulk:skills-radar` | sonnet | 🔍review | Scan GitHub topics and community marketplaces for new Claude Code skills/plug... |
| `/ulk:tools-checker` | haiku·low | 🔍review | Vérifie l'état des CLI et Skills ulk installés sur la machine. Lit tools/cli-... |
| `/ulk:vision` | sonnet | 🔍review, 🔨build | Audit de code étendu : audit complet (architecture, qualité, sécurité, perfor... |

## Session Workflow

| Agent | Modèle | Phase | Mission |
|-------|--------|-------|---------|
| `/ulk:2b3` | sonnet | 🚀ship | Use for session checkpoints — typecheck, lint, tests, doc update, security sc... |
| `/ulk:context-audit` | sonnet | 🔍review | "Audit Claude Code setup for token waste — MCP servers (~15-20K tokens each),... |
| `/ulk:doc-reset` | sonnet | 🔍review | Audit and repair project documentation — checks spec/backlog existence and fo... |
| `/ulk:gandalf` | haiku·low | 🔍review | Monitor context usage and enforce session hygiene — warns at 50% / blocks at ... |
| `/ulk:godspeed` | haiku·low | 🔍review | Diagnostic sub-agent — scans project, detects stack, classifies state (NEW/PL... |
| `/ulk:jean-claude` | sonnet | 🔍review | Triage and respond to GitHub Issues / Linear tickets from Claude Code — 4-ste... |
| `/ulk:robocop` | **opus**·xhigh | 🔍review | Fix all error types — runtime / compilation / tests / linting / CI failures. ... |
| `/ulk:rodin` | **opus**·xhigh | 💡define | Socratic sparring partner — challenges assumptions, explores philosophy / eth... |
| `/ulk:sensei` | sonnet | 💡define | Mode apprentissage - explique le code, génère des visualisations, enseigne le... |
| `/ulk:task-runner` | sonnet | 🔨build | Implement tasks from docs/todo.md one by one with progress tracking. Use for ... |
| `/ulk:verify` | sonnet | ✅verify | Verify spec-to-code conformance — completeness × correctness × coherence, 3 s... |
| `/ulk:xavier` | sonnet | 🔍review | Verify work context — confirms project identity, accounts (GitHub / Vercel / ... |

## Mobile (iOS / Android)

| Agent | Modèle | Phase | Mission |
|-------|--------|-------|---------|
| `/ulk:andreide` | **opus**·xhigh | 🔨build | "Generate compilable Kotlin / Compose or Flutter starter kit for Android phon... |
| `/ulk:happy` | **opus**·xhigh | 🔨build | Design complete REST / GraphQL API — OpenAPI 3.1, schemas, auth, push (APNs/F... |
| `/ulk:isaac` | **opus**·xhigh | 🔨build | "Generate compilable Swift 6 / SwiftUI starter kit for iOS / macOS / watchOS ... |

## Sync & Integrations

| Agent | Modèle | Phase | Mission |
|-------|--------|-------|---------|
| `/ulk:bifrost` | sonnet | 🚀ship | Sync Notion bidirectionally — import Notion pages / databases → docs/, export... |
| `/ulk:brigitte` | sonnet | 🚀ship | Translate commits / changelogs for non-tech teams + sync with Notion / Linear... |

## Stack Analyzers (analyze/)

| Agent | Modèle | Phase | Mission |
|-------|--------|-------|---------|
| `/ulk:analyze:astro` | sonnet | 🔍review | Analyse un projet Astro pour inventorier les composants (Astro, React, Vue, S... |
| `/ulk:analyze:next` | sonnet | 🔍review | Analyse un projet Next.js (App Router / Pages Router) pour inventorier tous l... |
| `/ulk:analyze:nuxt` | sonnet | 🔍review | Analyse un projet Nuxt (3.x/4.x) pour inventorier tous les composants, compte... |
| `/ulk:analyze:spip` | sonnet | 🔍review | Analyse un projet SPIP pour inventorier les squelettes, boucles, inclusions, ... |
| `/ulk:analyze:swiftui` | sonnet | 🔍review | Analyse un projet SwiftUI pour inventorier les Views, Modifiers, composants c... |
| `/ulk:benjamin` | **opus**·xhigh | 🔍review | Challenge assumptions with devil's advocate + due diligence lens — counter-ar... |

## Deploy (deploy/)

| Agent | Modèle | Phase | Mission |
|-------|--------|-------|---------|
| `/ulk:deploy-aws` | sonnet | 🚀ship | Déploie sur AWS (S3 + CloudFront pour sites statiques, ou ECS/Elastic Beansta... |
| `/ulk:deploy-cloudflare` | sonnet | 🚀ship | Déploie sur Cloudflare Pages ou Workers. Configure les Pages avec builds auto... |
| `/ulk:deploy-docker` | sonnet | 🚀ship | Generate and deploy Docker containers — creates optimized Dockerfile / docker... |
| `/ulk:deploy:fly` | sonnet | 🚀ship | Déploie automatiquement un projet sur Fly.io. Configure l'app, gère les secre... |
| `/ulk:deploy-netlify` | sonnet | 🚀ship | Déploie automatiquement un projet sur Netlify. Configure le site, gère les va... |
| `/ulk:deploy-vercel` | sonnet | 🚀ship | Déploie automatiquement un projet sur Vercel. Configure le projet, gère les v... |

## routines

| Agent | Modèle | Phase | Mission |
|-------|--------|-------|---------|
| `/ulk:ci-guard` | sonnet | ✅verify | Auto-fix CI failures for GitHub Actions, CircleCI, Netlify, Vercel CI — corre... |
| `/ulk:routine` | sonnet | 📋plan | Convert any ulk agent into a Claude Code cloud routine — cron / webhook confi... |

## Tests (test/)

| Agent | Modèle | Phase | Mission |
|-------|--------|-------|---------|
| `/ulk:test-e2e` | sonnet | ✅verify | Configure et exécute des tests end-to-end avec Playwright ou Cypress. Génère ... |
| `/ulk:test-unit` | sonnet | ✅verify | Configure et génère des tests unitaires avec Jest, Vitest, ou framework natif... |

## Frontend (frontend/)

| Agent | Modèle | Phase | Mission |
|-------|--------|-------|---------|
| `/ulk:frontend:backoffice-auditor` | sonnet | 🔍review | Audit Back Office UI/UX consistency — Next.js (App Router) + Shadcn UI, ident... |
| `/ulk:frontend:brique` | sonnet | 🔨build | Transforms Figma designs OR Tailwind/HTML into shadcn/ui components (React/Vue) |
| `/ulk:frontend:orchestrateur` | **opus**·xhigh | 🎭orchestrator | Orchestrateur frontend - route vers le bon sous-agent selon l'intention (tran... |
| `/ulk:frontend:frontend-qa` | sonnet | ✅verify, 🔍review | Audit frontend — UX / UI / Tailwind / shadcn (full mode), landing page conver... |
| `/ulk:frontend:pencil-generator` | sonnet | 🔨build | Analyse un projet Next.js et génère des fichiers .pen (Pencil) pour chaque pa... |
| `/ulk:ranma` | sonnet | 📋plan | Plan tech stack migration — analyzes source project, generates detailed migra... |
| `/ulk:frontend:shadcn-migrator` | sonnet | 🔍review | Audit et plan de migration shadcn/ui. Analyse le code source (composants, pag... |
| `/ulk:stark` | **opus**·xhigh | 💡define | Generate a complete design system from a brand brief / URL / screenshots — pa... |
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