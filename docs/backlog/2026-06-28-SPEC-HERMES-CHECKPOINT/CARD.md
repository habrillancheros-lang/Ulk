---
title: "`checkpoint` — adaptation de 2b3 (08)"
type: spec
status: todo
issue: 273
assigned: Mathieu Drouet
description: Skill Hermes qui joue le rôle de gate qualité après toute modification notable : typecheck + lint + tests + doc update + security scan, rapport dans le vault. GAP HISTORIQUE #2 — déclenchable à la demande ou par cron (daily).
created: 2026-06-28
edited: 2026-06-28
links:
  - docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md
  - docs/research/transposition-ulk-hermes-2026-06-28.md
priority: high
effort: M
tags: [hermes, ulk, transposition, skill, checkpoint, quality, ci]
---

# `checkpoint` — adaptation de 2b3 (08)

**Épic** : [Adaptation ULK → Hermes](docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md) · **Priorité** : P0
**Source ULK** : 2b3 (08) · **Cible Hermes** : skill `checkpoint` (`skills/software-development/checkpoint/SKILL.md`)

2b3 (08) est l'agent checkpoint d'ULK : il vérifie le code (lint, tests, conformité spec), met à jour la doc et le todo, puis commit. C'est le GAP HISTORIQUE #2 de Hermes — sans lui, les modifications s'accumulent sans gate qualité. Dans Hermes, checkpoint devient une skill déclenchable par d'autres skills (task-runner, pipeline) via delegate_task, ou par cron pour un checkpoint daily automatique. Le rapport s'écrit dans le vault plutôt que dans la sortie console.

## Ce qui se transpose proprement
- La séquence typecheck → lint → tests est directement exécutable en bash depuis une skill
- La mise à jour doc (notes vault plutôt que docs/todo.md) est native Hermes
- Le scan sécurité minimal (secrets, dépendances) est atomique et scripatable
- Le rapport structuré devient une note Markdown dans `07_Hermes/checkpoint-reports/`

## Adaptation Hermes
Esquisse du `SKILL.md` :
```yaml
---
name: checkpoint
description: "Gate qualité post-modification : typecheck + lint + tests + doc-update + security-scan. Rapport dans 07_Hermes/checkpoint-reports/. Déclenchable à la demande ou par cron daily."
version: 1.0.0
platforms: [linux, macos]
metadata:
  hermes:
    tags: [checkpoint, quality, ci, lint, tests, security]
    related_skills: [task-runner, pipeline, vault-memory]
---
```
- **delegate_task** : non — checkpoint est une skill terminale (leaf), invoquée par d'autres via delegate_task
- **cron** : oui — `cron: daily@18:00` pour checkpoint automatique quotidien
- **Vault** : oui — écrit le rapport dans `07_Hermes/checkpoint-reports/YYYY-MM-DD-HH.md` (frontmatter: status pass|fail, checks[], duration)
- **Modèle conseillé** : haiku — tâche mécanique (exécution de commandes + rédaction rapport), coût minimal

## Étapes
1. Implémenter les 5 checks en séquence : typecheck (swift build / tsc), lint (swiftlint / biome), tests (swift test / vitest), doc-update (vérifier notes vault outdated), security-scan (trufflehog secrets + audit dépendances)
2. Produire un rapport structuré par check (status, output tronqué, durée)
3. Écrire le rapport dans `07_Hermes/checkpoint-reports/` avec frontmatter lisible par Obsidian Bases
4. Définir la config per-project dans `07_Hermes/checkpoint-config.md` (quels checks activer, commandes custom)
5. Câbler le cron daily dans la config Hermes
6. Tester le mode `--fast` (typecheck + lint seulement, sans tests) pour les checkpoints intercalaires

## Critères d'acceptation
- [ ] Les 5 checks s'exécutent en séquence et produisent chacun un status pass/fail
- [ ] Le rapport est écrit dans le vault après chaque run, lisible dans Obsidian
- [ ] Le cron daily fonctionne et produit un rapport sans intervention
- [ ] En cas de fail sur un check, les checks suivants continuent (mode resilient, pas fail-fast par défaut)
- [ ] Le mode `--fast` réduit le temps d'exécution à < 30s pour les projets Swift courants de Mathieu

## Pièges
- 2b3 fait aussi des commits — checkpoint Hermes NE commit pas (responsabilité séparée, déléguée à une skill `git-commit` future ou au pipeline)
- Les chemins de commandes varient selon le projet (Swift vs TypeScript) : la config per-project est obligatoire, pas optionnelle
- Le security-scan (trufflehog) peut être long sur les gros repos — le mettre en dernier et le rendre skippable via config
- Éviter d'écrire dans `07_Hermes/` si le vault n'est pas encore initialisé : ajouter un check de santé vault au démarrage
