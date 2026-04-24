---
title: "Analyse : OpenWolf patterns — Applicabilité à ulk"
type: analysis
category: research
date: 2026-04-20
ref: ULK-109
tags: [openwolf, patterns, analysis]
status: active
---

# Analyse : OpenWolf patterns — Applicabilité à ulk

> Ref: ULK-109 · Issue #86 · Date: 2026-04-20
> Source: [OpenWolf](https://github.com/cytostack/openwolf) (AGPL-3.0 — **ne pas intégrer directement**)

---

## Contexte

OpenWolf est un middleware Claude Code qui revendique ~65% de réduction de tokens via 3 artefacts persistants et 6 hooks Node invisibles. Cette analyse évalue ce qui peut être adapté dans ulk **sans copier de code AGPL**.

## Comparaison avec ulk

| OpenWolf | Ulk équivalent | Gap |
|----------|---------------|-----|
| `anatomy.md` — cartographie fichiers + token estimates | godspeed (00) + `agents/registry.json` | Pas de token estimates par fichier |
| `cerebrum.md` — Do-Not-Repeat list | Knowledge Vault Loop (lovecraft 47) + `MEMORY.md` | Concept similaire, déjà couvert |
| `token-ledger.json` — tracking lifetime | context-audit (55) + `docs/apfel-report.md` | Pas de ledger cumulatif par session |
| `buglog.json` — bug fix memory | memory-protocol (`docs/_memory/`) | Déjà couvert |
| Hooks Node invisibles | Hooks opt-in (`--with-memory-loop`) | Philosophie différente |

**Philosophie** : OpenWolf = middleware invisible automatique. Ulk = agents explicites transactionnels. Ces deux approches ne sont pas incompatibles — seuls les patterns compatibles avec l'approche ulk sont retenus.

---

## Pattern 1 — Token ledger par session

**Effort réel** : S (2h) · **Go/No-Go** : ✅ GO

**Idée** : Étendre `docs/apfel-report.md` avec un bloc agrégé de tokens économisés par session. Cumul : tokens apfel + estimation des read/edit/grep sur la session (chars/4).

**Valeur** : Permet à gandalf et context-audit de scorer plus précisément le gain réel vs le coût d'une session.

**Implémentation** :
```markdown
<!-- Bloc à ajouter à docs/apfel-report.md par 2b3 en Phase 5.7 -->
## Session 2026-04-20
- Apfel invocations : 12 (saved: ~8400 tokens)
- Total read ops : 34 fichiers (~142K chars → ~35500 tokens estimés)
- Net session estimate : ~45K tokens input
```

**Portage ulk** :
- Agent 2b3 (08) Phase 5.7 : ajouter bloc session au `docs/apfel-report.md`
- Godspeed (00) : reporter `estimated_tokens` dans le diagnostic
- Ticket dédié : ULK-140 [P3, effort-S]

---

## Pattern 2 — File-read deduplication via hook (PreToolUse)

**Effort réel** : M (3h) · **Go/No-Go** : ⚠️ NO (pour l'instant)

**Idée** : Hook `PreToolUse` sur Read qui vérifie un cache de session (`~/.claude/state/read-cache.json`) et avertit "fichier déjà lu il y a N tours" avant re-read silencieux.

**Problème** : Claude Code ne supporte pas encore les hooks `PreToolUse` sur le type `Read` de façon fiable en dehors du CLI. L'implémentation serait fragile sur les versions actuelles.

**Révision recommandée** : Réévaluer quand Claude Code expose `PreToolUse` pour tous les types d'outils de manière stable. Laisser en P3 non planifié.

---

## Pattern 3 — Enrichir godspeed avec token estimates

**Effort réel** : S (1-2h) · **Go/No-Go** : ✅ GO

**Idée** : Ajouter un champ `estimated_tokens` (approx. `chars/4`) par fichier dans le rapport godspeed. Permet de prioriser les fichiers coûteux pour l'exploration et de flagger les `CLAUDE.md` > 4000 tokens.

**Implémentation** :
```markdown
<!-- Dans le rapport GODSPEED -->
### Fichiers coûteux détectés
| Fichier | Taille | Tokens estimés | Action |
|---------|--------|----------------|--------|
| docs/spec.md | 26.8K | ~6700 | ⚠️ >4000 tokens |
| CLAUDE.md | 18.2K | ~4550 | ⚠️ >4000 tokens — caveman-compress disponible |
```

**Portage ulk** :
- Godspeed (00) : ajouter section "Fichiers coûteux" si >4000 tokens estimés
- Context-audit (55) : utiliser ces estimates pour le scoring de santé
- Ticket dédié : ULK-141 [P3, effort-S]

---

## Non-retenu

| Artefact | Raison |
|----------|--------|
| Middleware invisible (hooks auto) | Conflit avec `session-practices.md` — ulk préfère les agents explicites |
| Code OpenWolf direct | AGPL-3.0 copyleft fort, incompatible avec bundling ulk |
| `cerebrum.md` / `buglog.json` | Doublons avec Knowledge Vault Loop (lovecraft 47) + `docs/_memory/` |

---

## Tickets créés suite à cette analyse

| ID | Description | Priorité | Effort |
|----|-------------|----------|--------|
| ULK-140 | Token ledger par session dans `docs/apfel-report.md` (2b3 Phase 5.7) | P3 | S |
| ULK-141 | `estimated_tokens` par fichier dans rapport godspeed | P3 | S |

> Pattern 2 (file-read dedup) : réévaluer quand Claude Code stabilise `PreToolUse` sur Read.
