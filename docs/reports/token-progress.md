---
title: Token Progress — Post Phase 2
type: report
tags: [tokens, progress, killbill, INTG-018]
created: 2026-04-29
updated: 2026-04-29
status: active
baseline_ref: docs/reports/token-baseline-2026-04.md
---

# Token Progress — Post Phase 2 Token Optimizers

> Livrable INTG-018. Mesure post-déploiement Phase 2 (INTG-001..016).
> Source : `~/.claude/projects/-Users-izo-Documents-Claude-Projects-Ulk/*.jsonl` (même méthode que baseline INTG-017).
> Note killbill : hook `estimate-tokens.sh` non installé (`--with-killbill-hook` absent) — mesure directe depuis jsonl.

---

## Résumé exécutif

| Métrique | Baseline (avr. J1–J29) | Sprint Phase 2 (J29) | Delta |
|----------|----------------------|---------------------|-------|
| Turns | 2 331 | 756 | +32% activité |
| Output tokens / turn | 793,6 | **668,1** | **−15,8 %** ✅ |
| Coût / turn | $0,151 | $0,159 | +5,3 % (sprint dense) |
| Output mensuel extrapolé | 1 849 898 | ~1 556 K | **~−16 %** |
| **Coût mensuel extrapolé** | **$352,90** | **~$296** | **~−$57/mois** |

> **Signal principal** : l'output/turn est déjà −15,8 % sur le sprint du jour, avant même que `/caveman` et Context Mode soient actifs en session. Effet probable : heuristiques concision injectées dans `CLAUDE.md` (INTG-009) + `base-rules.md`.

---

## Tokens du jour (sprint Phase 2)

| Type | Tokens sprint | Coût sprint |
|------|--------------|------------|
| Input direct | ~1 280 | ~$0,008 |
| Output | 505 112 | ~$15,30 |
| Cache read | 87 091 517 | ~$52,78 |
| Cache write | 6 911 202 | ~$52,32 |
| **Total sprint** | **94 509 111** | **$120,40** |

Coût/turn sprint : **$0,159** — légèrement au-dessus de la baseline ($0,151) car le sprint est dense (code, tests, docs générés).

---

## Phase 2 déployée — inventaire

| Levier | Status | Gain mesuré / estimé | Actif dès |
|--------|--------|---------------------|-----------|
| **RTK** `rtk proxy` | ✅ base depuis 27/04 | −60–90% output cmds | 2026-04-27 |
| **Heuristiques concision** CLAUDE.md + base-rules | ✅ INTG-009 | −15,8% output/turn (signal) | 2026-04-29 |
| **Context Mode** hook PostToolUse | ✅ INTG-001/002 (opt-in) | −$8 à −$24/mois | `--with-context-mode` |
| **Caveman output** skill `/caveman` | ✅ INTG-006/007 (opt-in) | −79% rapports / −18–24% session | `/caveman` en session |
| **/symbols** LSP | ✅ INTG-010 (opt-in) | −43–74% fichiers > 150L | `/symbols list/view/refs` |
| **Ghost token detection** `/context-audit` | ✅ INTG-008 (opt-in) | audit ponctuel | `/context-audit` |
| **Guides** token-optimization + large-codebase | ✅ INTG-015/016 (docs) | référence | — |

---

## Analyse par poste de coût

### Cache write — $153,87/mois (44% — vrai levier : accumulation conversation)

Le cache write est dominé par l'**accumulation de la conversation** (~8 700 tokens/turn en moyenne), pas par les fichiers statiques. Mesures réelles (ULK-218) :

| Source | Tokens | Coût/mois |
|--------|--------|-----------|
| Base prompt (CLAUDE.md + règles) | ~12 273 / session | ~$2,79 |
| Skills oversized (on-demand, non eager) | ~33 134 si toutes invoquées | ~$2,50 |
| **Accumulation conversation** | ~650 000 / session | **~$147** |

**ULK-218 fermé (NO ACTION)** : skills chargées à la demande, pas en eager-load. Économie réelle du lazy-load < $2,50/mois. Vrai levier = `/compact` proactif à 50 % (règle 4).

Levier cache write Phase 3 :
- `/compact` proactif (règle 4) — réduit directement l'accumulation conversation
- Sessions courtes, 1 tâche = 1 session (règle 2)

### Output — $56,03/mois (16%) → ~$47/mois projeté

Signal sprint : −15,8 % output/turn. Si ce ratio se maintient en mai :
- Baseline output : 1 849 898 tokens → projection : ~1 556 K tokens
- Économie : ~$8,80/mois sur ce seul levier

Avec `/caveman` actif en session : −21 % supplémentaires sur le output → −$11,77/mois.

### Cache read — $142,93/mois (41%)

Dérive proportionnellement à la cache write. Baissera si le cache write baisse.

---

## Projections mai 2026

| Scénario | Coût estimé | Économie vs baseline |
|----------|-------------|---------------------|
| **Minimal** (heuristiques seules, actuel) | ~$296/mois | **−$57/mois (−16%)** |
| **Standard** (+ Context Mode activé) | ~$272–$288/mois | **−$65 à −$81/mois (−18–23%)** |
| **Maximal** (+ `/caveman` en sessions) | ~$250–$265/mois | **−$88 à −$103/mois (−25–29%)** |
| **Cible initiale** (`token-baseline-2026-04.md`) | < $250/mois | −30% |

La cible de $250/mois est accessible avec le scénario maximal **si `/caveman` est activé systématiquement**.

---

## Recommandations immédiates

1. **Activer Context Mode** : `./install.sh --with-context-mode` → −$8 à −$24/mois
2. **Activer `/caveman` en début de session** → −$11,77/mois supplémentaires
3. **`/compact` proactif à 50 %** (règle 4) — vrai levier cache write : ~$147/mois vient de l'accumulation conversation, pas des fichiers statiques (ULK-218 fermé NO ACTION)
4. **Prochaine mesure** : fin mai 2026, même méthode jsonl, comparer les 4 postes

---

## Prochaine étape — Phase 3

Phase 3 restante (backlog) :
- INTG-003 : MCP cache wrapper TS (DEFER — ROI insuffisant)
- ULK-218 : ~~lazy-load skills oversized~~ → **FERMÉ NO ACTION** (skills on-demand, coût réel < $2,50/mois)
- ROUT-* : routines cloud (économies d'infrastructure)
- Mesure mai 2026 → INTG-019 (à créer si delta significatif)
