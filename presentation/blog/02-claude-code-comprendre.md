---
titre: "Comprendre Claude Code complètement"
slug: claude-code-comprendre
type: blog
ordre: 2
date: 2026-05-04
auteur: math.drouet
tags: [claude-code, cli, mcp, sub-agents, plugins, skills, managed-agents, local-llm]
duree_lecture: 14 min
sources:
  - https://docs.claude.com/en/docs/claude-code
  - CLAUDE.md
  - .claude/rules/session-practices.md
  - framework/agents/_shared/managed-agents-protocol.md
  - framework/agents/_shared/local-llm-protocol.md
  - framework/agents/_shared/plugins-protocol.md
  - framework/agents/_shared/context-hygiene-protocol.md
---

# Comprendre Claude Code complètement

Pré-requis pour lire ulk. Sans connaître Claude Code, le reste du framework reste opaque. Ce billet déroule chaque brique et termine sur les nouveautés de 2026 (Managed Agents, LLM locaux, Context Mode).

## Ce qu'est Claude Code

Outil CLI publié par Anthropic. Délégation de tâches de codage à Claude depuis un terminal. Lit et écrit des fichiers, exécute du shell, orchestre des sous-agents. Source officielle : `https://docs.claude.com/en/docs/claude-code`.

Installation type :

```bash
npm install -g @anthropic-ai/claude-code
claude         # démarre une session dans le dossier courant
```

À l'ouverture, Claude Code charge automatiquement `CLAUDE.md` à la racine (instructions du repo). C'est la base de tout : ce fichier décrit le contexte projet pour chaque session.

## Brique 1 — le contexte (context window)

Claude travaille dans une **fenêtre limitée**. Tout ce qui est lu, écrit, retourné par un outil consomme cette fenêtre. Au-delà de 80 % de remplissage, le compactage automatique se déclenche, mais Claude est souvent **déjà en dérive avant ce seuil**.

Règle pratique mesurée par ulk : **ne jamais dépasser 50 % et espérer de bons résultats**. Source : `.claude/rules/session-practices.md`.

Conséquence directe : la qualité des sorties d'un agent dépend autant de **ce qu'il lit** que de **ce qu'il écrit**. Lire un fichier de 800 lignes pour répondre à une question sur 10 lignes est une saturation gratuite. D'où l'importance des outils ciblés (`Glob`, `Grep`, skill `/symbols`).

## Brique 2 — les outils (tools)

Claude appelle des outils prédéfinis via JSON Schema. Les principaux :

| Outil | Usage |
|---|---|
| `Read` | Lire un fichier (avec offset/limit pour les gros) |
| `Write` | Écrire/écraser un fichier |
| `Edit` | Modifier une portion exacte d'un fichier |
| `Bash` | Exécuter du shell |
| `Glob` | Recherche par pattern de chemin |
| `Grep` | Recherche par pattern de contenu (ripgrep) |
| `Task` | Lancer un sub-agent |

Chaque appel d'outil = un échange structuré. Le protocole MCP (cf. brique 7) étend ce mécanisme à des serveurs externes.

## Brique 3 — les sub-agents

Un sub-agent est une **instance Claude lancée par l'agent principal avec son propre contexte**. Le sub-agent fait son travail puis retourne **uniquement la synthèse** au parent. Le contexte principal reste intact.

C'est l'outil n°1 contre la saturation. Exemple : explorer un module legacy de 50 fichiers en main consomme 30-50 K tokens, en sub-agent ça consomme zéro côté principal — seul le résumé final remonte.

Règle ulk (issue de `_shared/context-hygiene-protocol.md`) : **déléguer les explorations lourdes dès le départ**.

## Brique 4 — les slash-commands

Commandes textuelles préfixées par `/`. Natives :

- `/clear` — reset complet de la session.
- `/compact [instruction]` — compresser le contexte avec instruction explicite (préserver X, oublier Y).
- `/rewind` — reculer au dernier checkpoint propre.
- `/help` — aide.

ulk en ajoute une cinquantaine : `/ulk:bruce`, `/ulk:godspeed`, `/ulk:sargeras`, etc. Chacune est un fichier Markdown dans `framework/agents/` (ou plus précisément `~/.claude/commands/` après `ulk install`).

## Brique 5 — les skills

