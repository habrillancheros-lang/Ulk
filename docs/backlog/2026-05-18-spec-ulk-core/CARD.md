---
title: Spec — ulk core (vision, architecture, UX)
type: spec
status: done
assigned: shuri
description: Spec narrative du projet ulk — vision, stack, principes archi, UX, qualité
created: 2026-05-18
edited: 2026-05-18
links:
  - "[[2026-05-18-spec-ulk-agent-system]]"
  - "[[2026-05-18-spec-ulk-roadmap]]"
  - "[[2026-05-18-spec-go-cli]]"
priority: high
effort: L
tags: [spec, ulk, core, architecture]
spec: ulk-core
---

# Spec — ulk core

> Condensé de `spec.md` §1-5 + §7-9 + §13 (2061 lignes, v4.3.0, 2026-04-29).
> Document complet archivé dans `docs/_archive/07-spec-legacy-2026-05-18/spec.md`.

## 1. Vision & contexte

**ulk** est un AI Development Toolkit open-source qui étend Claude Code avec un écosystème de 87 agents spécialisés couvrant l'intégralité du cycle de développement logiciel.

**Nom** : "Ulk" = "loup" en vieux norrois. Bruce est le Swedish Vallhund de l'auteur.

**Mission** : Devenir le standard pour le développement assisté par IA — frugal en tokens, progressivement extensible.

**Auteur** : Mathieu Drouet (alias izo) — créateur et mainteneur principal.

## 2. Problèmes résolus

| Problème | Solution ulk |
|----------|-------------|
| Claude Code sans mémoire inter-sessions | Subagents avec `memory: local` |
| Tokens excessifs | CLI-first + context-protocol |
| Agents non réutilisables | 87 agents spécialisés installables |
| Pas de workflow documentaire standardisé | Pipeline Shuri (spec → todo → sync) |
| Orchestration manuelle | Bruce + task-runner + Kanban |

## 3. Stack technique

| Couche | Technologie |
|--------|-------------|
| Runtime agents | Claude Code CLI (Anthropic) |
| Langage agents | Markdown + frontmatter YAML |
| Générateur docs | Node.js sans dépendances |
| Site web | Astro (GitHub Pages) |
| CLI natif | Go + cobra + bubbletea |
| Schemas | JSON Schema draft-07 |
| CI/CD | GitHub Actions |

## 4. Principes architecturaux

1. **Convention over configuration** — structure dossiers = comportement
2. **CLI-first over MCP** — 0 token pour CLI vs N tokens pour MCP
3. **Zéro dépendance** — pas de `package.json` à la racine
4. **Agents as code** — chaque agent = fichier Markdown versionnable
5. **Context frugality** — chaque token compte, protocoles d'économie intégrés
6. **Séparation des responsabilités** — agents locaux vs externes vs one-shot

## 5. Structure monorepo

```
ulk/
├── framework/
│   ├── agents/          # Sources des agents (87 fichiers .md)
│   │   ├── _shared/     # 36 protocoles partagés
│   │   ├── orchestrators/ · docs/ · audit/ · session/ · mobile/ · sync/
│   │   ├── analyze/ · deploy/ · test/ · frontend/ · vps/ · routines/
│   ├── cheatheet/       # Générateur de documentation (Node.js)
│   ├── cli/             # CLI Go natif (cobra + bubbletea TUI)
│   ├── community-skills/ # Skills communautaires (figma, swift, flutter…)
│   ├── packages/        # TypeScript (core, status-board)
│   ├── schemas/         # 13 JSON schemas cross-platform
│   └── tools/           # Registre CLI + diagnostic
├── .claude/
│   ├── agents/          # 11 subagents avec mémoire persistante
│   └── rules/           # Règles path-specific
├── site/                # GitHub Pages (Astro)
├── install.sh           # Wrapper 15 lignes → ulk install (Go)
└── uninstall.sh
```

## 6. Périmètre v4.x (actuel)

**In scope** : 87 agents · 11 subagents persistants · 12+ skills CLI · CLI Go natif · Pipeline Shuri · Protocoles partagés · Site GitHub Pages · Générateur docs · CLI-registry 50 outils · Path-specific rules · Agent Teams (exp) · Framework tests golden files

**Out of scope** : interface web · bridge JS↔Swift finalisé · multi-utilisateur · SDK officiel agents custom

## 7. UX & parcours clés

### Installation
```bash
./install.sh                         # local (clone + symlink)
curl -fsSL .../install-remote.sh | bash  # distant (one-liner)
```

### Session quotidienne
```
1. "bruce go"       → diagnostic automatique
2. "next"           → prochaine tâche
3. [implémentation]
4. "checkpoint"     → 2b3 vérifie, commite
5. /clear           → nouvelle session propre
```

### Profils utilisateurs

| Profil | Usage |
|--------|-------|
| Solo developer (primaire) | Orchestration complète via Bruce |
| Dev Claude Code (secondaire) | Installation agents spécifiques |
| Équipe (futur) | Blueprints métier, Agent Teams |

## 8. Qualité & sécurité

- Secrets jamais dans les fichiers `.md`
- CLI > MCP (réduction surface d'attaque)
- install.sh idempotent, non-destructif
- Agents non-destructifs : ne suppriment jamais de contenu manuel

## 9. Performances contexte LLM

| Mécanisme | Économie estimée |
|-----------|-----------------|
| Context-protocol | -3 à -10K tokens par agent |
| CLI-first vs MCP | 0 tokens vs N tokens |
| Parallélisme orchestrateurs | -40% temps total |
| Règle des 50% | Sessions viables et prévisibles |

## 10. Schemas JSON (framework/schemas/)

13 schemas cross-platform : todo, spec, project, dashboard, cli-registry, skills-registry, recettage-item, recettage-state, report-ed209, report-sargeras, figma-design-system-rules.

## 11. Glossaire

| Terme | Définition |
|-------|-----------|
| **Agent** | Fichier Markdown + frontmatter YAML — assistant IA spécialisé Claude Code |
| **Subagent** | Agent avec `memory: local` dans `.claude/agents/` |
| **Skill** | Doc structurée d'un CLI dans `~/.claude/skills/ulk-*/` |
| **MCP** | Model Context Protocol — serveur d'outils pour Claude Code |
| **Context-protocol** | Bloc `CONTEXTE PROJET:` transmis entre orchestrateurs (-30% tokens) |
| **CLI-first** | Préférer les CLI aux MCP pour économiser le contexte LLM |
| **Managed Agents** | API Anthropic (beta) : agents persistants + sessions cloud sandbox |
