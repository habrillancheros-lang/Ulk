---
title: Référence CLI
description: Les commandes du binaire ulk.
section: Référence
order: 1
---

# Référence CLI

Le binaire `ulk` gère l'installation, la mise à jour et l'outillage du
Panthéon. Toutes les commandes sont sans effet de bord destructeur par
défaut — les opérations risquées exigent une confirmation ou un `--dry-run`.

## Cycle de vie

```bash
ulk status          # version + modules installés
ulk update          # mettre à jour agents et skills
ulk self-update     # mettre à jour le binaire lui-même
ulk doctor          # diagnostiquer l'installation
```

## Installation

```bash
ulk install                  # installe les agents + hooks
ulk install --audit-only     # audit pré-install, sans écrire
ulk install --dry-run        # simuler sans modifier
ulk clean --dry-run          # lister les fichiers orphelins
```

Des dizaines de bundles optionnels s'activent par flag
(`--with-figma-skills`, `--with-vps`, `--with-session-defaults`…).
Voir la page [Installer](/install/) pour les plus courants.

## Skills

```bash
ulk skills list              # skills externes déclarées
ulk skills update            # récupérer / mettre à jour
```

## Multi-LLM

```bash
ulk export --target vibe
```

Génère les configs TOML des 8 sous-agents pivots pour Mistral Vibe
(`.vibe/agents/`), dérivées de `registry.json`,
afin de porter le Panthéon hors de Claude Code. `AGENTS.md` (contexte
projet lu par Vibe) est maintenu à la main.

## Tableau de bord

```bash
ulk dashboard       # TUI (agents, skills, MCPs, modules)
```

## Managed agents

```bash
ulk ma <agent> "<prompt>"    # session cloud, sans machine locale
```
