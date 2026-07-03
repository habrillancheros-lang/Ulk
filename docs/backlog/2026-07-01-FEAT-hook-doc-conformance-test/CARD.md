---
title: W3 — Test de conformité doc↔code des hooks (anti-entropie interne)
type: task
status: done
assigned: robocop
description: Ajouter un test qui parse les modes/options documentés dans les protocoles _shared/ des hooks (sentinel d'abord) et échoue si le code du hook ne les implémente pas — aurait attrapé automatiquement la divergence mode:gate documenté mais absent. Applique la philosophie de verify (65) à l'outillage de ulk lui-même.
created: 2026-07-01
edited: 2026-07-04
links:
  - "[[2026-07-01-milestone-anti-entropy-gates]]"
priority: medium
effort: M
tags: [ulk, hooks, test, anti-entropy, dogfooding, conformance]
---

# W3 — Test de conformité doc↔code des hooks

**ANTI-ENTROPY-W3** · [P2] · le garde structurel qui empêche la récidive

## Problème

L'entropie interne de ulk = **divergence silencieuse doc↔code**. Cas concret trouvé le
2026-07-01 : `sentinel-protocol.md:118` documente un `mode: gate` que `sentinel.sh`
n'implémente pas. Aucun test ne l'a détecté parce que la doc et le code vivent sans lien
vérifié. C'est *exactement* le mal du post de Marc Tallec appliqué à ulk : une option qui
existe sur le papier mais pas dans la réalité.

verify (65) vérifie déjà spec↔code pour les projets **utilisateurs**. Rien ne le fait pour
l'**outillage ulk**. W3 comble ce trou : *ulk se vérifie lui-même* (dogfooding).

## Quoi faire

### 1. Extraire les modes/options documentés

Parser les protocoles de hooks (`sentinel-protocol.md` en premier) pour en extraire la liste
des modes déclarés (`log`, `remind`, `gate`, `off`) et options de config (`cleared_ttl_seconds`,
`log_file`…). Format léger : un bloc balisé ou la table Markdown existante.

### 2. Vérifier l'implémentation

Pour chaque mode/option documenté, asserter qu'il est réellement branché dans le hook
(`sentinel.sh`) — présence d'une branche de décision distincte, pas juste une mention en
commentaire. Inversement, signaler tout mode implémenté mais non documenté (dérive dans
l'autre sens).

### 3. Câbler dans la CI

Ajouter au harnais de test existant (`framework/tests/*.mjs` ou `go test` selon le langage
le plus naturel) et exécuter dans la CI. Échec = build rouge, message `file:line` nommant le
mode divergent.

### 4. Généraliser (léger)

Concevoir le test paramétré par (protocole, hook) pour couvrir ensuite `refusal-scope`,
`update-check`, etc. sans réécrire la logique. Ne pas sur-généraliser (règle KISS #4) : commencer
par sentinel, un seul couple.

## Fichiers concernés

| Fichier | Action |
|---|---|
| `framework/tests/hooks-conformance.test.mjs` (nouveau) | Test doc↔code, sentinel d'abord |
| `framework/agents/_shared/sentinel-protocol.md` | Rendre les modes machine-parsables (table balisée) |
| CI workflow (`.github/workflows/*`) | Exécuter le test de conformité |

## Critères de done

- [x] Test qui échoue si un mode documenté n'est pas implémenté (rejoue `mode: gate` pré-W1 → rouge)
- [x] Test qui signale un mode implémenté mais non documenté (dérive inverse)
- [x] Message d'échec cité `file:line`, actionnable
- [x] Branché dans la CI (build rouge sur divergence)
- [x] Paramétrable (protocole, hook) pour extension future — sans sur-ingénierie
- [x] Vert une fois W1 mergé (`mode: gate` implémenté)

## Implémentation (2026-07-04) · clôt l'epic

| Surface | Changement |
|---|---|
| `framework/tests/hooks-conformance.test.mjs` (nouveau) | Parseurs purs `parseContracts` / `implementedModes` / `checkConformance` + test réel sur sentinel + **4 méta-tests** (mode manquant, mode non documenté, commentaire ignoré, affectation ≠ branche) |
| `framework/agents/_shared/sentinel-protocol.md` | Bloc `<!-- ulk:hook-contract -->` machine-lisible (source de vérité des modes) |
| `scripts/hooks/pre-push` | CI : `hooks-conformance` + `sentinel-hook` (W1/W2, non câblés jusqu'ici) ajoutés au gate |

Mécanisme : un protocole déclare `<!-- ulk:hook-contract / hook: … / modes: … -->` ; le test
extrait les modes documentés et vérifie que **chaque mode a une branche `mode == "x"`** (ou est
le défaut) dans le hook, et qu'aucun mode implémenté n'est absent de la doc. Paramétrable :
ajouter un bloc-contrat à un autre protocole suffit (refusal-scope, update-check…).

Vérification : `node --test framework/tests/hooks-conformance.test.mjs` → 6/6 · suite globale 866/866.

### Durcissement issu du gate review (feature-dev:code-reviewer)

1 finding réel : le regex `==?` **confondait affectation et branche** — `remind` ne « comptait »
que via sa ligne de défaut, pas via une vraie branche. Séparation en `branches` (via `==`) +
`dflt` (1ʳᵉ affectation littérale) ; un méta-test prouve désormais qu'une réaffectation `mode = "gate"`
ne simule pas une branche. Le `off` reste validé par le test réel (supprimer sa branche → rouge).
