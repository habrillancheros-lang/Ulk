---
titre: Plan éditorial — présentation du framework ulk
type: plan
date: 2026-04-25
maj: 2026-05-04
auteur: math.drouet
livrables: [billets-blog, todo-tournage-video, slides-marp]
audience: tous (dev avancés, débutants Claude, tech leads, grand public dev)
sources:
  - CLAUDE.md
  - framework/agents/registry.json
  - .claude/rules/session-practices.md
  - framework/agents/_shared/managed-agents-protocol.md
  - framework/agents/_shared/local-llm-protocol.md
  - framework/agents/_shared/obsidian-doc-protocol.md
  - framework/agents/_shared/faru-protocol.md
  - framework/agents/_shared/plugins-protocol.md
  - framework/agents/_shared/context-hygiene-protocol.md
  - framework/accountability/protocol.md
  - framework/tools/cli-registry.json
---

# Plan éditorial — ulk

Vue d'ensemble des supports à produire pour présenter le framework ulk (86 agents Claude Code, source `framework/agents/registry.json` `count: 86`) sous trois formats : billets de blog, TODO de tournage vidéo, slides exportables.

## 1. Objectifs

- Faire comprendre **ce qu'est ulk** : un monorepo de 86 agents IA spécialisés pour Claude Code (numérotation 00→63 + 17 agents VPS opt-in).
- Faire comprendre **comment fonctionne Claude Code** (CLI, sub-agents, plugins, skills, MCP, Managed Agents Anthropic, LLM locaux, hooks).
- Avoir un **moment dédié à la présentation des agents** (top 10 disséqués, strate 2026, hors top 10).
- Montrer **3 use cases concrets** : from-scratch → prod, audit projet existant, workflow quotidien.
- Fournir un **TODO complet de tournage vidéo** pour produire la démo.
- **Tout expliquer**. Ne rien laisser sous-entendu. Pas de jargon non défini.

## 2. Structure des livrables

| Format | Fichier | Rôle |
|---|---|---|
| Plan éditorial | `00-plan-editorial.md` | Ce fichier — orchestration |
| Blog #1 | `blog/01-intro-ulk.md` | Pourquoi ulk, problème résolu, qui c'est pour |
| Blog #2 | `blog/02-claude-code-comprendre.md` | Comprendre Claude Code complètement (10 briques) |
| Blog #3 | `blog/03-structure-framework.md` | Structure interne, dossier par dossier |
| Blog #4 | `blog/04-agents-majeurs.md` | **Moment dédié agents** : top 10 + strate 2026 + hors top 10 |
| Blog #5 | `blog/05-use-cases.md` | 3 use cases (from-scratch, audit, quotidien) |
| Blog #6 | `blog/06-avantages-inconvenients.md` | Pros chiffrés, cons honnêtes, quand l'utiliser |
| Vidéo | `video/script-demo-complete.md` | TODO de tournage (35-45 min, 11 sections) |
| Slides | `slides/deck-marp.md` | Deck Marp 35+ slides, exportable PPTX/PDF |

## 3. Calendrier suggéré (séquence de publication)

1. **Semaine 1** — Blog #1 (intro) + Blog #2 (Claude Code) → poser le contexte.
2. **Semaine 2** — Blog #3 (structure) + Blog #4 (agents) → entrer dans le détail.
3. **Semaine 3** — Vidéo de démo complète + Blog #5 (use cases) → preuve par l'exemple.
4. **Semaine 4** — Présentation slides (talk public, conf, équipe) + Blog #6 (avantages/inconvénients).

## 4. Sources de vérité utilisées

- `CLAUDE.md` (racine) — vue d'ensemble du framework, conventions, agents clés, sections Managed Agents / Accountability / Context Mode / Memory.
- `framework/agents/registry.json` — registre auto-généré des 86 agents (nom, fichier, catégorie, modèle, phase, description, tools, invocation).
- `.claude/rules/session-practices.md` — les 4 règles d'hygiène de contexte.
- `framework/agents/_shared/*.md` — protocoles partagés (memory, plugins, figma, routines, phase-grid, managed-agents, local-llm, obsidian-doc, faru, context-hygiene).
- `framework/accountability/protocol.md` — audit trail des mutations agents (PostToolUse hook).
- `framework/tools/cli-registry.json` — CLIs préférés (notesmd-cli, defuddle, pandoc, rtk obligatoires depuis 2026-04-29).

## 5. Ton et angle éditorial

