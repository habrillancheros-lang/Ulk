---
title: W3 — Review « ne pas faire confiance au rapport »
type: task
status: done
assigned: verify
description: Inscrire dans verify-protocol.md + verify (65) + 2b3 la posture anti auto-notation de Superpowers — le rapport/plan/code sont des allégations non vérifiées, un rationale ne baisse jamais la sévérité d'un finding
created: 2026-06-21
edited: 2026-06-21
links:
  - "[[2026-06-21-milestone-superpowers-import]]"
  - "[[2026-06-21-FEAT-superpowers-w2-verification-gate]]"
priority: high
effort: S
tags: [ulk, agents, verify, code-review, severity, discipline]
---

# W3 — Review « ne pas faire confiance au rapport »

**SUPERPOWERS-W3** · [P0] · Tier 1

ulk fait la review *implicitement* (verify + `/code-review` dans 2b3 §4.5/4.7), sans
poser que les claims ne se notent pas eux-mêmes. Superpowers est explicite :
*« a stated rationale never downgrades a finding's severity »* ·
*« the plan's authorship does not grade its own work; the human decides »*.

## Pourquoi

Un reviewer qui croit le rapport laisse passer les défauts justifiés (« laissé tel quel
par YAGNI », « simple volontairement »). Une ligne de principe, gros effet sur la rigueur.

## Quoi faire

### 1. `framework/agents/_shared/verify-protocol.md`

Ajouter une sous-section « Ne pas faire confiance au rapport » :

- Traiter rapport d'implémenteur / rationale de plan / commentaires de code comme
  **allégations non vérifiées**, jugées contre le diff.
- Un rationale énoncé **ne baisse jamais** la sévérité d'un finding.
- Si le plan/brief mandate explicitement quelque chose que la grille traite comme défaut
  (test qui n'assert rien, duplication verbatim) → c'est un finding `Important`, labellisé
  *plan-mandated* ; l'humain tranche.
- Reconnaître les points forts *avant* de lister les issues (la louange juste rend le
  reste crédible).

### 2. Sévérités bloquantes explicites

Confirmer dans verify (65) et la matrice 3×3 que CRITICAL bloque (déjà câblé task-runner
§3.1.5, bruce §5.0, 2b3 §4.7) et clarifier la calibration Critical / Important / Minor
(reprendre les définitions du `task-reviewer-prompt.md` de Superpowers).

### 3. 2b3 (08)

Phase 4.5/4.7 : le verdict de review ne fait pas confiance aux claims du code/du plan.

## Fichiers concernés

| Fichier | Action |
|---|---|
| `framework/agents/_shared/verify-protocol.md` | **Ajouter** sous-section anti auto-notation + calibration sévérités |
| `framework/agents/verify/65-verify.md` (chemin à confirmer) | Renvoi / héritage |
| `framework/agents/session/08-2b3.md` | Posture review §4.5/4.7 |

## Critères de done

- [x] Sous-section « Ne pas faire confiance au rapport » dans `verify-protocol.md`
- [x] Règle : un rationale ne baisse jamais une sévérité
- [x] Cas *plan-mandated defect* → finding WARNING (Important), humain tranche
- [x] Calibration Critical/Important/Minor clarifiée (mappée CRITICAL/WARNING/SUGGESTION)
- [x] verify (65) hérite verify-protocol.md + 2b3 Phase 4.5 aligné
- [x] Louange-avant-issues documentée

## Note

Trio Tier 1 (W1+W2+W3) → une seule PR.
