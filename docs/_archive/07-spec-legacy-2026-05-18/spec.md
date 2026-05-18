---
title: "Spécification projet — ulk"
type: spec
version: "4.3.0"
date: 2026-04-03
updated: 2026-04-29
status: active
author: shuri
tags:
  - specification
  - ai-toolkit
  - claude-code
  - monorepo
  - cli-go
  - managed-agents
  - token-optimizers
includes:
  - cli-go (ex spec-cli-go.md v1.1.0 — fusionné 2026-04-29)
  - managed-agents (ex spec-managed-agents.md v0.1.0 — fusionné 2026-04-29)
  - token-optimizers (ex spec-token-optimizers.md v0.1.0 — fusionné 2026-04-29)
---

# Spécification projet — ulk

> Document généré par l'agent Shuri (01) en mode orchestré (CONTEXTE PROJET fourni).
> Sources : code source + docs reverse-engineerées par Strange (16) + brief projet.
> **2026-04-29** : consolidation des 3 sous-specs (CLI Go, Managed Agents, Token Optimizers) dans ce fichier unique.

---

## 1. Contexte et objectifs

### 1.1 À propos du nom

**Bruce** (nom réel **Ulk**) est un Swedish Vallhund — une race de chien viking millénaire, trapue et intrépide, surnommée "le chien des Vikings". Comme son ancêtre qui accompagnait les drakkars à travers les mers nordiques, Ulk accompagne les développeurs à travers les océans de code.

> "Ulk" signifie "loup" en vieux norrois. Car sous ses airs adorables, Bruce est un gardien féroce de la qualité du code.

### 1.2 Vision

