---
title: Démarrage
description: Installer Ulk et convoquer Bruce en trois commandes.
section: Guide
order: 1
---

# Démarrage

Ulk est une boîte à outils IA pour Claude Code : **<!-- ulk:count:roster -->78<!-- /ulk:count --> agents spécialisés**,
un CLI Go, et un jeu de skills et de hooks. Trois commandes suffisent pour
être opérationnel.

## Prérequis

- **macOS** avec [Homebrew](https://brew.sh)
- **Claude Code** installé ([claude.ai/code](https://claude.ai/code))
- **Go 1.22+** pour la compilation du CLI

## Installer

```bash
brew install izo/tap/ulk
cd mon-projet
ulk install
```

`ulk install` dépose les agents dans `~/.claude/`, configure les hooks et
génère les commandes. L'installation est idempotente : la relancer ne casse
rien et met à jour ce qui a bougé.

## Convoquer Bruce

Bruce est le point d'entrée unique : il diagnostique le projet, le décompose,
et délègue à l'agent adéquat.

```bash
claude
> /ulk:bruce go
```

Vous n'avez rien à mémoriser — le langage naturel suffit. `status`,
`on reprend`, `checkpoint`, `audit` : Bruce détecte l'intention et route
vers le bon agent.

## Et ensuite

- Comprendre l'enchaînement des agents → [Le workflow](/docs/workflow/)
- La liste des commandes du CLI → [Référence CLI](/docs/cli/)
- Explorer les <!-- ulk:count:roster -->78<!-- /ulk:count --> agents → [le Panthéon](/pantheon/)
