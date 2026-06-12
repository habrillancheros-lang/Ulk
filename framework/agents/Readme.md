# Agents ulk

Suite d'agents specialises pour le developpement assiste par IA.

---

## Liste des Agents

### Point d'Entree

```
agents/
└── 00-godspeed.md             # Dispatcher : analyse le projet, propose les agents pertinents
```

**Usage :**
```bash
"godspeed"                     # Diagnostic rapide + suggestions
"team"                         # Conseils Agent Teams
"plan"                         # Activer le mode Plan
"sensei"                       # Mode apprentissage
```

### Agents Principaux (01-09)

```
agents/
├── 01-shuri.md                # Doc pipeline : spec → todo Kanban → sync locale → conversion
│                              # (fusionne spec-writer + todo-generator + sync-local + kanban-converter)
├── 04-task-runner.md          # Implemente + track avancement
├── 05-vision.md               # Code audit (8 dimensions, score /10) + simplification via /simplify
│                              # (fusionne code-auditor + code-simplifier)
├── 06-a11y-auditor.md         # Audit accessibilite WCAG 2.1/2.2
└── 09-friday.md               # Docs manager : context.md snapshot + /docs organisation, health
# perf-auditor (07) archivé 2026-06-09 (_archived/) → sargeras (45) axe performance, harper (66) adversarial
                               # (fusionne context-generator + documentalist)
```

### Orchestrateurs

```
agents/
├── 18-blackemperor.md         # Orchestrateur unifie 5 modes (audit, legacy, release, review, ship)
├── 25-bruce.md                # Point d'entree principal ulk : idee → spec → todo → tasks → audits
├── 27-isaac.md                # Apple orchestrator : lit docs/api/ (Happy) → SwiftUI starter kit → App Store
├── 45-sargeras.md             # Audit omniscient : 10 axes, metriques, scores, verdict
├── 47-lovecraft.md            # lovecraft : super agent doc Obsidian (audit → reconstruction → vault)
│                              # Orchestre shuri (01) + strange (16) + friday (09) ; vault Obsidian via notesmd-cli + skills kepano (ex-obsidian-vault 39, archivé 2026-06-09)
├── 48-andreide.md                # andreide : orchestrateur Android natif, lit docs/api/ (Happy) → Kotlin/Compose ou Flutter → Google Play
└── 49-happy.md                # happy : architecte API exhaustif → docs/api/ (OpenAPI 3.1, auth, push) · Prérequis pour Isaac + Andreide
```

**Usage :**
```bash
# Orchestrateur unifie (4 modes)
"audit-complet"                # blackemperor mode=audit : spec + code + perf + a11y + todo
"legacy-revival"               # blackemperor mode=legacy : doc + simplify + fix + optimize
"pre-release"                  # blackemperor mode=release : audits + tests → GO/NO-GO
"ship"                         # blackemperor mode=ship : simplify + docs + sync + release

# Product Manager
"J'ai une idee de projet"      # bruce : accompagne de l'idee a l'implementation

# Mobile API
"API mobile pour ce projet"    # isaac : audit web → conception API → documentation
```

### Agents Specialises (11-42)

```
agents/
├── 11-robocop.md              # Detective et fixeur d'erreurs (runtime, compilation, tests, linting)
├── 16-strange.md              # Reverse documentation : reconstitue doc complete a partir du code → docs/rewrite/
├── 17-agamotto.md             # Reverse design system : reconstitue tokens, composants, patterns, guidelines depuis Figma/Pencil/Penpot → docs/design-system/
├── 21-bifrost.md              # Notion bridge : import (Notion → local) + export (Markdown → Notion QA)
│                              # (fusionne notion-importer + beetlejuice)
├── 24-brigitte.md             # Communications bienveillantes + sync Notion/Linear
├── 26-picsou.md               # Estimateur couts hebergement (compare providers)
├── 31-ranma.md                # Migration planner (WP→SPIP, Next→Nuxt, etc.)
├── 32-seo-auditor.md          # Audit SEO & GEO (technique, on-page, citations IA)
├── 34-gandalf.md              # Context guardian (hygiene session, discipline, context rot)
├── 35-project-decomposer.md   # Decompose specs en prompts Claude Code autonomes
├── 36-marketing-maestro.md    # Orchestrateur marketing showcase (CRO, copywriting)
├── 38-sensei.md               # Mode apprentissage (explications, diagrammes ASCII, HTML)
├── 40-astride.md              # Code review sarcastique + conseils vraie vie
├── 41-amiral.md               # Audit generalisabilite → branche autonome/open-source
├── 43-tools-checker.md        # Diagnostic environnement (CLI + Skills)
# obsidian-vault (39) archivé 2026-06-09 (_archived/) → notesmd-cli + skills kepano (legacy) / shuri mode=refactor (migration faru)
# claude-md-optimizer (42) archivé 2026-06-09 (_archived/) → skill /claude-md-improver (Anthropic)
└── 45-sargeras.md             # Audit omniscient (10 axes, metriques, scores, verdict)
```

