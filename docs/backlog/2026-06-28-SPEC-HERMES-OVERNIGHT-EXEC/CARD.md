---
title: "overnight-exec — adaptation de thor (74) + loki (75)"
type: spec
status: todo
issue: 275
assigned: Mathieu Drouet
description: Skill Hermes d'exécution ou d'exploration autonome de nuit — mode exec (brief→livrable via delegate_task) ou mode dream (exploration→cards backlog). Mappe directement sur delegate_task + cron, combinaison la plus naturelle pour Hermes.
created: 2026-06-28
edited: 2026-06-28
links:
  - docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md
  - docs/research/transposition-ulk-hermes-2026-06-28.md
priority: medium
effort: M
tags: [hermes, ulk, transposition, skill, overnight, delegate, cron, autonomous]
---

# overnight-exec — adaptation de thor (74) + loki (75)

**Épic** : [Adaptation ULK → Hermes](docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md) · **Priorité** : P2
**Source ULK** : thor (74, exécution overnight brief→PR) + loki (75, exploration overnight→backlog) · **Cible Hermes** : skill `overnight-exec` (`skills/autonomous-ai-agents/overnight-exec/SKILL.md`)

thor exécute un brief complet de nuit (découpe→parallélise→livre un PR prêt). loki explore un domaine de nuit et génère des cards backlog. Dans Hermes, les deux modes convergent vers le même pattern : `cron` déclenche la skill la nuit, `delegate_task` parallélise les sous-tâches, le vault reçoit le livrable (PR summary ou cards). C'est la combinaison `cron + delegate_task` la plus naturelle du catalogue.

## Ce qui se transpose proprement
- Pipeline overnight déclenché à heure fixe → `cron`
- Découpe en sous-tâches parallèles (thor) → `delegate_task` avec ≥2 workers
- Exploration multi-axes en parallèle (loki) → `delegate_task` avec axes différents
- Résultat déposé dans le vault → notes backlog ou livrable structuré

## Adaptation Hermes
Esquisse du `SKILL.md` :
```yaml
---
name: overnight-exec
description: "Exécution ou exploration autonome de nuit. Mode exec : brief → découpe → delegate_task parallèle → livrable dans le vault. Mode dream : domaine → exploration multi-axes → cards backlog dans le vault. Déclenché par cron."
version: 1.0.0
platforms: [linux, macos]
metadata:
  hermes:
    tags: [overnight, autonomous, delegate, cron, backlog, exec, dream]
    related_skills: [adversarial-review, engineering-advisor]
---
```
- **delegate_task** : OUI — cœur des deux modes. Mode `exec` : sous-tâches par composant du brief (ex. : `backend-impl` + `frontend-impl` + `tests`). Mode `dream` : sous-tâches par axe d'exploration (ex. : `market-signals` + `tech-trends` + `user-pain-points`).
- **cron** : OUI — déclenchement nocturne configuré à l'activation (ex. : `0 2 * * *` pour 2h du matin). Input brief/domaine lu depuis le vault.
- **Vault** : OUI (lecture + écriture) — lire `overnight-queue.md` (brief ou domaine à explorer) ; écrire le livrable dans `overnight-results/YYYY-MM-DD-<mode>.md` + créer les cards backlog en mode `dream`
- **Modèle conseillé** : sonnet — sessions longues et non supervisées ; opus uniquement si le brief exige une architecture complexe et que le coût est acceptable la nuit

## Étapes
1. Créer `skills/autonomous-ai-agents/overnight-exec/SKILL.md`
2. Définir le format `overnight-queue.md` : frontmatter `mode: exec|dream`, `brief:` (exec) ou `domain:` (dream), `axes:` (dream, optionnel), `due:` (date de livraison souhaitée)
3. Section DISPATCH : lire la queue, choisir le mode, valider que l'input est complet avant de lancer
4. Mode `exec` : décomposer le brief en ≥2 sous-tâches indépendantes → `delegate_task` → assembler les outputs → écrire `overnight-results/`
5. Mode `dream` : définir 3-5 axes d'exploration → `delegate_task` → agréger → générer cards backlog au format CARD.md dans `docs/backlog/`
6. Section REPORT : résumé exécutif déposé dans le vault + notification (si Hermes supporte les hooks de fin de cron)
7. Configurer `cron` à `0 2 * * *` par défaut, paramétrable dans la queue
8. Tester : mode `exec` sur un brief technique simple, mode `dream` sur un domaine produit

## Critères d'acceptation
- [ ] `cron` déclenche la skill sans intervention manuelle
- [ ] `delegate_task` lance ≥2 sous-tâches en parallèle dans les deux modes
- [ ] Mode `exec` : livrable structuré et utilisable dans `overnight-results/`
- [ ] Mode `dream` : ≥3 cards backlog CARD.md valides créées dans `docs/backlog/`
- [ ] La skill vérifie que `overnight-queue.md` existe et est valide AVANT de lancer les sous-tâches (fail fast)
- [ ] Résumé exécutif lisible en < 2 min le lendemain matin

## Pièges
- La queue doit être validée en amont : un brief vague ou un domaine trop large bloque tout le pipeline overnight. Ajouter une étape de validation explicite (DISPATCH) avant `delegate_task`.
- Mode `dream` génère potentiellement beaucoup de cards — limiter à 5 cards max par run, priorisées par impact estimé
- `cron` + `delegate_task` : s'assurer que les sous-tâches ont un timeout raisonnable (≤30 min chacune) pour ne pas bloquer le cron suivant
- Distinction thor/loki doit rester visible dans les logs du vault : tagger le résultat avec `mode: exec` ou `mode: dream` pour les retrouver facilement
