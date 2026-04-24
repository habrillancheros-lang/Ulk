---
title: "ulk — Documentation Hub"
type: moc
category: meta
date: 2026-04-24
tags: [moc, navigation, home]
status: active
---

# ulk — Documentation Hub

> **Toolkit d'agents IA pour Claude Code** — 45+ agents spécialisés.
> Version 4.1.0 · Mis à jour : 2026-04-24 · Généré par lovecraft (47)

---

## Navigation principale

### Comprendre le projet

| Document | Rôle | Lien |
|----------|------|------|
| Cahier des charges | Contexte, objectifs, périmètre, contraintes | [[01-cahier-des-charges]] |
| Spécification | Spécification maître v4.0.0 | [[spec]] |
| Doc technique | Architecture, stack, agents, packages, hooks | [[02-doc-technique]] |
| Architecture | Diagrammes Mermaid, flux, orchestration | [[06-architecture]] |
| ADR | Architecture Decision Records | [[adr]] |

### Utiliser ulk

| Document | Rôle | Lien |
|----------|------|------|
| Guide | Démarrage rapide, workflows, installation | [[guide]] |
| Référence agents | 71 agents par catégorie | [[reference]] |
| Glossaire | Terminologie projet | [[glossaire]] |
| User stories | Cas d'usage fonctionnels | [[04-user-stories]] |

### Suivre l'avancement

| Document | Rôle | Lien |
|----------|------|------|
| Kanban | Backlog Monoboard (todo/WIP/done) | [[todo]] |
| Context LLM | Snapshot 6K pour injection dans prompt | [[context]] |

### Meta & conventions

| Document | Rôle | Lien |
|----------|------|------|
| Conventions | Nommage, frontmatter, règles éditoriales | [[00-meta/conventions]] |
| Index docs | Index global (à générer) | [[00-meta/index]] |
| README docs | Index de navigation docs/ | [[README]] |

---

## Audits & analyses

| Document | Lien |
|----------|------|
| CutKiller audit 2026-04-21 | [[audits/cutkiller-2026-04-21]] |
| CutKiller audit 2026-04-20 | [[audits/cutkiller-2026-04-20]] |
| Sargeras audit 2026-04-21 | [[audits/sargeras-2026-04-21]] |
| Sargeras audit 2026-04-18 | [[audits/sargeras-2026-04-18]] |
| Sargeras audit 2026-04-10 | [[audits/sargeras-2026-04-10]] |
| Boilerplate audit 2026-04-10 | [[analysis/boilerplate-audit-2026-04-10]] |
| OpenWolf patterns 2026-04-20 | [[analysis/openwolf-patterns]] |

## Rapports

| Document | Lien |
|----------|------|
| Rapport Amiral 2026-04-18 | [[reports/amiral-2026-04-18]] |
| CLAUDE.md audit 2026-04-18 | [[reports/claude-md-audit-2026-04-18]] |
| Astride — Analyse agents 2026-04-15 | [[reports/astride-agent-analysis-2026-04-15]] |
| Astride — install.sh 2026-04-15 | [[reports/astride-install-2026-04-15]] |
| Astride — Skills & Apfel 2026-04-15 | [[reports/astride-skills-apfel-2026-04-15]] |
| Pre-release 2026-04-13 | [[reports/pre-release-2026-04-13]] |

---

## Plans archivés

| Plan | Spec | Statut |
|------|------|--------|
| Doc refonte | [[superpowers/specs/2026-04-09-doc-refonte-design]] | [[_archive-2026-04/superpowers/2026-04-09-doc-refonte]] |
| Site refonte | [[superpowers/specs/2026-04-09-site-refonte-design]] | [[_archive-2026-04/superpowers/2026-04-09-site-refonte]] |
| Apfel integration | [[superpowers/specs/2026-04-14-apfel-integration-design]] | [[_archive-2026-04/superpowers/2026-04-14-apfel-integration]] |

---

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
node cheatheet/generate-unified-docs.js    # ulk.md
node cheatheet/generate-registry.cjs      # registry.json + registry.md
node cheatheet/generate-commands.cjs      # commands/

# Mettre à jour ce vault
lovecraft sync     # MAJ vault depuis derniers changements
lovecraft memory   # Boucle mémoire capture → distribute
```

---

> Ouvrir Obsidian → "Ouvrir un dossier" → pointer sur `docs/`
> Puis installer les plugins depuis [[.obsidian/REQUIREMENTS]]
