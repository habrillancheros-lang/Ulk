---
title: "ulk — Documentation Hub"
type: moc
category: meta
date: 2026-05-18
tags: [moc, navigation, home]
status: active
---

# ulk — Documentation Hub

> **Toolkit d'agents IA pour Claude Code** — 87 agents spécialisés.
> Version 5.1.0 · Mis à jour : 2026-05-18 · Reconstruit par obsidian-vault (39)

---

## Navigation principale

### Comprendre le projet

| Document | Rôle | Lien |
|----------|------|------|
| Cahier des charges | Contexte, objectifs, périmètre, contraintes | [[rewrite/01-cahier-des-charges]] |
| Doc technique | Architecture, stack, agents, packages, hooks | [[rewrite/02-doc-technique]] |
| Architecture | Diagrammes Mermaid, flux, orchestration | [[rewrite/06-architecture]] |
| ADR | Architecture Decision Records | [[meta/adr]] |

### Utiliser ulk

| Document | Rôle | Lien |
|----------|------|------|
| Guide | Démarrage rapide, workflows, installation | [[guides/guide]] |
| Référence agents | 87 agents par catégorie | [[meta/reference]] |
| Glossaire | Terminologie projet | [[meta/glossaire]] |
| User stories | Cas d'usage fonctionnels | [[rewrite/04-user-stories]] |
| Conventions | Nommage, frontmatter, règles éditoriales | [[meta/conventions]] |

### Suivre l'avancement

| Document | Rôle | Lien |
|----------|------|------|
| Backlog faru | Cartes tâches/specs/milestones (git-natif) | [[backlog/]] |
| Context LLM | Snapshot pour injection dans prompt | [[rewrite/context]] |
| README docs | Index de navigation docs/ | [[README]] |

---

## Audits & analyses

| Document | Lien |
|----------|------|
| Sargeras — État des lieux 2026-05-14 | [[audits/sargeras-etat-des-lieux-2026-05-14]] |
| Sargeras — Release 5.0.0 2026-05-14 | [[audits/sargeras-release-5.0.0-2026-05-14]] |
| ED-209 sécurité 2026-05-14 | [[audits/ed209-2026-05-14]] |
| Code audit 2026-05-14 | [[audits/audit-code-2026-05-14]] |
| Sargeras audit 2026-04-21 | [[audits/sargeras-2026-04-21]] |
| Sargeras audit 2026-04-18 | [[audits/sargeras-2026-04-18]] |
| Sargeras audit 2026-04-10 | [[audits/sargeras-2026-04-10]] |
| CutKiller audit 2026-04-21 | [[audits/cutkiller-2026-04-21]] |
| CutKiller audit 2026-04-20 | [[audits/cutkiller-2026-04-20]] |
| Engineering audit LLM local | [[audits/engineering-audit-llm-local]] |
| Spike MA-001 ED-209 | [[audits/spike-ma-001-ed209]] |
| Spike MA-002 Lovecraft | [[audits/spike-ma-002-lovecraft]] |
| Rapport Amiral 2026-04-18 | [[audits/amiral-2026-04-18]] |
| CLAUDE.md audit 2026-04-18 | [[audits/claude-md-audit-2026-04-18]] |
| Astride — Analyse agents 2026-04-15 | [[audits/astride-agent-analysis-2026-04-15]] |
| Astride — install.sh 2026-04-15 | [[audits/astride-install-2026-04-15]] |
| Astride — Skills & Apfel 2026-04-15 | [[audits/astride-skills-apfel-2026-04-15]] |
| Pre-release 2026-04-13 | [[audits/pre-release-2026-04-13]] |

## Recherche & spikes

| Document | Lien |
|----------|------|
| Caveman (output mode) | [[research/spike-caveman]] |
| Caveman Shrink (MCP proxy) | [[research/spike-caveman-shrink]] |
| Context Mode | [[research/spike-context-mode]] |
| Code Review Graph | [[research/spike-code-review-graph]] |
| Feedback Loop | [[research/spike-feedback-loop]] |
| Managed Agents | [[research/spike-managed-agents-models]] |
| Token optimization | [[research/spike-token-savior]] |
| LLM local sprint | [[research/llm-local-sprint]] |
| Apple frameworks | [[research/apple-frameworks-spike]] |

## Rapports tokens

| Document | Lien |
|----------|------|
| Baseline tokens 2026-04 | [[reports/token-baseline-2026-04]] |
| Progression tokens | [[reports/token-progress]] |

---

## Structure du vault

```
docs/
├── meta/          Conventions · Référence agents · ADR · Glossaire
├── rewrite/       Docs narratives (cahier des charges · doc technique · archi · user stories)
├── research/      Spikes · veille · notes de recherche
├── audits/        Tous les audits et rapports
├── design-system/ Design system (TUI prototype · ulk-zed)
├── guides/        Guides usage (CLI Go · managed agents · portabilité)
├── presentation/  Blog · slides · vidéo
├── reports/       Rapports métriques tokens
├── backlog/          Cartes faru (tâches · specs · milestones) — ne pas numéroter
├── design-wireframe/ Cartes design (wireframes · composants) — ne pas numéroter
├── _archive/         Archives (specs legacy · todo kanban legacy)
└── _memory/          Mémoire inter-sessions (lovecraft 47)
```

## Commandes rapides

```bash
# Installer ulk
./install.sh

# Agents principaux
bruce          # Orchestrateur — auto-détecte l'état du projet
godspeed       # Diagnostic rapide
shuri          # Pipeline spec → todo → sync
2b3            # Checkpoint fin de session
sargeras       # Audit 10 axes complet

# Régénérer la doc
node framework/cheatheet/generate-registry.cjs      # registry.json + registry.md
node framework/cheatheet/generate-commands.cjs      # commands/

# Faru (backlog git-natif)
faru                   # Board web local (localhost:3000)
ulk skills update      # Rafraîchir les skills externes
```

---

> Ouvrir Obsidian → "Ouvrir un dossier" → pointer sur `docs/`
> Puis installer les plugins depuis [[.obsidian/REQUIREMENTS]]
