---
titre: "La structure interne d'ulk, dossier par dossier"
slug: structure-framework
type: blog
ordre: 3
date: 2026-05-04
auteur: math.drouet
tags: [ulk, monorepo, agents, architecture, go-cli, managed-agents, accountability, obsidian]
duree_lecture: 12 min
sources:
  - CLAUDE.md
  - framework/agents/registry.json
  - framework/accountability/protocol.md
  - framework/agents/_shared/obsidian-doc-protocol.md
  - framework/agents/_shared/faru-protocol.md
  - framework/agents/_shared/managed-agents-protocol.md
---

# La structure interne d'ulk, dossier par dossier

ulk est un monorepo. Cet article cartographie chaque répertoire et explique son rôle. Le but : qu'un dev puisse cloner le repo, ouvrir un dossier au hasard, et comprendre immédiatement ce qu'il fait.

## Vue racine

```
ulk/
├─ framework/
│  ├─ agents/                # 86 agents (un fichier .md par agent)
│  ├─ managed-agents/        # 5 agents portés sur Managed Agents Anthropic (beta)
│  ├─ accountability/        # protocole audit trail des mutations agents
│  ├─ packages/
│  │  ├─ core/               # lib TS partagée (parser, types, GitHub client)
│  │  └─ status-board/       # dashboard de suivi de projet
│  ├─ schemas/               # JSON Schemas (todo, spec, project, dashboard, recettage)
│  ├─ cheatheet/             # générateur de doc Node.js (zéro dép)
│  ├─ community-skills/      # skills tierces bundlées (Figma, Swift, Flutter, kepano, etc.)
│  ├─ cli/                   # CLI Go v5 (binaire `ulk` : cobra + bubbletea + lipgloss)
│  ├─ tests/                 # golden file tests (frontmatter, sections H2, invocations)
│  └─ tools/                 # check-tools.sh, cli-registry.json, llm-local.sh, linear.sh
├─ site/                     # doc GitHub Pages (Astro)
├─ install.sh                # wrapper mince (exec ulk install "$@") — supprimé en v5.1
├─ uninstall.sh
├─ CLAUDE.md                 # instructions du repo (chargé à chaque session Claude)
└─ package.json              # workspaces npm
```

Source : `CLAUDE.md` section *Project Overview*.

## `framework/agents/` — le cœur

86 fichiers Markdown, un par agent. Numérotation globale 00→63 (jean-claude est le dernier, prochain libre = 64) + 17 agents VPS opt-in (numéros `null`, activés via `ulk install --with-vps`).

### Organisation par catégorie

```
framework/agents/
├─ orchestrators/    # Bruce, Tony, Lovecraft, project-decomposer, blackemperor, mdr
├─ docs/             # Shuri, Strange, Friday, obsidian-vault
├─ audit/            # Sargeras, Rodin, ED-209, Killbill, context-audit, gandalf
├─ session/          # Godspeed, 2b3, Robocop, Xavier, jean-claude
├─ mobile/           # agents iOS / Swift / Flutter
├─ sync/             # Bifrost (Linear/Notion/GitHub sync)
├─ routines/         # cloud routines (Routine 53, CI Guard 54)
├─ analyze/          # analyse statique
├─ deploy/           # déploiement
├─ test/             # exécution tests
├─ frontend/         # Stark, Brique, Agathe, Frodo, Alex
├─ vps/              # ops VPS (opt-in via --with-vps)
└─ specials/         # quarantaine (vide actuellement)
```

Source : `CLAUDE.md` section *Agent System*. Décompte par catégorie via `jq` sur `framework/agents/registry.json` :

```bash
jq '[.agents[]|.category] | group_by(.) | map({cat: .[0], n: length})' framework/agents/registry.json
```

Résultat : audit (17), vps (17), frontend (10), session (10), docs (6), orchestrators (6), deploy (6), analyze (5), mobile (3), routines (2), sync (2), test (2).

### Numérotation

Chaque agent a un numéro global préservé. Dernier ajouté : **jean-claude (63)**, agent support virtuel (avril 2026). Prochain disponible : **64**. Le registre `framework/agents/registry.json` est auto-généré par `node framework/cheatheet/generate-registry.cjs` — `count: 86`.

Pour voir le détail d'un agent depuis le terminal :

```bash
cat framework/agents/orchestrators/25-bruce.md | head -30
jq '.agents[] | select(.number==25)' framework/agents/registry.json
```

### Phases (frontmatter `phase:`)

Chaque agent déclare sa phase :

