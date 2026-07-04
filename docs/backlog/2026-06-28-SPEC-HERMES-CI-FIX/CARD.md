---
title: "CI Fix — adaptation de ci-guard (54)"
type: spec
status: todo
issue: 272
assigned: Mathieu Drouet
description: Auto-fix des échecs CI GitHub Actions dans Hermes. S'appuie sur la skill github existante pour lire les logs, diagnostiquer, proposer ou appliquer un correctif via delegate_task.
created: 2026-06-28
edited: 2026-06-28
links:
  - docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md
  - docs/research/transposition-ulk-hermes-2026-06-28.md
priority: medium
effort: M
tags: [hermes, ulk, transposition, skill, ci, github, autofix]
---

# CI Fix — adaptation de ci-guard (54)

**Épic** : [Adaptation ULK → Hermes](docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md) · **Priorité** : P2
**Source ULK** : ci-guard (54) · **Cible Hermes** : skill `ci-fix` (`skills/github/ci-fix/SKILL.md`)

ci-guard surveille les pipelines CI dans ULK, détecte les échecs et orchestre robocop (11) pour les corriger. Dans Hermes, la skill `github` existante donne déjà accès aux API GitHub (checks, workflows, logs). `ci-fix` se branche dessus pour former un pipeline complet : polling des runs échoués → extraction du log pertinent → diagnostic → correctif via delegate_task sur les fichiers concernés. GAP #4 identifié : ci-guard est un orchestrateur lourd en ULK ; la transposition Hermes doit rester une skill ciblée, pas un orchestrateur.

## Ce qui se transpose proprement
- Lecture des logs CI via `github` (API `/repos/{owner}/{repo}/actions/runs`)
- Extraction du step échoué + message d'erreur
- Catégorisation d'erreur (lint, test, build, deps) → stratégie de fix adaptée
- Rapport structuré : run_id · step · erreur · action proposée

## Adaptation Hermes
Esquisse du `SKILL.md` :
```yaml
---
name: ci-fix
description: "Détecte les échecs CI GitHub Actions, extrait le log pertinent et applique ou propose un correctif automatique."
version: 1.0.0
platforms: [linux, macos]
metadata:
  hermes:
    tags: [ci, github, autofix, actions, pipeline]
    related_skills: [github, verify-conformance]
---
```
- **delegate_task** : oui — délègue le correctif effectif (édition fichiers) à une sous-tâche isolée après diagnostic
- **cron** : oui — polling optionnel sur les repos configurés (ex. `*/15 * * * *` sur les heures ouvrées)
- **Vault** : écriture — log des runs traités dans `mdr-vault/logs/ci-fix/` pour éviter les doublons et tracer les corrections
- **Modèle conseillé** : sonnet — analyse de logs + génération de correctif nécessite plus que haiku

## Étapes
1. Mapper les appels API GitHub nécessaires (déjà disponibles via skill `github`)
2. Implémenter la détection : runs échoués dans les N dernières heures (paramétrable)
3. Écrire le parser de logs CI (extraction step échoué, message, fichier:ligne si dispo)
4. Catégoriser l'erreur → sélectionner la stratégie de fix (lint auto-fixable, test failure, dep manquante…)
5. Implémenter delegate_task pour le correctif (édition fichier + commit via `github`)
6. Ajouter le cron de polling + log vault
7. Tester sur un repo réel avec un échec CI reproductible

## Critères d'acceptation
- [ ] Détection correcte d'un run échoué via API GitHub
- [ ] Extraction du step et du message d'erreur pertinent
- [ ] Au moins 2 catégories de fix implémentées (lint, dep manquante)
- [ ] delegate_task effectue le commit du correctif sans intervention manuelle
- [ ] Log vault sans doublons (idempotent sur le même run_id)

## Pièges
- ci-guard en ULK orchestre plusieurs agents (robocop, ed209) — ne pas reproduire cette complexité ; rester sur un pipeline linéaire dans Hermes
- Les logs GitHub Actions peuvent être volumineux : extraire uniquement le step échoué, pas le log complet (token cost)
- Gérer le cas "correctif impossible" proprement : log + notification, pas de boucle infinie

---