**ulk** est un AI Development Toolkit open-source qui étend Claude Code (CLI officiel d'Anthropic) avec un écosystème de 82 agents spécialisés couvrant l'intégralité du cycle de développement logiciel — de la spécification au déploiement, en passant par l'audit, le débogage et la synchronisation.

**Mission** : Devenir le standard pour le développement assisté par IA, en fournissant aux développeurs un compagnon intelligent, frugal en tokens, et progressivement extensible.

### 1.3 Objectifs

| Objectif | Description | Mesure |
|----------|-------------|--------|
| Automatisation AI | 82 agents spécialisés couvrant tout le cycle dev | Nombre d'agents actifs |
| Frugalité contexte | CLI-first + context-protocol pour économiser les tokens LLM | -30% tokens via context-protocol |
| Installation légère | Une commande pour installer, zéro configuration | `curl \| bash` ou `install.sh` |
| Orchestration intelligente | Bruce + Blackemperor comme points d'entrée uniques | Réduction du temps de démarrage |
| Mémoire persistante | 11 subagents avec auto-memory inter-sessions | Sessions reprises sans reconnaissance |
| Extensibilité | Skills CLI, agents custom, blueprints métier | SDK agents en roadmap |
| Documentation vivante | Site GitHub Pages + génération automatique | Auto-deploy sur push |

### 1.4 Auteur

**Mathieu Drouet** (alias izo) — créateur et mainteneur principal. Usage quotidien en développement, publication open-source pour la communauté Claude Code.

---

## 2. Problème à résoudre

### 2.1 Problèmes identifiés

| Problème | Impact | Solution ulk |
|----------|--------|-------------|
| Claude Code sans mémoire inter-sessions | Perd le contexte à chaque session | Subagents avec `memory: local` |
| Consommation de tokens excessive | Coûts élevés, sessions courtes | CLI-first + context-protocol |
| Agents monolithiques non réutilisables | Chaque projet repart de zéro | 82 agents spécialisés installables |
| Pas de workflow documentaire standardisé | Docs obsolètes, spec inexistante | Pipeline Shuri (spec → todo → sync) |
| Orchestration manuelle des tâches | Pertes de temps, oublis | Bruce + task-runner avec Kanban |
| Pas de standard pour le dev assisté par IA | Pratiques inconsistantes | ulk comme référence méthodologique |

### 2.2 Contraintes structurelles

- **Zéro dépendance npm** à la racine — intentionnel, pour ne pas imposer un runtime
- **CLI-first** — préférer les outils CLI (gh, vercel, neonctl...) aux MCP pour réduire la consommation de contexte
- **Règle des 50%** — ne jamais dépasser 50% du contexte LLM en session
- **Idempotence** — `install.sh` re-exécutable sans effets de bord
- **Non-destructif** — les agents ne suppriment jamais de contenu manuel

---

## 3. Utilisateurs et cas d'usage

### 3.1 Profils utilisateurs

| Profil | Description | Usage principal |
|--------|-------------|-----------------|
| **Solo developer** (primaire) | Mathieu Drouet, usage quotidien | Orchestration complète via Bruce |
| **Développeur Claude Code** (secondaire) | Communauté CLI, early adopters | Installation d'agents spécifiques |
| **Équipe de développement** (futur) | Partage de conventions et workflows | Blueprints métier, Agent Teams |

### 3.2 Cas d'usage principaux

**Démarrage de projet**
```
Utilisateur: "bruce go"
→ Godspeed diagnostic → Shuri spec → Shuri todo → Task-runner
→ Projet structuré, backlog priorisé, convention documentées
```

**Session de développement**
```
Utilisateur: "next"
→ Bruce consulte todo.md → Task-runner exécute → 2b3 checkpoint
→ Tâche implémentée, testée, commitée, docs mises à jour
```

**Audit et qualité**
```
Utilisateur: "audit all" (via Bruce)
→ Blackemperor mode=audit → Vision + Perf-auditor + A11y (parallèle)
→ Rapport consolidé + todo.md enrichi
```

**Correction d'erreurs**
```
Utilisateur: "fix" ou "fix #42"
→ Bruce → Robocop → Diagnostic → Fix → Vérification → Close issue
```

**Synchronisation documentation**
```
Utilisateur: "sync"
→ Brigitte → Linear/Notion bidirectionnel
→ Bifrost pour import/export Notion ponctuels
```

**Fin de session**
```
Utilisateur: "checkpoint"
→ 2b3 → Diff code → Conformité CLAUDE.md → Update docs → Commit
```

---

## 4. Portée (Scope)

### 4.1 In scope (v4.x — actuel)

- [x] 82 agents spécialisés (framework/agents/ + sous-dossiers)
- [x] 11 subagents persistants (.claude/agents/ avec auto-memory)
- [x] 12+ skills CLI custom (skills/ulk-*/)
- [x] Installation locale (symlinks) et distante (curl | bash)
- [x] Orchestrateurs Bruce (PM) et Blackemperor (5 modes)
- [x] Pipeline documentaire Shuri (spec → todo → sync)
- [x] Protocoles partagés (36 fichiers framework/agents/_shared/)
- [x] Schemas JSON (13 schemas cross-platform, framework/schemas/)
- [x] Site GitHub Pages (Astro) avec référence des commandes
- [x] Générateur de documentation (framework/cheatheet/)
- [x] Registre CLI (50 outils, diagnostic automatique, framework/tools/)
- [x] Path-specific rules (.claude/rules/)
- [x] Agent Teams (expérimental, activation manuelle)
- [x] CLI Go natif (framework/cli/) — cobra + bubbletea TUI + goreleaser + homebrew tap
- [x] Framework de tests golden files (framework/tests/agents/ — 21+ agents testés)

### 4.2 Out of scope (v3.x)

- ❌ Interface web de gestion des agents (futur dashboard)
- ❌ Exécution d'agents sans Claude Code (dépendance au runtime Anthropic)
- ❌ Bridge JS ↔ Swift finalisé (schemas définis, bridge non implémenté)
- ❌ Multi-utilisateur / partage en temps réel
- ❌ SDK officiel pour agents custom (roadmap v4)

### 4.3 Roadmap (futur)

| Priorité | Fonctionnalité | Description |
|----------|---------------|-------------|
| P1 | Bundles agents | Consolidation en bundles thématiques (Frontend, Backend, Mobile) |
| P1 | Blueprints métier | Templates complets SaaS / Mobile / Legacy |
| P1 | packages/core | Bibliothèque TypeScript partagée (parser, types, GitHub client) |
| P2 | packages/status-board | Dashboard local de suivi projet |
| P2 | SDK agents custom | API pour créer des agents compatibles ulk |
| P2 | Optimisation ulk.png | Image 1.8MB à compresser |
| P3 | packages/apple | App macOS SwiftUI via package |
| P3 | Nested Agent Teams | Équipes d'agents hiérarchiques |

### 4.4 Managed Agents (cloud sessions)

Les agents ulk sont portables vers [Managed Agents Anthropic](https://anthropic.com) pour exécution cloud sans machine locale. 5 agents prioritaires portés : ed209, sargeras, lovecraft, ci-guard, 2b3.

- Spec détaillée : [[spec-managed-agents|Managed Agents — spec]]
- Guide démarrage : [[13-guides/managed-agents|Getting Started]]
- Protocol de portage : `framework/agents/_shared/managed-agents-protocol.md`

---

## 5. Architecture et choix techniques

### 5.1 Stack

| Couche | Technologie | Justification |
|--------|-------------|---------------|
| Runtime agents | Claude Code CLI (Anthropic) | Runtime officiel, intégration native |
| Langage agents | Markdown + frontmatter YAML | Auto-documenté, diff-able, zéro dépendance |
| Générateur docs | Node.js sans dépendances | Cheatheet — portable, léger |
| Site web | Astro (GitHub Pages) | Auto-deploy sur push main |
| CLI natif | Go + cobra + bubbletea | Distribution binaire, zéro runtime |
| Schemas | JSON Schema draft-07 | Cross-platform JS ↔ Go |
| CI/CD | GitHub Actions | Auto-deploy + cron hebdomadaire |
| Gestion source | Git + gh CLI | Standard, CLI > MCP |

### 5.2 Principes architecturaux

1. **Convention over configuration** — la structure des dossiers définit le comportement
2. **CLI-first over MCP** — 0 token de contexte pour les CLI vs N tokens pour les MCP
3. **Zéro dépendance** — aucun `package.json` à la racine, aucun `node_modules`
4. **Agents as code** — chaque agent est un fichier Markdown auto-descriptif et versionnable
5. **Context frugality** — chaque token compte, protocoles d'économie intégrés à tous les niveaux
6. **Séparation des responsabilités** — agents locaux (shuri) vs externes (brigitte) vs one-shot (bifrost)

### 5.3 Structure du monorepo

```
ulk/
├── framework/
│   ├── agents/                 # Sources des agents (82 fichiers .md)
│   │   ├── _shared/            # 36 protocoles partagés
│   │   ├── analyze/            # Analyseurs de stack (5 agents)
│   │   ├── deploy/             # Déploiement (5 agents)
│   │   ├── test/               # Tests (2 agents)
│   │   ├── frontend/           # Suite frontend (7 agents + checklists)
│   │   ├── vps/                # Suite VPS (optionnelle)
│   │   ├── routines/           # Agents de cloud routines
│   │   ├── orchestrators/      # Orchestrateurs (bruce, blackemperor…)
│   │   ├── docs/               # Agents documentaires (shuri, friday…)
│   │   ├── audit/              # Agents d'audit (sargeras, ed209…)
│   │   ├── session/            # Agents de session (robocop, 2b3…)
│   │   ├── mobile/             # Agents mobile (steve, fluke…)
│   │   ├── sync/               # Agents de sync (brigitte, bifrost…)
│   │   └── specials/           # Quarantaine (vide)
│   ├── cheatheet/              # Générateur de documentation (Node.js)
│   ├── cli/                    # CLI Go natif (cobra + bubbletea TUI)
│   ├── community-skills/       # Skills communautaires (figma, swift, flutter…)
│   ├── install/                # Scripts d'installation décomposés
│   ├── packages/               # Packages TypeScript (core, status-board)
│   ├── schemas/                # 13 JSON schemas cross-platform
│   ├── tests/                  # Framework de tests golden files (21+ agents)
│   └── tools/                  # Registre CLI + diagnostic
├── commands/                   # Miroir installable (symlinké via install.sh)
├── .claude/
│   ├── agents/                 # 11 subagents avec mémoire persistante
│   └── rules/                  # Règles path-specific
├── site/                       # GitHub Pages (Astro)
├── install.sh                  # Installation locale (symlinks)
├── install-remote.sh           # Installation distante (copie)
└── uninstall.sh                # Désinstallation
```

### 5.4 Modèle de distribution des agents

| Modèle | Agents | Usage |
|--------|--------|-------|
| **opus** | 6 agents | Orchestrateurs complexes : Bruce, Blackemperor, Robocop, Strange, Sargeras, Rodin |
| **sonnet** | 40+ agents | Spécialistes : audits, génération, sync, analyse |

### 5.5 Philosophie CLI-first

```
CLI disponible     → l'utiliser (0 tokens de contexte)
CLI absent + MCP   → utiliser le MCP
Ni l'un ni l'autre → informer l'utilisateur
```

#### 5.5.1 CLIs qui remplacent un MCP (mapping canonique)

| CLI | Remplace | Catégorie | Statut registry |
|-----|----------|-----------|-----------------|
| `gh` | GitHub MCP | VCS | `replaces_mcp: github-mcp-server` |
| `vercel` | Vercel MCP | Deploy | `replaces_mcp: vercel-mcp` |
| `neonctl` | Neon MCP | Database | `replaces_mcp: neon-mcp-server` |
| `wrangler` | Cloudflare MCP (KV/D1/R2/Workers) | Deploy | **À compléter** : `replaces_mcp: null` aujourd'hui |
| `supabase` | Supabase MCP (partiel) | Database | `replaces_mcp: supabase-mcp (partiel)` |
| `gws` + `gcalcli` + `himalaya` | Google Calendar/Gmail/Drive MCPs | Productivity | `gws` à promouvoir `optional` → `recommended` |
| `notion` (notion-cli) | Notion MCP | Project mgmt | CLI-first, fallback MCP via `notion-protocol.md` |
| `figma-export` | Figma MCP (partiel : assets/styles/variables) | Design | `replaces_mcp: figma-mcp (partiel)` — lecture nodes reste MCP |
| `sentry-cli` | Sentry MCP | Monitoring | À ajouter |
| `playwright` | Browser/Puppeteer MCP | Browser | À ajouter |
| `twilio-cli` | Twilio MCP | SMS | À ajouter |
| `firebase-tools` | Firebase MCP | Backend/Auth | À ajouter |
| `fastlane` | App Store / Play Store MCPs | Mobile | À ajouter |

#### 5.5.2 MCPs incompressibles (pas de CLI viable)

| MCP | Raison | Agents consommateurs |
|-----|--------|----------------------|
| **Figma** (`mcp__plugin_figma_figma`) | Pas de CLI pour lire nodes / extraire tokens / variables détaillées | brique (01), agamotto (17), visual-auditor (03) |
| **Linear** (`mcp__linear`) | Pas de CLI officielle ; GraphQL via curl viable mais verbose pour ops complexes | brigitte (24) |
| **Pencil / Penpot** (`mcp__pencil`) | Pas de CLI Penpot officielle | agamotto (17) |
| **Chrome DevTools** (`mcp__chrome-devtools`) | Aucune CLI couvrant DOM/network/perf/screenshots à parité | visual-auditor (03), frontend-qa (02), seo-auditor (32), agamotto (17) |
| **shadcn registry** (`mcp__shadcn`) | La CLI `shadcn` ne couvre pas la recherche dans le registry | brique (01), shadcn-migrator (07) |

#### 5.5.3 Drifts détectés (audit 2026-04-29)

1. **Cloudflare** — `wrangler` couvre 90 %+ mais `replaces_mcp: null` dans `framework/tools/cli-registry.json` ; le MCP Cloudflare reste chargé en session (~10-12K tokens)
2. **Doublon Figma agamotto** — `framework/agents/docs/17-agamotto.md:5` charge `mcp__claude_ai_Figma__*` ET `mcp__plugin_figma_figma__*` simultanément
3. **`gws` priorité sous-évaluée** — `optional` aujourd'hui, devrait être `recommended` (remplace 3 MCPs Google : Calendar + Gmail + Drive)
4. **Wrapper Linear absent** — pas de `framework/tools/linear.sh` qui factoriserait les ops courantes (list issues, create comment) en curl + GraphQL + jq, alors que le pattern est documenté

#### 5.5.4 CLIs candidates à ajouter (audit 2026-04-29)

Issues de `agarrharr/awesome-cli-apps` + `alebcay/awesome-shell` + `phmullins/awesome-macos-commandline` (archivé).

- **Tier `essential`/`required`** (11 CLIs) : `ripgrep`, `fd`, `mise`, `jc`, `yq`, `playwright`, `sentry-cli`, `gitleaks`, `trivy`, `fastlane`, `imagemagick`
- **Tier `recommended`** (~50 CLIs) : groupées par bundles thématiques opt-in via `install.sh` :
  - `--with-cloud-clis` : `aws`, `gcloud`, `doctl`, `render`, `railway`, `netlify`, `s5cmd`, `rclone`
  - `--with-database-clis` : `mycli`, `litecli`, `iredis`, `usql`, `mongosh`, `prisma`, `redis-cli`
  - `--with-container-clis` : `k9s`, `helm`, `kubectx`, `stern`, `dive`
  - `--with-security-clis` : `sops`, `age`, `bw`, `doppler`, `trufflehog`
  - `--with-mobile-clis` : `xcbeautify`, `swiftformat`, `swiftlint`, `fastlane`
  - `--with-notif-clis` : `himalaya`, `gcalcli`, `twilio-cli`, `ntfy`, `pingme`, `slack-cli`, `terminal-notifier`
  - `--with-monitoring-clis` : `posthog-cli`, `datadog-ci`, `lnav`
  - `--with-ai-clis` : `llm`, `aichat`, `mods`
  - `--with-doc-clis` : `glow`, `vale`, `lychee`, `markdownlint-cli2`, `monolith`
  - `--with-data-clis` : `ast-grep`, `dasel`, `gron`, `jo`, `xsv`
  - `--with-design-clis` : `svgo`, `pastel`
  - `--with-devops-clis` : `direnv`, `just`, `act`, `pre-commit`, `xh`

Détail complet du plan d'action : `docs/todo.md` § *Audit MCP→CLI (analyse 2026-04-29)* (#ULK-223 à #ULK-240).

### 5.6 CLI Go natif (framework/cli/)

Un CLI Go distribué indépendamment du runtime Node.js, pour les opérations d'installation et de maintenance. Spécification complète en **section 14**.

| Aspect | Détail |
|--------|--------|
| Framework | [cobra](https://github.com/spf13/cobra) — commandes structurées |
| TUI | [bubbletea](https://github.com/charmbracelet/bubbletea) — wizard sélecteur modules + barre de progression |
| Distribution | [goreleaser](https://goreleaser.com) — 4 cibles : darwin/linux × arm64/amd64 |
| Homebrew | `brew install izo/tap/ulk` |
| Tests | 75 tests unitaires Go, couverture ≥ 90% |

**Commandes exposées :**

| Commande | Action |
|----------|--------|
| `ulk install` | Installation locale avec sélecteur TUI des modules |
| `ulk update` | Mise à jour depuis le repo |
| `ulk uninstall` | Désinstallation propre |
| `ulk status` | État de l'installation (agents, skills, subagents) |
| `ulk verify` | Vérification de l'intégrité de l'installation |
| `ulk check` | Diagnostic environnement CLI + Skills |

---

## 6. Système d'agents

### 6.1 Point d'entrée principal

**Bruce (25)** — Orchestrateur PM. Auto-détecte l'état du projet via Godspeed, orchestre les autres agents.

| Commande | Action |
|----------|--------|
| `go` | Lance l'action la plus logique |
| `status` | Relance Godspeed diagnostic |
| `next` | Prochaine tâche dans todo.md |
| `fix` | Dispatche Robocop |
| `audit` / `audit all` | Audit code / audits parallèles |
| `review` | Review complétude via Blackemperor |
| `ship` | Blackemperor mode=ship |
| `sync` | Brigitte (Notion/Linear) |

### 6.2 Agents principaux

| # | Agent | Modèle | Mission |
|---|-------|--------|---------|
| 00 | **Godspeed** | sonnet | Diagnostic projet (stack, état, suggestions) |
| 01 | **Shuri** | sonnet | Pipeline doc : spec → todo Kanban → sync locale |
| 04 | **Task-runner** | sonnet | Exécution et suivi de tâches depuis todo.md |
| 05 | **Vision** | sonnet | Audit code 8 dimensions (score /10) + simplification |
| 06 | **A11y-auditor** | sonnet | Audit accessibilité WCAG 2.1/2.2 |
| 07 | **Perf-auditor** | sonnet | Audit performance (Core Web Vitals, bundle, backend) |
| 08 | **2b3** | sonnet | Checkpoint fin de session (diff → conformité → commit) |
| 09 | **Friday** | sonnet | Docs manager : context.md snapshot + organisation /docs |
| 11 | **Robocop** | opus | Détective et fixeur d'erreurs (runtime, compile, tests, lint) |
| 16 | **Strange** | opus | Documentation inversée depuis le code source |
| 17 | **Agamotto** | opus | Reverse design system (Figma/Pencil/Penpot → tokens) |
| 18 | **Blackemperor** | opus | Orchestrateur 5 modes (audit/legacy/release/review/ship) |
| 21 | **Bifrost** | sonnet | Pont Notion : import + export QA |
| 24 | **Brigitte** | sonnet | Sync Notion/Linear bidirectionnel + communications |
| 25 | **Bruce** | opus | Point d'entrée principal — PM orchestrateur |
| 26 | **Picsou** | sonnet | Estimation coûts hébergement multi-providers |
| 27 | **Steve** | sonnet | Orchestrateur Apple : web → API → SwiftUI starter |
| 31 | **Ranma** | sonnet | Planificateur de migration inter-stacks |
| 32 | **SEO-auditor** | sonnet | Audit SEO & GEO (technique, on-page, AI citations) |
| 34 | **Gandalf** | sonnet | Gardien de santé contexte (50% rule, hygiène de session) |
| 35 | **Project-decomposer** | sonnet | Specs → prompts Claude Code autonomes |
| 38 | **Sensei** | sonnet | Mode apprentissage : explications, diagrammes, HTML |
| 39 | **Obsidian-vault** | sonnet | Transforme /docs en vault Obsidian complet |
| 40 | **Astride** | sonnet | Code review sarcastique (snobisme de combat) |
| 41 | **Amiral** | sonnet | Audit de généralisabilité open-source |
| 42 | **Claude-md-optimizer** | sonnet | Audit + optimisation CLAUDE.md |
| 43 | **Tools-checker** | sonnet | Diagnostic environnement CLI + Skills |
| 45 | **Sargeras** | opus | Audit omniscient 10 axes, métriques quantitatives, verdict |
| 46 | **Rodin** | opus | Interlocuteur socratique anti-chambre d'écho |
| 50 | **Tony** | opus | Ingénieur en chef : brief → stack + architecture + timing (modes from-scratch / audit) |
| 52 | **ED-209** | opus | Audit sécurité 10 axes OWASP — rapport structuré (report-ed209.json) |
| 53 | **Routine** | sonnet | Architecte de cloud routines autonomes |
| 54 | **CI Guard** | sonnet | Auto-fix CI/CD — détecte et corrige les failing workflows |
| 55 | **Context Audit** | sonnet | Health score contexte 0-100, détecte token waste |
| 56 | **Killbill** | sonnet | Cost killer — killswitch Vercel/GitHub/Neon + api-budget |
| 57 | **Xavier** | sonnet | Vérificateur de contexte de travail (comptes/machine/restrictions) |
| 58 | **Stark** | sonnet | Designer en chef (brief/marque/URL → design system complet via Hue) |
| 59 | **Alex** | opus | Conseiller-auditeur musitech (Laravel + IA + APIs musicales) |
| 60 | **Agathe** | sonnet | DA garante du goût, design system, mise en page |

### 6.3 Agents spécialisés (sous-dossiers)

**Frontend (15-frontend/)** — 7 agents :
- `00-orchestrateur` : Coordinateur frontend, point d'entrée unifié
- `01-brique` : Figma/HTML → composants shadcn/ui (React/Vue)
- `02-frontend-qa` : QA frontend (3 modes : full, landing, shadcn)
- `03-visual-auditor` : Audit visuel via Chrome DevTools MCP
- `04-backoffice-auditor` : Audit Back Office (Next.js + shadcn)
- `05-svg-analyzer` : Inventaire pages + maquettes SVG
- `06-pencil-generator` : Next.js → fichiers .pen (Pencil)

**Analyseurs de stack (10-analyze/)** — 5 agents :
Astro, Next.js, Nuxt, SPIP, SwiftUI — analyse approfondie par framework.

**Déploiement (11-deploy/)** — 5 agents :
Vercel, Netlify, Cloudflare, Docker, AWS.

**Tests (12-test/)** — 2 agents :
Unit (Jest/Vitest), E2E (Playwright/Cypress).

**VPS (agents-vps/)** — suite optionnelle, 17+ agents.

### 6.4 Subagents persistants (.claude/agents/)

11 subagents avec `memory: local` pour la persistance inter-sessions :

| Subagent | Clé mémoire | Persiste |
|----------|-------------|----------|
| bruce | `bruce_project_state` | État projet, stack, dernière/prochaine tâche, préférences |
| godspeed | `godspeed_cache` | Cache diagnostic (expire au prochain commit) |
| gandalf | `gandalf_last_check` | % contexte, alertes, recommandations |
| task-runner | `taskrunner_metrics` | Vélocité, ajustements catégories, blockers |
| 2b3 | `checkpoint_patterns` | Issues récurrents, taux de succès simplification |
| strange | `analysis_state` | État analyse, lacunes, documents générés |
| steve | `steve_project_state` | Décisions API, plateformes cibles, signing, phases |
| fluke | `fluke_project_state` | Stack web, source API, flutter vs kotlin, form factors Android, phases |
| tony | `tony_user_preferences` + `tony_project_history` | Stacks préférées, tech évitées, niveau expérience, historique projets |
| xavier | `xavier_known_projects` + `xavier_recurring_mismatches` | Index global projets connus, fingerprint comptes, mismatches récurrents |
| tools-checker | *(sans clé persistante)* | Diagnostic environnement CLI + Skills |

Stockage : `~/.claude/agent-memory-local/<agent-name>/`

### 6.5 Protocoles partagés (_shared/)

36 fichiers dans `framework/agents/_shared/` (sélection des principaux) :

| Fichier | Usage |
|---------|-------|
| `base-rules.md` | Règles communes, formats, conventions de scoring |
| `context-protocol.md` | Passage de contexte inter-agents (-30% tokens) |
| `context-hygiene-protocol.md` | 4 règles obligatoires : `/rewind`, `/clear`, sub-agents, `/compact` |
| `update-protocol.md` | Mise à jour incrémentale (jamais de réécriture complète) |
| `auditor-base.md` | Template rapport + scoring pour agents d'audit |
| `stack-detection.md` | Détection automatique de stack |
| `agent-teams.md` | Patterns de coordination multi-agents (experimental) |
| `cli-tools-protocol.md` | Priorité CLI > MCP |
| `claude-code-mastery.md` | Bonnes pratiques avancées Claude Code |
| `model-policy.md` | Critères opus vs sonnet + assignation courante |
| `memory-protocol.md` | Vault loop : MEMORY.md → docs/_memory/ |
| `plugins-protocol.md` | Délégation aux plugins officiels Anthropic |
| `figma-protocol.md` | Skills et MCP Figma |
| `local-llm-protocol.md` | Protocole apfel + ollama pour micro-tâches locales |
| `notion-protocol.md` | CLI notion-cli prioritaire, MCP en fallback |
| `routines-protocol.md` | Sessions autonomes sans machine locale |
| `phase-grid.md` | Grille des 6 phases + mapping agents |
| `discovery-protocol.md` | Frontmatter étendu, spec complète |
| `workflows.md` | Patterns d'invocation par cas d'usage |
| `simplify-principles.md` | Principes de simplification (2b3, vision) |
| `reverse-doc-base.md` | Base documentation inversée (strange) |
| `amiral-audit-axes.md` · `amiral-delivery-protocol.md` · `amiral-graft-protocol.md` | Protocoles audit open-source (amiral) |
| `apfel-protocol.md` | LLM local Apple Silicon (apfel) |
| `asc-commands.md` | Commandes App Store Connect |
| `claude-design-protocol.md` | Protocole design Claude |
| `design-system-template.md` | Template design system |
| `ios-roadmap.md` | Roadmap iOS |
| `pencil-spec.md` | Spécification Pencil |
| `strange-prompt-mode.md` · `strange-rewrite-templates.md` | Modes et templates Strange (16) |
| `swift-starter-kit-templates.md` | Templates Swift starter kit |
| `vault-harmonize.md` · `vault-memory.md` | Vault Obsidian + mémoire croisée |
| `checklists/` | Checklists partagées (code, UX, Tailwind, shadcn, UI) |

---

## 7. Données et modèles

### 7.1 Format des agents (fichier Markdown)

```yaml
---
name: agent-name
description: Description et déclencheurs d'invocation
tools: View, Read, Grep, Glob, Bash, Write, AskUserQuestionTool
model: opus | sonnet
---
```

### 7.2 Format des subagents (avec mémoire)

```yaml
---
name: agent-name
description: Description
tools: [...]
model: sonnet
memory: local
---
```

### 7.3 Schemas JSON (framework/schemas/)

13 schemas validant les structures de données cross-platform :

| Schema | Usage |
|--------|-------|
| `todo.schema.json` | Format todo.md Monoboard Kanban |
| `todo-file.schema.json` | Structure fichier todo complet |
| `spec.schema.json` | Structure docs/spec.md |
| `project.schema.json` | Métadonnées projet |
| `dashboard.schema.json` | Dashboard de suivi |
| `cli-registry.schema.json` | Registre outils CLI |
| `skills-registry.schema.json` | Registre des skills installées |
| `recettage-item.schema.json` | Items de recettage QA |
| `recettage-state.schema.json` | État global de recettage |
| `report-ed209.json` | Rapport audit sécurité (ed209) |
| `report-sargeras.json` | Rapport audit omniscient (sargeras) |
| `figma-design-system-rules.schema.json` | Règles design system Figma |
| `README.md` | Documentation des schemas |

### 7.4 Format todo.md (Monoboard Kanban)

```markdown
---
kanban-plugin: board
project: [Nom du Projet]
version: "1.0.0"
updated: YYYY-MM-DD
---

## Backlog | ## Todo | ## In Progress | ## Blocked | ## Done | ## Archive
```

Format des cartes :
- Courte : `- [ ] #PREFIX-NNN [PX] Titre #zone #effort-size`
- Détaillée : avec checklist, dépendances, zone fichier

### 7.5 Registre CLI (framework/tools/cli-registry.json)

50 outils CLI référencés avec leur équivalent MCP et fallback.

---

## 8. UX et parcours clés

### 8.1 Installation

```bash
# Option A — Distante (one-liner)
curl -fsSL https://raw.githubusercontent.com/izo/ulk/main/install-remote.sh | bash

# Option B — Locale (clone + symlink)
git clone https://github.com/izo/ulk && cd ulk && ./install.sh

# Options
./install.sh --with-vps --with-teams --with-community-skills
./install.sh --check-tools   # Diagnostic CLI + Skills
./install.sh --verify        # Diagnostic complet
```

### 8.2 Mise à jour

```bash
/ulk:update   # ou : git pull && ./install.sh
```

### 8.3 Invocation des agents

Les agents s'invoquent via langage naturel dans Claude Code :

```
/ulk:bruce         → Orchestrateur principal
/ulk:godspeed      → Diagnostic projet
/ulk:shuri         → Pipeline documentaire
/ulk:blackemperor  → Orchestrateur 5 modes
```

Ou via mots-clés naturels : `"bruce"`, `"go"`, `"audit"`, `"spec"`, etc.

### 8.4 Workflow type (session quotidienne)

```
1. Ouvrir Claude Code dans le projet
2. "bruce go"                    → diagnostic automatique
3. "next"                        → prochaine tâche
4. [implémentation]
5. "checkpoint"                  → 2b3 vérifie, commite
6. /clear                        → nouvelle session propre
```

### 8.5 Workflow orchestré (audit complet)

```
"blackemperor audit" →
  Shuri spec
  ↓
  Vision + Perf-auditor + A11y-auditor (parallèle, -40% temps)
  ↓
  Shuri todo (consolidation)
  ↓
  Rapport + actions priorisées
```

---

## 9. Qualité : sécurité, performance, observabilité

### 9.1 Sécurité

| Aspect | Implémentation |
|--------|---------------|
| Secrets dans agents | Jamais de credentials dans les fichiers .md |
| CLI > MCP | Réduction de la surface d'attaque via MCP |
| Open-source | Code lisible et auditable |
| install.sh | Idempotent, pas d'exécution de code non contrôlé |

### 9.2 Performance contexte LLM

| Mécanisme | Économie estimée |
|-----------|-----------------|
| Context-protocol (`CONTEXTE PROJET:`) | -3 à -10K tokens par agent |
| CLI-first vs MCP | 0 tokens vs N tokens |
| Parallélisme orchestrateurs | -40% temps total |
| Règle des 50% | Sessions viables et prévisibles |
| Mode orchestré (contexte reçu) | Skip Phase 1 reconnaissance |

### 9.3 Observabilité

| Outil | Données |
|-------|---------|
| `tools/check-tools.sh` | État CLI + Skills installés |
| Gandalf | % contexte en temps réel, alertes |
| Task-runner | Vélocité, métriques de progression |
| Sargeras | Audit 10 axes avec métriques quantitatives |
| `docs/audits/` | Rapports historisés |

### 9.4 Qualité des agents

- **Annonces de phases** : Chaque agent annonce ses phases pour la transparence
- **Questions avant génération** : `AskUserQuestionTool` avant toute rédaction
- **Non-destructif** : Ne jamais supprimer de contenu manuel
- **Idempotence** : Relancer plusieurs fois donne le même résultat
- **IDs stables** : Séquentiels par préfixe, jamais de doublons

---

## 10. Risques, hypothèses, inconnues

### 10.1 Risques identifiés

| Risque | Probabilité | Impact | Mitigation |
|--------|------------|--------|------------|
| Breaking changes Claude Code CLI | Moyen | Élevé | Veille active, mise à jour rapide |
| CLAUDE.md trop volumineux (>200 lignes) | Actif | Moyen | Claude-md-optimizer (42) |
| Fragmentation agents (trop nombreux) | Moyen | Moyen | Roadmap bundles + blueprints |
| Dépendance à opus pour orchestrateurs | Faible | Faible | Sonnet comme fallback |
| Agent Teams instables (experimental) | Élevé | Faible | Activation opt-in, documentation |
| Image ulk.png optimisée | ~~Résolu~~ | — | Compressée 748K→179K via pngquant (ULK-020) |
| Bridge JS↔Swift non finalisé | Actif | Moyen | Schemas définis, à implémenter |

### 10.2 Hypothèses

- Claude Code reste le runtime principal (pas de migration vers d'autres LLM)
- Les agents Markdown restent le format supporté par Claude Code
- La communauté Claude Code adopte les conventions ulk comme référence
- L'auteur maintient un rythme régulier de contributions

### 10.3 Inconnues

- Roadmap officielle Claude Code (Agent Teams stable ? SDK officiel ?)
- Adoption communautaire (métriques à définir)
- Compatibilité avec les futures versions du CLI Anthropic
- Financement / modèle économique (actuellement bénévolat)

---

## 11. Roadmap proposée

### Phase 1 — Consolidation (v3.x actuel → v3.5)

| Tâche | Priorité | Effort |
|-------|----------|--------|
| Stabiliser la branche `fix/update-agent-invocation-paths` | P0 | XS |
| Optimiser CLAUDE.md (>200 lignes → réduire) | P1 | S |
| Compresser ulk.png (1.8MB) | P2 | XS |
| Finaliser packages/core (TypeScript parser, types) | P1 | L |
| Finaliser packages/status-board (dashboard local) | P2 | XL |
| Compléter la couverture de tests | P2 | M |
| Générer docs/todo.md depuis cette spec | P0 | S |

### Phase 2 — Bundles et blueprints (v4.0)

| Tâche | Priorité | Effort |
|-------|----------|--------|
| Bundle Frontend (brique + frontend-qa + visual-auditor) | P1 | M |
| Bundle Backend (robocop + vision + perf-auditor) | P1 | M |
| Bundle Mobile (steve + bill + agamotto) | P1 | M |
| Blueprint SaaS (Next.js + Vercel + Neon) | P2 | L |
| Blueprint Mobile (Steve + Bill workflow complet) | P2 | L |
| Blueprint Legacy Revival (ranma + blackemperor legacy) | P2 | L |

### Phase 3 — SDK et écosystème (v4.5+)

| Tâche | Priorité | Effort |
|-------|----------|--------|
| SDK pour agents custom compatibles ulk | P2 | XL |
| Dashboard local (packages/status-board finalisé) | P2 | XL |
| Bridge JS↔Swift finalisé (schemas + implémentation) | P3 | XXL |
| Nested Agent Teams (si Claude Code supporte) | P3 | L |

### Phase 4 — Maturité & Stabilité (v4.2)

> Réponse aux inconvénients structurels identifiés dans l'analyse produit (2026-04-25).
> Priorité : corriger les manques mesurables avant d'étendre les fonctionnalités.

#### A — Tests de régression de prompts (point 6)

Les agents sont des prompts markdown : une modification silencieuse peut casser un comportement sans qu'aucun test n'échoue. Solution : golden files structurels + CI Haiku.

| Tâche | Priorité | Effort |
|-------|----------|--------|
| Framework `framework/tests/agents/` + 5 golden files pivots | P1 | M |
| CI job `test-agents` sur PR modifiant `framework/agents/**` | P1 | S |
| Extension à 10 agents (vision, sargeras, robocop, ed209, killbill) | P2 | S |

#### B — Budget tokens API Claude (point 5)

Killbill couvre les coûts cloud, pas les coûts API Anthropic. Hook PreToolUse + log JSONL + skill de rapport.

| Tâche | Priorité | Effort |
|-------|----------|--------|
| Hook PreToolUse → `api-usage.jsonl` (estimation tokens par appel Task) | P1 | M |
| Skill `/killbill api-budget` (rapport mensuel top-5 agents coûteux) | P1 | S |
| Alerte coût estimé dans Bruce Phase 5 avant `audit all` / `sargeras` | P2 | XS |

#### C — UX Starter Pack (points 1, 2, 3)

Trop de surface exposée dès le premier lancement. Mode first-run restreint + commandes verbes métier.

| Tâche | Priorité | Effort |
|-------|----------|--------|
| Mode First Run Bruce — 5 agents exposés, `bruce unlock` pour le reste | P1 | M |
| Commandes verbes métier (`audit code`, `audit security`, `budget`) | P1 | S |

#### D — Portabilité & Communauté (points 4, 7)

Réduire le risque lock-in et baisser la barrière à la contribution.

| Tâche | Priorité | Effort |
|-------|----------|--------|
| Guide portabilité `docs/guides/portability.md` (Cursor/Aider/Codex) | P2 | M |
| Template "agent en 5 min" dans CONTRIBUTING.md + good-first-issue | P2 | S |

#### E — Compatibilité & Conformité (points 8, 9, 10)

Réduire les frictions sur projets non-greenfield et améliorer la portabilité Linux/Windows.

| Tâche | Priorité | Effort |
|-------|----------|--------|
| Flag `--audit-only` — écriture dans `.ulk-reports/` uniquement | P2 | M |
| CI matrix Linux/Windows dans `test.yml` | P2 | S |
| Schémas JSON rapports structurés (sargeras, ed209) + validation ajv | P2 | M |

#### F — Token Optimizers

Réduire la consommation de tokens Claude sans dégrader la qualité des agents. Voir [[spec-token-optimizers|Token Optimizers — spec détaillée]] pour la roadmap d'optimisation des tokens (spikes, décisions ouvertes, matrice des leviers). Spec consolidée dans § 16 de ce document.

---

## 12. TODO priorisée

> Générer docs/todo.md avec `shuri mode=todo` après validation de cette spec.

**Tâches immédiates (P0) :**
- [ ] Merger `fix/update-agent-invocation-paths` → main
- [ ] Générer docs/todo.md (Monoboard Kanban) depuis cette spec

**Tâches importantes (P1) :**
- [ ] Réduire CLAUDE.md (audit via claude-md-optimizer)
- [ ] Finaliser packages/core (TypeScript library)
- [ ] Documenter les conventions de création d'agents (mise à jour agents-authoring.md)
- [ ] Vérifier cohérence numérotation agents (trous dans la séquence)

**Tâches utiles (P2) :**
- [ ] Compresser ulk.png (1.8MB → < 200KB)
- [ ] Finaliser packages/status-board
- [ ] Compléter couverture tests
- [ ] Bundle agents thématiques (définition + implémentation)

**Nice-to-have (P3) :**
- [ ] SDK agents custom
- [ ] Bridge JS↔Swift
- [ ] Nested Agent Teams

---

## 13. Annexes

### 13.1 Glossaire

| Terme | Définition |
|-------|-----------|
| **Agent** | Fichier Markdown avec frontmatter YAML définissant un assistant IA spécialisé pour Claude Code |
| **Subagent** | Agent avec `memory: local` dans `.claude/agents/` — persistance inter-sessions |
| **Skill** | Documentation structurée d'un CLI dans `~/.claude/skills/ulk-*/` — chargée automatiquement par Claude Code |
| **MCP** | Model Context Protocol — serveur d'outils pour Claude Code |
| **Context-protocol** | Convention ulk : bloc `CONTEXTE PROJET:` transmis entre orchestrateurs pour éviter la reconnaissance (-30% tokens) |
| **Monoboard** | Format de todo.md en Kanban avec `kanban-plugin: board`, compatible Obsidian |
| **Opus** | Modèle Claude le plus puissant — réservé aux orchestrateurs complexes |
| **Sonnet** | Modèle Claude intermédiaire — agents spécialistes |
| **Bruce** | (1) le chien Vallhund suédois de l'auteur, (2) l'orchestrateur principal ulk |
| **CLI-first** | Philosophie ulk : préférer les CLI aux MCP pour économiser le contexte LLM |
| **Agent Teams** | Fonctionnalité expérimentale Claude Code : sessions Claude Code indépendantes qui communiquent entre elles |
| **Blob CONTEXTE** | Bloc de texte normalisé transmis par les orchestrateurs aux sous-agents pour éviter la phase de reconnaissance |
| **Managed Agents** | Surface API Anthropic (beta) : agents persistants + sessions cloud sandbox — voir section 15 |
| **memory_store** | Container mémoire cloud Anthropic FUSE-mountable cross-sessions (Managed Agents) |

### 13.2 Références

| Ressource | URL |
|-----------|-----|
| Site officiel ulk | https://ulk.regrets.app |
| Repository GitHub | https://github.com/izo/ulk |
| Claude Code docs | https://code.claude.com/docs |
| Agent Teams docs | https://code.claude.com/docs/en/agent-teams |
| CHANGELOG | `CHANGELOG.md` |

### 13.3 Fichiers clés du projet

| Fichier | Rôle |
|---------|------|
| `CLAUDE.md` | Instructions projet pour Claude Code |
| `framework/agents/*.md` | Définitions des agents |
| `framework/agents/_shared/*.md` | Protocoles partagés (36 fichiers) |
| `framework/agents/registry.json` | Registre machine-readable (source de vérité) |
| `.claude/agents/*.md` | 11 subagents avec mémoire persistante |
| `.claude/rules/*.md` | Règles path-specific (chargées à la demande) |
| `install.sh` | Script d'installation locale |
| `install-remote.sh` | One-liner installation distante |
| `framework/tools/cli-registry.json` | Registre des 50 outils CLI |
| `framework/tools/check-tools.sh` | Diagnostic environnement |
| `framework/cheatheet/generate-registry.cjs` | Générateur de registre agents |
| `framework/cheatheet/generate-commands.cjs` | Générateur de commandes installables |
| `framework/cli/` | CLI Go natif (cobra + bubbletea) |
| `framework/schemas/` | 13 JSON schemas cross-platform |
| `framework/tests/agents/` | Golden files tests (21+ agents) |

### 13.4 Convention de numérotation des agents

| Plage | Catégorie |
|-------|-----------|
| 00-09 | Agents core (diagnostic, doc, tasks, audit) |
| 11-19 | Agents debug, reverse-doc, orchestrateurs |
| 20-29 | Agents sync, communications, orchestrateurs PM |
| 30-39 | Agents spécialisés (SEO, migration, vault) |
| 40-49 | Agents avancés (audit omniscient, mobiles, IA) |
| 50-60 | Agents stratégiques (engineering, architecture, design, sécurité) |
| 61+ | Prochain disponible : **63** |

Sous-dossiers (namespace distinct, numérotation indépendante) :
- `analyze/` — Analyseurs de stack (5 agents)
- `deploy/` — Déploiement (5 agents)
- `test/` — Tests (2 agents)
- `frontend/` — Suite frontend (7 agents + checklists)
- `vps/` — Suite VPS optionnelle (17+ agents)
- `routines/` — Cloud routines autonomes

---

# 14. Sous-projet — CLI Go (refonte)

> Sous-projet de ulk v5.x. Remplace `install.sh` + `framework/install/*.sh` (1688 lignes bash).
> Architecture définie dans `docs/engineering-audit.md`. **Source initiale** : `spec-cli-go.md` v1.1.0 (2026-04-25, Tony → Shuri).

## 14.1 Contexte et objectifs

### 14.1.1 Problème

L'installateur actuel est un script bash de 1688 lignes réparties sur 4 fichiers. Il fonctionne
mais atteint ses limites structurelles :

- **Pas de state tracking** — l'état de l'installation est recalculé en inspectant `~/.claude/`
  à chaque exécution plutôt que stocké
- **Mise à jour tout-ou-rien** — `git pull && ./install.sh` réinstalle l'intégralité, sans
  différencier ce qui a changé
- **Merge JSON fragile** — la fusion des hooks dans `settings.json` est assurée par un heredoc
  Python embarqué dans bash, déjà patché plusieurs fois
- **Pas de rollback automatique** — des backups `.bak.timestamp` sont créés mais non restaurés
  en cas d'échec
- **Pas de désinstallation modulaire** — impossible de désinstaller un seul skill/module
- **Distribution** — requiert `git clone` + bash + Python, frein à l'adoption

### 14.1.2 Vision

Un binaire unique `ulk` distribué via Homebrew qui :
- connaît l'état de l'installation à tout moment (`~/.ulk/state.json`)
- met à jour sélectivement (seuls les fichiers dont le hash a changé)
- rollback automatiquement en cas d'échec
- offre une TUI bubbletea aussi soignée que gum mais sans dépendance externe

### 14.1.3 Périmètre

| Inclus — Phase 1 | Exclus — Phase 1 |
|---|---|
| CLI `ulk` (Go, binaire statique) | App macOS (Phase 2) |
| Feature parity complète avec install.sh | Serveur/daemon background |
| State tracking `~/.ulk/state.json` | Gestion multi-machine |
| Rollback automatique | Marketplace de skills tiers |
| Mise à jour incrémentale | UI graphique |
| Désinstallation modulaire | |
| Distribution Homebrew (macOS + Linux) | |
| TUI bubbletea (wizard + progress + status) | |

## 14.2 Utilisateurs et cas d'usage

### 14.2.1 Persona principal

**Développeur solo ou lead tech** — utilise Claude Code quotidiennement, installe ulk une fois
puis met à jour occasionnellement. Préfère `brew install` à `git clone && ./install.sh`.
N'est pas nécessairement expert bash.

### 14.2.2 Cas d'usage prioritaires

**UC-01 — Première installation**
```
brew install izo/tap/ulk
ulk install
```
TUI bubbletea : sélecteur de modules avec cases à cocher, confirmation, barre de progression.
Résultat : 80 agents + skills installés dans `~/.claude/`, `~/.ulk/state.json` créé.

**UC-02 — Mise à jour**
```
brew upgrade ulk          # met à jour le binaire
ulk update                # met à jour les agents/skills
```
Diff des checksums → copie uniquement les fichiers modifiés → mise à jour `state.json`.
Si échec en cours : rollback automatique vers la version précédente.

**UC-03 — Ajout d'un module optionnel**
```
ulk install --with-vps
```
Installe uniquement les agents VPS, met à jour `state.json`. Ne retouche pas les autres modules.

**UC-04 — Désinstallation modulaire**
```
ulk uninstall --module=swift-skills
```
Supprime uniquement les skills Swift de `~/.claude/skills/swift-*/`, met à jour `state.json`.

**UC-05 — Diagnostic**
```
ulk status      # affiche modules installés, version, dernière mise à jour
ulk verify      # vérifie l'intégrité de l'installation
ulk check       # diagnostique CLIs disponibles (gh, vercel, neonctl…)
```

**UC-06 — Dry-run**
```
ulk install --dry-run
```
Simule sans rien modifier. Affiche exactement ce qui serait copié/supprimé.

**UC-07 — Installation des CLIs recommandés manquants**
```
ulk install-deps
```
Scanne la machine, affiche un sélecteur multi-choix des CLIs manquants (essential + recommended)
avec leur commande d'installation (brew/npm), pré-coche tous les outils installables
automatiquement, lance l'installation avec une barre de progression par outil, puis affiche
un résumé succès/échec.

## 14.3 Spécifications fonctionnelles

### 14.3.1 Commandes CLI

#### `ulk install`

```
ulk install [OPTIONS]

Options :
  --with-vps              Inclure agents VPS
  --with-teams            Activer Agent Teams (expérimental)
  --with-figma-mcp        Configurer serveur MCP Figma
  --with-stitch-mcp       Configurer serveur MCP Stitch
  --with-addy-skills      Skills addyosmani
  --with-a11y-skills      Skills accessibilité (RAWeb/RAAM)
  --with-obsidian-skills  Skills Obsidian (kepano)
  --with-nothing-design   Skill Nothing design system
  --with-memory-loop      Hooks memory loop
  --with-xavier-hook      Hook SessionStart Xavier
  --with-cli-telemetry    Hook CLI usage tracking
  --with-cwb-app-icon     Skill cwb-app-icon
  --dry-run               Simuler sans modifier
  --no-tui                Mode non-interactif (CI/CD friendly)
  --audit-only            Audit pré-install → .ulk-reports/audit-<ts>.json (sans écrire dans ~/.claude/)
  --profile [web|ios|mobile|full]  Profil de skills prédéfini
```

Comportement :
1. Si `~/.ulk/state.json` absent → première installation → lancer wizard TUI
2. Si `state.json` présent + aucune option → réinstaller avec les mêmes modules qu'avant
3. Toujours créer un backup avant de modifier `~/.claude/commands/ulk/`
4. Écrire `state.json` en dernier (après succès complet)

#### `ulk update`

```
ulk update [OPTIONS]

Options :
  --check    Vérifier la disponibilité d'une mise à jour sans l'appliquer
  --force    Forcer même si les checksums sont identiques
```

Comportement :
1. Lire `state.json` → checksums actuels
2. Calculer checksums de la source locale (après `brew upgrade ulk` le binaire est déjà à jour)
3. Diff → liste des fichiers modifiés
4. Afficher le diff à l'utilisateur (combien de fichiers, quels modules)
5. Confirmer → copier uniquement les fichiers modifiés
6. Rollback si erreur en cours de copie

#### `ulk uninstall`

```
ulk uninstall [OPTIONS]

Options :
  --module [nom]   Désinstaller un module spécifique
  --all            Désinstaller ulk complètement
```

#### `ulk status`

Affiche (via lipgloss) :
- Version installée vs version disponible
- Liste des modules actifs/inactifs
- Date dernière mise à jour
- Nombre d'agents, skills

#### `ulk verify`

Reproduit le comportement de `./install.sh --verify` :
- Vérifie les chemins clés dans `~/.claude/`
- Vérifie Node.js, Claude CLI
- Vérifie apfel + ollama (optionnel)

#### `ulk check`

Reproduit `./install.sh --check` / `framework/tools/check-tools.sh` :
- Inventaire des CLIs disponibles (gh, vercel, neonctl…)
- Inventaire des skills installées

#### `ulk install-deps`

```
ulk install-deps [OPTIONS]

Options :
  --all          Inclure aussi les outils priority=optional (par défaut : essential + recommended)
  --dry-run      Afficher la liste sans rien installer
  --no-tui       Mode non-interactif — installer tous les outils installables sans demander
```

Comportement :
1. Charger `framework/tools/cli-registry.json` (porté en `internal/registry/cli.go`)
2. Pour chaque outil de priorité ciblée → exécuter `check` (ex : `command -v gh`)
3. Construire la liste des outils manquants avec `install_cmd` adapté à l'OS (`macos` / `global`)
4. Afficher le sélecteur TUI bubbletea (cf. section 14.3.2)
5. Pour chaque outil sélectionné : `gum spin`-équivalent + `exec.Command` → résultat ✓/✗
6. Résumé final dans une boîte stylisée

Source de vérité : la logique bash actuelle (`framework/install/check.sh:cmd_install_deps`)
réécrite en Go avec parité fonctionnelle. Pas d'appel externe à `python3 check-tools.py` —
le registry JSON est embarqué dans le binaire via `embed.FS`.

### 14.3.2 TUI bubbletea

#### Wizard d'installation (première fois)

```
┌─ ulk — Installation ────────────────────────────────┐
│                                                      │
│  Sélectionnez les modules à installer :              │
│                                                      │
│  [x] Figma skills (7)     figma-use · implement…    │
│  [x] Swift skills (7)     SwiftUI · SwiftData…      │
│  [x] Flutter skills (2)   Flutter Tester · OWASP    │
│  [x] context-audit        /context-audit             │
│  [ ] VPS agents           agents serveur             │
│  [ ] Agent Teams          expérimental               │
│  [ ] CLI telemetry        analytics usage            │
│  [ ] Memory loop          hooks mémoire              │
│  [ ] Xavier hook          vérif contexte             │
│                                                      │
│  [Entrée] Confirmer   [Espace] Sélectionner          │
└──────────────────────────────────────────────────────┘
```

#### Barre de progression

```
  Installing ulk v4.2.0

  ████████████████████░░░░  78%

  → Copying agents/orchestrators/…   (47/79)
```

#### Sélecteur d'install-deps (`ulk install-deps`)

```
┌─ ulk — Outils recommandés ──────────────────────────────────┐
│                                                              │
│  8 CLI(s) manquant(s)  ·  8 installable(s) automatiquement   │
│                                                              │
│  ↑↓ naviguer   espace (dés)sélectionner   entrée confirmer   │
│                                                              │
│  [x] Notion CLI                brew install notion-cli       │
│  [x] Supabase CLI              brew install supabase/tap/…   │
│  [x] Fly.io CLI (flyctl)       brew install flyctl           │
│  [x] Composer (PHP)            brew install composer         │
│  [x] Pandoc                    brew install pandoc           │
│  [x] Resend CLI                npm i -g resend-cli           │
│  [x] Figma Export CLI          npm i -g @figma-export/cli    │
│  [ ] SPIP-Cli                  sudo git clone https://…      │
│                                                              │
└──────────────────────────────────────────────────────────────┘
```

Comportement :
- Tous les outils installables sont pré-cochés (case `[x]`)
- Les outils sans `install_cmd` (installation manuelle requise) restent décochables
  mais affichent un avertissement à la confirmation
- Pendant l'installation, chaque ligne devient :
  ```
  ⠋  Notion CLI       brew install notion-cli       ← en cours (spinner)
  ✓  Supabase CLI     installé                       ← succès
  ✗  Fly.io CLI       échec — lancez : brew install flyctl   ← échec
  ```
- Résumé final dans une boîte `lipgloss.Border(double)` :
  - Vert si zéro échec
  - Orange sinon, avec récapitulatif des commandes à relancer manuellement

#### Status dashboard (`ulk status`)

```
  ulk v4.2.0  ·  installed 2026-04-25  ·  up to date

  MODULES
  ✓  figma-skills    7 skills
  ✓  swift-skills    7 skills
  ✓  flutter-skills  2 skills
  ✓  context-audit
  ○  vps             --with-vps
  ○  agent-teams     --with-teams

  AGENTS     79 installés  →  ~/.claude/commands/ulk/
  SUBAGENTS  11 agents mémoire
```

### 14.3.3 State file — `~/.ulk/state.json`

Schema complet :

```json
{
  "version": "4.2.0",
  "source": "github.com/izo/ulk",
  "installedAt": "2026-04-25T15:00:00Z",
  "updatedAt": "2026-04-25T15:00:00Z",
  "modules": {
    "figma-skills":   true,
    "swift-skills":   true,
    "flutter-skills": true,
    "context-audit":  true,
    "vps":            false,
    "agent-teams":    false,
    "cli-telemetry":  false,
    "memory-loop":    false,
    "xavier-hook":    false,
    "cwb-app-icon":   false,
    "addy-skills":    false,
    "a11y-skills":    false,
    "obsidian-skills":false,
    "nothing-design": false
  },
  "checksums": {
    "agents/": "sha256:...",
    "commands/": "sha256:...",
    "skills/figma": "sha256:..."
  },
  "claudeDir": "/Users/xxx/.claude",
  "backup": {
    "path": "~/.ulk/backups/4.1.0/",
    "version": "4.1.0",
    "createdAt": "2026-04-25T14:00:00Z"
  }
}
```

### 14.3.4 Merge JSON (hooks/settings)

Remplace le heredoc Python embarqué dans `skills.sh`.

Règles de merge (identiques à l'actuel) :
- Déduplication par `(matcher, command)` — ne jamais écrire deux fois le même hook
- Si le matcher existe déjà → fusionner les hooks dans l'entrée existante
- Sinon → ajouter l'entrée
- Préserver toutes les entrées existantes non-ulk

Doit passer les tests unitaires Go (`config/hooks_test.go`) avec les fixtures
des cas déjà patchés (cli-telemetry, memory-loop, xavier).

## 14.4 Spécifications techniques

### 14.4.1 Langage et dépendances

| Composant | Choix |
|---|---|
| Langage | Go 1.22+ |
| CLI framework | `cobra/v2` |
| TUI | `bubbletea` + `lipgloss` + `bubbles` |
| JSON | `encoding/json` (stdlib) |
| Checksums | `crypto/sha256` (stdlib) |
| HTTP (update check) | `net/http` (stdlib) |
| Build | `goreleaser` |
| Tests | `testing` (stdlib) + `testify` |

Aucune dépendance runtime pour l'utilisateur final. Binaire statique (`CGO_ENABLED=0`).

### 14.4.2 Structure de projet

```
framework/cli/                  # ou repo séparé ulk-cli
  cmd/
    ulk/
      main.go
      root.go                   # cobra root + flags globaux
      install.go
      update.go
      uninstall.go
      status.go
      verify.go
      check.go
  internal/
    installer/
      installer.go
      modules.go                # définition des 14 modules
      state.go                  # r/w ~/.ulk/state.json
      rollback.go
    config/
      hooks.go                  # merge hooks settings.json
      hooks_test.go
      settings.go               # settings.local.json (Agent Teams…)
    registry/
      registry.go               # parse agents/registry.json
      diff.go                   # checksums diff
    tui/
      wizard.go                 # sélecteur modules bubbletea
      progress.go
      status.go
    update/
      updater.go
  .goreleaser.yml
  go.mod
  go.sum
  Makefile
```

### 14.4.3 Builds et distribution

Cibles de compilation :

| OS | Arch | Notes |
|---|---|---|
| darwin | arm64 | Apple Silicon (prioritaire) |
| darwin | amd64 | Intel Mac (rétrocompat) |
| linux | amd64 | CI/CD, VPS, WSL |
| linux | arm64 | Raspberry Pi, serveurs ARM |

Pipeline goreleaser → GitHub Actions (`on: push: tags: ["v*"]`) :
1. Compilation 4 cibles
2. Archives `.tar.gz` + checksums SHA256
3. GitHub Release avec changelog auto
4. Mise à jour formule `izo/homebrew-tap`

Formule Homebrew :
```ruby
class Ulk < Formula
  desc "AI-assisted development toolkit — 80 agents for Claude Code"
  homepage "https://izo.github.io/ulk/"
  version "4.2.0"

  on_macos do
    on_arm do
      url "https://github.com/izo/ulk/releases/download/v#{version}/ulk_Darwin_arm64.tar.gz"
    end
    on_intel do
      url "https://github.com/izo/ulk/releases/download/v#{version}/ulk_Darwin_amd64.tar.gz"
    end
  end

  on_linux do
    # …
  end

  def install
    bin.install "ulk"
  end

  test do
    system "#{bin}/ulk", "verify"
  end
end
```

### 14.4.4 Compatibilité avec l'existant

| Élément | Comportement |
|---|---|
| `~/.claude/` | Structure identique — aucun changement de chemin |
| `install.sh` | Reste fonctionnel pendant la transition (Phase 1-3) |
| `uninstall.sh` | Wrappé par `ulk uninstall --all` |
| `framework/tools/check-tools.sh` | Logique portée dans `ulk check` |
| `framework/tools/check-tools.py --missing-json` | Logique portée dans `internal/registry/cli.go` (cf. §14.9) |
| `framework/tools/cli-registry.json` | Embarqué dans le binaire via `//go:embed` |
| `agents/registry.json` | Lu par `internal/registry/registry.go` |

`install.sh` devient en Phase 4 :
```bash
#!/usr/bin/env bash
exec ulk install "$@"
```

## 14.5 Tests

### 14.5.1 Tests unitaires (Go)

| Package | Couverture minimale |
|---|---|
| `internal/config` (merge JSON) | 90% — cas nominaux + edge cases (dedup, matcher existant) |
| `internal/installer/state` | 80% — r/w, corruption, chemin manquant |
| `internal/registry/diff` | 80% — diff checksums |
| `internal/installer/rollback` | 70% — backup + restore |

### 14.5.2 Tests d'intégration

- `ulk install --dry-run` ne doit rien écrire dans `~/.claude/`
- `ulk install --no-tui` doit être idempotent (second run = no-op si checksums identiques)
- `ulk uninstall --all` + `ulk install` → état identique à une première installation

### 14.5.3 Tests CI

Matrix GitHub Actions : `[darwin-arm64, linux-amd64]` × `[Go 1.22, Go 1.23]`.
Les tests sur darwin-arm64 ne peuvent pas tourner en GitHub Actions standard
(runners ARM macOS = payants) → utiliser linux pour la plupart + tests manuels macOS.

## 14.6 Plan de migration

Voir `docs/engineering-audit.md` section 5 — Plan de migration progressive.

Invariant : l'`install.sh` reste fonctionnel à chaque étape de la transition.

### Sortie Bash — Condition de freeze install.sh

`install.sh` peut être réduit au wrapper `exec ulk install "$@"` (Phase 4) **si et seulement si** toutes les conditions ci-dessous sont satisfaites.

#### Commandes Go requises (feature parity complète)

| Commande `ulk` | Équivalent bash | Options critiques |
|---|---|---|
| `ulk install` | `./install.sh` | tous les `--with-*`, `--dry-run`, `--no-tui`, `--audit-only`, `--profile` |
| `ulk uninstall --all` | `./install.sh --uninstall` · `./uninstall.sh` | — |
| `ulk uninstall --module <nom>` | — | — |
| `ulk verify` | `./install.sh --verify` | — |
| `ulk check` | `./install.sh --check` · `framework/tools/check-tools.sh` | — |
| `ulk install-deps` | `./install.sh --install-deps` | `--all`, `--dry-run`, `--no-tui` |
| `ulk status` | — | — |
| `ulk update` | `git pull && ./install.sh` | `--check`, `--force` |

#### Critères de test (tous doivent être verts)

- [ ] `ulk install --dry-run` n'écrit rien dans `~/.claude/`
- [ ] `ulk install --no-tui` est idempotent (second run = no-op si checksums identiques)
- [ ] `ulk install --audit-only` génère un rapport JSON valide sans modifier `~/.claude/`
- [ ] `ulk uninstall --all` + `ulk install` → état identique à une première installation
- [ ] `ulk verify` retourne le même résultat que `./install.sh --verify` sur environnement propre
- [ ] `ulk check` couvre tous les CLIs de `framework/tools/cli-registry.json`
- [ ] CI matrix darwin-arm64 + linux-amd64 × Go 1.22/1.23 : 100% vert (§14.5.3)
- [ ] `brew install izo/tap/ulk` fonctionne (Phase 3 terminée)

#### Condition formelle de déclenchement

```
freeze_ok = (
  toutes les commandes du tableau ci-dessus présentes dans le binaire `ulk`
  ET tous les critères de test passent
  ET brew tap live (ulk_version >= "4.2.0")
)
```

Procédure : tag `v4.3.0-freeze-candidate` → CI valide → merge PR `feat: freeze install.sh` → `install.sh` réduit à :

```bash
#!/usr/bin/env bash
exec ulk install "$@"
```

Supprimé en v4.4.0 (un cycle après le freeze).

## 14.7 Phase 2 — App macOS (outline)

> Hors scope Phase 1. Documenté ici pour orienter les décisions d'architecture Phase 1.

**Stack** : Wails v2 (Go + frontend Svelte dans NSApp). Même module `internal/` que le CLI.

> [!NOTE] Apple frameworks (macOS 26+)
> Lors du spike Wails, envisager d'intégrer : **Apple Vision** (OCR screenshots Figma/a11y, ~100 LOC Swift wrapper) et **FoundationModels** (modèle 3B on-device, ~200ms vs 800ms apfel subprocess, imports conditionnels macOS 26+). Source : `docs/09-research/apple-frameworks-spike.md`. Verdict actuel : MAYBE.

**Distribution** : Homebrew Cask dans le même tap `izo/homebrew-tap`.

**Vues** :
- **Dashboard** — état installation (lit `~/.ulk/state.json` en temps réel via fsnotify)
- **Modules** — toggles modules avec description, version, taille
- **Mises à jour** — diff version courante vs dernière release GitHub, changelog, bouton update
- **Paramètres** — hooks actifs, MCP configurés, Agent Teams

**Prérequis** : `ulk` binaire installé — l'app est une interface graphique, pas un remplacement.

**Signing** : Developer ID Application (99€/an Apple Developer Program).
Notarisation automatique via `goreleaser` + `gon`.

## 14.8 Décisions ouvertes

| Question | Options | Recommandation |
|---|---|---|
| Repo séparé ou dans ulk monorepo ? | `framework/cli/` vs `github.com/izo/ulk-cli` | Monorepo d'abord, extraction si le CLI grandit |
| Version CLI synchronisée avec ulk ? | Même numéro vs versioning indépendant | Même numéro (simplifie Homebrew formula) |
| `ulk update` = git pull ou binaire embarque les agents ? | Git pull + copy vs binaire self-contained | Git pull + copy (agents changent souvent, binaire resterait lourd) |
| Spike goreleaser avant de commencer ? | 1 journée de validation pipeline | Recommandé — valider la chaîne end-to-end avant de porter 1688 lignes |

## 14.9 Baseline parity — améliorations bash v4.1.0

> Améliorations apportées à `install.sh` / `framework/install/*.sh` pendant la phase de
> préparation à la refonte Go. Elles **fixent le standard UX** que le port Go doit atteindre :
> toute regression visible par l'utilisateur final est inacceptable.

### 14.9.1 Sélecteur TUI pour `--install-deps`

**Avant** : `./install.sh --install-deps` listait les CLIs manquants en texte et demandait une
confirmation globale (tout ou rien). Pas de granularité, pas de feedback per-tool.

**Après** : flow gum à 3 étapes (cf. §14.3.2 sélecteur d'install-deps) :
1. `gum spin` pendant le scan
2. `gum choose --no-limit` avec tous les outils installables pré-sélectionnés
3. `gum spin` par outil pendant l'install + résumé `gum style --border double`

**Implémentation bash actuelle** : `framework/install/check.sh:cmd_install_deps` —
optimisation clé : mapping `display_line → install_cmd` dans un fichier temp (Python 1×),
lookup `grep -F` dans la boucle bash (évite N× startup Python).

**Parité Go** : `internal/installer/deps.go` doit reproduire exactement cette UX, en se passant
du fichier temp (map en mémoire).

### 14.9.2 Mode `--missing-json` dans `check-tools.py`

Ajout d'un mode machine-readable pour découpler scan et UI :

```bash
python3 check-tools.py --missing-json
# → [{"id":"gh","name":"GitHub CLI","priority":"essential","install_cmd":"brew install gh","note":""}, …]
```

Permet à `cmd_install_deps` (bash) de scanner via Python puis construire l'UI en bash sans
parser du texte. Le port Go intègre directement la logique (pas d'appel externe).

### 14.9.3 Détection LLM local dans le résumé d'install

L'install summary détecte `apfel` et `ollama` :
- ✓ `LLM local  apfel · ollama gemma3:1b — micro-tasks, 0 Claude tokens` si détectés
- ○ `LLM local  brew install Arthur-Ficial/tap/apfel · brew install ollama` sinon

Affiché dans la table gum + le fallback printf. Le port Go scanne ces deux binaires et écrit
l'état dans `state.json` sous `optional.localLLM = "apfel" | "ollama" | "both" | "none"`.

### 14.9.4 Section `What's new in v4.x` dans `--help`

`./install.sh --help` affiche désormais une section listant les nouveautés de la version :
```
What's new in v4.1.0:
  + 7 new agents : Tony (50) · ED-209 (52) · Routine (53) · CI Guard (54) …
  + LLM local    : apfel + ollama gemma3:1b — 0 Claude tokens
  + Notion CLI   : brew install notion-cli — CLI-first, replaces MCP
  + Vault loop   : lovecraft memory capture/distribute
  + Cloud routines: /schedule agents
```

**Parité Go** : `ulk help` doit lire `framework/CHANGELOG.md` et extraire la section de la
version courante. Permet de versionner les release notes sans toucher au code Go.

### 14.9.5 Stitch MCP optionnel sans clé

**Avant** : si l'utilisateur sélectionnait Stitch MCP sans fournir de clé API, un message
verbose affichait la commande complète `claude mcp add stitch --transport http https://… --header "X-Goog-Api-Key: VOTRE_CLE" -s user` (170 caractères).

**Après** : message bref `"ignoré (optionnel) — relancez avec --with-stitch-mcp pour configurer"`.

**Parité Go** : tous les modules `--with-*-mcp` doivent traiter l'absence de prérequis
(clé API, login OAuth) comme un skip silencieux, pas un échec d'install.

### 14.9.6 Bug fix : chemin de `check-tools.sh`

Après le déplacement `tools/` → `framework/tools/`, le message d'aide pointait vers un
chemin obsolète. Corrigé en redirigeant vers `./install.sh --install-deps` (point d'entrée
unique).

**Parité Go** : ne plus avoir de message qui mentionne `check-tools.sh` ou `check-tools.py` —
l'utilisateur ne doit jamais avoir à connaître l'implémentation interne.

### 14.9.7 Banner `80 agents` (compteur dynamique)

Banner et wizard summary affichent `"80 agents"` (était `"45+ agents"`).

**Parité Go** : le compteur doit être **dynamique** — calculé à partir de `agents/registry.json`
au moment du build via `//go:generate` ou injecté à la compilation via `-ldflags`. Le bash
actuel est encore en dur, c'est une dette à corriger en Go.

### 14.9.8 Tableau récapitulatif parité

| Feature bash v4.1.0 | Module Go cible | Test attendu |
|---|---|---|
| `cmd_install_deps` TUI gum | `internal/installer/deps.go` + `internal/tui/deps_chooser.go` | E2E test : sélection partielle + dry-run |
| `--missing-json` (decoupling scan/UI) | `internal/registry/cli.go:FindMissing()` | unit test : retourne `[]ToolStatus` |
| Détection LLM local | `internal/installer/llm.go:DetectLocalLLM()` | unit test : mock `exec.LookPath` |
| Section "What's new" | `cmd/ulk/help.go` lit `embed.FS` du CHANGELOG | unit test : extraction section v4.x |
| Skip silencieux MCP sans clé | `internal/installer/mcp.go:Configure()` retourne `ErrSkipped` | unit test : Configure sans env var |
| Compteur agents dynamique | `var AgentCount int = registry.CountAgents()` | unit test + benchmark |

---

# 15. Sous-projet — Managed Agents (Anthropic API)

> Document de cadrage : intégrer **Managed Agents** (offre cloud Anthropic, beta `managed-agents-2026-04-01`) dans **ulk** sans réinventer ce que Claude Code fait déjà bien. Objectif : porter les agents qui ont une vraie valeur en mode cloud (routines longues, déclenchement sur événement, audits sans machine locale) — laisser les autres en mode Claude Code.
>
> **Source initiale** : `spec-managed-agents.md` v0.1.0 (draft, 2026-04-27, shuri).

## 15.1 Contexte et objectifs

### 15.1.1 Qu'est-ce que Managed Agents ?

Une troisième surface de l'API Anthropic (à côté de `messages.create()` et de la boucle agentique custom) :

- On crée un **Agent** persistant et versionné (`POST /v1/agents`) : `model`, `system`, `tools`, `mcp_servers`, `skills`.
- On lance des **Sessions** (`POST /v1/sessions`) qui référencent l'agent par ID + un **Environment** (template de container).
- Anthropic héberge la boucle agentique et provisionne un container par session pour l'exécution des outils (bash, file ops, code).
- La session expose un flux d'événements SSE ; on envoie des messages utilisateurs et des résultats de tools custom en retour.

**Statut** : public beta, header `managed-agents-2026-04-01` (auto-injecté par les SDK). **Non disponible** sur Amazon Bedrock, Google Vertex AI, Microsoft Foundry — first-party Anthropic uniquement.

### 15.1.2 Pourquoi pour ulk ?

**ulk** vit aujourd'hui dans Claude Code (CLI local). Limitations connues :

| Limite Claude Code | Conséquence pour ulk |
|---|---|
| Nécessite une machine ouverte | Routines (agent 53) dépendent de cron/launchd local |
| Pas d'API standard pour invoquer un agent | Impossible de déclencher un agent depuis un webhook GitHub/Linear |
| Une seule session = un seul utilisateur | Pas de concurrence pour audits batch |
| État local (`.claude/agent-memory-local/`) | Mémoire non partagée entre machines/équipes |

**Managed Agents apporte** : sessions persistées, déclenchables par API, sandbox cloud isolée, mémoire cross-sessions (`memory_stores`), versioning natif.

### 15.1.3 Objectif de cette section

1. Identifier les agents ulk qui gagnent à passer en Managed Agents (vs ceux qui restent purs Claude Code).
2. Définir l'**architecture de portage** : un même cœur de prompt → deux surfaces (Claude Code + Managed Agents) sans duplication.
3. Cadrer le pipeline d'installation (`./install.sh --with-managed-agents`), le mapping outils, la gestion secrets.
4. Produire un plan d'intégration phasé (voir `docs/todo-managed-agents.md`).

### 15.1.4 Hors scope

- Migration **forcée** de tous les agents ulk vers Managed Agents (la majorité reste mieux en Claude Code).
- Réécriture du système de mémoire local (`agent-memory-local/`) — Managed Agents l'**augmente**, ne le remplace pas.
- Support Bedrock/Vertex (Managed Agents n'y est pas dispo).
- Wrapping de l'API Anthropic dans un SDK ulk maison — on utilise les SDK officiels (`@anthropic-ai/sdk`, `anthropic`).

## 15.2 Problème à résoudre

### 15.2.1 Cas d'usage cibles

| # | Cas d'usage | Agent ulk concerné | Pourquoi Managed Agents |
|---|---|---|---|
| U1 | Routine quotidienne (8h, 18h) sans machine locale | 2b3 (08), lovecraft (47), godspeed (00) | Cloud, déclenchable par cron Anthropic ou webhook |
| U2 | Audit sécurité/qualité long (>10 min, isolé) | sargeras (45), ed209 (52) | Container dédié, pas de pollution machine locale |
| U3 | PR review automatique sur événement GitHub | blackemperor (18) en mode review | Webhook → API call → session, pas de daemon local |
| U4 | Mémoire partagée multi-machines / multi-développeurs | lovecraft (47) Knowledge Vault | `memory_stores` FUSE-mount cross-sessions |
| U5 | CI/CD auto-fix sur build failure | ci-guard (54), robocop (11) | Trigger `check_suite.completed` → session cloud |
| U6 | Rapports/dashboards générés (artefacts non-locaux) | killbill (56), context-audit | Artefacts dans `/mnt/session/outputs/`, downloadables via Files API |

### 15.2.2 Cas d'usage explicitement non cibles (restent Claude Code)

| Agent | Raison |
|---|---|
| Bruce (25), task-runner (04) | Orchestrent l'IDE local, dépendent de `/clear`, `/rewind`, sub-agents Claude Code |
| Tony (50), Stark (58), Agathe (60), mdr (61) | Conversationnels long-cours, intéractifs, valeur dans la latence faible et le `AskUserQuestion` |
| Shuri (01) mode interactif | Édite `docs/spec.md` ↔ `docs/todo.md` du repo local, plus simple en Claude Code |
| Xavier (57), Gandalf (34) | Vérifient le contexte de session Claude Code lui-même (méta) |

> Règle : **un agent passe en Managed Agents si (a) il s'exécute sans intervention humaine OU (b) il bénéficie d'une isolation cloud, ET (c) son output est consommable hors-IDE (rapport, fichier, commit, message).**

## 15.3 Architecture cible

### 15.3.1 Principe : un cœur, deux surfaces

Aujourd'hui, un agent ulk = un fichier `framework/agents/<category>/<name>.md` avec frontmatter + prompt. Pour porter un agent en Managed Agents sans duplication :

```
framework/agents/<category>/<name>.md             # source unique
├── frontmatter (name, description, phase, memory…)
├── core prompt (instructions métier, portable)   ← partagé
├── claude-code-specifics (sub-agents, skills…)   ← Claude Code only
└── managed-agents-specifics (vault refs, …)      ← MA only (optionnel)
```

Un **générateur** (`framework/cheatheet/generate-managed-agents.cjs`, à créer) lit ces sources et produit :

```
framework/managed-agents/
├── <name>.agent.yaml          # spec Anthropic (compatible ant CLI)
├── <name>.environment.yaml    # template d'environnement
└── README.md                  # ID stockés après `ant beta:agents create`
```

### 15.3.2 Mapping conceptuel

| Concept ulk | Concept Managed Agents | Notes |
|---|---|---|
| Agent Markdown (frontmatter + prompt) | `agents.create({name, system, model, tools, …})` | `system` = corps du prompt, frontmatter `name`/`description` mappés directement |
| Bash + CLIs (`gh`, `vercel`, `neonctl`) dans le prompt | `tools: [{type: "agent_toolset_20260401"}]` (bash inclus) + secrets via custom tool (cf. §15.3.5) | CLIs installables via packages d'env, secrets via host-side custom tool |
| `.claude/skills/figma-*/`, `swift-*/`, `hue/` | `skills: [{type: "custom", skill_id, version}]` après upload via `/v1/skills` | Skills officielles Anthropic (`xlsx`, `docx`, `pptx`, `pdf`) ajoutables aussi |
| MCP Figma/Linear/Notion (`./install.sh --with-figma-mcp`) | `mcp_servers: [{type: "url", name, url}]` + `vault_ids` sur la session | Auth OAuth via vaults Anthropic (auto-refresh) |
| `agent-memory-local/<agent>/` | Pas de mapping direct ; **complémentaire** | Local pour Claude Code, ne migre pas |
| Knowledge Vault (lovecraft, `docs/_memory/`) | `memory_stores` (FUSE mount `/mnt/memory/<store>/`) | Cross-sessions, versioné, auditable |
| Artefacts générés (rapports `.ulk-reports/…`) | `/mnt/session/outputs/` + `files.list({scope_id})` | Téléchargement post-session via Files API |
| GitHub repo cloné dans `/workspace/` | `resources: [{type: "github_repository", url, authorization_token}]` | Multi-repo possible, PAT via Anthropic git proxy (jamais dans la sandbox) |
| `ulk install --with-vps` | Pas applicable | VPS ulk reste Claude Code-only (fork de session local) |

### 15.3.3 Modèle d'invocation : Agent (once) → Session (every run)

C'est la règle non-négociable de Managed Agents.

```
                                                    ┌─────── webhook GitHub ────────┐
┌─ Setup (CI / install.sh / manuel) ─┐              │                                │
│ ant beta:agents create < x.yaml    │              ▼                                │
│   → AGENT_ID stocké dans           │   ┌─ Runtime (par invocation) ──┐             │
│     .ulk/managed-agents/ids.json   │ ─▶│ sessions.create({           │             │
│                                    │   │   agent: AGENT_ID,          │             │
│ ant beta:environments create < … │   │   environment_id: ENV_ID,   │             │
└────────────────────────────────────┘   │   resources: [...]          │             │
                                         │ })                          │             │
                                         │ → stream events             │             │
                                         └─────────────────────────────┘             │
```

**Setup** = via `ant` CLI (recommandé Anthropic, YAML versionné). **Runtime** = via SDK (`@anthropic-ai/sdk` ou `anthropic` Python).

### 15.3.4 Distribution

```
ulk/
├── framework/
│   ├── agents/                              # source unique (Markdown, inchangé)
│   ├── managed-agents/                      # NOUVEAU
│   │   ├── _shared/
│   │   │   ├── environments/                # 2-3 environnements types (dev, audit, ci)
│   │   │   └── orchestrator-template.ts     # squelette client SSE (TS) + variant Python
│   │   ├── sargeras.agent.yaml              # généré
│   │   ├── ed209.agent.yaml                 # généré
│   │   ├── lovecraft.agent.yaml             # généré
│   │   └── …
│   └── cheatheet/
│       └── generate-managed-agents.cjs      # NOUVEAU générateur
├── install.sh
│   └── --with-managed-agents                # NOUVEAU flag : installe ant CLI + applique les YAMLs
└── .ulk/                                    # gitignored
    └── managed-agents/
        └── ids.json                         # AGENT_ID + ENV_ID après création
```

### 15.3.5 Gestion des secrets

Trois cas distincts :

| Type de secret | Mécanisme Managed Agents | Mapping ulk |
|---|---|---|
| **OAuth MCP** (Figma, Linear, Notion, GitHub MCP) | Vaults Anthropic (`vaults.credentials.create`) avec auto-refresh | Migration des credentials MCP locaux vers vault au moment de `ant beta:vaults create` |
| **Token GitHub pour clone repo** | Champ `authorization_token` sur `resources[].github_repository` | Réutilise `GITHUB_TOKEN` (env var côté orchestrateur) |
| **CLIs avec secret** (`gh`, `vercel`, `neonctl`, `apfel`) | **Pas de variables d'environnement dans le container** + vaults limités au MCP | → **custom tool host-side** : l'agent émet `agent.custom_tool_use`, l'orchestrateur (qui détient le secret) exécute la commande et renvoie `user.custom_tool_result`. Pattern documenté `shared/managed-agents-client-patterns.md` §9. |

**Implication** : dans une session Managed Agents, on **ne peut pas faire** `bash: gh pr create` directement (token absent du container). On doit soit (a) passer par le serveur MCP GitHub officiel + vault, soit (b) déclarer un custom tool `gh_pr_create` géré par l'orchestrateur. Le mapping ulk doit le rendre transparent dans le générateur.

### 15.3.6 Mémoire : 3 niveaux complémentaires

```
┌─ Niveau 1 : agent-memory-local (Claude Code) ────┐
│ ~/.claude/agent-memory-local/<agent>/             │
│ Local, par dev, persisté entre sessions CC         │
└────────────────────────────────────────────────────┘
                    +
┌─ Niveau 2 : Knowledge Vault (lovecraft 47) ──────┐
│ docs/_memory/ + CLAUDE.md vault block              │
│ Versionné dans le repo, partagé via git            │
└────────────────────────────────────────────────────┘
                    +  ← NOUVEAU avec MA
┌─ Niveau 3 : memory_stores (Managed Agents) ──────┐
│ memstore_… dans Anthropic, FUSE mount             │
│ Cross-sessions cloud, versioné côté Anthropic     │
│ Audit + redact natifs                              │
└────────────────────────────────────────────────────┘
```

**Pont 2 ↔ 3** : `lovecraft memory sync` pousse `docs/_memory/` vers un memory store Anthropic et vice-versa. Permet une mémoire commune entre sessions Claude Code locales et sessions Managed Agents cloud.

## 15.4 Périmètre de portage (Phase 1)

Sur les 83 agents, **5 candidats prioritaires** pour la Phase 1 (cf. `docs/todo-managed-agents.md`) :

| # | Agent | Cas d'usage MA | Trigger | Outputs |
|---|---|---|---|---|
| 1 | **ed209 (52)** — security audit | U2, U6 | Manuel + cron mensuel | Rapport `.ulk-reports/ed209-<ts>.md` |
| 2 | **sargeras (45)** — 10-axis audit | U2, U6 | Manuel + cron hebdo | Rapport `.ulk-reports/sargeras-<ts>.md` |
| 3 | **lovecraft (47)** — memory capture | U1, U4 | Cron 8h + post-2b3 | Mise à jour `docs/_memory/` + memory_store |
| 4 | **ci-guard (54)** — CI auto-fix | U5 | Webhook `check_suite.completed` | PR avec correctif |
| 5 | **2b3 (08)** — daily checkpoint | U1 | Cron 18h | Commit + update `docs/todo.md` |

**Critères de sélection** :

- ✅ Boucle fermée (pas besoin de `AskUserQuestion`)
- ✅ Output fichier/commit/PR consommable hors-IDE
- ✅ Tools standards (bash, read, write, edit, web_fetch) — pas de skill UI Figma
- ✅ Durée raisonnable (1-15 min) — sinon `task_budget` à régler

## 15.5 Plan d'intégration (résumé)

Détail complet : `docs/todo-managed-agents.md`.

| Phase | Livrable | Effort estimé |
|---|---|---|
| **0 — Spike** | POC `ed209` en Managed Agents (manuel, sans pipeline) | 1 jour |
| **1 — Tooling** | Générateur YAML + `--with-managed-agents` + ant CLI install | 3-4 jours |
| **2 — Phase 1 agents** | 5 agents portés (ed209, sargeras, lovecraft, ci-guard, 2b3) | 5-7 jours |
| **3 — Routines (53)** | Agent 53 émet sessions Managed Agents au lieu de cron local | 2-3 jours |
| **4 — Memory bridge** | `lovecraft memory sync` ↔ memory_store Anthropic | 2 jours |
| **5 — Skills upload** | Pipeline upload `~/.claude/skills/` → `/v1/skills` (figma, hue, swift…) | 3 jours |
| **6 — Distribution & docs** | Doc utilisateur, exemples, onboarding | 2 jours |
| **TOTAL** | ~20 jours | |

## 15.6 Risques et arbitrages

| Risque | Probabilité | Impact | Mitigation |
|---|---|---|---|
| API Managed Agents en beta — breaking changes | Moyenne | Élevé | Pin du beta header (`managed-agents-2026-04-01`), tests d'intégration en CI |
| Coût tokens cloud > Claude Code local (Opus 4.7 in 1M ctx) | Moyenne | Moyen | Sélection stricte des agents portés, `effort: medium` par défaut, `task_budget` configuré, monitoring via killbill (56) |
| Secrets CLI non-supportés en sandbox | Élevée | Élevé | Pattern custom tool host-side (§15.3.5), documenté et templaté |
| Divergence prompt Claude Code ↔ Managed Agents | Moyenne | Moyen | Source unique Markdown + générateur, golden tests pour les 5 agents portés |
| Anthropic CLI (`ant`) instable / install macOS-only | Faible | Moyen | Fallback SDK direct (`agents.create()`) si `ant` absent ; doc install pour Linux |
| Vaults MCP : credentials inaccessibles aux CLIs locaux | Élevée | Faible | Vaults sont MCP-only par design, on ne migre pas les CLIs (cf. §15.3.5) |
| Latence session creation (provision container) | Faible | Faible | OK pour routines (asynchrone), problématique pour interactif → on n'y porte pas les agents interactifs |

## 15.7 Critères de succès (Phase 1)

- [ ] 5 agents portés tournent en Managed Agents avec parité fonctionnelle vs Claude Code (golden tests verts)
- [ ] `./install.sh --with-managed-agents` configure `ant` CLI + crée agents/environments en <5min
- [ ] Une routine `2b3 daily 18h` s'exécute en cloud sans machine locale, produit un commit + push
- [ ] Coût d'une session `ed209` documenté (mesuré via `span.model_request_end` → `model_usage`)
- [ ] Doc utilisateur à jour : `docs/guides/managed-agents.md` + section dans `docs/spec.md`
- [ ] `killbill api-budget` consolide coûts Claude Code + Managed Agents

## 15.8 Décisions ouvertes

À trancher avant Phase 2 :

1. **CLI vs SDK pour le runtime** : générer du TypeScript (`@anthropic-ai/sdk`) ou du Python (`anthropic`) pour les orchestrateurs ? → Proposition : **TypeScript** (cohérent avec `framework/packages/core`).
2. **Modèle par défaut** : `claude-opus-4-7` (qualité) ou `claude-sonnet-4-6` (coût) pour les agents portés ? → Proposition : **Sonnet 4.6 par défaut**, Opus 4.7 opt-in dans le frontmatter (`managed-agents.model:`).
3. **Taille du memory_store partagé lovecraft** : un store global ou un par projet ? → Proposition : **un par workspace ulk** (= un par repo), créé à `./install.sh --with-managed-agents`.
4. **Versioning des agents** : `agents.update()` à chaque pull/install ou versioning manuel ? → Proposition : **update auto** sur `install.sh`, `version` capturée dans `.ulk/managed-agents/ids.json`.
5. **Hébergement de l'orchestrateur SSE** (pour les triggers webhook) : Vercel function, GitHub Actions, ou cloud routine Anthropic native quand dispo ? → Proposition : **GitHub Actions** Phase 2, **routine Anthropic** dès qu'elle remplace cron-based.

## 15.9 Références (Managed Agents)

- `shared/managed-agents-overview.md` (skill claude-api) — reading guide canonique
- `shared/managed-agents-core.md` — architecture Agent/Session/Environment
- `shared/managed-agents-tools.md` — toolsets, MCP, vaults, skills
- `shared/managed-agents-client-patterns.md` — 9 patterns dont host-side custom tool (§9)
- `shared/managed-agents-memory.md` — memory_stores, FUSE mount, versioning
- `shared/anthropic-cli.md` — CLI `ant` pour le control plane
- `framework/agents/_shared/routines-protocol.md` (ulk) — routines actuelles (à compléter)
- `framework/agents/_shared/memory-protocol.md` (ulk) — protocole mémoire actuel
- `docs/todo-managed-agents.md` — backlog opérationnel

---

# 16. Sous-projet — Token Optimizers (évaluation & intégration)

> Document de cadrage : évaluer 10 outils communautaires d'optimisation de tokens et définir lesquels intégrer dans **ulk** (sous quelle forme : agent, hook, skill, doc, MCP, ou rejet).
>
> **Source initiale** : `spec-token-optimizers.md` v0.1.0 (draft, 2026-04-26, shuri).

## 16.1 Contexte et objectifs

### 16.1.1 Problème

Les sessions Claude Code dérivent en consommation de tokens via plusieurs canaux : sortie verbose, logs CLI, dumps GitHub, fichiers entiers chargés au lieu de symboles, MCP non cachés, docs surdimensionnées. ulk traite déjà partiellement ce problème (CLI-first, sub-agents, context-protocol, `/context-audit`, `gandalf`, `killbill`), mais **n'a pas évalué l'écosystème externe** d'outils dédiés à la frugalité tokens.

### 16.1.2 Objectif

Évaluer 10 outils tiers, statuer **adopt / adapt / observe / reject** pour chacun, et produire un plan d'intégration ciblé pour ceux retenus.

### 16.1.3 Critères d'évaluation

| Critère | Description |
|---|---|
| **Gain mesurable** | Réduction tokens vérifiable, sans régression de précision |
| **Coût d'intégration** | Effort install + maintenance pour ulk |
| **Recouvrement** | Doublonne-t-il une capacité ulk existante (gandalf, killbill, context-audit, sub-agents) ? |
| **Stack compatibility** | Markdown / Bash / TypeScript / MCP — pas de runtime exotique imposé |
| **Licence** | MIT/Apache/BSD préférés. AGPL = reject par défaut |
| **Maintenance amont** | Activité GitHub récente, pas de projet abandonné |
| **Surface de risque** | Compression lossy → vérifier qu'on ne perd pas de précision sur les tâches sensibles (security, refactor) |

### 16.1.4 Hors scope

- Réécriture de gandalf / killbill / context-audit
- Intégration de modèles non-Claude
- Migration vers une autre plateforme

## 16.2 Catalogue des 10 outils

> Pour chaque outil : description, mécanisme, gain annoncé, recouvrement avec ulk, recommandation initiale (à valider par spike).

### 16.2.1 Caveman Claude

- **Quoi** : system prompt qui force Claude à parler en style "homme des cavernes" (mots simples, télégraphique).
- **Mécanisme** : prompt-only, aucune dépendance.
- **Gain annoncé** : -75% output tokens, sans perte de précision technique.
- **Recouvrement ulk** : partiel — `Claude Token Efficient` (CLAUDE.md concision) couvre déjà la partie output. Caveman pousse plus loin.
- **Risque** : style peut dégrader la lisibilité des PR comments / docs générées.
- **Reco initiale** : **adapt** → exposer comme **mode opt-in** d'un agent (ex. `2b3 --caveman` pour les checkpoints), pas en mode global.
- **Forme dans ulk** : skill `/caveman` + flag `caveman: true` dans le frontmatter agent.

### 16.2.2 RTK (Rust Token Killer)

- **Quoi** : binaire Rust qui compresse la sortie terminal avant qu'elle n'atteigne le contexte Claude.
- **Mécanisme** : proxy CLI (`rtk proxy <cmd>`) ou pipe shell (`cmd | rtk`) — strip de couleurs, dédup lignes, troncature intelligente, regroupement.
- **Gain annoncé** : -60 à -90% par session.
- **Recouvrement ulk** : **fort** avec `Context Mode` (SQLite) et la règle CLI-first.
- **Risque** : binaire externe = dépendance install supplémentaire, perte d'info sur logs structurés (JSON).
- **Décision (2026-04-27)** : **adopt** — validé par mainteneur (izo). Inclus dans l'install de base ulk (priority `required` dans `cli-registry.json`).
- **Forme dans ulk** : recommandé dans `cli-registry.json` (install via `brew install rtk` ou `curl … | sh`). Invocation par les agents via `rtk proxy <cmd>` pour les commandes verbose. Hook PostToolUse de réécriture transparente : à concevoir en suivi (limites actuelles du protocole hooks Claude Code pour la modification d'output).

### 16.2.3 Code Review Graph

- **Quoi** : knowledge graph d'une codebase via Tree-sitter, requêtable par Claude.
- **Mécanisme** : indexation AST locale, expose une interface (probablement MCP) pour navigation symbolique.
- **Gain annoncé** : 739K → 15K tokens sur un monorepo (-98%).
- **Recouvrement ulk** : moyen — `Token Savior` (16.2.10) couvre une partie (navigation symbolique). `Claude Context Zilliz` (16.2.8) couvre l'autre (recherche hybride).
- **Risque** : indexation initiale coûteuse, à régénérer sur changements lourds.
- **Reco initiale** : **adapt** → étudier comme **moteur sous-jacent** d'un futur agent `code-graph` ou comme MCP à brancher sur les agents d'audit (vision, sargeras).
- **Forme dans ulk** : MCP optionnel + agent navigateur dédié.

### 16.2.4 Context Mode

- **Quoi** : sandbox des outputs (logs, appels GitHub) dans SQLite, query-able sur demande.
- **Mécanisme** : intercepte les retours d'outils, stocke en local, renvoie un pointeur compact à Claude.
- **Gain annoncé** : -98% sur logs et appels GitHub.
- **Recouvrement ulk** : faible — c'est exactement ce qui manque à ulk côté logs CI / GitHub MCP.
- **Risque** : ajout d'une couche entre les MCP et Claude → debug plus complexe.
- **Reco initiale** : **adopt** (priorité haute) — high-leverage sur le pain point ulk #1 (CI logs + GitHub MCP).
- **Forme dans ulk** : intégration via hook PostToolUse + skill `/context-mode query <id>`.

### 16.2.5 Claude Token Optimizer

- **Quoi** : prompts de setup qui condensent les docs (ex. `CLAUDE.md`) à l'install.
- **Mécanisme** : LLM pass de compression sur les docs de référence.
- **Gain annoncé** : 11K → 1.3K tokens sur la doc projet.
- **Recouvrement ulk** : **direct** — c'est le rôle du plugin `claude-md-improver` déjà référencé dans `plugins-protocol.md`.
- **Reco initiale** : **reject** (doublon) — sauf si benchmark démontre un gain supérieur à `claude-md-improver`.
- **Action** : benchmark comparatif `claude-md-improver` vs Claude Token Optimizer sur 3 `CLAUDE.md` de projets pilotes.

### 16.2.6 Token Optimizer (ghost tokens)

- **Quoi** : audit qui traque les "tokens fantômes" (whitespace, encodage, blocks invisibles).
- **Mécanisme** : analyse statique des fichiers chargés en contexte.
- **Gain annoncé** : variable, surtout sur projets bloatés.
- **Recouvrement ulk** : partiel avec `/context-audit` (skill existante, score 0-100).
- **Reco initiale** : **adapt** → intégrer la logique de détection ghost tokens dans `/context-audit` (extension, pas remplacement).
- **Forme dans ulk** : nouvelle section dans `~/.claude/skills/context-audit/`.

### 16.2.7 Token Optimizer MCP

- **Quoi** : couche de cache agressif sur tous les outils MCP utilisés par Claude.
- **Mécanisme** : MCP wrapper qui mémorise les réponses (key = signature de l'appel) et renvoie le cache si possible.
- **Gain annoncé** : -95%+ sur appels MCP redondants.
- **Recouvrement ulk** : nul — capacité absente d'ulk.
- **Risque** : cache stale (ex. `list_pull_requests` qui change toutes les minutes) → besoin TTL configurable et invalidation.
- **Reco initiale** : **adopt** (priorité haute) — gain énorme sur les agents qui boucle (godspeed, sargeras, ed209).
- **Forme dans ulk** : `--with-mcp-cache` dans `install.sh` + doc TTL par MCP.

### 16.2.8 Claude Context (Zilliz)

- **Quoi** : recherche vectorielle hybride (BM25 + dense) sur la codebase entière.
- **Mécanisme** : Milvus/Zilliz local + indexation embeddings.
- **Gain annoncé** : -40% coût session, codebase entière "context-able".
- **Recouvrement ulk** : moyen avec `Code Review Graph` (16.2.3) et `Token Savior` (16.2.10) — approches concurrentes.
- **Risque** : infra locale (Milvus) = lourde. Dépendance à un service Zilliz cloud = coût + privacy.
- **Reco initiale** : **observe** — trop d'infra pour le ROI sur projets ulk-typed (taille moyenne). Pertinent uniquement pour monorepos > 100K LOC.
- **Forme dans ulk** : non intégré dans le core, mais documenté comme option avancée dans `guides/large-codebase.md` (à créer).

### 16.2.9 Claude Token Efficient

- **Quoi** : un `CLAUDE.md` template qui impose concision, zero code change.
- **Mécanisme** : pure documentation / instructions LLM.
- **Gain annoncé** : variable, dépend du baseline.
- **Recouvrement ulk** : **fort** avec section "Tone and style" du CLAUDE.md projet et avec `Caveman Claude` (16.2.1).
- **Reco initiale** : **adapt** → extraire les meilleures heuristiques et les fusionner dans le bloc concision du `CLAUDE.md` ulk + dans `claude-md-improver`.
- **Forme dans ulk** : update de `CLAUDE.md` + référence dans `framework/agents/_shared/base-rules.md`.

### 16.2.10 Token Savior

- **Quoi** : navigation par symboles (fonctions, classes) au lieu de fichiers entiers, avec mémoire persistante.
- **Mécanisme** : LSP + cache local de symboles + entrée standardisée pour Claude.
- **Gain annoncé** : -97% par session, mémoire persistante.
- **Recouvrement ulk** : moyen avec `Code Review Graph` (16.2.3). Token Savior est plus léger (LSP-based) et plus aligné avec la philosophie ulk (CLI-first).
- **Reco initiale** : **adopt** (priorité moyenne) — choisir entre Token Savior et Code Review Graph après spike comparatif.
- **Forme dans ulk** : MCP optionnel + skill `/symbols` + prompt template pour les agents code-heavy.

## 16.3 Synthèse — décisions par défaut (à valider par spikes)

| # | Outil | Décision | Forme | Priorité |
|---|---|---|---|---|
| 16.2.4 | Context Mode | **adopt** | Hook PostToolUse + skill | P0 |
| 16.2.7 | Token Optimizer MCP | **adopt** | Wrapper MCP + flag install | P0 |
| 16.2.10 | Token Savior | **adopt** | MCP + skill `/symbols` | P1 |
| 16.2.1 | Caveman Claude | **adapt** | Skill `/caveman` opt-in | P1 |
| 16.2.6 | Ghost Tokens | **adapt** | Extension `/context-audit` | P1 |
| 16.2.9 | Claude Token Efficient | **adapt** | Update CLAUDE.md + base-rules | P1 |
| 16.2.3 | Code Review Graph | **adapt** | MCP optionnel + agent dédié | P2 |
| 16.2.2 | RTK | **adopt** (2026-04-27) | CLI required dans registry · invocation `rtk proxy <cmd>` | P1 |
| 16.2.8 | Claude Context (Zilliz) | **observe** | Doc guide large-codebase | P3 |
| 16.2.5 | Claude Token Optimizer | **reject (doublon)** | Benchmark vs claude-md-improver | — |

## 16.4 Plan d'intégration

### 16.4.1 Phase 1 — Spikes (1 sprint)

Pour chaque outil **adopt** ou **adapt** : spike de 4-8h pour confirmer le gain et la maintenabilité.

Critères de validation par spike :
- Gain reproduit sur un projet ulk-typed (au moins 50% du gain annoncé)
- Pas de régression sur la précision (vérification manuelle sur 3 prompts repère)
- Install < 5 minutes
- Licence compatible

### 16.4.2 Phase 2 — Intégration P0 (Context Mode + Token Optimizer MCP)

Livrables :
- Hook PostToolUse `context-mode.sh` (intercept logs CI / GitHub MCP → SQLite local)
- Skill `/context-mode <query>` pour rappeler un output stocké
- Wrapper MCP cache (`--with-mcp-cache`) avec TTL par serveur (configurable dans `~/.claude/settings.json`)
- Doc `framework/agents/_shared/token-optimizers-protocol.md`

### 16.4.3 Phase 3 — Intégration P1

- Skill `/caveman` (mode opt-in)
- Extension `/context-audit` ghost tokens
- Update CLAUDE.md + `base-rules.md` (concision)
- Skill `/symbols` (Token Savior)

### 16.4.4 Phase 4 — Intégration P2

- MCP Code Review Graph (optionnel) + agent `code-graph` (numéro 61)
- ~~Décision finale RTK vs bash wrapper~~ — tranché 2026-04-27 : RTK adopté (cf. §16.2.2)

### 16.4.5 Phase 5 — Documentation

- Guide `docs/guides/token-optimization.md` recensant tous les leviers ulk
- Section dédiée dans `docs/spec.md` § Phase 4 (Maturité & Stabilité)

## 16.5 Risques & atténuation

| Risque | Atténuation |
|---|---|
| Compression lossy → réponse imprécise | Spikes systématiques + tests de régression de prompts (Phase A todo principal) |
| Cache MCP stale | TTL configurable + invalidation explicite via skill |
| Multiplication des leviers → complexité | Doc unique `token-optimizers-protocol.md` + invocation orchestrée par gandalf |
| Dépendances natives (Rust, Milvus) | Toutes opt-in via flags `--with-*` ; jamais imposées |
| Doublon avec capacités ulk existantes | Décisions explicites dans § 16.3 (reject/adapt) |

## 16.6 Métriques de succès

- **Tokens / session** : baseline mesurée par `killbill api-budget` avant intégration vs après
- **Coût $ / session** : -30% minimum sur sessions agents-heavy (sargeras, ed209, godspeed)
- **Health score** (`/context-audit`) : +15 points minimum
- **Adoption** : ≥ 3 des 7 outils retenus utilisés en production interne sous 1 mois

## 16.7 Références (Token Optimizers)

- `framework/agents/_shared/context-hygiene-protocol.md` (4 règles existantes)
- `framework/agents/_shared/plugins-protocol.md` (claude-md-improver)
- `~/.claude/skills/context-audit/` (skill existante)
- Agent `gandalf` (34) — health check
- Agent `killbill` (56) — coût + killswitch
- Skill `/context-audit` — score 0-100

## 16.8 Décisions ouvertes (Token Optimizers)

1. Token Savior **vs** Code Review Graph : un seul agent navigateur ou les deux complémentaires ?
2. Cache MCP : TTL par défaut (suggestion : 5 min lecture, 0 écriture) ?
3. Caveman mode : invocation par flag agent ou skill globale ?
4. ~~Spike RTK : avant ou après benchmark bash wrapper ?~~ — tranché 2026-04-27 : RTK adopté en base sans spike préalable (validation mainteneur).

> Décisions à trancher en revue de spec avec mainteneur (izo) avant Phase 1.

---

*Spec consolidée le 2026-04-29 — fusion de 4 fichiers (`spec.md` v4.2.0 + `spec-cli-go.md` v1.1.0 + `spec-managed-agents.md` v0.1.0 + `spec-token-optimizers.md` v0.1.0) → `spec.md` v4.3.0.*
*Spec originale générée le 2026-04-03 par Shuri (01) en mode orchestré.*
*Prochaine étape recommandée : `shuri mode=todo` pour synchroniser docs/todo.md.*

---

## Voir aussi

- [[02-doc-technique|Documentation technique]]
- [[01-cahier-des-charges|Cahier des charges]]
- [[06-architecture|Architecture]]
- [[04-user-stories|User Stories]]
- [[../08-todos/todo|Kanban Monoboard]]
- [[../00-meta/context|Context LLM]]
