# ulk — AI-Assisted Development Toolkit

> **Compatible avec** : OpenAI Codex CLI · Mistral Vibe · Google Gemini CLI (voir aussi `GEMINI.md`)
>
> ulk est un monorepo de **<!-- ulk:count:roster -->78<!-- /ulk:count --> agents IA spécialisés** pour Claude Code, portable vers d'autres CLI LLM.
> Ce fichier fournit le contexte projet pour que l'agent puisse travailler efficacement dans ce repo.

## Qu'est-ce qu'ulk ?

ulk est une boîte à outils de développement assisté par IA — une collection de prompts d'agents spécialisés (custom commands Claude Code) + un CLI Go pour les installer/gérer. Les agents couvrent tout le cycle de développement : orchestration, audit, documentation, déploiement, frontend, mobile, VPS.

**Structure principale :**
```
framework/
├── agents/          # agents .md avec frontmatter YAML
│   ├── _shared/     # Protocoles partagés (base-rules, context-hygiene, etc.)
│   ├── orchestrators/  # Bruce, Blackemperor, Tony, Obiwan, Lovecraft
│   ├── audit/       # Sargeras, ED-209, Harper, Vision, Perf, SEO, A11y
│   ├── session/     # 2b3, Godspeed, Gandalf, Task-Runner, Verify, Robocop
│   ├── docs/        # Shuri, Strange, Agamotto, Friday, Obsidian-Vault, Georges
│   ├── frontend/    # Brique, Stark, Agathe, Frontend-QA, Visual-Auditor
│   ├── deploy/      # Vercel, Cloudflare, AWS, Netlify, Fly, Docker
│   ├── mobile/      # Isaac (iOS), Andreide (Android), Happy (API)
│   ├── analyze/     # Next.js, Astro, Nuxt, SPIP, SwiftUI
│   ├── routines/    # CI-Guard, Routine
│   ├── sync/        # Brigitte, Bifrost
│   ├── test/        # Test-Unit, Test-E2E
│   └── vps/         # 17 agents VPS spécialisés
├── cli/             # CLI Go (ulk install, ulk export, ulk dashboard)
├── packages/        # npm workspaces (site Astro, training, skills)
└── tools/           # Scripts utilitaires (generate-registry.cjs, description-audit.py)
docs/
├── backlog/         # Cartes Faru (kanban git-natif, une carte = un dossier)
└── _memory/         # Vault mémoire cross-sessions (format Obsidian)
```

## Comment utiliser les agents dans ce repo

