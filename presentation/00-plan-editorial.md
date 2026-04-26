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

Dernière vérification : 2026-04-25 (HEAD `47c441f`).

À surveiller pour mise à jour des supports :

- **Epic ULK-160 → ULK-180** : refonte CLI en Go + Homebrew tap. Quand la phase 4 est livrée, remplacer `git clone + ./install.sh` par `brew install izo/tap/ulk` dans le billet #1, le script vidéo (scène 2), et les slides.
- **ULK-184/185/186** : extension Killbill pour suivre les coûts API Claude. Quand livré, mettre à jour le billet #6 (inconvénient #5) et le billet #4 (description Killbill).
- **Tests golden files** (Epic ULK-181 → ULK-183, livré) : déjà reflété dans le billet #3 (`framework/tests/`) et le billet #6 (inconvénient #6).
- **Nouvelles options install.sh** : `--with-caveman-skill`, `--install-deps` (déjà reflétés dans le billet #1).
- **Compteur d'agents** : **80 actuellement** (Stark 58 ajouté en avril 2026). Si ça change, mettre à jour les 8 fichiers de présentation.
- **Stark (58)** intégré : référencé dans le billet #4 (premier nouvel agent dans la section hors top 10), billet #5 (use case #1 Insta → Astro), slides (slide dédiée + ajout dans la table top agents), script vidéo (scène 7).
