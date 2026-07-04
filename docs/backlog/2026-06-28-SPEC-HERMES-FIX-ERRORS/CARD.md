---
title: "Fix-Errors — adaptation de robocop (11)"
type: spec
status: todo
issue: 242
assigned: Mathieu Drouet
description: Skill Hermes qui lit un rapport d'erreurs (runtime, compilation, tests, lint, CI) et applique les corrections. Modèle sonnet/opus, jugement ouvert. GAP #3 de la transposition.
created: 2026-06-28
edited: 2026-06-28
links:
  - docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md
  - docs/research/transposition-ulk-hermes-2026-06-28.md
priority: high
effort: M
tags: [hermes, ulk, transposition, skill, fix, debug, errors]
---

# Fix-Errors — adaptation de robocop (11)

**Épic** : [Adaptation ULK → Hermes](docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md) · **Priorité** : P1
**Source ULK** : robocop (11) · **Cible Hermes** : skill `fix-errors` (`skills/software-development/fix-errors/SKILL.md`)

Robocop est l'agent de réparation d'ULK : il lit logs CI, traces de crash, sorties de lint ou résultats de tests, isole la cause racine et applique le correctif minimal. C'est le GAP #3 identifié dans la transposition : aucune skill Hermes existante ne couvre ce cycle "lire erreur → localiser → corriger → vérifier". Essentiel pour Mathieu qui gère un VPS Hostinger (Docker, Swift builds, CI).

## Ce qui se transpose proprement
- Ingestion d'un rapport d'erreur brut (stdin, fichier log, output CI collé) → extraction du message d'erreur et du contexte fichier:ligne
- Stratégie de fix en 3 passes : isoler → corriger minimal → vérifier (pas de réécriture globale)
- Support multi-type : compilation Swift/Go, runtime Node, tests vitest/XCTest, lint Biome/SwiftLint, CI GitHub Actions
- Sortie : diff + explication courte + commande de vérification

## Adaptation Hermes
Esquisse du `SKILL.md` :
```yaml
---
name: fix-errors
description: "Lit un rapport d'erreurs (compilation, runtime, tests, lint, CI) et applique le correctif minimal avec vérification."
version: 1.0.0
platforms: [linux, macos]
metadata:
  hermes:
    tags: [fix, debug, errors, ci, lint, runtime, compilation]
    related_skills: [diagnostic, project-audit, vps-pipeline]
---
```
- **delegate_task** : oui — peut déléguer à `diagnostic` pour pré-classifier l'erreur avant de corriger
- **cron** : non — déclenchement réactif uniquement (sur erreur détectée)
- **Vault** : écrit optionnellement un log dans `07_Hermes/fix-log.md` (date, fichier:ligne, type d'erreur, résolution) pour historique
- **Modèle conseillé** : sonnet par défaut, opus si l'erreur est ambiguë ou implique un refactoring — la skill doit détecter la complexité et escalader

## Étapes
1. Écrire `skills/software-development/fix-errors/SKILL.md`
2. Définir le prompt d'extraction : parse le rapport d'erreur → `{type, file, line, message, context}`
3. Implémenter les 3 passes (isoler / corriger / vérifier) avec escalade sonnet→opus si incertitude > seuil
4. Ajouter support CI : lire les logs GitHub Actions depuis le vault (`07_Hermes/ci/`) ou stdin
5. Brancher le log vault (`07_Hermes/fix-log.md`)
6. Tester sur 5 types d'erreurs réels (Swift build, Biome lint, vitest fail, Docker compose, Go test)

## Critères d'acceptation
- [ ] La skill parse correctement les formats d'erreur Swift, Go, Node/vitest, Biome, Docker
- [ ] Le correctif appliqué est minimal (pas de réécriture de fichier entier)
- [ ] La commande de vérification est exécutable et retourne un exit code exploitable
- [ ] L'escalade sonnet→opus est déclenchée automatiquement sur les erreurs ambiguës
- [ ] Le log vault est écrit sans doublon (idempotent si même erreur relancée)
- [ ] Couvre le GAP #3 : aucune régression sur les cas déjà couverts par `vps-pipeline`

## Pièges
- Robocop ULK a accès à l'historique git pour contextualiser le bug — Hermes doit simuler ça via le vault (`04_DEV/<projet>/`) ou le passer en contexte explicite
- Ne pas confondre erreur de compilation et erreur de logique : la skill doit refuser de "corriger" ce qui ressemble à un choix délibéré et demander confirmation
- Les logs CI compressés (RTK, context-mode) nécessitent un décompresseur en amont — documenter ce prérequis
