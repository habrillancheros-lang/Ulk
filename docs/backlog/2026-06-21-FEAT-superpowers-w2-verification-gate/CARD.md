---
title: W2 — Verification gate anti-auto-mensonge
type: task
status: done
assigned: task-runner
description: Ajouter une "Verification Gate" dans base-rules.md (aucun claim de succès sans sortie de commande fraîche dans le même message), inspirée du skill verification-before-completion de Superpowers — 0 token, fiabilité immédiate
created: 2026-06-21
edited: 2026-06-21
links:
  - "[[2026-06-21-milestone-superpowers-import]]"
  - "[[2026-06-21-FEAT-superpowers-w1-tdd-protocol]]"
priority: high
effort: S
tags: [ulk, agents, base-rules, verification, honesty, discipline]
---

# W2 — Verification gate anti-auto-mensonge

**SUPERPOWERS-W2** · [P0] · Tier 1

Un agent ulk peut déclarer « ✅ terminé » sans preuve fraîche. Superpowers a un skill
entier dédié : *« Claiming work is complete without verification is dishonesty »*.

## Pourquoi

Honnêteté = valeur cœur. Coût ~0 token, gros effet sur la fiabilité et la confiance.
Loi Superpowers : `NO COMPLETION CLAIMS WITHOUT FRESH VERIFICATION EVIDENCE`.

## Quoi faire

### 1. Ajouter une section « Verification Gate » dans `base-rules.md`

`framework/agents/_shared/base-rules.md` — section concise :

- **Gate function** : avant tout claim de succès/complétion →
  1. IDENTIFY la commande qui prouve le claim
  2. RUN (complète, fraîche, dans CE message)
  3. READ la sortie + exit code + nombre d'échecs
  4. VERIFY que la sortie confirme
  5. *only then* énoncer le claim **avec** la preuve
- **Red Flags** (table courte) : « should », « probably », « seems to », « Great! »,
  « Done! » sans preuve, faire confiance au rapport d'un sous-agent sans vérifier le diff.
- **Portée** : phrases exactes, paraphrases, *implications* de succès — avant commit / PR /
  passage à la tâche suivante / délégation.

### 2. Renvois depuis les agents concernés

S'assurer que 2b3 (08), robocop (11), task-runner (04) et verify (65) héritent ou
référencent la règle (ils `extends:` déjà `base-rules.md` — vérifier que c'est le cas).

## Fichiers concernés

| Fichier | Action |
|---|---|
| `framework/agents/_shared/base-rules.md` | **Ajouter** section « Verification Gate » + table Red Flags |
| `framework/agents/session/08-2b3.md` | Vérifier l'héritage `base-rules.md` (sinon ajouter renvoi) |

## Critères de done

- [x] Section « Verification Gate » + gate function 5 étapes dans `base-rules.md`
- [x] Table de Red Flags (mots interdits sans preuve)
- [x] Portée explicite (paraphrases + implications, pas seulement phrases exactes)
- [x] 2b3 / robocop / task-runner / verify couverts (héritage `base-rules.md` confirmé)
- [x] Reste dans le budget (section concise, pas de duplication)

## Note

À implémenter dans la même PR que W1 et [[2026-06-21-FEAT-superpowers-w3-review-anti-self-grading]].
