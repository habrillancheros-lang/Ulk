# ulk 🐺

AI Development Toolkit pour Claude Code.

[![Live Demo](https://img.shields.io/badge/demo-live-blue)](https://izo.github.io/ulk/)
[![GitHub](https://img.shields.io/github/stars/izo/ulk?style=social)](https://github.com/izo/ulk)
[![Version](https://img.shields.io/badge/version-3.5.0-purple)](https://github.com/izo/ulk/releases)

## Pourquoi "ulk" ?

**Bruce**, de son vrai nom **Ulk**, est un Vallhund suédois — une race de chien viking millénaire, trapue et intrépide, surnommée "le chien des Vikings".

Comme son ancêtre qui accompagnait les drakkars à travers les mers nordiques, Ulk accompagne les développeurs à travers les océans de code. Petit mais costaud, il ne recule devant aucun défi : audits de sécurité, refactoring de legacy code, ou déploiement à 3h du matin.

> Le nom "ulk" signifie "loup" en vieux norrois. Car sous ses airs adorables, Bruce est un gardien féroce de la qualité du code.

## Installation

```bash
curl -fsSL https://raw.githubusercontent.com/izo/ulk/main/install-remote.sh | bash
```

Après installation, utilisez `/ulk:update` pour mettre à jour.

## Désinstallation

```bash
# Depuis le dossier ulk cloné
./uninstall.sh

# Ou directement
rm -rf ~/.claude/commands/ulk
```

Options disponibles :
- `--force` ou `-f` : Supprime sans confirmation
- `--dry-run` : Affiche ce qui serait supprimé sans rien faire

## Commandes disponibles

### Agents de développement (`/ulk:*`)

| Commande | Description |
|----------|-------------|
| `bruce` | Point d'entrée principal ulk : idée → projet complet |
| `godspeed` | Diagnostic sous-agent : scan, détection stack, classification |
| `shuri` | Doc pipeline : spec → todo Kanban → sync locale → conversion (fusionne spec-writer + todo-generator + sync-local + kanban-converter) |
| `task-runner` | Exécute les tâches du todo.md (/batch: autonome, /schedule: planifié) |
| `vision` | Code audit (8 dimensions, score /10) + simplification via /simplify (fusionne code-auditor + code-simplifier) |
| `a11y-auditor` | Audit accessibilité WCAG 2.1/2.2 |
| `perf-auditor` | Audit performance et Core Web Vitals |
| `2b3` | Routine fin de session : vérif code → conformité CLAUDE.md → docs → todo → simplify → Code Review → commit |
| `friday` | Docs manager : context.md snapshot + /docs organisation, health (fusionne context-generator + documentalist) |
| `robocop` | Détective et fixeur d'erreurs (/batch: auto-fix, Agent Teams: multi-hypothèses) |
| `blackemperor` | Orchestrateur unifié 5 modes : audit, legacy, release, review, ship |
| `bifrost` | Notion bridge : import (Notion → local) + export (Markdown → Notion QA) (fusionne notion-importer + beetlejuice) |
| `brigitte` | Communications bienveillantes + sync Notion/Linear |
| `picsou` | Estimation coûts d'hébergement multi-providers |
| `steve` | API mobile + SwiftUI : audit web → API → starter kit |
| `ranma` | Planificateur de migration (WP→SPIP, Next→Nuxt, etc.) |
| `seo-auditor` | Audit SEO & GEO (technique, on-page, AI citations) |
| `gandalf` | Context guardian (Automemory, /schedule proactif, hygiène de session) |
| `marketing-maestro` | Marketing showcase : CRO, copywriting |
| `sensei` | Mode apprentissage : explications, diagrammes, visualisations |
| `astride` | Snobisme de combat : code review sarcastique, conseils en vraie vie |
| `obsidian-vault` | Transforme /docs en vault Obsidian + todos → Kanban boards |
| `lovecraft` | Super agent documentation Obsidian : audit doc → reconstruction → organisation → vault. Orchestre shuri, strange, friday, obsidian-vault |
| `amiral` | Audit de généralisabilité : secrets, couplages, deps → rapport + branche amiral |
| `claude-md-optimizer` | Audit + optimisation CLAUDE.md |
| `project-decomposer` | Specs → prompts Claude Code autonomes |
| `strange` | Documentation inversée : reconstitue docs complètes depuis le code |
| `agamotto` | Reverse design system : Figma/Pencil/Penpot → tokens, composants, patterns |
| `tools-checker` | Diagnostic environnement : CLI + Skills installés |
| `happy` | Architecte API exhaustif : audit web → API REST/GraphQL → docs/api/ (OpenAPI 3.1, auth, push) · Prérequis pour Steve + Fluke |
| `fluke` | Orchestrateur Android natif : lit docs/api/ (Happy) → Kotlin/Compose ou Flutter starter → Google Play |
| `sargeras` | Audit omniscient : 10 axes, métriques quantitatives, scores, verdict production-ready |

### Orchestrateur blackemperor (`/ulk:blackemperor`)

5 modes de workflow automatisé :

| Mode | Invocation | Description |
|------|-----------|-------------|
| audit | `"audit-complet"` | spec + code + perf + a11y + todo (5 agents en parallèle) |
| legacy | `"legacy-revival"` | doc + simplify + fix + optimize (6 agents) |
| release | `"pre-release"` | Checklist pre-release + GO/NO-GO |
| review | `"review"` | Complétude code vs spec/prompt/issue |
| ship | `"ship"` | simplify + docs + sync + release |

### Frontend (`/ulk:frontend:*`)

| Commande | Description |
|----------|-------------|
| `orchestrateur` | Route vers le bon agent frontend selon l'intention |
| `brique` | Figma/HTML → shadcn/ui pixel-perfect (React/Vue, Next/Nuxt) |
| `frontend-qa` | Audit frontend UX/UI (full, landing, shadcn) |
| `visual-auditor` | Audit visuel via Chrome DevTools MCP |
| `backoffice-auditor` | Audit cohérence Back Office (Next.js + Shadcn) |
| `svg-analyzer` | Analyse React/Next.js → SVG via Shad2SVG |
| `pencil-generator` | Génère fichiers .pen depuis Next.js |

### Analyseurs de stack (`/ulk:analyze:*`)

| Commande | Description |
|----------|-------------|
| `nuxt` | Analyse Nuxt 3/4, SSR, Nuxt UI |
| `next` | Analyse Next.js 13-15, App Router, RSC |
| `astro` | Analyse Astro 3-5, Islands Architecture |
| `swiftui` | Analyse SwiftUI, MVVM/TCA |
| `spip` | Analyse SPIP 3-5, squelettes, CVT |

### Déploiement (`/ulk:deploy:*`)

| Commande | Description |
|----------|-------------|
| `vercel` | Déploie sur Vercel |
| `netlify` | Déploie sur Netlify |
| `cloudflare` | Déploie sur Cloudflare Pages/Workers |
| `docker` | Build et déploie containers Docker |
| `aws` | Déploie sur AWS S3/CloudFront/ECS |

### Tests (`/ulk:test:*`)

| Commande | Description |
|----------|-------------|
| `unit` | Configure tests unitaires Jest/Vitest |
| `e2e` | Configure tests E2E Playwright/Cypress |

### Agents VPS (`/ulk:vps:*`)

17 agents pour gérer vos serveurs multi-projets :

`orchestrateur` · `audit` · `securite` · `reseau` · `docker` · `deploiement` · `cicd` · `monitoring` · `backups` · `incidents` · `migration` · `cleanup` · `documentation` · `compliance` · `couts-ressources` · `environnements` · `installateur`

## CLI Tools & Skills

Les agents ulk preferent les CLI aux MCP pour reduire la consommation de contexte (un MCP injecte 40-50% du contexte avant toute action utile).

### Regle

- CLI disponible → l'utiliser (0 tokens de contexte)
- CLI absent, MCP configure → utiliser le MCP
- Ni l'un ni l'autre → informer l'utilisateur

### CLI recommandes

| Outil | Remplace | Categorie |
|-------|----------|-----------|
| `gh` | GitHub MCP | VCS |
| `vercel` | Vercel MCP | Deploy |
| `neonctl` | Neon MCP | Database |
| `asc` | — | Apple |
| `spip` | — | CMS |

### Skills custom ulk

12 skills installes automatiquement dans `~/.claude/skills/ulk-*/` :

`ulk-github` · `ulk-deploy-vercel` · `ulk-neon` · `ulk-docker` · `ulk-spip` · `ulk-asc` · `ulk-figma` · `ulk-shadcn` · `ulk-pgcli` · `ulk-pandoc` · `ulk-productivity` · `ulk-find-skill`

### Skills communautaires recommandés

```bash
./install.sh --with-community-skills  # frontend-design, react-best-practices, find-skills, shadcn/ui

# Ou manuellement :
bunx --bun skills add shadcn/ui       # Skill officiel shadcn/ui (brique, frontend-qa, backoffice-auditor, shadcn-migrator)
npx skills add anthropics/skills --skill frontend-design -a claude-code -g -y
npx skills add vercel-labs/agent-skills --skill react-best-practices -a claude-code -g -y
```

### Diagnostic

```bash
./tools/check-tools.sh              # Diagnostic CLI + Skills
./install.sh --check-tools          # Idem via l'installeur
```

## Site web

Le site de documentation est disponible sur [izo.github.io/ulk](https://izo.github.io/ulk/).

### Raccourcis clavier

| Touche | Action |
|--------|--------|
| `T` | Toggle light/dark mode |
| `D` | Scroll vers Installation |
| `C` | Ouvrir GitHub (clone) |
| `S` | Ouvrir GitHub (source) |

### Design

- Style inspiré de [Zed.dev](https://zed.dev)
- Police IBM Plex Mono / IBM Plex Sans
- Dark mode avec persistance localStorage
- Respect de `prefers-color-scheme`

## Features Claude Code natives intégrées

Les agents ulk tirent parti des features natives de Claude Code :

| Feature | Agents concernés | Usage |
|---------|-----------------|-------|
| **`/batch`** | task-runner, vision, robocop, bruce | Exécution autonome multi-tâches (remplace /ralph-loop) |
| **Automemory** | gandalf, bruce, godspeed, task-runner, 2b3 | Persistance inter-sessions (état projet, vélocité, patterns) |
| **`/schedule`** | vision, gandalf, 2b3, task-runner | Audits et checkpoints planifiés (cron) |
| **Code Review natif** | 2b3 (Phase 4.5), bruce (Phase 5), blackemperor | Quality gate PR-level avant commit |
| **`/simplify`** | vision, 2b3 (Phase 4) | Simplification automatique (3 agents parallèles) |
| **Agent Teams** | blackemperor, robocop, frontend orchestrator | Teammates parallèles avec communication croisée |

## Workflows recommandés

### Nouveau projet
```
/ulk:shuri mode=full → /ulk:task-runner
```

### Audit complet (automatisé)
```
/ulk:blackemperor  # ou "audit-complet"
# mode=audit : shuri spec → [vision + perf-auditor + a11y-auditor] (parallel) → shuri todo
```

### Code legacy
```
/ulk:blackemperor  # ou "legacy-revival"
# mode=legacy : shuri spec → vision audit → [vision simplify + perf-auditor] (parallel) → robocop → shuri sync
```

### Pre-release check
```
/ulk:blackemperor  # ou "pre-release"
# mode=release : [audits parallèles] → robocop → tests → Verdict GO/NO-GO
```

### Todo.md Kanban Obsidian (automatique)

Les agents principaux vérifient et mettent à jour `docs/todo.md` en format Monoboard Kanban Obsidian (`kanban-plugin: board`) :

- **godspeed** — détecte le format (kanban/legacy) et rapporte les stats par colonne
- **bruce** — Phase 0.5 : propose la conversion si format legacy, affiche les colonnes en mode Resume
- **robocop** — marque la tâche liée comme done, ou crée une carte `#FIX-NNN` dans `## Done`
- **blackemperor** — Phase 0 dans tous les modes ; mode=review écrit des cartes `#REV-NNN` dans `## Todo`

```
# Convertir un todo.md legacy en Monoboard Kanban
/ulk:shuri mode=convert
```

### Figma → Code pixel-perfect
```
# Setup (une fois par projet)
/figma:create-design-system-rules

# Conversion (95-100% fidélité)
/ulk:frontend:brique
```

### API mobile + Apple native
```
/ulk:steve
# Audit web → design API → docs/api/ + SwiftUI starter kit
```

### Génération SVG de maquettes
```
/svg-analyzer
# Phase 1 : Analyse projet → ANALYSE_PAGES.md
# Phase 2 : Génération SVG → output/*.svg + index.html
```

### /docs → Vault Obsidian (hub complet)
```
/ulk:lovecraft
# Audit doc (score /100) → reconstruction manquants → organisation → vault complet
# Orchestre shuri + strange + friday + obsidian-vault
# Génère REQUIREMENTS.md (plugins, MCPs, skills, CLIs)

/ulk:obsidian-vault  # vault seul (sans audit ni reconstruction)
```

### Préparer un fork propre / open-source
```
/ulk:amiral
# Audit généralisabilité → rapport scoré /100 → plan branche amiral + prompts
```

### Audit omniscient (état des lieux complet)
```
/ulk:sargeras
# Auto-détecte stack → métriques quantitatives → 10 axes → docs/audits/sargeras-YYYY-MM-DD.md
```

### Audit manuel (pas à pas)
```
/ulk:vision → /ulk:perf-auditor → /ulk:a11y-auditor
```

### Nouveau serveur VPS
```
/ulk:vps:audit → /ulk:vps:securite → /ulk:vps:docker → /ulk:vps:reseau
```

## Contribution

Les commandes sont définies dans [`site/data/commands.json`](site/data/commands.json).

Pour proposer un nouvel agent : [Ouvrir une issue](https://github.com/izo/ulk/issues/new)

## Auteur

Réalisé par **Mathieu Drouet** pour [regrets.app](https://regrets.app)

## Licence

MIT
