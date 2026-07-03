---
title: W2 — Verify (65) dans la cascade sentinel pre-push (spec↔code bloquant hors-prompt)
type: task
status: done
assigned: bruce
description: Câbler verify (65) dans la cascade pre-push du sentinel afin que la conformité spec↔code (l'axe anti-entropie) devienne réellement bloquante au niveau harness, et pas seulement une instruction prompt de task-runner/bruce que l'agent peut ignorer ou override.
created: 2026-07-01
edited: 2026-07-04
links:
  - "[[2026-07-01-milestone-anti-entropy-gates]]"
  - "[[2026-07-01-FEAT-sentinel-mode-gate]]"
priority: high
effort: M
tags: [ulk, hooks, sentinel, verify, anti-entropy]
---

# W2 — Verify dans la cascade pre-push

**ANTI-ENTROPY-W2** · [P1] · dépend de W1 (`mode: gate`)

## Problème

Les gates verify (65) existent (task-runner 3.1.5 bloque `wip→done`, bruce 5.0 bloque les
audits) mais sont **prompt-level** : c'est l'agent qui décide de suivre son propre prompt,
avec un override à chaque étape. À l'inverse, `sentinel.sh` est un **vrai hook harness** qui
peut bloquer un `git push`… mais sa cascade est `xavier`+`ed209` (contexte/sécu) — **verify
n'y est jamais**. Résultat : le seul rempart hors-prompt ne garde pas l'entropie produit.

## Quoi faire

### 1. Ajouter verify à la cascade pre-push (opt-in)

Étendre la cascade pre-push de `xavier → ed209` à `xavier → ed209 → verify` **quand** le
projet est en mode faru **et** qu'au moins une carte est touchée par le diff staged. Réutiliser
la détection de cartes touchées déjà écrite dans 2b3 Phase 4.7.1.

### 2. Bloquant seulement en `mode: gate` + CRITICAL

- `mode: log`/`remind` : verify tourne, informe, **ne bloque pas** le push (flux rapide intact).
- `mode: gate` (W1) : un finding **CRITICAL** de verify manque de preuve `pass` → push bloqué,
  message listant les cartes en dérive + `docs/audits/verify-<slug>.md`.

### 3. Périmètre restreint (KISS, règle #4)

Ne déclencher que si des cartes faru sont réellement impactées. Aucune carte touchée →
verify skip, log `⏭️`. Pas de verify sur un push de doc/config. Pas de nouveau flag : réutiliser
`.ulk/config.json` (`sentinel.mode`) et le mode doc (`faru`).

## Fichiers concernés

| Fichier | Action |
|---|---|
| `framework/tools/hooks/sentinel.sh` | Cascade pre-push += `verify` si faru + cartes touchées |
| `framework/agents/_shared/sentinel-protocol.md` | Documenter la cascade étendue + condition faru |
| `framework/agents/_shared/verify-protocol.md` | Noter le point d'entrée hook (preuve `pass` émise) |
| `framework/agents/session/65-verify.md` | Émettre la ligne de preuve `sentinel-log.jsonl` en fin de run |

## Critères de done

- [x] Cascade pre-push inclut verify uniquement en mode faru + cartes touchées
- [x] `mode: log`/`remind` : verify informe sans bloquer (flux rapide intact)
- [x] `mode: gate` + CRITICAL sans preuve `pass` → push bloqué, message pédagogique
- [x] Aucune carte touchée → skip silencieux (`⏭️`), pas de faux positif sur push doc/config
- [x] verify émet sa preuve dans `sentinel-log.jsonl` (contrat W1)
- [x] Golden test verify inchangé + test hook cascade étendue
- [x] Documenté dans sentinel-protocol.md + verify-protocol.md

## Implémentation (2026-07-04) · dépend de W1

| Surface | Changement |
|---|---|
| `framework/tools/hooks/sentinel.sh` | `_pushed_cards()` (staged + range `@{u}..HEAD` avec fallback `origin/HEAD`/`origin/main`/`master`) → `cascade += ["verify"]` si faru + carte poussée ; message + log tracent les cartes ; détection **fail-open** |
| `framework/agents/session/65-verify.md` | § *Preuve Sentinel* : émission `pass`/`fail` (exit 0/1) en fin de run, trigger `pre-push` |
| `framework/agents/_shared/sentinel-protocol.md` | § *Extension verify (W2)* dans la cascade pre-push (conditions faru + cartes) |
| `framework/agents/_shared/verify-protocol.md` | Ligne câblage `sentinel.sh` + encadré prompt-level vs harness-level + évolution v1.2 |
| `framework/tests/sentinel-hook.test.mjs` | +7 tests W2 : gate exige verify, verify pass débloque, skip sans carte, non-faru, remind, **carte committée (range)**, **premier push branche neuve (fallback)**, fail-open |

Vérification : `node --test framework/tests/sentinel-hook.test.mjs` → 24/24 · suite globale 853/853.

### Durcissements issus du gate review (feature-dev:code-reviewer)

2 findings réels (liés), corrigés :

1. **Premier push d'une branche neuve non couvert** — `@{u}..HEAD` échoue sans upstream
   (cas d'usage courant : task-runner crée une branche, commit un CARD.md, premier push).
   `_push_range()` ajoute un fallback `origin/HEAD` → `origin/main`/`origin/master`.
2. **Tests n'exerçaient que le chemin `--cached`** (fausse confiance sur le range) — ajout de
   deux tests avec repo git réel + remote bare : carte **committée** (range `@{u}..HEAD`) et
   **premier push branche neuve** (fallback). Prouvent le correctif #1.