### Frontend Agents (15-frontend/)

```
agents/15-frontend/
├── 00-orchestrateur.md        # Orchestrateur frontend unifie (point d'entree)
│                              # Bundle Frontend : brique → frontend-qa → visual-auditor
│                              # Invocation bundle : /ulk:frontend:bundle ou "bundle frontend"
├── 01-brique.md               # Figma OU HTML/Tailwind → shadcn/ui (React/Vue)
├── 02-frontend-qa.md          # Audit frontend unifie : full, landing page, shadcn deep
├── 03-visual-auditor.md       # Audit visuel via Chrome DevTools MCP
└── checklists/                # Checklists de reference QA frontend
# backoffice-auditor (04) archivé 2026-06-09 (_archived/) → frontend-qa (02) / visual-auditor (03)
# svg-analyzer (05), pencil-generator (06), shadcn-migrator (07) archivés 2026-06-09 (_archived/) → brique (01)
    ├── ux-checklist.md        # Navigation, user flows, interactions
    ├── ui-checklist.md        # Visual consistency, typography, colors
    ├── tailwind-checklist.md  # Tailwind config, patterns, v4
    ├── shadcn-checklist.md    # shadcn/ui setup, usage, theming
    └── code-checklist.md      # Architecture, components, TypeScript
```

### Stack Analyzers (10-analyze/)

Agents d'analyse technique approfondie par stack :

```
agents/10-analyze/
├── astro.md      # Analyse Astro (Islands, Content Collections)
├── next.md       # Analyse Next.js (App Router, Server/Client)
├── nuxt.md       # Analyse Nuxt (SSR, hydration, Nuxt UI)
├── spip.md       # Analyse SPIP (boucles, squelettes, CVT)
└── swiftui.md    # Analyse SwiftUI (MVVM, TCA, multi-platform)
```

### Deploy Agents (11-deploy/)

```
agents/11-deploy/
├── vercel.md       # Deploiement Vercel (Next.js, frameworks JS)
├── netlify.md      # Deploiement Netlify (JAMstack, Functions)
├── cloudflare.md   # Cloudflare Pages + Workers (edge computing)
├── docker.md       # Containerisation Docker + docker-compose
└── aws.md          # AWS (S3+CloudFront, ECS, Elastic Beanstalk)
```

### Test Agents (12-test/)

```
agents/12-test/
├── unit.md     # Tests unitaires (Jest, Vitest)
└── e2e.md      # Tests end-to-end (Playwright, Cypress)
```

---

## Agent Teams (experimental)

> Doc officielle : https://code.claude.com/docs/en/agent-teams

Les orchestrateurs (blackemperor, bruce) supportent les **Agent Teams** comme
alternative aux subagents pour le travail parallele.

### Qu'est-ce que c'est ?

Les Agent Teams coordonnent plusieurs instances Claude Code qui travaillent
ensemble, communiquent entre elles directement via un systeme de messagerie,
et se coordonnent via une task list partagee.

| | Subagents (defaut) | Agent Teams |
|---|---|---|
| **Contexte** | Propre fenetre, resultat retourne au parent | Propre fenetre, completement independant |
| **Communication** | Rapport au parent uniquement | Teammates communiquent entre eux directement |
| **Coordination** | L'agent principal gere tout | Task list partagee + auto-coordination |
| **Meilleur pour** | Taches ciblees, resultat seul | Travail complexe, discussion, collaboration |
| **Cout tokens** | Plus bas | Plus eleve (chaque teammate = instance Claude) |

### Cas d'usage

- **Audit parallele** - 3 reviewers (secu, perf, tests) partagent leurs findings
- **Debug adversarial** - Hypotheses concurrentes, debat scientifique
- **Feature multi-layer** - Frontend + Backend + Tests en parallele
- **Code review** - Perspectives multiples, findings croises

### Activation

```json
{
  "env": {
    "CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS": "1"
  }
}
```

### Modes d'affichage