| Phase | Rôle | Exemples |
|---|---|---|
| `define` | Cadrage, brief → spec | Tony, Stark |
| `plan` | Découpage, todo, archi | Shuri, project-decomposer |
| `build` | Implémentation | Brique, task-runner |
| `verify` | Tests, lint, recettage | (test/), context-audit |
| `review` | Audit, debug, doc reverse | Sargeras, ED-209, Robocop, Xavier, Strange |
| `ship` | Commit, release, deploy | 2b3, Killbill, (deploy/) |
| `orchestrator` | Coordination multi-agents | Bruce, Lovecraft, blackemperor |

Grille complète : `framework/agents/_shared/phase-grid.md`.

### Protocoles partagés (`_shared/`)

Le sous-dossier `framework/agents/_shared/` contient les protocoles transverses, hérités par les agents qui en ont besoin :

- `base-rules.md` — règles héritées par **tous** les agents.
- `context-hygiene-protocol.md` — les 4 règles obligatoires.
- `phase-grid.md` — grille des 7 phases.
- `memory-protocol.md` — Knowledge Vault Loop Obsidian-compatible.
- `plugins-protocol.md` — délégation aux plugins officiels Anthropic.
- `figma-protocol.md` — workflow skills Figma.
- `notion-protocol.md` — Notion CLI-first, fallback MCP.
- `linear-protocol.md` — Linear CLI-first (`linear.sh` + `$LINEAR_API_KEY` + `jq`), fallback MCP.
- `routines-protocol.md` — sessions autonomes sans machine locale.
- `local-llm-protocol.md` — délégation à apfel/ollama pour micro-tâches.
- `managed-agents-protocol.md` — agents portés sur Managed Agents Anthropic (beta).
- `obsidian-doc-protocol.md` — format canonique de la doc projet.
- `faru-protocol.md` — kanban git-natif agent-first (alternative/complément à Obsidian).

## `framework/managed-agents/` — sessions cloud

Sous-arbre dédié aux agents portés sur **Managed Agents Anthropic** (beta — sessions Claude Code cloud sans machine locale) :

```
framework/managed-agents/
├─ orchestrators/   # ed209, sargeras, 2b3, ci-guard, lovecraft-memory-capture
└─ triggers/
   ├─ cron-daily.ts        # Vercel/Lambda schedule handler
   └─ webhook-github.ts    # event check_run handler
```

Activation : `ulk install --with-managed-agents`. Invocation : `ulk ma <agent> "<prompt>"`. Spec : `framework/agents/_shared/managed-agents-protocol.md`.

## `framework/accountability/` — audit trail

Audit trail unifié des mutations agents (`Edit`, `Write`, `MultiEdit`, `NotebookEdit`, `Bash`) → `<projet>/.ulk-reports/accountability.jsonl`. Activation : `ulk install --with-accountability` (PostToolUse hook, opt-in, gitignored par défaut).

Lecture :

```bash
./framework/tools/accountability-report.sh --since 2026-05-01 --tool Edit
./framework/tools/accountability-report.sh --file 'src/auth/**' --json
```

Consommateurs prévus : Killbill (corrélation coût/mutation), Gandalf (drift detection), Sargeras (base factuelle audit), ED-209 (écritures suspectes), 2b3 (résumé checkpoint), mdr 61 (métriques produit).

Spec : `framework/accountability/protocol.md`.

## `framework/packages/` — TypeScript partagé

Deux packages workspace npm :

- **`core`** — parser Markdown, types, client GitHub. Utilisé par les outils internes (générateur cheatheet, status-board).
- **`status-board`** — dashboard projet (HTML + JS) consultable en local.

À la racine, `package.json` est un workspace npm. **Les agents eux-mêmes restent Markdown sans dépendance** — la séparation est intentionnelle.

## `framework/schemas/` — JSON Schemas

Schémas partagés entre packages JS/TS :

- `todo.schema.json` — Monoboard Kanban / Obsidian Kanban.
- `spec.schema.json` — spec produit.
- `project.schema.json` — métadonnées projet.
- `dashboard.schema.json` — status-board.
- `recettage.schema.json` — checklists de recette.

Garantit la cohérence des fichiers générés par les agents. Validés en CI.

## `framework/cheatheet/` — générateur de doc

Générateur Node.js, **zéro dépendance externe** :

- `generate-registry.cjs` — produit `agents/registry.json` + `agents/registry.md` à partir des frontmatters.
- `generate-commands.cjs` — produit `commands/` à partir de `agents/` (auto-exécuté par `ulk install`).
- `generate-managed-agents-yaml.cjs` — produit la conf YAML des Managed Agents.

