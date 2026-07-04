---
title: "Spec-Writer — adaptation de shuri (01)"
type: spec
status: todo
issue: 269
assigned: Mathieu Drouet
description: Skill Hermes qui génère specs, todos et CLAUDE.md à partir d'un brief, et les écrit comme notes Obsidian avec frontmatter PARA. Peut déléguer l'exécution via delegate_task.
created: 2026-06-28
edited: 2026-06-28
links:
  - docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md
  - docs/research/transposition-ulk-hermes-2026-06-28.md
priority: high
effort: M
tags: [hermes, ulk, transposition, skill, spec, docs, planning]
---

# Spec-Writer — adaptation de shuri (01)

**Épic** : [Adaptation ULK → Hermes](docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md) · **Priorité** : P1
**Source ULK** : shuri (01) · **Cible Hermes** : skill `spec-writer` (`skills/note-taking/spec-writer/SKILL.md`)

Shuri est le pipeline docs d'ULK : à partir d'un brief texte ou d'une intention, elle génère les specs Faru (CARD.md), le todo kanban, le CLAUDE.md projet et les notes techniques. Chez Hermes, cette skill crée les notes PARA directement dans le vault `mdr-vault` — `01_PROJETS/<card>/CARD.md` pour les specs, `00_INBOX/` pour les briefs entrants. Elle est le point d'entrée pour convertir une idée en tâche planifiée, et peut déléguer l'exécution à d'autres skills via `delegate_task`.

## Ce qui se transpose proprement
- Brief texte → CARD.md Faru avec frontmatter PARA (title, type, status, assigned, priority, effort, tags)
- Décomposition en étapes + critères d'acceptation (structure identique ULK et Hermes)
- Génération de CLAUDE.md projet (contexte, stack, commandes essentielles)
- Logique de catégorisation PARA : spec → `01_PROJETS/`, notes techniques → `03_RESSOURCES/`, briefs bruts → `00_INBOX/`

## Adaptation Hermes
Esquisse du `SKILL.md` :
```yaml
---
name: spec-writer
description: "Génère specs (CARD.md), todos et CLAUDE.md depuis un brief et les écrit dans le vault Obsidian avec frontmatter PARA."
version: 1.0.0
platforms: [linux, macos]
metadata:
  hermes:
    tags: [spec, docs, planning, para, card, brief]
    related_skills: [diagnostic, routine-builder, project-audit]
---
```
- **delegate_task** : oui — après création de la CARD.md, peut déléguer à une skill d'exécution (ex: `fix-errors`, `vps-pipeline`) si `auto_execute: true` dans le brief
- **cron** : non — déclenchement sur brief entrant
- **Vault** : écriture directe — `01_PROJETS/<slug>/CARD.md`, `00_INBOX/<date>-brief.md`, `03_RESSOURCES/<projet>/CLAUDE.md`
- **Modèle conseillé** : sonnet — nécessite de la cohérence structurelle mais pas de raisonnement lourd

## Étapes
1. Écrire `skills/note-taking/spec-writer/SKILL.md`
2. Définir le prompt de décomposition brief → CARD.md (reprendre le template ULK Faru verbatim)
3. Implémenter la logique PARA : classifier la destination selon le type de note
4. Ajouter la génération optionnelle de CLAUDE.md (`--with-claude-md` flag)
5. Brancher `delegate_task` : si le brief contient un signal d'exécution immédiate, déléguer à la skill cible
6. Tester sur 3 briefs réels (feature, bug, ops) et valider le frontmatter Obsidian

## Critères d'acceptation
- [ ] Le CARD.md généré respecte le template Faru (tous les champs frontmatter présents et valides)
- [ ] La classification PARA est correcte pour les 3 types (spec, brief brut, note technique)
- [ ] La délégation via `delegate_task` fonctionne si `auto_execute: true`
- [ ] Le CLAUDE.md généré est exploitable par un agent Claude Code sans modification manuelle
- [ ] Idempotent : relancer sur le même brief n'écrase pas une CARD.md existante (check avant écriture)

## Pièges
- Shuri ULK s'appuie sur le contexte projet courant (godspeed en amont) — spec-writer Hermes doit soit appeler `diagnostic` d'abord, soit accepter la stack en paramètre explicite
- Le format Faru évolue avec ULK : versionner le template dans la skill pour éviter la dérive
- Ne pas confondre `00_INBOX` (temporaire, à trier) et `01_PROJETS` (engagé) — la skill doit demander confirmation avant de promouvoir un brief en spec
