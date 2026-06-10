---
title: Audit durabilité du roster (kata récurrent — trigger sortie de modèle)
type: kata
status: done
priority: medium
schedule: "0 9 1 */3 *"
trigger: "model-release + quarterly fallback"
assigned: Mathieu Drouet
created: 2026-06-05
edited: 2026-06-05
source: "Olivier Wulveryck — See, Act, Correct (2026-06-04) — axe amplificateur/compensateur + conditions d'invalidation"
related: 2026-06-05-task-agent-amplifier-audit, framework/agents/_shared/model-policy.md, framework/agents/audit/45-sargeras.md, framework/agents/_shared/routines-protocol.md
description: Kata récurrent qui ré-évalue la durabilité du roster (amplificateur vs compensateur) et retire la dette transitoire arrivée à expiration. Déclenché à chaque sortie de modèle par défaut (événement d'invalidation réel) + filet trimestriel. Transforme l'audit ponctuel en invariant auto-déclenché.
---

# Audit durabilité du roster — kata récurrent

## Pourquoi un kata et pas une tâche

Le risque réel de ulk n'est pas « trop d'agents » à un instant T — c'est que **rien ne suit la dette compensatoire dans le temps**. La carte one-shot `2026-06-05-task-agent-amplifier-audit` établit la baseline ; ce kata la **rejoue automatiquement** pour que le roster s'auto-nettoie au lieu de gonfler.

L'article *See, Act, Correct* insiste : un cadre robuste a des **conditions d'invalidation explicites**. Pour ulk, l'événement d'invalidation n'est pas le calendrier — c'est **« un nouveau modèle est sorti »** (preuve : le passage Opus 4.7→4.8 a déjà rendu obsolète une partie de l'échafaudage d'effort). D'où le double trigger.

## Triggers

| Trigger | Mécanisme | Rôle |
|---------|-----------|------|
| **Sortie de modèle par défaut** | étape obligatoire dans la procédure de bump (`model-policy.md` § gouvernance) | attrape les sauts — le vrai moment où un compensateur meurt |
| **Trimestriel** (`schedule: 0 9 1 */3 *`) | routine cloud (`53`) ou `faru` kata | filet de sécurité — attrape la dérive lente |

## Procédure (à chaque run)

1. **Lire** les `durability:` / `sunset_when:` du `registry.json` (champ ajouté, voir levier 1 ci-dessous).
2. **Évaluer les conditions d'expiration** : pour chaque agent/skill tagué `compensatory`, sa `sunset_when` est-elle atteinte par le modèle courant ?
3. **Re-scorer** les items `mixed` / non tagués apparus depuis le dernier run (delta only — pas de re-audit complet, cf. anti-pattern « complexity trap » : on masque l'historique, on ne le re-synthétise pas).
4. **Produire** `docs/audits/durability-<timestamp>.md` avec verdicts `KEEP` / `WATCH` / `SUNSET-NOW`, en mode comparatif RESOLVED/NEW (comme sargeras).
5. **Proposer** (jamais exécuter sans accord) les retraits/fusions pour les `SUNSET-NOW`.
6. **Si un archivage est exécuté** : propager dans les corps actifs — lancer `node --test framework/tests/archived-refs.test.mjs` (doit passer au vert avant de clore) + appliquer la table d'absorption dans agents/blueprints/bundles/rules. *(Étape ajoutée 2026-06-10 — son absence a produit 140 références mortes lors de l'archivage du 2026-06-09.)*
7. **Bump des pins managed-agents** : à chaque sortie de modèle, mettre à jour les versions pinnées des manifests `managed-agents:` (sargeras, ed209, 2b3, ci-guard, lovecraft) — exception alias-only documentée dans `model-policy.md`.

## Critères d'acceptation (par run)

- [ ] Rapport `docs/audits/durability-<timestamp>.md` généré, comparatif avec le run précédent
- [ ] Tout agent `compensatory` dont la `sunset_when` est atteinte est listé en `SUNSET-NOW` avec proposition concrète
- [ ] Aucun retrait appliqué sans validation humaine (le kata propose, l'humain dispose)
- [ ] `model-policy.md` § « Distribution » à jour si un agent change de classe

## Câblage

- **Host** : sargeras (45) — déjà routine weekly + déjà comparatif d'audits. La durabilité devient son **11e axe** (ou un sous-rapport dédié).
- **Données** : champ `durability` / `sunset_when` du `registry.json` (levier 1).
- **Gate amont** : `.claude/rules/agents-authoring.md` exige une `sunset_when` pour tout nouvel agent `compensatory` (levier 3) → la dette ne peut plus entrer non-tracée.

## Dépendances

- Bloqué par : `2026-06-05-task-agent-amplifier-audit` (baseline + premier remplissage des `durability:`)
- Les 3 leviers d'infra (champ registry, procédure model-bump, gate authoring) sont livrés avec cette carte.

## Changelog

- 2026-06-05 · claude · création du kata depuis l'analyse « comment régler le risque de maintenance du roster »
