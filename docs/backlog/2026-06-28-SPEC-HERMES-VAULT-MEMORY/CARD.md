---
title: "`vault-memory` — adaptation de lovecraft (47)"
type: spec
status: todo
issue: 256
assigned: Mathieu Drouet
description: Skill Hermes qui capture, distille et harmonise la mémoire dans mdr-vault selon la structure PARA. Consolidation REM-style (merge doublons, archive obsolète, reconstruit MOC). FIT NATIF — Hermes vit déjà dans un vault Obsidian, c'est une amplification directe.
created: 2026-06-28
edited: 2026-06-28
links:
  - docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md
  - docs/research/transposition-ulk-hermes-2026-06-28.md
priority: high
effort: L
tags: [hermes, ulk, transposition, skill, memory, vault, obsidian, para]
---

# `vault-memory` — adaptation de lovecraft (47)

**Épic** : [Adaptation ULK → Hermes](docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md) · **Priorité** : P0
**Source ULK** : lovecraft (47) · **Cible Hermes** : skill `vault-memory` (`skills/note-taking/vault-memory/SKILL.md`)

Lovecraft (47) gère la mémoire longue d'ULK : capture des décisions/patterns de session, distillation dans `docs/_memory/`, consolidation REM-style hebdomadaire (merge doublons, normalise horodatages, archive obsolètes, reconstruit MOC). C'est le FIT LE PLUS NATIF de toute l'adaptation ULK→Hermes : là où ULK simule un vault, Hermes vit littéralement dans `mdr-vault`. La skill n'est pas un rattrapage mais une amplification — elle exploite la structure PARA existante, les Obsidian Bases pour les requêtes, et la hiérarchie `07_Hermes` pour les métadonnées Hermes. Pour Mathieu photographe+product+dev, c'est la continuité de contexte entre toutes ses activités.

## Ce qui se transpose proprement
- La capture de faits depuis une session → écriture directe dans `00_INBOX` ou `03_RESSOURCES` (PARA natif)
- La distillation (résumer, tagger, lier) → opérations Markdown standard + frontmatter Obsidian
- La consolidation REM-style → script de merge/archive sur les notes vault (bash + LLM pour le résumé)
- La reconstruction du MOC → génération d'une note index avec wikilinks Obsidian
- Les Obsidian Bases remplacent les requêtes SQLite custom de lovecraft — plus puissant et natif

## Adaptation Hermes
Esquisse du `SKILL.md` :
```yaml
---
name: vault-memory
description: "Capture, distille et harmonise la mémoire dans mdr-vault (PARA). Consolidation REM-style : merge doublons, archive obsolètes, reconstruit MOC. Exploite Obsidian Bases pour les requêtes. Amplification native — Hermes vit dans le vault."
version: 1.0.0
platforms: [linux, macos]
metadata:
  hermes:
    tags: [memory, vault, obsidian, para, moc, consolidation, knowledge]
    related_skills: [pipeline, orchestrator-router, task-runner, checkpoint]
---
```
- **delegate_task** : optionnel — peut déléguer la phase de distillation à un modèle plus léger
- **cron** : oui — `cron: weekly@sunday@02:00` pour la consolidation REM-style (même cadence qu'auto-dream ULK)
- **Vault** : oui — c'est le cœur de la skill. Lit tout `mdr-vault`, écrit dans `00_INBOX` (capture), `03_RESSOURCES` (distillé), `07_Hermes/memory-index.md` (MOC), `07_Hermes/consolidation-log.md` (rapport)
- **Modèle conseillé** : sonnet pour capture/distillation · haiku pour la consolidation mécanique (merge/archive)

## Étapes
1. Implémenter la **capture** : ingestion d'un fait/décision depuis le contexte courant → note dans `00_INBOX` avec frontmatter (date, source, tags, type: fact|decision|pattern)
2. Implémenter la **distillation** : reformuler la note brute, enrichir le frontmatter (links, categories), déplacer vers `03_RESSOURCES/<categorie>/`
3. Implémenter la **consolidation REM** : scanner tout le vault, détecter les doublons (TF-IDF ou embed cosine similarity), merger, archiver les obsolètes dans `02_ARCHIVES/`, mettre à jour les wikilinks
4. Implémenter la **reconstruction MOC** : générer `07_Hermes/memory-index.md` avec wikilinks groupés par catégorie + Obsidian Base query embedded
5. Définir les catégories de mémoire pour Mathieu (photo, dev-swift, product, hermes-config, décisions-archi)
6. Tester la consolidation sur un corpus de 20+ notes avec doublons intentionnels

## Critères d'acceptation
- [ ] La capture écrit une note correctement formattée dans `00_INBOX` en < 3s
- [ ] La distillation enrichit le frontmatter et déplace la note dans la bonne section PARA
- [ ] La consolidation REM détecte et merge ≥ 80% des doublons évidents sur le corpus de test
- [ ] Le MOC reconstruit liste toutes les notes actives avec les bons wikilinks
- [ ] Le cron weekly fonctionne sans intervention et le log est lisible dans le vault

## Pièges
- Ne pas écraser les notes manuelles de Mathieu : la consolidation doit être additive/archivante, jamais destructive sur les notes sans flag `hermes-managed: true`
- La détection de doublons par LLM est coûteuse à grande échelle — utiliser TF-IDF local d'abord, LLM uniquement pour la décision finale de merge
- Les wikilinks Obsidian sont sensibles à la casse et aux espaces — normaliser les slugs avant génération
- La structure PARA de `mdr-vault` peut évoluer — la skill doit lire la config PARA depuis `07_Hermes/vault-config.md` plutôt que hardcoder les chemins
- Distinguer la mémoire Hermes (`07_Hermes/`) de la mémoire personnelle Mathieu (`03_RESSOURCES/`) : deux niveaux de capture avec des règles de rétention différentes