### Workflow standard
1. **Diagnostic** → `godspeed` (scanne le projet, détecte le stack, retourne un rapport structuré)
2. **Orchestration** → `bruce` (analyse l'état, choisit les agents appropriés, délègue)
3. **Tâches spécifiques** → agents spécialisés selon le besoin
4. **Checkpoint** → `2b3` (typecheck, lint, tests, commit, doc update)

### Conventions de travail
- **Langue** : tout en français (rapports, commentaires de docs)
- **Format doc** : Faru (kanban git-natif) — cartes dans `docs/backlog/YYYY-MM-DD-TYPE-SLUG/CARD.md`
- **Format spec** : `docs/07-spec/spec.md` (Obsidian + wikilinks + callouts)
- **Format todo** : `docs/todo.md` (plugin Kanban Obsidian — `## Colonne` + `- [ ] carte`)
- **Règle priorité CLI** : CLI disponible → l'utiliser. Pas de CLI → MCP. Ni l'un ni l'autre → informer l'utilisateur.

### Règles absolues (issues de `_shared/base-rules.md`)
1. **Exhaustif** — couvrir l'intégralité du périmètre demandé
2. **Factuel** — chaque finding avec `fichier:ligne` quand applicable
3. **Actionnable** — chaque issue = une recommandation concrète
4. **Priorisé** — Sécurité > Performance > Qualité > Style
5. **Non destructif** — ne pas supprimer sans archiver ou documenter
6. **Jamais auto-sélectionner sur ambiguïté** — toujours demander à l'utilisateur
7. **Changements chirurgicaux** — toucher uniquement ce qui est nécessaire

---

## Catalogue des agents par catégorie

### Orchestrateurs

| Agent | Modèle | Invocation | Rôle |
|-------|--------|------------|------|
| **bruce** | opus | `bruce` / `ulk` | Point d'entrée principal — orchestre tous les agents |
| **blackemperor** | opus | `audit-complet` / `legacy-revival` | Orchestrateur unifié (5 modes) |
| **tony** | opus | `tony` / `engineer` | Stack et architecture pour nouveaux projets |
| **mathieu** | opus | `mathieu` / `product audit` | Stratégie produit, roadmap, audit LLM |
| **lovecraft** | opus | `lovecraft memory capture` | Gestion mémoire vault Obsidian |
| **project-decomposer** | sonnet | `decompose` | Décompose PRD/brief en cartes Faru |

### Audit et qualité

| Agent | Modèle | Invocation | Rôle |
|-------|--------|------------|------|
| **sargeras** | opus | `sargeras` | Audit omniscient 10 axes (auto-détecte le stack) |
| **ed209** | opus | `security audit` / `ed209` | Audit sécurité OWASP complet |
| **harper** | opus | `adversarial review` | Review adversarial (≥2 sous-agents concurrents) |
| **vision** | sonnet | `code audit` | Audit de code étendu (architecture, qualité, sécurité) |
| **perf-auditor** | sonnet | `perf audit` | Performance frontend + backend |
| **seo-auditor** | sonnet | `seo audit` | SEO + GEO (schema.org, Core Web Vitals) |
| **a11y-auditor** | sonnet | `a11y audit` | Accessibilité WCAG 2.1/2.2 |
| **frodo** | opus | `generational audit` | UX 5 générations (Boomers → Gen Alpha) |
| **agathe** | opus | `design review` | Garante design system (typographie, palette, layout) |
| **skills-radar** | sonnet | `skills radar` | Scan nouveaux skills/plugins du marketplace |
| **tools-checker** | haiku | `tools check` | Vérifie CLIs et skills installés |
| **feedback-loop** | sonnet | `failure patterns` | Méta-analyse des patterns d'échec inter-sessions |
| **killbill** | opus | `kill cloud waste` | Audit + kill switch cloud (Vercel/GitHub/Neon) |
| **cutkiller** | sonnet | `cloud costs` | Audit dépenses cloud |
| **picsou** | sonnet | `hosting costs` | Estimation + comparaison hébergeurs |
| **amiral** | sonnet | `generalizability audit` | Audit généralisabilité + greffe de modules |
| **minitel** | sonnet | `microcopy audit` | UX writing, microcopy, voice & tone |
| **astride** | sonnet | `org audit` | Dynamiques organisationnelles, bus factor |
| **alex** | sonnet | `music-tech audit` | Audit projets music-tech (Laravel + IA + APIs musicales) |
| **benjamin** | opus | `devil's advocate` | Contre-argument systématique, due diligence |

### Session et contexte

| Agent | Modèle | Invocation | Rôle |
|-------|--------|------------|------|
| **godspeed** | haiku | `godspeed` / `status` | Diagnostic projet (stack, état, rapport structuré) |
| **2b3** | sonnet | `checkpoint` / `wrap up` | Checkpoint de fin de session |
| **gandalf** | haiku | `gandalf` / `context check` | Surveillance santé du contexte |
| **task-runner** | sonnet | `next task` / `continue` | Implémente les tâches de docs/todo.md |
| **verify** | sonnet | `verify` | Conformité spec ↔ code (3 dimensions) |
| **robocop** | opus | `fix errors` / `robocop` | Fix tous types d'erreurs (build, CI, lint) |
| **context-audit** | sonnet | `context audit` | Audit token waste (MCPs, CLAUDE.md, skills) |
| **doc-reset** | sonnet | `doc reset` | Audit et réparation documentation |
| **xavier** | sonnet | `xavier` | Vérification contexte de travail (comptes, machine) |
| **jean-claude** | sonnet | `triage issues` | Triage GitHub Issues / Linear |
| **rodin** | opus | `rodin` | Partenaire Socratique, questionnement philosophique |
| **sensei** | sonnet | `explain` / `teach` | Mode apprentissage, explications pédagogiques |

### Documentation

| Agent | Modèle | Invocation | Rôle |
|-------|--------|------------|------|
| **shuri** | sonnet | `shuri` / `generate docs` | Génère spec.md, todo.md, CLAUDE.md |
| **strange** | opus | `reverse doc` / `strange` | Reverse-documentation d'un codebase |
| **agamotto** | opus | `extract design` | Extrait design system depuis Figma/Pencil |
| **friday** | sonnet | `context doc` | Génère docs/context.md (15K max) |
| **obsidian-vault** | sonnet | `obsidian` | Transforme /docs en vault Obsidian |
| **marketing-maestro** | sonnet | `marketing audit` | Orchestrateur marketing (landing pages) |
| **georges** | sonnet | `georges` / `video production` | Vidéos IA via claude-code-video-toolkit (Remotion + TTS + FLUX) |

### Frontend et design

| Agent | Modèle | Invocation | Rôle |
|-------|--------|------------|------|
| **frontend-orchestrateur** | opus | `frontend` | Orchestre tous les agents frontend |
| **stark** | opus | `design system` / `stark` | Génère un design system complet (palette, typo, tokens) |
| **brique** | sonnet | `figma to code` / `brique` | Figma → shadcn/ui (React/Vue) |
| **khadgar** | sonnet | `frontend audit` | Audit UX/UI/Tailwind/shadcn |
| **visual-auditor** | sonnet | `visual audit` | Audit visuel (screenshots, a11y, regressions) |
| **backoffice-auditor** | sonnet | `backoffice audit` | Audit Back-Office (Next.js + Shadcn) |
| **shadcn-migrator** | sonnet | `shadcn migration` | Migration vers shadcn/ui |
| **ranma** | sonnet | `tech migration` | Plan migration de stack |
| **svg-analyzer** | sonnet | `svg audit` | Analyse composants React/Next.js |
| **pencil-generator** | sonnet | `pencil` | Génère fichiers .pen (wireframes Pencil) |

### Mobile

| Agent | Modèle | Invocation | Rôle |
|-------|--------|------------|------|
| **isaac** | opus | `ios kit` / `isaac` | Starter kit Swift 6 / SwiftUI (iOS/macOS/watchOS/tvOS) + Apple HIG skills ehmo (détection auto Phase 0) |
| **andreide** | opus | `android kit` / `andreide` | Starter kit Kotlin/Compose ou Flutter Android |
| **happy** | opus | `api design` / `happy` | Design API REST/GraphQL (OpenAPI 3.1) |

### Analyse de stack

| Agent | Modèle | Invocation | Rôle |
|-------|--------|------------|------|
| **analyze-next** | sonnet | `analyze next` | Analyse projet Next.js |
| **analyze-astro** | sonnet | `analyze astro` | Analyse projet Astro |
| **analyze-nuxt** | sonnet | `analyze nuxt` | Analyse projet Nuxt |
| **analyze-spip** | sonnet | `analyze spip` | Analyse projet SPIP |
| **analyze-swiftui** | sonnet | `analyze swiftui` | Analyse projet SwiftUI |

### Déploiement

| Agent | Modèle | Invocation | Rôle |
|-------|--------|------------|------|
| **deploy-vercel** | sonnet | `deploy vercel` | Déploiement Vercel |
| **deploy-cloudflare** | sonnet | `deploy cloudflare` | Déploiement Cloudflare Pages/Workers |
| **deploy-aws** | sonnet | `deploy aws` | Déploiement AWS (S3, CloudFront, ECS) |
| **deploy-netlify** | sonnet | `deploy netlify` | Déploiement Netlify |
| **deploy-fly** | sonnet | `deploy fly` | Déploiement Fly.io |
| **deploy-docker** | sonnet | `deploy docker` | Conteneurisation Docker |

### Routines et CI

| Agent | Modèle | Invocation | Rôle |
|-------|--------|------------|------|
| **ci-guard** | sonnet | `fix ci` | Auto-fix CI failures (GitHub Actions, CircleCI) |
| **routine** | sonnet | `create routine` | Convertit un agent en cloud routine (cron/webhook) |
| **code-graph** | sonnet | `code graph` | Navigation AST via Code Review Graph MCP |

### Sync et intégrations

| Agent | Modèle | Invocation | Rôle |
|-------|--------|------------|------|
| **brigitte** | sonnet | `changelog` / `brigitte` | Traduit commits pour équipes non-tech + sync Notion/Linear |
| **bifrost** | sonnet | `sync notion` | Sync Notion bidirectionnel |

### Tests

| Agent | Modèle | Invocation | Rôle |
|-------|--------|------------|------|
| **test-unit** | sonnet | `unit tests` | Tests unitaires (Jest, Vitest) |
| **test-e2e** | sonnet | `e2e tests` | Tests E2E (Playwright, Cypress) |

### VPS (17 agents spécialisés)

Agents dédiés à la gestion de serveurs VPS : `orchestrateur-vps`, `securite-vps`, `audit-vps`, `installateur-vps`, `deploiement-vps`, `docker-vps`, `monitoring-vps`, `backups-vps`, `cleanup-vps`, `incidents-vps`, `cicd-vps`, `environnements-vps`, `migration-vps`, `reseau-vps`, `compliance-vps`, `couts-ressources-vps`, `documentation-vps`.

---

## CLIs essentielles pour travailler dans ce repo

```bash
# Gestion ulk
./install.sh              # Installer les agents dans ~/.claude
./install.sh --dry-run    # Simuler l'installation
ulk install --audit-only  # Audit pré-install sans écrire
ulk dashboard             # TUI dashboard (5 onglets)
ulk export --target all   # Régénérer tous les fichiers multi-LLM
ulk skills update         # Fetch/refresh skills registry (HIG, creative-director, design-md, etc.)
node framework/cheatheet/generate-registry.cjs  # Régénérer registry.json

# CLIs externes requises (priority: CLI > MCP > fallback)
curl.md <url>             # URL → Markdown (premier réflexe web)
mb go <url>               # Navigateur stateful (login, forms)
shot-scraper <url>        # Captures visuelles, PDF, a11y
gh pr list                # GitHub CLI
notesmd-cli               # Vault Obsidian sans app desktop
```

### Skills registry notables (`ulk skills update`)

| Skill | Agents | Rôle |
|-------|--------|------|
| `ios/ipados/macos/watchos/tvos-design-guidelines` | isaac (27) | Apple HIG par plateforme (détection auto Phase 0) |
| `android-design-guidelines` | andreide (48) | Material Design 3 / Jetpack Compose |
| `creative-director` | stark (58), agathe (60), mathieu (61) | Direction créative brief → directions visuelles → critique 5D (nexu-io/open-design, 150 design systems) |
| `design-md` | stark (58), agathe (60), mathieu (61) | Génère design.md structuré depuis brief/URL — pipeline `/hue` → `design-md` (nexu-io/open-design) |
| `ux-writing` | minitel (67) | UX writing / microcopy standards |
| `gstack` | isaac (27) | Browser headless QA + équipe virtuelle 23 spécialistes (garrytan/gstack, MIT, 103k★) |

## Multi-LLM — Ce fichier est partagé entre Codex et Mistral Vibe

Si tu utilises **OpenAI Codex CLI** : ce fichier est lu automatiquement depuis la racine git. Les agents ulk sont disponibles comme inspiration de prompts spécialisés.

Si tu utilises **Mistral Vibe** : ce fichier est lu au démarrage de session. Pour les configs agents Mistral, voir `.vibe/agents/`.

Si tu utilises **Google Gemini CLI** : voir `GEMINI.md` + `.gemini/agents/` pour les sous-agents natifs.

> Référence protocole : `framework/agents/_shared/multi-provider-protocol.md`
