---
title: "ulk — Documentation Hub"
type: moc
category: meta
date: 2026-04-10
tags: [moc, navigation, home]
status: active
---

# ulk — Documentation Hub

> **Toolkit d'agents IA pour Claude Code** — 45+ agents spécialisés.
> Version 4.0.0 · Mis à jour : 2026-04-10 · Généré par lovecraft (47)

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
| Sargeras audit 2026-04-10 | [[audits/sargeras-2026-04-10]] |
| Boilerplate audit 2026-04-10 | [[analysis/boilerplate-audit-2026-04-10]] |

---

## Plans en cours

| Plan | Spec | Statut |
|------|------|--------|
| Doc refonte | [[superpowers/specs/2026-04-09-doc-refonte-design]] | [[superpowers/plans/2026-04-09-doc-refonte]] |
| Site refonte | [[superpowers/specs/2026-04-09-site-refonte-design]] | [[superpowers/plans/2026-04-09-site-refonte]] |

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