| Mode | Description | Config |
|------|-------------|--------|
| **auto** (defaut) | Split si tmux detecte, sinon in-process | — |
| **in-process** | Tous dans le terminal principal | `"teammateMode": "in-process"` |
| **split panes** | Chaque teammate dans son panneau | `"teammateMode": "tmux"` |

CLI : `claude --teammate-mode in-process`

### Controle

- **Delegate** (`shift+tab`) : lead coordonne sans coder
- **Plan Approval** : teammates planifient, lead approuve avant implementation
- **Navigation** : `Shift+Up/Down` (in-process), `Enter` pour voir, `Ctrl+T` pour task list

### Usage

```bash
# Les orchestrateurs proposent automatiquement le mode Agent Team
"audit-complet"                # blackemperor propose subagents OU Agent Team
"Implemente les taches P0"    # bruce propose des teammates par couche

# Invocation directe
"Cree une equipe d'agents pour auditer ce repo"
"Spawne 3 teammates pour investiguer ce bug"
```

### Regles cles

1. Deux teammates ne modifient **jamais** le meme fichier
2. Le lead consolide spec.md et todo.md apres les teammates
3. Inclure les details de tache dans le prompt de spawn (l'historique du lead ne se transmet pas)
4. Maximum 5 teammates par equipe
5. Le lead shutdown les teammates, puis cleanup l'equipe
6. Activer le mode Delegate pour les orchestrateurs

### Limitations

- `/resume` ne restaure pas les teammates in-process
- Une equipe par session (cleanup avant d'en creer une nouvelle)
- Pas d'imbrication (teammates ne peuvent pas spawner d'autres teammates)
- Split panes : tmux ou iTerm2 requis

**Voir** : `_shared/agent-teams.md` pour la documentation complete

---

## Workflows Types

### Setup Nouveau Projet

```bash
"Analyse ce projet, genere spec et todo, puis sync la doc"
# → shuri mode=full (01) → friday (09)

"Setup dans Linear et Notion"
# → brigitte (24)
```

### Session Dev

```bash
"Quelle est la prochaine tache ?"    # → 04
"Continue"                            # → 04
"Rapport"                             # → 04
```

### Orchestrateurs (workflows complets)

```bash
"Audit complet"                # blackemperor : spec → [code+perf+a11y] → todo
"Legacy revival"               # blackemperor : spec → audit → simplify → fix → doc
"Pre-release check"            # blackemperor : audits + tests → GO/NO-GO
"Ship it!"                     # blackemperor : simplify → doc → sync → release

"J'ai une idee de projet"     # bruce : discovery → spec → todo → implementation → audits

"API mobile"                   # isaac → docs/api/
```

### Reverse Documentation

```bash
"Documente ce projet a partir du code"    # strange : reconstitue 6 docs dans docs/rewrite/
"reverse doc"                              # strange : alias
"Doc technique manquante"                  # strange : mode reverse documentation
```

### Reverse Design System

```bash
"Documente ce design system"              # agamotto : reconstitue 5 docs dans docs/design-system/
"reverse design system"                    # agamotto : alias
"Tokens manquants depuis Figma"           # agamotto : extraction tokens
"Extrais le design system depuis Figma"   # agamotto : analyse Figma + MCP
"Documente les composants Pencil"         # agamotto : analyse fichier .pen
```

### Audits Individuels

```bash
"Audit omniscient" → sargeras (45)     # 10 axes, metriques, verdict → docs/audits/
"Audit code" → vision mode=audit (05)
"Audit accessibilite" → 06
"Audit performance" → 07
"Simplifier le code" → vision mode=simplify (05)
"Audit SEO" → 32
```

### Frontend (15-frontend/)

```bash
"bundle frontend" → 15-frontend/00              # Bundle : brique → frontend-qa → visual-auditor
"/ulk:frontend:bundle" → 15-frontend/00         # Bundle Frontend (alias direct)
"Audit frontend" → 15-frontend/02               # Frontend QA unifie
"Audit visuel" → 15-frontend/03                 # Chrome DevTools MCP
"Audit Back Office" → 15-frontend/04            # Coherence Next.js + Shadcn
"Figma → shadcn" → 15-frontend/01               # brique
"HTML → shadcn" → 15-frontend/01                # brique
"Genere SVG" → 15-frontend/05                   # SVG analyzer
"Next.js → Pencil" → 15-frontend/06             # Pencil generator
```

### Maintenance

```bash
"Synchronise avec Notion et Linear"   # → brigitte (24)
"Mets a jour la doc"                  # → shuri mode=sync (01)
"Ou on en est ?"                      # → task-runner (04)
"gandalf"                             # Health check contexte/session
```

### Apprentissage

```bash
"sensei"                              # Mode apprentissage interactif
"Explique ce fichier"                 # Explication detaillee + diagrammes ASCII
"Diagramme architecture"              # Genere diagramme ASCII
"Genere une visualisation HTML"       # Page HTML interactive
```

### Obsidian Vault

```bash
# Hub documentation Obsidian (lovecraft)
"lovecraft"                           # Pipeline complet : audit → reconstruction → vault
"lovecraft audit"                     # Analyse doc existante + score /100 + lacunes
"lovecraft sync"                      # MAJ rapide vault depuis derniers changements
"lovecraft requirements"              # Liste plugins/MCPs/skills/CLIs requis

# Vault Obsidian seul : ex-obsidian-vault (39) archivé 2026-06-09 → notesmd-cli + skills kepano, ou shuri mode=refactor
```

---

## Commandes Rapides

### Spec & Todo (via Shuri)
```
"Genere une spec"                      # shuri mode=spec
"Genere une todo depuis la spec"       # shuri mode=todo
"Analyse ce projet et cree spec + todo" # shuri mode=full
```

### Orchestrateurs
```
"audit-complet"
"legacy-revival"
"pre-release"
"ship"
"bruce"
"blackemperor"
```

### Audits
```
"Audit code complet"                   # vision mode=audit
"Audit performance"                    # sargeras (axe performance) — harper en mode adversarial
"Audit accessibilite"                  # a11y-auditor
"Simplifier le code"                   # vision mode=simplify
"Audit SEO"                            # seo-auditor
"Audit Back Office"                    # frontend-qa / visual-auditor
```

### Erreurs
```
"Fix this error: [message]"
"Fix GitHub issue #42"
"Les tests echouent"
```

### Context & Session
```
"gandalf"                      # Health check contexte
"gandalf status"               # Evaluation rapide
"gandalf save"                 # Persister l'etat avant /clear
```

---

## Flow Recommande

### 1. Demarrage Projet

```
shuri mode=full (01)     # spec → todo → sync
    ↓
friday mode=context (09) # context.md snapshot
    ↓
brigitte (24)            # (optionnel, sync Notion/Linear)
```

### 2. Developpement

```
task-runner (04)         # boucle implementation
    ↓
shuri mode=sync (01)     # mise a jour doc
    ↓
brigitte (24)            # (optionnel, sync Notion/Linear)
```

### 3. Pre-Release

```
blackemperor mode=release
    ↓ (lance automatiquement)
[vision + sargeras + a11y-auditor] (parallele)
    ↓
robocop (si bloqueurs)
    ↓
Verdict GO/NO-GO
```

### 4. Raccourci : Audit avec Agent Teams

```
blackemperor mode=audit + Agent Team
    ↓ (spawne 3 teammates)
teammate-code + teammate-perf + teammate-a11y (parallele, communiquent)
    ↓
Lead consolide les rapports
    ↓
shuri mode=todo (01)
```

---

## Separation des Responsabilites

### 01-shuri mode=sync (Documentation Locale)
- Met a jour spec.md, CLAUDE.md, README.md
- NE gere PAS Linear/Notion

### 21-bifrost (Notion Bridge)
- mode=import : Import unidirectionnel Notion → Local (docs/imports/)
- mode=export : Markdown → Notion QA avec User Stories

### 27-isaac (API Mobile)
- Audit web → conception API → docs/api/
- Documentation parite iOS/Android

---

## Architecture Partagee (_shared/)

| Fichier | Role |
|---------|------|
| `_shared/base-rules.md` | Regles communes, formats, conventions |
| `_shared/auditor-base.md` | Template rapport, scoring, protocole update |
| `_shared/stack-detection.md` | Detection de stack et format sortie |
| `_shared/context-protocol.md` | Passage de contexte inter-agents |
| `_shared/update-protocol.md` | Mise a jour incrementale des documents |
| `_shared/agent-teams.md` | Protocole Agent Teams (experimental) |
| `_shared/claude-code-mastery.md` | Tips Boris Cherny, productivite |

---

## Documentation Complete

Voir `CLAUDE.md` pour la documentation detaillee de chaque agent, incluant :
- Architecture des agents et Agent Teams
- Patterns de detection de stack
- Creation de nouveaux agents
- Configuration MCP
- Protocole de contexte inter-agents
- Exemples d'utilisation

---

_Agents ulk - AI-Assisted Development Toolkit_
