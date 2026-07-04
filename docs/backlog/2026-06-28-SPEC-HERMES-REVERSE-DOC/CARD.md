---
title: "reverse-doc — adaptation de strange (16)"
type: spec
status: todo
issue: 258
assigned: Mathieu Drouet
description: Skill Hermes qui reconstitue toute la documentation d'un projet depuis son code source et la stocke en notes vault PARA.
created: 2026-06-28
edited: 2026-06-28
links:
  - docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md
  - docs/research/transposition-ulk-hermes-2026-06-28.md
priority: low
effort: M
tags: [hermes, ulk, transposition, skill, reverse, docs, reconstitution]
---

# reverse-doc — adaptation de strange (16)

**Épic** : [Adaptation ULK → Hermes](docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md) · **Priorité** : P3
**Source ULK** : `strange` (16) · **Cible Hermes** : skill `reverse-doc` (`skills/note-taking/reverse-doc/SKILL.md`)

`strange` dans ULK produit `docs/rewrite/` avec cahier des charges, doc technique, doc utilisateur, user stories, glossaire et architecture. Dans Hermes, la sortie va directement dans le vault PARA : chaque artefact devient une note `Projects/<projet>/docs/` ou `Resources/<projet>/`. La skill peut s'appuyer sur `delegate_task` pour paralléliser la génération des artefacts si le projet est large.

## Ce qui se transpose proprement
- Les 6 artefacts ULK : cahier des charges, doc technique, doc utilisateur, user stories, glossaire, architecture
- La phase d'analyse préalable (lire les fichiers source, identifier la stack, cartographier les modules)
- Le mapping en notes Markdown avec frontmatter Obsidian

## Adaptation Hermes
Esquisse du `SKILL.md` :
```yaml
---
name: reverse-doc
description: "Reconstitue la documentation d'un projet depuis le code source : CDC, doc technique/user, user stories, glossaire, architecture. Stocke en notes vault PARA."
version: 1.0.0
platforms: [linux, macos]
metadata:
  hermes:
    tags: [reverse, docs, reconstitution, vault, architecture, user-stories]
    related_skills: [note-taking, doc-repair, stack-analyze]
---
```
- **delegate_task** : oui — déléguer la génération de chaque artefact en sous-tâche parallèle (CDC / doc technique / user stories / glossaire / architecture)
- **cron** : non — déclenchement à la demande, éventuellement post-push via skill `github`
- **Vault** : écriture dans `Projects/<projet>/docs/` (CDC, user stories) et `Resources/<projet>/` (doc technique, glossaire, architecture)
- **Modèle conseillé** : sonnet — synthèse de code complexe, rédaction structurée multi-artefact

## Étapes
1. Définir la structure de sortie vault (arborescence PARA par projet)
2. Phase analyse : lister les fichiers source, détecter stack (s'appuie sur `stack-analyze` si disponible)
3. Générer chaque artefact via `delegate_task` (6 tâches parallèles)
4. Écrire les notes vault avec frontmatter `type: doc`, `project: <nom>`, `generated: true`
5. Créer un index `Projects/<projet>/README.md` listant les artefacts générés
6. Tester sur un projet réel de Mathieu (ex. un dépôt GitHub)

## Critères d'acceptation
- [ ] Les 6 artefacts sont générés et stockés dans le vault
- [ ] Chaque note a un frontmatter valide (`title`, `type`, `project`, `generated`, `date`)
- [ ] L'index de projet est créé et liste tous les artefacts avec liens Wikilinks
- [ ] Fonctionne sur un projet ≥ 500 lignes de code

## Pièges
- `delegate_task` en parallèle peut produire des notes avec des glossaires incohérents — consolider en post-traitement
- Ne pas inclure le code source dans les notes (taille vault) : références uniquement (`fichier:ligne`)
- Les projets sans README ni commentaires nécessitent un effort sonnet élevé — prévoir un fallback haiku pour les petits projets