Une skill = un dossier avec un `SKILL.md` qui décrit un savoir-faire (créer un PPTX, auditer l'accessibilité, déployer Vercel, parser un PDF). Claude **lit la skill avant** d'exécuter la tâche pour s'aligner sur les best practices.

ulk bundle par défaut :

| Famille | Nombre | Exemples |
|---|---|---|
| Figma (officielles) | 7 | `figma-use`, `figma-implement-design`, `figma-code-connect` |
| Swift (officielles Anthropic) | 7 | SwiftUI Pro, SwiftData Pro, Concurrency Pro |
| Flutter (officielles Anthropic) | 2 | Flutter Tester, OWASP Mobile Security |
| Obsidian / kepano | 5 | `obsidian-markdown`, `obsidian-bases`, `obsidian-cli`, `json-canvas`, `defuddle` |
| Optimisations tokens | 2 | `/symbols` (-74 % via LSP TS), `/caveman` (-79 % rapports) |
| Audit | 1 | `context-audit` (health score 0-100) |
| iOS / macOS | 1 | `cwb-app-icon` (génération `.appiconset`, opt-in) |
| Anthropic core | 4 | `xlsx`, `pptx`, `docx`, `pdf` |

## Brique 6 — les plugins

Bundles installables = skills + commandes + MCP. ulk **délègue aux plugins officiels Anthropic** plutôt que de réinventer :

- `/feature-dev` (utilisé par task-runner)
- `/simplify` (utilisé par vision, 2b3)
- `/commit` (utilisé par 2b3)
- `/pr-review-toolkit:review-pr` (utilisé par 2b3, blackemperor)
- `/frontend-design` (utilisé par brique)
- `/claude-md-improver` (utilisé par claude-md-optimizer)

Référence : `framework/agents/_shared/plugins-protocol.md`. Installation des plugins via le marketplace Claude Code (`~/.claude/plugins/`).

## Brique 7 — MCP (Model Context Protocol)

Protocole standard pour connecter Claude à des sources externes : Figma, Linear, Notion, Cloudflare, Vercel, GitHub, Slack, Asana, etc. Un serveur MCP expose des outils que Claude appelle comme n'importe quel autre outil.

ulk impose une **règle de priorité** (`CLAUDE.md` section *CLI Tools*) :

> *« Priority rule : CLI available → use it (0 tokens). No CLI + MCP configured → use MCP. Neither → inform user. »*

Conséquence : `gh` plutôt que MCP GitHub, `vercel` plutôt que MCP Vercel, `notesmd-cli` plutôt que MCP Obsidian. Économie de tokens réseau, exécution locale, plus rapide.

CLIs **obligatoires** depuis 2026-04-29 dans ulk :

- `notesmd-cli` (Yakitrak, Go MIT) — vault Obsidian headless, ne nécessite pas l'app desktop ouverte
- `defuddle` (kepano, MIT) — extraction Markdown propre depuis le web
- `pandoc` — conversions docx/pdf/rst/epub/odt/tex/HTML
- `rtk` (rtk-ai, MIT) — compression tokens des sorties verbose (-60 à -90 %)

## Brique 8 — Managed Agents Anthropic (beta)

Sessions Claude Code **exécutées dans le cloud Anthropic, sans machine locale**. Activation côté ulk :

```bash
ulk install --with-managed-agents
```

5 agents portés à ce jour dans `framework/managed-agents/orchestrators/` : `ed209`, `sargeras`, `2b3`, `ci-guard`, `lovecraft-memory-capture`.

Invocation depuis le terminal :

```bash
ulk ma sargeras "Audit le repo ulk — 10 axes, rapport dans docs/audits/"
ulk ma ed209   "Audit sécurité framework/agents/ — OWASP top 10"
```

Le binaire `ulk ma` charge l'`AGENT_ID` depuis `.ulk/managed-agents/ids.json`, crée une session SSE côté Anthropic, streame la sortie. Triggers automatiques disponibles : `cron-daily.ts` (Vercel/Lambda schedule), `webhook-github.ts` (event `check_run`).

Spec complète : `framework/agents/_shared/managed-agents-protocol.md`.

## Brique 9 — LLM locaux (apfel + ollama)

Pour les **micro-tâches** (commit message, classification CI, extraction tags, détection secrets, TODO), Claude peut déléguer à un LLM local **gratuit** :

| Tool | Plateforme | Usage |
|---|---|---|
| **apfel** | macOS 26+ Apple Silicon | Fichiers courts (<4K tokens), latence ~1 s |
| **ollama gemma3:1b** | Multiplateforme | Diffs longs jusqu'à 128K ctx |

Installation :

```bash
brew install Arthur-Ficial/tap/apfel        # macOS 26+ uniquement
brew install ollama && ollama pull gemma3:1b
```

Protocole unifié : `framework/agents/_shared/local-llm-protocol.md`. Helpers Bash : `framework/tools/llm-local.sh` (`llm_detect`, `llm_commit_message`, `llm_classify_ci_error`, `llm_extract_spec_meta`).

Agents ulk qui en bénéficient : `2b3 (08)`, `godspeed (00)`, `task-runner (04)`, `ci-guard (54)`, `shuri (01)`. Fallback Claude si aucun LLM local disponible.

**Gain mesuré** : ~355 à 795 output tokens économisés par session + latence réduite (apfel ~1 s vs Claude 2-5 s par micro-tâche). Sprint complet : `docs/09-research/llm-local-sprint.md`.

## Brique 10 — Hooks et automatismes (PreToolUse / PostToolUse)

Claude Code expose des **hooks** qui s'exécutent avant ou après chaque appel d'outil. ulk en utilise plusieurs en opt-in :

- `--with-accountability` — hook PostToolUse qui logge **chaque mutation** (Edit, Write, MultiEdit, NotebookEdit, Bash) dans `<projet>/.ulk-reports/accountability.jsonl`. Lecture : `./framework/tools/accountability-report.sh`.
- `--with-context-mode` — hook PostToolUse qui intercepte les outputs > 2000 tokens (`Bash`, `mcp__github__*`), les stocke en SQLite (`~/.claude/state/context-mode.sqlite`), retourne un pointeur compact `[context-mode#<id>]`. Économie chiffrée : **-$8 à -$24/mois** sur les output tokens.
- `--with-memory-loop` — hooks Lovecraft (Knowledge Vault Loop) : capture mémoire en 2b3, surface en godspeed, audit santé en gandalf.
- `--with-xavier-hook` — au démarrage de session, Xavier affiche une carte contexte sans consommer de tokens Claude.

Pour le détail : `CLAUDE.md` sections *Accountability*, *Context Mode*, *Memory*.

## Les 4 règles d'hygiène de contexte

Référence canonique : `framework/agents/_shared/context-hygiene-protocol.md`. Héritées par tous les agents via `base-rules.md`.

| # | Règle | Quand l'appliquer | Pourquoi |
|---|---|---|---|
| 1 | `/rewind` au lieu de corriger | Quand Claude part dans la mauvaise direction | La mauvaise tentative reste dans le contexte et pollue tout ce qui suit |
| 2 | `/clear` quand on change de tâche | Nouvelle tâche = nouvelle session | Le contexte d'un debug n'a rien à faire dans la session d'une nouvelle feature |
| 3 | Sub-agents pour explorations lourdes | Avant tout grep/glob volumineux | Le sub-agent a son propre contexte, retourne juste la synthèse |
| 4 | `/compact` proactif à 50-60 % | Avant le compact auto à 80 % | À 80 % Claude est déjà en dérive ; à 50-60 % on peut donner une instruction explicite (préserver X, oublier Y) |

Audit du respect des règles : agent `gandalf (34)` ; skill `/context-audit` (score 0-100).

## Workflow type recommandé (issu de `session-practices.md`)

1. **START** — lire la tâche depuis issue/todo.
2. **RESEARCH** (sub-agent) — explorer le code, identifier les impacts.
3. **PLAN** (sub-agent) — proposer une approche, lister les étapes.
4. **IMPLEMENT** — exécuter, tester, commit.
5. **REVIEW** — mettre à jour issue/todo, `/clear`.

## Mémoire entre sessions

Trois mécanismes superposés :

- `CLAUDE.md` racine — instructions du repo, chargé automatiquement à chaque session.
- `MEMORY.md` + dossier `memory/` — mémoire sémantique typée (user, feedback, project, reference).
- **Knowledge Vault Loop** ulk (Lovecraft 47) — capture/distribute/surface entre sessions, vault Obsidian-compatible. Auto-intégré : 2b3 (Phase 5.7) capture, godspeed (Phase 1.5) surface, gandalf (Phase 5) audite la santé.

Activation : `ulk install --with-memory-loop`.

## Pour aller plus loin

- Doc officielle Claude Code : `https://docs.claude.com`
- Mastery tips ulk : `framework/agents/_shared/claude-code-mastery.md`
- Skill `/context-audit` (bundlée par ulk) : score de santé contexte 0-100
- Protocole hygiène complet : `framework/agents/_shared/context-hygiene-protocol.md`

## TL;DR

Claude Code = CLI + outils + sub-agents + slash-commands + skills + plugins + MCP + Managed Agents (cloud) + LLM locaux (gratuits, micro-tâches) + hooks (Pre/PostToolUse). ulk ajoute 86 agents Markdown pré-faits, des protocoles partagés, et formalise les règles d'hygiène pour ne pas saturer le contexte.

Suite : billet **#3** — la structure interne du monorepo ulk, dossier par dossier.
