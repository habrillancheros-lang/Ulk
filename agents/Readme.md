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
├── 01-spec-writer.md          # Analyse projet → spec.md (tous stacks)
├── 02-todo-generator.md       # spec.md → todo.md (taches priorisees)
├── 03-sync-local.md           # Sync doc locale (spec, CLAUDE, README)
├── 04-task-runner.md          # Implemente + track avancement
├── 05-code-auditor.md         # Audit code (archi, qualite, secu, dette)
├── 06-a11y-auditor.md         # Audit accessibilite WCAG 2.1/2.2
├── 07-perf-auditor.md         # Audit performance (Core Web Vitals, bundle, DB)
└── 09-context-generator.md    # Genere docs/context.md (snapshot 15K pour onboarding LLM, llm.txt déprécié)
```

### Orchestrateurs

```
agents/
├── 18-blackemperor.md         # Orchestrateur unifie 4 modes (audit, legacy, release, ship)
├── 25-bruce.md                # Point d'entree principal ulk : idee → spec → todo → tasks → audits
└── 27-steve.md                # API mobile : audit web → API → doc → parite iOS/Android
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
"API mobile pour ce projet"    # steve : audit web → conception API → documentation
```

### Agents Specialises (11-39)

```
agents/
├── 11-robocop.md              # Detective et fixeur d'erreurs (runtime, compilation, tests, linting)
├── 13-documentalist.md        # Gere /docs (organise, valide, maintient)
├── 17-code-simplifier.md      # Audit simplification codebase + plugin code-simplifier
├── 21-notion-importer.md      # Import page Notion + liens → spec_notion.md + todo_notion.md
├── 24-brigitte.md             # Communications bienveillantes + sync Notion/Linear
├── 26-picsou.md               # Estimateur couts hebergement (compare providers)
├── 31-ranma.md                # Migration planner (WP→SPIP, Next→Nuxt, etc.)
├── 32-seo-auditor.md          # Audit SEO & GEO (technique, on-page, citations IA)
├── 34-gandalf.md              # Context guardian (hygiene session, discipline, context rot)
├── 36-marketing-maestro.md    # Orchestrateur marketing showcase (CRO, copywriting)
├── 37-beetlejuice.md          # Markdown → Notion QA
├── 38-sensei.md               # Mode apprentissage (explications, diagrammes ASCII, HTML)
└── 39-obsidian-vault.md       # /docs → vault Obsidian + todos → Kanban boards
```

### Frontend Agents (15-frontend/)

```
agents/15-frontend/
├── 00-orchestrateur.md        # Orchestrateur frontend unifie (point d'entree)
├── 01-brique.md               # Figma OU HTML/Tailwind → shadcn/ui (React/Vue)
├── 02-frontend-qa.md          # Audit frontend unifie : full, landing page, shadcn deep
├── 03-visual-auditor.md       # Audit visuel via Chrome DevTools MCP
├── 04-backoffice-auditor.md   # Audit coherence Back Office (Next.js + Shadcn)
├── 05-svg-analyzer.md         # Analyse React/Next.js → inventaire → SVG via Shad2SVG API
├── 06-pencil-generator.md     # Next.js → fichiers .pen avec design tokens
└── checklists/                # Checklists de reference QA frontend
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
# → 01 → 02 → 03 → 09

"Setup dans Linear et Notion"
# → 08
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

"API mobile"                   # steve → docs/api/
```

### Audits Individuels

```bash
"Audit code" → 05
"Audit accessibilite" → 06
"Audit performance" → 07
"Audit simplification" → 17
"Audit SEO" → 32
```

### Frontend (15-frontend/)

```bash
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
"Synchronise avec Notion et Linear"   # → 08
"Mets a jour la doc"                  # → 03
"Ou on en est ?"                      # → 04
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
"obsidian vault"                      # /docs → vault Obsidian complet
"obsidian kanban only"                # Todos uniquement → boards Kanban
"obsidian moc"                        # Regenerer le MOC (_HOME.md)
```

---

## Commandes Rapides

### Spec & Todo
```
"Genere une spec"
"Genere une todo depuis la spec"
"Analyse ce projet et cree spec + todo"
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
"Audit code complet"
"Audit performance"
"Audit accessibilite"
"Audit simplification"
"Audit SEO"
"Audit Back Office"
"Quick wins perf"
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
01-spec-writer
    ↓
02-todo-generator
    ↓
03-sync-local
    ↓
09-context-generator
    ↓
24-brigitte (optionnel, sync Notion/Linear)
```

### 2. Developpement

```
04-task-runner (boucle)
    ↓
03-sync-local (mise a jour doc)
    ↓
24-brigitte (optionnel, sync Notion/Linear)
```

### 3. Pre-Release

```
blackemperor mode=release
    ↓ (lance automatiquement)
[code-auditor + perf-auditor + a11y-auditor] (parallele)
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
todo-generator
```

---

## Separation des Responsabilites

### 03-sync-local (Documentation Locale)
- Met a jour spec.md, CLAUDE.md, README.md
- NE gere PAS Linear/Notion

### 21-notion-importer (Import Notion)
- Import unidirectionnel Notion → Local
- Genere docs/spec_notion.md + docs/todo_notion.md

### 27-steve (API Mobile)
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
