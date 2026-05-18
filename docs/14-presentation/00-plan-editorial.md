---
titre: Plan éditorial — présentation du framework ulk
type: plan
date: 2026-04-25
auteur: math.drouet
livrables: [billets-blog, script-video, slides-marp]
audience: tous (dev avancés, débutants Claude, tech leads, grand public dev)
sources:
  - /Users/izo/Dev/Docs/Ulk/CLAUDE.md
  - /Users/izo/Dev/Docs/Ulk/framework/agents/registry.json
  - /Users/izo/Dev/Docs/Ulk/.claude/rules/session-practices.md
---

# Plan éditorial — ulk

Vue d'ensemble des supports à produire pour présenter le framework ulk (80 agents Claude Code) sous trois formats : billets de blog, script vidéo de démo, slides exportables.

## 1. Objectifs

- Faire comprendre **ce qu'est ulk** : un monorepo de 80 agents IA spécialisés pour Claude Code.
- Faire comprendre **comment fonctionne Claude Code** (CLI, sub-agents, plugins, skills, MCP).
- Montrer **3 use cases concrets** : from scratch → prod, audit projet existant, workflow quotidien.
- Détailler les **10 agents majeurs** : Bruce, Godspeed, Tony, 2b3, Sargeras, Shuri, Robocop, Lovecraft, Xavier, Killbill.
- Fournir un **exemple complet en vidéo** (script découpé scène par scène).

## 2. Structure des livrables

| Format | Fichier | Rôle |
|---|---|---|
| Plan éditorial | `00-plan-editorial.md` | Ce fichier — orchestration |
| Blog #1 | `blog/01-intro-ulk.md` | Pourquoi ulk, problème résolu |
| Blog #2 | `blog/02-claude-code-comprendre.md` | Comment fonctionne Claude Code |
| Blog #3 | `blog/03-structure-framework.md` | Anatomie du monorepo ulk |
| Blog #4 | `blog/04-agents-majeurs.md` | Les 10 agents piliers |
| Blog #5 | `blog/05-use-cases.md` | 3 use cases (from-scratch, audit, quotidien) |
| Blog #6 | `blog/06-avantages-inconvenients.md` | Pros/cons d'ulk, quand l'utiliser |
| Vidéo | `video/script-demo-complete.md` | Script vidéo découpé scène par scène |
| Slides | `slides/deck-marp.md` | Deck Marp/Slidev exportable PPTX/PDF |

## 3. Calendrier suggéré (séquence de publication)

1. **Semaine 1** — Blog #1 (intro) + Blog #2 (Claude Code) → poser le contexte.
2. **Semaine 2** — Blog #3 (structure) + Blog #4 (agents) → entrer dans le détail.
3. **Semaine 3** — Vidéo de démo complète + Blog #5 (use cases) → preuve par l'exemple.
4. **Semaine 4** — Présentation slides (talk public, conf, équipe).

## 4. Sources de vérité utilisées

- `CLAUDE.md` (racine) — vue d'ensemble du framework, conventions, agents clés.
- `framework/agents/registry.json` — registre auto-généré des 80 agents (nom, fichier, catégorie, modèle, phase, description, tools, invocation).
- `.claude/rules/session-practices.md` — les 4 règles d'hygiène de contexte.
- `framework/agents/_shared/*.md` — protocoles partagés (memory, plugins, figma, routines, phase-grid).

## 5. Ton et angle éditorial

- **Verifié, sourcé** : chaque affirmation pointe vers un fichier/agent du repo.
- **Pas de marketing creux** : montrer le code, montrer les commandes, montrer les sorties.
- **Pédagogique** : du débutant Claude au tech lead — chaque article a une accroche grand public et une partie technique avancée.
- **Pas de jargon non défini** : MCP, skill, agent, sub-agent, slash-command sont expliqués au premier emploi.

## 6. Liens entre supports

- Les **billets de blog** sont la version longue lisible.
- La **vidéo** est la version démo vivante.
- Les **slides** sont la version condensée pour talk en public ou pitch en interne.
- Tous trois pointent vers le repo GitHub : `https://izo.github.io/ulk/`.

## 7. Veille — état du repo

Dernière vérification : 2026-05-04 (HEAD `48f7434`).

Mises à jour effectuées :

- **Compteur d'agents** : **86 actuellement** (registry.json `count: 86`, 2026-05-04). Mis à jour dans billets #1-#6, slides, script vidéo.
- **CLI Go Phases 0-2 livrées** (ULK-265-267) : `modules.go` refactorisé, interface `Installable`, 5 hooks unifiés, RTK base. Billets #1 et #3 mis à jour. La commande `./install.sh` reste valide.
- **ULK-186 livré** : alerte coût pré-audit dans Bruce Phase 5.1. Billet #6 mis à jour. ULK-184/185 en cours.
- **jean-claude (63), mdr (61), frodo (62)** : ajoutés dans le billet #4 (hors top 10).
- **Tests golden files** (Epic ULK-181 → ULK-183, livré) : déjà reflété dans le billet #3.

À surveiller pour la suite :

- **CLI Go Phase 3-4** : quand la phase 4 (Homebrew tap) sera livrée, remplacer `./install.sh` par `brew install izo/tap/ulk` dans les billets, slides, script vidéo.
- **ULK-184/185** : hook killbill + skill `/killbill api-budget` → mettre à jour billet #6 inconvénient #5 quand livrés.
