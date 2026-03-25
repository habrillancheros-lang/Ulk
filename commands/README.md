# ulk Commands

Custom Commands pour Claude Code - agents spécialisés pour le développement.

## Installation

Depuis la racine du repo :

```bash
./install.sh
```

Cela crée un symlink `~/.claude/commands/ulk` → `./commands/`

## Désinstallation

```bash
./uninstall.sh
```

## Usage

Dans Claude Code, invoquez les agents avec :

```
/ulk:agents:shuri
/ulk:agents:vision
/ulk:agents:friday
/ulk:analyze:nuxt
...
```

## Agents disponibles

### Workflow (`/ulk:agents:*`)

| Agent | Description |
|-------|-------------|
| `bruce` | Point d'entrée principal ulk : idée → projet complet |
| `godspeed` | Sous-agent diagnostic : scan projet, détecte stack, classifie état |
| `shuri` | Doc pipeline : spec → todo Kanban → sync locale → conversion (fusionne spec-writer + todo-generator + sync-local + kanban-converter) |
| `task-runner` | Exécute et track les tâches |
| `vision` | Code audit (8 dimensions, score /10) + simplification via /simplify (fusionne code-auditor + code-simplifier) |
| `a11y-auditor` | Audit accessibilité WCAG |
| `perf-auditor` | Audit performance |
| `friday` | Docs manager : context.md snapshot + /docs organisation, health (fusionne context-generator + documentalist) |
| `robocop` | Détective et fixeur d'erreurs (runtime, compilation, tests, linting) |
| `blackemperor` | Orchestrateur unifié 5 modes : audit, legacy, release, review, ship |
| `bifrost` | Notion bridge : import (Notion → local) + export (Markdown → Notion QA) (fusionne notion-importer + beetlejuice) |
| `brigitte` | Communications bienveillantes + sync Notion/Linear |
| `picsou` | Estimation coûts d'hébergement multi-providers |
| `steve` | API mobile + SwiftUI : audit web → API → starter kit |
| `ranma` | Planificateur de migration (WP→SPIP, Next→Nuxt, etc.) |
| `seo-auditor` | Audit SEO & GEO (technique, on-page, AI citations) |
| `gandalf` | Context guardian (hygiène de session, discipline) |
| `marketing-maestro` | Marketing showcase : CRO, copywriting |
| `sensei` | Mode apprentissage : explications, diagrammes, visualisations |
| `astride` | Snobisme de combat : code review sarcastique, conseils en vraie vie |
| `obsidian-vault` | /docs → vault Obsidian + todos → Kanban boards |
| `amiral` | Audit généralisabilité → branche autonome/open-source |
| `claude-md-optimizer` | Audit + optimisation CLAUDE.md |
| `project-decomposer` | Specs → prompts Claude Code autonomes |

### Analyzers (`/ulk:analyze:*`)

| Analyzer | Stack |
|----------|-------|
| `nuxt` | Nuxt 3/4 |
| `next` | Next.js 13-15 |
| `astro` | Astro 3-5 |
| `spip` | SPIP 3-5 |
| `swiftui` | SwiftUI iOS/macOS |

### Deploy (`/ulk:deploy:*`)

| Agent | Platform |
|-------|----------|
| `vercel` | Vercel (Next.js, Nuxt, Astro, SvelteKit, static) |
| `netlify` | Netlify (JAMstack, serverless functions) |
| `cloudflare` | Cloudflare Pages + Workers |
| `docker` | Docker containerization + docker-compose |
| `aws` | AWS (S3+CloudFront, ECS, Elastic Beanstalk) |

### Frontend (`/ulk:frontend:*`)

| Agent | Description |
|-------|-------------|
| `orchestrateur` | Orchestrateur frontend - route vers le bon agent |
| `brique` | Figma OU HTML/Tailwind → composants shadcn/ui (React/Vue) |
| `frontend-qa` | Audit frontend UX/UI (full, landing, shadcn) |
| `visual-auditor` | Audit visuel via Chrome DevTools MCP |
| `backoffice-auditor` | Audit cohérence Back Office (Next.js + Shadcn) |
| `svg-analyzer` | Analyse React/Next.js → inventaire pages/composants → génère SVG via Shad2SVG |
| `pencil-generator` | Analyse Next.js → génère fichiers .pen pour Pencil (pages, layouts, tokens) |

### Test (`/ulk:test:*`)

| Agent | Framework |
|-------|-----------|
| `unit` | Jest, Vitest - tests unitaires |
| `e2e` | Playwright, Cypress - tests end-to-end |

## Orchestrateur blackemperor

L'orchestrateur unifié `blackemperor` combine plusieurs agents en 5 modes :

**Usage :** `/ulk:agents:blackemperor` ou via les commandes raccourcies

### mode=audit (`"audit-complet"`)
shuri spec → [vision + perf-auditor + a11y-auditor] (parallèle) → shuri todo

### mode=legacy (`"legacy-revival"`)
shuri spec → vision audit → [vision simplify + perf-auditor] (parallèle) → robocop → shuri sync

### mode=release (`"pre-release"`)
[vision + perf-auditor + a11y-auditor] (parallèle) → robocop → tests → GO/NO-GO

### mode=review (`"review"`)
extraction exigences → analyse complétude → matrice → gaps → todo

### mode=ship (`"ship"`)
vision simplify → shuri sync → friday context → release

## Structure

```
commands/
├── agents/           # Agents workflow
│   ├── shuri.md           # Doc pipeline (spec → todo → sync)
│   ├── vision.md          # Code audit + simplification
│   ├── friday.md          # Docs manager + context
│   ├── bifrost.md         # Notion bridge (import + export)
│   ├── blackemperor.md    # Unified orchestrator (5 modes)
│   ├── bruce.md           # Point d'entrée principal ulk
│   ├── steve.md           # API mobile + SwiftUI
│   ├── gandalf.md         # Context guardian
│   └── ...
├── analyze/          # Stack analyzers (5)
│   ├── nuxt.md
│   ├── next.md
│   ├── astro.md
│   ├── spip.md
│   └── swiftui.md
├── deploy/           # Deployment agents (5)
│   ├── vercel.md
│   ├── netlify.md
│   ├── cloudflare.md
│   ├── docker.md
│   └── aws.md
├── frontend/         # Frontend agents (7)
│   ├── orchestrateur.md   # Frontend orchestrator
│   ├── brique.md          # Figma/HTML → shadcn/ui
│   ├── frontend-qa.md     # Audit frontend UX/UI
│   ├── visual-auditor.md  # Audit visuel Chrome DevTools
│   ├── backoffice-auditor.md  # Audit cohérence BO
│   ├── svg-analyzer.md    # SVG mockup generator
│   └── pencil-generator.md    # Next.js → .pen files
├── test/             # Test agents (2)
│   ├── unit.md
│   └── e2e.md
└── README.md
```

## Format des commandes

Chaque fichier `.md` utilise le format :

```yaml
---
description: 'Description affichée dans Claude Code'
---

# Instructions de l'agent
...
```

## Développement

Pour ajouter un agent :

1. Créer `agents/nom-agent.md` ou `analyze/stack.md`
2. Ajouter le frontmatter `description`
3. Écrire les instructions
4. L'agent est immédiatement disponible (symlink)