À régénérer après tout ajout/modif d'agent :

```bash
node framework/cheatheet/generate-registry.cjs
node framework/cheatheet/generate-commands.cjs
```

## `framework/tests/` — golden file tests

Tests de régression structurels. Ajoutés en avril 2026 (Epic ULK-181→183) :

- `agents-golden.test.mjs` — runner Node natif (`node --test`).
- `agents/<agent>.golden.md` — fixtures golden, une par agent. Chaque golden valide : frontmatter requis, sections H2 critiques, patterns d'invocation.
- `generate-golden-files.cjs` — auto-génération calibrée (sections H2, `min_table_rows` à 50 %).
- `cheatheet.test.mjs` — tests du générateur de doc.
- `install.bats` — tests bats (legacy install.sh).

**Portée** : structurel, déterministe, gratuit. **Limite** : ne teste pas le comportement à l'exécution d'un agent. Couverture testscript installer Go : 85.8 % (commit `015b84e`).

## `framework/community-skills/` — skills tierces bundlées

Skills tierces copiées dans `~/.claude/skills/` à l'install :

| Famille | Nombre | Source / licence |
|---|---|---|
| Figma (officielles) | 7 | Figma, MIT |
| Swift (officielles Anthropic) | 7 | Anthropic |
| Flutter (officielles Anthropic) | 2 | Anthropic |
| Obsidian / kepano | 5 | Steph Ango (kepano), MIT |
| `symbols` (LSP TS, -74 % tokens) | 1 | ulk, MIT |
| `caveman-output` (-79 % tokens rapports) | 1 | Julius Brussee, MIT |
| `context-audit` | 1 | ulk, MIT |
| `cwb-app-icon` | 1 | iOS/macOS appiconset |
| `dominikmartn` (Nothing design) | 1 | opt-in |

5 skills Obsidian / kepano bundlées par défaut depuis 2026-04-29 :

- `obsidian-markdown` — frontmatter YAML, wikilinks `[[Note]]`, callouts `> [!NOTE]`, MOC files.
- `obsidian-bases` — fichiers `.base` (vues table/cards/list/map, filtres, formules, summaries).
- `obsidian-cli` — interaction vault en ligne de commande (lecture/écriture/recherche, plugin/theme dev).
- `json-canvas` — fichiers `.canvas` (mind maps, flowcharts, JSON Canvas Spec 1.0).
- `defuddle` — extraction Markdown propre depuis le web (token optimization).

Opt-out : `ulk install --without-obsidian-skills`.

## `framework/cli/` — CLI Go v5

Depuis avril 2026 (commit `e483a93`), l'installateur historique en bash est remplacé par un binaire Go natif :

- **Stack** : `cobra` (commandes), `bubbletea` (TUI), `lipgloss` (rendu), `go:embed` (assets statiques bundlés).
- **44 modules** internes au lieu de 109 variables `OPT_*` en bash.
- **36 flags** `--with-*` couverts par état JSON v2 (`internal/installer/state.go`).
- **Commandes** : `ulk install`, `update --check`, `uninstall --module/--all`, `status`, `verify`, `doctor --fix`, `self-update`, `install --audit-only`, `ma <agent> "<prompt>"`.
- **Distribution** : `goreleaser` (darwin arm64/amd64 + linux amd64/arm64) + Homebrew tap `izo/homebrew-tap` (`brew install izo/tap/ulk`).
- **Tests** : couverture module 100 %, installer 85.8 %, testscript E2E sur `uninstall --module`/`--all`.

```bash
ulk install                                                                  # base
ulk install --with-vps --with-teams                                          # opt-in modules
ulk install --with-managed-agents --with-accountability --with-context-mode  # nouvelles features 2026
ulk doctor --fix                                                             # diagnostic auto-fix
ulk install --audit-only                                                     # rapport sans écriture (.ulk-reports/audit-<ts>.json)
```

`install.sh` est devenu un wrapper mince (`exec ulk install "$@"`) à supprimer en v5.1. Source : commits `e483a93`, `bc395d2`, `015b84e`, ADRs dans `docs/adr/GO-*`.

## `framework/tools/` — outils Bash et registres

- `cli-registry.json` — liste canonique des CLIs préférés (priority : required, recommended, optional).
- `check-tools.sh` — diagnostic CLIs + skills installées.
- `llm-local.sh` — helpers `llm_detect`, `llm_commit_message`, `llm_classify_ci_error`, `llm_extract_spec_meta`.
- `linear.sh` — wrapper Linear API (`$LINEAR_API_KEY` + `jq`), CLI-first vs MCP.
- `accountability-report.sh` — lecteur du JSONL audit trail.
- `rtk-compress.sh` — hook PreToolUse de compression `rtk proxy`.

