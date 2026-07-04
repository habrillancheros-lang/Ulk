---
title: "doc-repair — adaptation de doc-reset"
type: spec
status: todo
issue: 263
assigned: Mathieu Drouet
description: Skill Hermes qui audite et répare la documentation du vault (notes orphelines, frontmatter manquant, liens cassés).
created: 2026-06-28
edited: 2026-06-28
links:
  - docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md
  - docs/research/transposition-ulk-hermes-2026-06-28.md
priority: low
effort: S
tags: [hermes, ulk, transposition, skill, docs, repair, audit]
---

# doc-repair — adaptation de doc-reset

**Épic** : [Adaptation ULK → Hermes](docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md) · **Priorité** : P3
**Source ULK** : `doc-reset` · **Cible Hermes** : skill `doc-repair` (`skills/note-taking/doc-repair/SKILL.md`)

`doc-reset` dans ULK vérifie la présence des fichiers spec/backlog et réinitialise la structure documentaire. Dans Hermes, le périmètre devient le vault PARA : détecter les notes orphelines (aucun lien entrant), le frontmatter incomplet ou manquant, les liens Wikilinks cassés, et proposer un plan de réparation plutôt qu'une réinitialisation destructive.

## Ce qui se transpose proprement
- Audit de présence : existence des dossiers PARA attendus (Projects, Areas, Resources, Archives)
- Détection frontmatter incomplet (`title`, `type`, `status` manquants)
- Rapport structuré avec liste d'actions correctives

## Adaptation Hermes
Esquisse du `SKILL.md` :
```yaml
---
name: doc-repair
description: "Audite le vault Obsidian (PARA) : notes orphelines, frontmatter manquant, liens cassés. Génère un rapport de réparation."
version: 1.0.0
platforms: [linux, macos]
metadata:
  hermes:
    tags: [vault, docs, audit, repair, para]
    related_skills: [note-taking, reverse-doc]
---
```
- **delegate_task** : non — tâche courte, traitement direct
- **cron** : usage possible (audit hebdo du vault, ex. dimanche 08h)
- **Vault** : lecture de toutes les notes PARA + écriture d'un rapport `Resources/reports/doc-repair-YYYY-MM-DD.md`
- **Modèle conseillé** : haiku — tâche mécanique de scan, pas d'interprétation complexe

## Étapes
1. Lister le contenu du vault via l'outil fichier Hermes
2. Identifier les notes sans frontmatter `title`/`type`/`status`
3. Identifier les notes sans lien entrant (orphelines)
4. Vérifier les Wikilinks (cibles inexistantes)
5. Écrire le rapport dans `Resources/reports/`
6. Écrire le `SKILL.md` et tester sur le vault `mdr-vault`

## Critères d'acceptation
- [ ] Rapport généré avec sections : orphelines / frontmatter incomplet / liens cassés
- [ ] Aucune note modifiée sans confirmation explicite (audit-only par défaut)
- [ ] Test sur vault réel `mdr-vault` avec au moins 3 anomalies détectées

## Pièges
- Ne pas confondre « orpheline » et « note racine volontaire » (ex. `README.md` vault) — exclure les notes PARA de niveau 0
- Ne pas réécrire le frontmatter automatiquement : proposer uniquement, laisser Mathieu valider