- **Vérifié, sourcé** : chaque affirmation pointe vers un fichier/agent/commit du repo.
- **Pas de marketing creux** : montrer le code, montrer les commandes, montrer les sorties, montrer les chiffres mesurés.
- **Pédagogique** : du débutant Claude au tech lead — chaque article a une accroche grand public et une partie technique avancée.
- **Pas de jargon non défini** : MCP, skill, agent, sub-agent, slash-command, Managed Agent, LLM local sont expliqués au premier emploi.
- **Anti-générique** : préférer un exemple concret à une abstraction. Utiliser des chiffres mesurés (-$8 à -$24/mois pour Context Mode, -74 % tokens pour `/symbols`, etc.).
- **Moment dédié agents** : le billet #4 est volontairement long. Les agents méritent leur présentation détaillée (nom, rôle, invocation, sortie, **origine du nom**, quand l'utiliser).

## 6. Liens entre supports

- Les **billets de blog** sont la version longue lisible.
- Le **TODO de tournage vidéo** est le checklist exhaustif pour produire une vidéo de 35-45 min qui couvre tout l'outil (et ses extraits courts LinkedIn / X / TikTok).
- Les **slides** sont la version condensée pour talk en public ou pitch en interne (35+ slides, durée ~30-45 min).
- Tous trois pointent vers le repo GitHub : `https://izo.github.io/ulk/` et la commande d'install : `brew install izo/tap/ulk`.

## 7. Veille — état du repo

Dernière vérification : 2026-05-04 (HEAD `ef64bd7`). Précédente : 2026-04-25 (HEAD `47c441f`) — 173 commits intercalés.

À surveiller pour mise à jour des supports :

- **CLI Go v5 livrée** (commit `e483a93`) : binaire `ulk install` distribué via Homebrew tap (`bc395d2`). `install.sh` est désormais un wrapper mince. Reflété dans tous les supports.
- **Compteur d'agents** : **86 actuellement** (registry.json `count: 86`, max number `63 jean-claude`, prochain libre `64`). Si ça change, mettre à jour les 9 fichiers de présentation.
- **Stark (58)** intégré : référencé billet #4 (strate 2026), billet #5 (use case #1 Insta → Astro), slides (slide dédiée), TODO vidéo (section 4.3 + scène démo).
- **jean-claude (63)** intégré (avril 2026, commits `4ca503a` + `1461141` + `3430666`) : agent support virtuel — triage GitHub Issues (`gh`) + Linear (`linear.sh` / MCP). Wiré dans Bruce et 2b3. Référencé billet #4 (strate 2026), billet #5 (workflow quotidien), slides (slide dédiée), TODO vidéo (section 7).
- **Managed Agents Anthropic** (beta) : sessions cloud sans machine locale via `ulk ma <agent> "<prompt>"`. 5 agents portés (`ed209`, `sargeras`, `2b3`, `ci-guard`, `lovecraft-memory-capture`). Reflété billets #1, #2, #5, #6 + slides + TODO vidéo (section 6).
- **Accountability hook** (PostToolUse, opt-in `--with-accountability`) : audit trail JSONL des mutations agents. Reflété billet #3 et #6.
- **Context Mode** (opt-in `--with-context-mode`, SQLite, -$8 à -$24/mois output tokens) : reflété billet #6 (avantage chiffré), slides, TODO vidéo.
- **Local LLM** (apfel macOS 26+ + ollama gemma3:1b multiplateforme) : reflété billets #1, #2, #4 (2b3, godspeed, ci-guard, shuri, task-runner), #6 + slides + TODO vidéo.
- **Skills Obsidian / kepano bundlées** (5 skills depuis 2026-04-29) : reflété billet #3 (format canonique doc).
- **CLI obligatoires** (notesmd-cli, defuddle, pandoc, rtk) depuis 2026-04-29 : reflété billet #2 et #5.
- **Faru** (kanban git-natif, opt-in `doc-mode: faru` ou `coexist`) : reflété billet #3.
- **Plugin ui-ux-pro-max-skill** (nextlevelbuilder, 72.8k stars, ULK-252 ADOPT-CONDITIONAL) : à intégrer si pertinent.
- **Skills `/symbols` (-74 % tokens) et `/caveman` (-79 % tokens rapports)** : reflété billet #6 + slides.
- **Tests golden files** (Epic ULK-181 → ULK-183, livré) : reflété dans le billet #3 (`framework/tests/`) et le billet #6 (inconvénient #6).
- **ULK-184/185/186** : extension Killbill pour suivre les coûts API Claude. Quand livré, mettre à jour le billet #6 (inconvénient #5) et le billet #4 (description Killbill).
