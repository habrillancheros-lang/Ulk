---
titre: "ulk : 86 agents IA pour Claude Code, pourquoi et pour qui"
slug: intro-ulk
type: blog
ordre: 1
date: 2026-05-04
auteur: math.drouet
tags: [claude-code, ai-agents, monorepo, productivité-dev, framework]
duree_lecture: 7 min
sources:
  - CLAUDE.md
  - framework/agents/registry.json
  - framework/agents/_shared/phase-grid.md
  - .claude/rules/session-practices.md
---

# ulk : 86 agents IA pour Claude Code, pourquoi et pour qui

## Ce qu'est ulk en une phrase

ulk est un monorepo open source qui ajoute à **Claude Code** (le CLI d'Anthropic) **86 agents IA pré-configurés**, des **protocoles partagés**, une **CLI Go native distribuée par Homebrew** et un **système de règles d'hygiène de contexte**. Le tout vit dans `~/.claude/` après une commande d'install.

Source de vérité : `framework/agents/registry.json` — `count: 86` (vérifié au 2026-05-04).

## Pourquoi un framework par-dessus Claude Code

Claude Code, livré seul, est puissant mais générique. Sur un projet réel, on tape les mêmes prompts encore et encore : *« regarde l'état du repo »*, *« audite la sécurité »*, *« écris la spec, le todo, sync le README »*, *« vérifie qu'on est sur le bon compte avant de pousser »*. Trois conséquences observables :

1. **On consomme du contexte pour rien.** Chaque session re-décrit ce qui devrait être structuré une fois pour toutes.
2. **Les sorties varient.** Deux personnes qui font le même audit obtiennent deux rapports incomparables.
3. **On dépend de la mémoire de l'humain.** Personne ne se souvient de l'ordre exact, du flag exact, de la convention exacte.

ulk est la formalisation de ces tâches répétées en **fichiers Markdown invocables**, plus une CLI qui les installe proprement.

## Anatomie d'un agent ulk

Un agent ulk = un fichier `.md` dans `framework/agents/` avec :

- Un **frontmatter YAML** : `name`, `phase`, `model`, `tools`, `description`, alias d'invocation.
- Une **catégorie** parmi 12 : `orchestrators`, `docs`, `audit`, `session`, `mobile`, `sync`, `routines`, `analyze`, `deploy`, `test`, `frontend`, `vps`.
- Une **phase** parmi 7 (cf. `framework/agents/_shared/phase-grid.md`) : `define`, `plan`, `build`, `verify`, `review`, `ship`, `orchestrator`.
- Un **protocole d'invocation** : `/ulk:nom-agent` ou alias langage naturel (`"bruce"`, `"audit omniscient"`).

Les agents sont du **Markdown sans dépendance** (cf. `CLAUDE.md` racine). Pas de runtime exotique, pas de SaaS, pas de lock-in.

## Le seul agent à mémoriser pour démarrer : Bruce (25)

```
/ulk:bruce
```

Bruce orchestre. Il appelle d'abord **Godspeed (00, diagnostic)**, puis route vers les agents adaptés (Tony pour l'archi, Shuri pour la doc, Sargeras pour l'audit, etc.). Le viewer sait par où commencer même sans connaître les 85 autres agents.

Source : `CLAUDE.md` section *Agent System* — *« Primary entry: /ulk:bruce — auto-detects project state, orchestrates all agents. »*

## Ce qu'on obtient concrètement

| Besoin | Agent | Ce que ça produit |
|---|---|---|
| Diagnostic projet en 30 s | Godspeed (00) | Rapport stack / état / dette / CLI dispo / LLM local |
| Brief vague → stack + archi + timing | Tony (50) | Recommandation chiffrée, handoff vers Stark/Shuri |
| Pipeline doc complet | Shuri (01) | `docs/spec.md`, `docs/todo.md` Kanban, sync `CLAUDE.md`/`README.md` |
| Audit 10 axes | Sargeras (45) | Rapport scoré : sécu, perf, archi, tests, doc, code, CI, a11y, coûts, conformité |
| Audit sécurité dédié | ED-209 (52) | OWASP top 10, secrets, dépendances, headers |
| Audit coûts cloud | Killbill (56) | Plan d'économies Vercel + GitHub + Neon, killswitch dry-run |
| Vérification de contexte | Xavier (57) | Suis-je sur le bon repo, le bon compte, la bonne machine ? |
| Mémoire entre sessions | Lovecraft (47) | `MEMORY.md` capturé / distribué / surface, vault Obsidian-compatible |
| Checkpoint propre | 2b3 (08) | Tests, lint, secrets, todo, commit message via LLM local |
| Triage issues GitHub / Linear | jean-claude (63) | Catégorisation + label + réponse proposée |
| Design system depuis brief / URL / codebase | Stark (58) | `design-model.yaml`, `tokens.css`, 6 composants HTML statiques |

## La nouveauté qui change tout : sessions cloud autonomes

Depuis avril 2026, ulk porte 5 agents sur les **Managed Agents Anthropic (beta)** : `ed209`, `sargeras`, `2b3`, `ci-guard`, `lovecraft-memory-capture`. On les invoque sans machine locale :

```bash
ulk ma sargeras "Audit le repo — 10 axes, rapport dans docs/audits/"
ulk ma ed209   "Audit sécurité framework/agents/ — OWASP top 10"
```

Triggers possibles : `cron-daily.ts` (Vercel/Lambda schedule) et `webhook-github.ts` (event `check_run`). Concrètement : on dort, ulk audite. Spec : `framework/agents/_shared/managed-agents-protocol.md`.

## Ce qu'ulk n'est pas

- **Pas un fork de Claude Code.** C'est une surcouche : agents Markdown + CLI Go + skills tierces bundlées.
- **Pas un produit fermé.** Tout est dans `~/.claude/` après `ulk install`. MIT.
- **Pas une dépendance lourde.** Les agents eux-mêmes n'ont aucune dépendance externe.
- **Pas une plateforme cloud.** Les Managed Agents passent par l'infra Anthropic, pas par un serveur ulk.

## Installation — la version courte

Depuis avril 2026, ulk est distribué en binaire Go via Homebrew (refonte CLI livrée commit `e483a93`) :

```bash
brew install izo/tap/ulk
ulk install
```

Trois flags utiles dès le départ :

```bash
ulk install --with-managed-agents    # sessions cloud Anthropic
ulk install --with-accountability    # audit trail des mutations
ulk install --with-context-mode      # économie -$8 à -$24/mois sur output tokens
```

Diagnostic auto : `ulk doctor --fix`. Audit pré-install sans écriture : `ulk install --audit-only`.

L'ancien `install.sh` reste comme wrapper transitoire (`exec ulk install "$@"`) — sera supprimé en v5.1.

## Pour qui

- **Dév solo qui jongle entre plusieurs projets** : Xavier + Lovecraft transforment la reprise quotidienne.
- **Équipe qui veut un vocabulaire IA partagé** : `/ulk:bruce`, `/ulk:sargeras` au lieu d'un Notion de prompts ad hoc.
- **Tech lead** : audits récurrents en cloud routines, contrôle de coût, contrôle de contexte de travail.
- **Projet from-scratch** : Bruce → Tony → Stark → Shuri → project-decomposer fait gagner une demi-journée de cadrage.

Pas pour : utilisateurs Cursor / Aider / Copilot (ulk dépend de Claude Code), débutants Claude Code complets (apprendre `/clear`, `/compact`, sub-agents avant), projets de 200 lignes (l'overhead n'est pas justifié).

## Suite des billets

- **#2** — Comprendre Claude Code en détail (CLI, sub-agents, skills, plugins, MCP, Managed Agents, LLM locaux).
- **#3** — La structure interne du monorepo ulk (chaque dossier expliqué).
- **#4** — Les 86 agents : un moment dédié, top 10 disséqués, strate 2026 documentée, hors top 10 listés.
- **#5** — 3 use cases concrets avec commandes complètes.
- **#6** — Avantages, limites, quand utiliser, quand passer son chemin.

Repo : `https://izo.github.io/ulk/` · Install : `brew install izo/tap/ulk`
