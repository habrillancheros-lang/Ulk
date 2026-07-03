---
title: W1 — Sentinel mode:gate (infalsifiable, proof-of-work)
type: task
status: todo
assigned: robocop
description: Implémenter dans sentinel.sh le mode:gate déjà documenté (sentinel-protocol.md:118) mais absent du code — le flag .ulk/sentinel-cleared seul ne suffit plus ; exiger une entrée fraîche dans sentinel-log.jsonl prouvant que la cascade a réellement tourné.
created: 2026-07-01
edited: 2026-07-01
links:
  - "[[2026-07-01-milestone-anti-entropy-gates]]"
priority: high
effort: M
tags: [ulk, hooks, sentinel, anti-entropy, security]
---

# W1 — Sentinel `mode: gate` (infalsifiable)

**ANTI-ENTROPY-W1** · [P1]

## Problème

`sentinel-protocol.md:118` documente trois modes :

| Mode | Comportement documenté |
|---|---|
| `log` | log + laisse passer |
| `remind` | bloque + instructions (défaut) |
| `gate` | **bloque ; le flag seul ne suffit pas — exige une entrée dans `sentinel-log.jsonl` prouvant que les checks ont tourné** |

Mais `sentinel.sh:168` décide `if cleared or bypass_reason or mode == "log": allow`. Le
flag `.ulk/sentinel-cleared` (que **le même agent** crée par `touch`) suffit quel que soit
le mode. `gate` se comporte comme `remind` → le mode conçu pour être tamper-evident n'existe
pas. Divergence doc↔code, et gate = théâtre (règle anti-entropie #2 du milestone).

## Quoi faire

### 1. Implémenter la sémantique `gate` dans `sentinel.sh`

Quand `mode == "gate"`, le flag `cleared` **ne suffit pas seul**. Autoriser le passage
uniquement si `sentinel-log.jsonl` contient, pour **chaque agent de la cascade**
(`xavier`+`ed209` en pre-push, `picsou`+`ed209` en pre-deploy), une entrée :

- fraîche (`ts` dans la fenêtre `cleared_ttl_seconds`, défaut 1800),
- avec un verdict de succès explicite (ex. `{"agent":"ed209","result":"pass",...}`).

Sinon → bloquer avec un message expliquant *quel* check manque (pas juste « refusé »).

### 2. Émission des preuves par les agents

Définir le contrat minimal : xavier/ed209/picsou écrivent une ligne de preuve dans
`sentinel-log.jsonl` en fin de run (agent, result pass|fail, ts, trigger). Documenter le
schéma dans `sentinel-protocol.md`.

### 3. Fail-safe préservé

Toute erreur de parsing / fichier absent → `exit 0` (comportement actuel, ligne 204). Le
durcissement ne doit jamais casser un push en cas de bug du hook.

### 4. Bypass conservés mais tracés

`SENTINEL_BYPASS=1`, `[BYPASS: raison]`, `sentinel_mode: off` restent valides et **loggés**
(règle : l'échappatoire est explicite et auditable, jamais silencieuse).

## Fichiers concernés

| Fichier | Action |
|---|---|
| `framework/tools/hooks/sentinel.sh` | Brancher `mode == "gate"` : proof-of-work au lieu du flag seul |
| `framework/agents/_shared/sentinel-protocol.md` | Schéma des lignes de preuve + clarifier gate vs remind |
| `framework/agents/audit/52-ed209.md` | Émettre la ligne de preuve en fin de `mode=quick` |
| `framework/agents/session/*xavier*`, `*picsou*` | Idem preuve de fin de run |

## Critères de done

- [ ] `mode: gate` : le flag `.ulk/sentinel-cleared` seul ne débloque plus (test)
- [ ] Passage autorisé uniquement si preuve fraîche + `pass` pour chaque agent de la cascade
- [ ] Message de blocage nomme le check manquant (pédagogique, cf. base-rules.md)
- [ ] Fail-safe : erreur/hook cassé → `exit 0`, jamais de push bloqué par bug
- [ ] `remind` et `log` inchangés (non-régression)
- [ ] Bypass toujours loggés dans `sentinel-log.jsonl`
- [ ] Test hook (python/bash) couvrant gate pass / gate block / fail-safe
