---
title: "sync-external — adaptation de bifrost (21) + brigitte (24)"
type: spec
status: todo
issue: 245
assigned: Mathieu Drouet
description: Skill Hermes de sync bidirectionnel Notion ↔ vault et génération de comms/changelog, fusion de bifrost et brigitte.
created: 2026-06-28
edited: 2026-06-28
links:
  - docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md
  - docs/research/transposition-ulk-hermes-2026-06-28.md
priority: low
effort: M
tags: [hermes, ulk, transposition, skill, sync, notion, comms]
---

# sync-external — adaptation de bifrost (21) + brigitte (24)

**Épic** : [Adaptation ULK → Hermes](docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md) · **Priorité** : P3
**Source ULK** : `bifrost` (21, Notion) + `brigitte` (24, comms/changelog) · **Cible Hermes** : skill `sync-external` (`skills/productivity/sync-external/SKILL.md`)

`bifrost` gère la synchronisation Notion ↔ vault ULK. `brigitte` génère les comms (announcements, changelogs, release notes) depuis les commits et specs. La fusion est logique : dans Hermes, publier vers l'externe (Notion, email, changelog) fait partie du même flux. La skill `sync-external` couvre deux modes — `--sync-notion` et `--publish-comms` — activables séparément ou enchaînés.

## Ce qui se transpose proprement
- **bifrost** : import pages Notion → notes vault Markdown, export notes vault → pages Notion (via Notion API)
- **brigitte** : lecture des commits git (skill `github`) + specs vault → génération changelog/release notes/announcements
- Les deux partagent le même sens du flux : vault comme source de vérité, Notion et email comme canaux de diffusion

## Adaptation Hermes
Esquisse du `SKILL.md` :
```yaml
---
name: sync-external
description: "Sync bidirectionnel Notion ↔ vault (import/export pages) + génération comms/changelog depuis commits et specs vault. Deux modes : --sync-notion et --publish-comms."
version: 1.0.0
platforms: [linux, macos]
metadata:
  hermes:
    tags: [sync, notion, comms, changelog, release-notes, email]
    related_skills: [note-taking, github, email]
---
```
- **delegate_task** : oui — déléguer la génération de chaque type de comm (changelog / announcement / release notes) en sous-tâches parallèles
- **cron** : recommandé — sync Notion quotidien (ex. 07h) + génération changelog hebdo (vendredi 17h)
- **Vault** : lecture de `Projects/*/` et `Areas/*/` pour l'export Notion ; écriture des pages importées dans `Resources/notion-import/`
- **Modèle conseillé** : sonnet — rédaction de comms (qualité rédactionnelle) + haiku pour le sync mécanique Notion

## Étapes
1. Implémenter le mode `--sync-notion` : lister les pages Notion via API → convertir en Markdown → écrire dans vault (et inversement)
2. Implémenter le mode `--publish-comms` : lire commits via `github`, lire specs vault, générer changelog Markdown
3. Ajouter un mode `--publish-email` optionnel : passer le changelog à la skill `email` (résumé hebdo)
4. Configurer le cron Hermes pour les deux modes
5. Tester le roundtrip Notion → vault → Notion sur une page réelle de Mathieu
6. Tester la génération changelog sur un dépôt GitHub avec commits conventionnels

## Critères d'acceptation
- [ ] Import Notion : une page Notion devient une note vault avec frontmatter (`source: notion`, `notion-id: <id>`)
- [ ] Export vault : une note modifiée est mise à jour dans Notion sans créer de doublon
- [ ] Changelog généré en Markdown valide avec sections par type (feat/fix/chore)
- [ ] Cron configuré et testé en dry-run (`--dry-run` sans écriture ni appel API)

## Pièges
- Notion API rate limit : 3 req/s — ne pas lancer de sync massif sans throttle
- Conflits de sync bidirectionnel : définir une règle claire (vault gagne sur Notion sauf si `notion-locked: true` dans le frontmatter)
- `brigitte` dans ULK génère des comms marketing ; dans Hermes, calibrer le ton pour éviter un changelog trop « marketing » si Mathieu veut un format technique pur — exposer un paramètre `--tone technical|marketing`
