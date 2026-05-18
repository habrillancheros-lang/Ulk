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
| Cahier des charges | Contexte, objectifs, périmètre, contraintes | [[01-rewrite/01-cahier-des-charges]] |
| Doc technique | Architecture, stack, agents, packages, hooks | [[01-rewrite/02-doc-technique]] |
| Architecture | Diagrammes Mermaid, flux, orchestration | [[01-rewrite/06-architecture]] |
| ADR | Architecture Decision Records | [[00-meta/adr]] |

### Utiliser ulk

| Document | Rôle | Lien |
|----------|------|------|
| Guide | Démarrage rapide, workflows, installation | [[13-guides/guide]] |
| Référence agents | 87 agents par catégorie | [[00-meta/reference]] |
| Glossaire | Terminologie projet | [[00-meta/glossaire]] |
| User stories | Cas d'usage fonctionnels | [[01-rewrite/04-user-stories]] |
| Conventions | Nommage, frontmatter, règles éditoriales | [[00-meta/conventions]] |

### Suivre l'avancement

| Document | Rôle | Lien |
|----------|------|------|
| Backlog faru | Cartes tâches/specs/milestones (git-natif) | [[backlog/]] |
| Context LLM | Snapshot pour injection dans prompt | [[01-rewrite/context]] |
| README docs | Index de navigation docs/ | [[README]] |

---

## Audits & analyses

| Document | Lien |
|----------|------|
| Sargeras — État des lieux 2026-05-14 | [[11-audits/sargeras-etat-des-lieux-2026-05-14]] |
| Sargeras — Release 5.0.0 2026-05-14 | [[11-audits/sargeras-release-5.0.0-2026-05-14]] |
| ED-209 sécurité 2026-05-14 | [[11-audits/ed209-2026-05-14]] |
| Code audit 2026-05-14 | [[11-audits/audit-code-2026-05-14]] |
| Sargeras audit 2026-04-21 | [[11-audits/sargeras-2026-04-21]] |
| Sargeras audit 2026-04-18 | [[11-audits/sargeras-2026-04-18]] |
| Sargeras audit 2026-04-10 | [[11-audits/sargeras-2026-04-10]] |
| CutKiller audit 2026-04-21 | [[11-audits/cutkiller-2026-04-21]] |
| CutKiller audit 2026-04-20 | [[11-audits/cutkiller-2026-04-20]] |
| Engineering audit LLM local | [[11-audits/engineering-audit-llm-local]] |
| Spike MA-001 ED-209 | [[11-audits/spike-ma-001-ed209]] |
| Spike MA-002 Lovecraft | [[11-audits/spike-ma-002-lovecraft]] |
| Rapport Amiral 2026-04-18 | [[11-audits/amiral-2026-04-18]] |
| CLAUDE.md audit 2026-04-18 | [[11-audits/claude-md-audit-2026-04-18]] |
| Astride — Analyse agents 2026-04-15 | [[11-audits/astride-agent-analysis-2026-04-15]] |
| Astride — install.sh 2026-04-15 | [[11-audits/astride-install-2026-04-15]] |
| Astride — Skills & Apfel 2026-04-15 | [[11-audits/astride-skills-apfel-2026-04-15]] |
| Pre-release 2026-04-13 | [[11-audits/pre-release-2026-04-13]] |

## Recherche & spikes

| Document | Lien |
|----------|------|
| Caveman (output mode) | [[09-research/spike-caveman]] |
| Caveman Shrink (MCP proxy) | [[09-research/spike-caveman-shrink]] |
| Context Mode | [[09-research/spike-context-mode]] |
| Code Review Graph | [[09-research/spike-code-review-graph]] |
| Feedback Loop | [[09-research/spike-feedback-loop]] |
| Managed Agents | [[09-research/spike-managed-agents-models]] |
| Token optimization | [[09-research/spike-token-savior]] |
| LLM local sprint | [[09-research/llm-local-sprint]] |
| Apple frameworks | [[09-research/apple-frameworks-spike]] |

## Rapports tokens

| Document | Lien |
|----------|------|
| Baseline tokens 2026-04 | [[15-reports/token-baseline-2026-04]] |
| Progression tokens | [[15-reports/token-progress]] |

---

## Structure du vault

```
docs/
├── 00-meta/          Conventions · Référence agents · ADR · Glossaire
├── 01-rewrite/       Docs narratives (cahier des charges · doc technique · archi · user stories)
├── 09-research/      Spikes · veille · notes de recherche
├── 11-audits/        Tous les audits et rapports
├── 12-design-system/ Design system (TUI prototype · ulk-zed)
├── 13-guides/        Guides usage (CLI Go · managed agents · portabilité)
├── 14-presentation/  Blog · slides · vidéo
├── 15-reports/       Rapports métriques tokens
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
