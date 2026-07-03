---
title: Agent ou commande doc-reset — remet la doc en état
type: task
status: done
completed: 2026-05-23
assigned: task-runner
description: Agent (ou skill) qui remet la documentation d'un projet quelconque dans un état cohérent — vérifie spec.md, todo.md, CLAUDE.md, liens morts
created: 2026-05-18
edited: 2026-05-18
links: []
priority: medium
effort: M
tags: [ulk, agents, docs, tooling]
---

# Agent ou commande doc-reset — remet la doc en état

**ULK-264** · [P2]

Créer un agent (ou une commande slash) capable de remettre la documentation d'un projet quelconque dans un état cohérent et à jour.

## Fonctionnalités

1. Vérifie que `docs/spec.md` (ou `docs/backlog/`) existe et est valide (frontmatter Obsidian, sections attendues)
2. Vérifie que `docs/todo.md` est au format Kanban Obsidian valide (colonnes, frontmatter)
3. Vérifie que `CLAUDE.md` contient les sections essentielles (project overview, commands, agent system)
4. Détecte les liens morts, les agents référencés mais inexistants, les fichiers mentionnés mais absents
5. Propose (ou applique avec `--fix`) les corrections minimales pour remettre en état

## Périmètre

- Fonctionne sur n'importe quel projet ulk (pas seulement ce repo)
- Nom suggéré : `doc-reset` (agent 65 ou skill `/doc-reset`)
- Complémentaire à Strange (16) reverse doc et Shuri (01) docs pipeline

## Critères de done

- [ ] Décision : agent numéroté (65+) ou skill `/doc-reset` ?
- [ ] Implémentation avec les 4 vérifications
- [ ] Mode `--fix` fonctionnel (corrections automatiques)
- [ ] Testé sur le repo ulk ET sur un projet tiers
- [ ] Hints d'invocation depuis Strange (16) et Shuri (01)
- [ ] Registry régénéré si agent
