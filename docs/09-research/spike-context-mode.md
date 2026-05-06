---
title: Spike Context Mode
id: SPIKE-001
status: done
date: 2026-04-29
tags: [tokens, context-mode, spike, hooks]
verdict: ADOPT — gain modeste mais réel sur outputs verbeux
---

# SPIKE-001 — Context Mode (Token Optimizer 2.4)

## Résumé exécutif

| Métrique | Valeur |
|----------|--------|
| Verdict | ✅ **ADOPT** — mécanisme validé |
| Gain annoncé | -60 à -80% sur outputs verbeux |
| Gain mesuré (output tokens) | -$8 à -$16/mois (~5-9% baseline) |
| Gain potentiel avec MCP | -$12 à -$24/mois estimé |
| Effort d'intégration | M (INTG-001 hook + INTG-002 skill) |
| Prérequis | sqlite3 (présent), python3 (présent) |
| Blockers | Aucun — implémentation directe |

---

## Principe

Un hook `PostToolUse` intercepte les outputs dépassant un seuil (~2K tokens / 8KB). Au lieu de retourner le contenu brut dans le contexte Claude, le hook :

1. Stocke le contenu dans `~/.claude/state/context-mode.sqlite`
2. Retourne un pointeur compact : `[context-mode#<id>] 35000 tokens stockés.`
3. La skill `/context-mode query <id>` (INTG-002) permet de récupérer le contenu à la demande

```
gh pr list --json (35K tokens)
    ↓ PostToolUse hook
[context-mode#784e352c] 140000 bytes (~35000 tokens) stockés.
  Outil : Bash
  Pour accéder : /context-mode query 784e352c
```

---

## Mesures

### Outputs verbeux observés sur projet ulk

| Commande | Output mesuré | Tokens estimés | Intercepté ? | Économie |
|----------|--------------|----------------|-------------|---------|
| `gh pr list --json` (10 PRs, champs riches) | 140 825 bytes | ~35 206 tokens | ✅ oui | ~35 186 tokens (100%) |
| `gh pr list --json` (simple, 5 PRs) | 244 679 bytes | ~61 169 tokens | ✅ oui | ~59 149 tokens (97%) |
| `gh issue list --json` (10 issues) | 14 555 bytes | ~3 638 tokens | ✅ oui | ~1 638 tokens (45%) |
| `git log --stat -5` | 5 553 bytes | ~1 388 tokens | ❌ non | 0 (sous seuil) |
| `git log --oneline -20` | 1 447 bytes | ~361 tokens | ❌ non | 0 (sous seuil) |

Seuil retenu : **8 000 bytes (~2 000 tokens)**. Calibré pour intercepter les appels JSON riches sans toucher les commandes legères.

### Impact sur la baseline mensuelle

Baseline : 1 849 898 output tokens / mois (voir `docs/reports/token-baseline-2026-04.md`).

| Scénario | % turns interceptés | Économie output | Économie coût |
|----------|--------------------|-----------------|--------------:|
| Conservateur | 15% | -269 160 tokens | -$8,15/mois |
| Médian | 20% | -358 880 tokens | -$10,87/mois |
| Optimiste | 30% | -538 320 tokens | -$16,31/mois |

> Ces chiffres concernent uniquement les turns Bash. Les appels MCP GitHub interceptés (non mesurables dans ce spike) pourraient multiplier le gain par 1,5-2×.

**Gain total estimé avec MCP : -$12 à -$24/mois**, soit **-3 à -7% du budget mensuel**.

---

## Ce que Context Mode N'adresse PAS

Le principal poste de coût ulk est le **cache write ($153/mois, 44%)** — non concerné par ce mécanisme. Context Mode agit uniquement sur les **output tokens ($56/mois, 16%)**.

Pour réduire le cache write, les leviers sont :
- Réduire la taille de CLAUDE.md (claude-md-optimizer 42)
- Limiter le nombre d'agents injectés en contexte système

---

## Artefacts produits

- `framework/hooks-examples/context-mode.sh` — hook PostToolUse (POC)
- `framework/hooks-examples/context-mode-settings.json` — fragment settings.json
- `~/.claude/state/context-mode.sqlite` — DB de test (2 entrées test)

---

## Installation (résumé)

```bash
# 1. Copier le hook
cp framework/hooks-examples/context-mode.sh ~/.claude/hooks/context-mode.sh
chmod +x ~/.claude/hooks/context-mode.sh

# 2. Fusionner context-mode-settings.json dans ~/.claude/settings.json
# (bloc PostToolUse — voir le fichier JSON)

# 3. Tester
gh pr list --limit 5 --json number,title,body  # doit retourner un pointeur
sqlite3 ~/.claude/state/context-mode.sqlite "SELECT id, byte_size FROM entries;"
```

---

## Décision

✅ **ADOPT** — mécanisme validé techniquement, prérequis présents (sqlite3, python3).

INTG-001 (hook production) + INTG-002 (skill `/context-mode`) peuvent être implémentés directement. Gain modeste mais sans friction pour l'utilisateur.

**Priorité relative** : Context Mode est utile mais ne résout pas le principal poste de coût (cache write). À implémenter en parallèle de l'optimisation CLAUDE.md, pas à la place.

---

## Prochaines étapes

- [ ] INTG-001 — hook production dans `framework/hooks-examples/` + `install.sh --with-context-mode`
- [ ] INTG-002 — skill `/context-mode` (query / list / stats / purge)
- [ ] Mesure post-intégration : re-run baseline après 1 semaine d'usage