## `site/` — doc publique

Documentation en Astro, déployée sur GitHub Pages. URL : `https://izo.github.io/ulk/`. Auto-déploiement sur push `main`.

## `CLAUDE.md` (racine) — l'unique fichier obligatoire

Fichier d'instructions du repo, chargé automatiquement à chaque session Claude Code. Contient :

- Vue d'ensemble du projet (compteur agents, stack).
- Commandes essentielles (`ulk install`, `ulk doctor`, etc.).
- Liste des agents clés (Bruce, Tony, Sargeras, Killbill, etc.).
- Les 4 règles d'hygiène de contexte.
- Liens vers les protocoles partagés.
- Sections : Managed Agents, Accountability, Context Mode, Memory, Skills.

C'est **l'unique fichier obligatoire** à connaître pour collaborer avec ulk.

## `.claude/rules/` — règles spécifiques par dossier

Règles path-specific :

- `agents-authoring.md` — comment créer un nouvel agent.
- `frontend-agents.md` — règles agents frontend.
- `cheatheet.md` — règles du générateur de doc.
- `packages.md` — build & test commands.
- `native-features.md` — `/batch`, auto memory, `/schedule`.
- `session-practices.md` — les 4 règles d'hygiène de contexte (référence canonique).
- `install-reference.md` — toutes les options d'install et leurs effets.

## Doc canonique : Obsidian-compatible

Depuis 2026-04-29, les fichiers `docs/spec*` et `docs/todo.md` suivent le format **Obsidian** (skills kepano bundlées par défaut) :

- `docs/spec.md` — frontmatter YAML + wikilinks `[[Note]]` + callouts `> [!NOTE]` (skill `obsidian-markdown`).
- `docs/spec.base` — vue agrégée Obsidian Base (filtres + formules + groupBy, skill `obsidian-bases`).
- `docs/todo.md` — board kanban format plugin Obsidian Kanban (`mgmeyers/obsidian-kanban`) : `kanban-plugin: board` en frontmatter, colonnes = `## H2`, cartes = `- [ ]`.

CLI `notesmd-cli` (Yakitrak, Go MIT) — **ne nécessite pas l'app Obsidian ouverte** (utilisable CI/headless) :

```bash
notesmd-cli daily | create | print | search | frontmatter | move
```

CLI `defuddle` (kepano, MIT) pour extraction Markdown depuis le web :

```bash
defuddle parse <url|file.html> [--markdown|--json]
```

CLI `pandoc` pour tout format non-Markdown (`.docx`, `.pdf`, `.rst`, `.org`, `.epub`, `.tex`, `.odt`, HTML riche). Plus de parser ad-hoc.

Voir `framework/agents/_shared/obsidian-doc-protocol.md`.

## Doc alternative : Faru (kanban git-natif)

Pour les specs long-courrier et les kata récurrents (dojo), ulk supporte **Faru** (`npm install -g faru`) :

- Chaque carte = dossier `docs/backlog/YYYY-MM-DD-TYPE-SLUG/CARD.md`.
- Board web live (`faru`, localhost:3000).
- Auto-commit git atomique.
- Dispatch natif vers agents Claude.
- Dojo scheduler cron.

Activation : déclarer `doc-mode: faru` (ou `coexist`) dans le frontmatter de `CLAUDE.md`. Auto-détection : si `docs/backlog/` existe et `doc-mode` absent → `coexist`. Coexistence recommandée : `docs/todo.md` (Obsidian) pour les tâches de session, `docs/backlog/` (faru) pour specs et kata.

Voir `framework/agents/_shared/faru-protocol.md`.

## Comment lire le repo en 5 minutes

1. Lire `CLAUDE.md` (racine).
2. Ouvrir `framework/agents/registry.json` (liste exhaustive des 86 agents).
3. Ouvrir `framework/agents/_shared/phase-grid.md` pour comprendre les phases.
4. Lire `.claude/rules/session-practices.md` pour les règles d'hygiène.
5. Tester `ulk install --audit-only` pour voir ce qui serait installé sans écrire.

## Suite

Billet **#4** : zoom sur les 86 agents — un moment dédié, top 10 disséqués (rôle, invocation, exemple de sortie, **référence culturelle**), strate 2026 documentée (Stark, Alex, Agathe, mdr, Frodo, jean-claude), hors top 10 listés.
