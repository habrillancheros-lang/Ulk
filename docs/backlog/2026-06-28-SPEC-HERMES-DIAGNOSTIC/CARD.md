---
title: "Diagnostic — adaptation de godspeed (00)"
type: spec
status: todo
issue: 264
assigned: Mathieu Drouet
description: Skill Hermes qui scanne un projet ou dossier du vault, détecte la stack et classifie l'état courant (NEW/PLANNED/IN_PROGRESS/DONE/BLOCKED). Read-only, haiku.
created: 2026-06-28
edited: 2026-06-28
links:
  - docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md
  - docs/research/transposition-ulk-hermes-2026-06-28.md
priority: high
effort: S
tags: [hermes, ulk, transposition, skill, diagnostic, scan, stack]
---

# Diagnostic — adaptation de godspeed (00)

**Épic** : [Adaptation ULK → Hermes](docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md) · **Priorité** : P1
**Source ULK** : godspeed (00) · **Cible Hermes** : skill `diagnostic` (`skills/software-development/diagnostic/SKILL.md`)

Godspeed est le sous-agent diagnostique d'ULK : en 1 passe haiku, il scanne le projet, identifie la stack (Go, Node, Swift, Astro…), classe l'état kanban et produit un rapport structuré. Chez Hermes, cette skill ouvre chaque session d'une card projet et alimente le frontmatter PARA (`04_DEV`, `01_PROJETS`). Elle est le point d'entrée naturel de toute chaîne (`diagnostic` → `spec-writer` ou `fix-errors`).

## Ce qui se transpose proprement
- Scan dossier → détection stack par patterns de fichiers (package.json, go.mod, Package.swift, pubspec.yaml…)
- Classification d'état sur 5 valeurs fixes : NEW / PLANNED / IN_PROGRESS / DONE / BLOCKED
- Sortie structurée (YAML ou Markdown front-matter) → compatible notes vault Obsidian
- Modèle haiku suffisant : pas de jugement, uniquement pattern-matching et classification

## Adaptation Hermes
Esquisse du `SKILL.md` :
```yaml
---
name: diagnostic
description: "Scanne un projet/dossier, détecte la stack, classifie l'état et retourne un rapport structuré YAML."
version: 1.0.0
platforms: [linux, macos]
metadata:
  hermes:
    tags: [diagnostic, scan, stack, read-only, entry-point]
    related_skills: [spec-writer, fix-errors, project-audit]
---
```
- **delegate_task** : non — skill terminale, retourne directement le rapport
- **cron** : envisageable (scan hebdo des projets `01_PROJETS` pour détecter les BLOCKED oubliés)
- **Vault** : lecture seule — parcourt `04_DEV/<projet>/` et `01_PROJETS/<card>/CARD.md` ; écrit optionnellement un frontmatter `state:` mis à jour
- **Modèle conseillé** : haiku — pattern-matching pur, 0 raisonnement nécessaire

## Étapes
1. Écrire `skills/software-development/diagnostic/SKILL.md` avec le frontmatter Hermes
2. Implémenter la logique scan : lister les fichiers racine, mapper vers une stack connue
3. Implémenter la classification d'état à partir de `CARD.md` (`status:` frontmatter PARA)
4. Définir le format de sortie (bloc YAML inline dans la note appelante)
5. Tester sur `04_DEV/` et `01_PROJETS/` du vault `mdr-vault`

## Critères d'acceptation
- [ ] La skill détecte correctement ≥ 5 stacks (Swift, Node, Go, Astro, Python)
- [ ] La classification d'état est cohérente avec le frontmatter PARA des CARD.md
- [ ] Le rapport YAML est valide et parseable par d'autres skills
- [ ] Aucune écriture non sollicitée dans le vault (read-only par défaut)
- [ ] Temps d'exécution < 5 s sur un dossier de 50 fichiers

## Pièges
- Ne pas confondre "état du projet" (frontmatter CARD.md) et "état du code" (présence de tests, CI…) — la v1 n'inspecte que le frontmatter
- Les monorepos (ex: `framework/` d'ULK) peuvent détecter plusieurs stacks : retourner un tableau, pas une valeur unique
- Haiku peut manquer les stacks exotiques — maintenir une liste de fallback explicite plutôt que de laisser haiku inférer
