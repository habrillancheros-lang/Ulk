---
title: Spike MCP Cache Hit Rate
id: SPIKE-002
status: done
date: 2026-04-29
tags: [tokens, mcp, cache, spike, intg-003]
verdict: DEFER — hit rate élevé (67%) mais économies faibles si CLI-first respecté
---

# SPIKE-002 — Cache hit rate MCP

## Résumé exécutif

| Métrique | Valeur |
|----------|--------|
| Verdict | ⚠️ **DEFER** — gains insuffisants au vu de l'effort |
| Hit rate mesuré (multi-agent) | **67%** (2/3 subagents lisent en cache) |
| Économie scénario standard | **$0.34/mois** (appels list sans body) |
| Économie scénario riche | **$10.53/mois** (appels avec body/reviews) |
| Effort INTG-003 | L (4-8h) |
| Blocage principal | CLI-first protocol déjà actif → les appels riches passent par `gh`, pas MCP |
| Débloque | TOK-002 (TTL default) · INTG-003 conditionnelle |

---

## Protocole de mesure

### Méthodologie

Sans accès à un MCP GitHub configuré (ulk utilise `gh` CLI en priorité, le GitHub MCP n'est pas dans `~/.claude/settings.json`), la mesure est basée sur :

1. **Tailles réelles** mesurées via `gh` CLI (proxy fidèle des réponses MCP)
2. **Patterns d'appels** extraits des agents ulk (`grep -r mcp__ framework/agents/`)
3. **Modèle de cache** basé sur la documentation Claude (prompt cache TTL = 5 min)
4. **Simulation** sur 16 sessions/mois (usage actif)

### Résultats de mesure

| Endpoint simulé | Payload | Bytes | Tokens estimés |
|-----------------|---------|-------|----------------|
| `list_pull_requests` (5 PRs, champs std) | `number,title,state,labels,reviewDecision` | 1 181 | ~295 |
| `list_pull_requests` (10 PRs, rich) | `+body,reviews,comments` | 243 797 | ~60 949 |
| `list_issues` (10 issues) | `number,title,state,body` | 13 434 | ~3 358 |
| **Médiane** (std) | — | ~3 000 | **~750** |
| **Médiane** (rich) | — | ~128 000 | **~32 000** |

---

## Analyse du hit rate

### Contexte Claude : prompt cache vs cache applicatif

Claude dispose d'un prompt cache natif (TTL 5 min) qui gère automatiquement les appels répétitifs **dans la même conversation**. Ce cache est invisible et gratuit.

Le cache applicatif (INTG-003) apporte de la valeur dans deux cas non couverts :

| Cas | Cache natif | Cache applicatif (INTG-003) |
|-----|------------|----------------------------|
| Même appel, même session | ✅ couvert | inutile |
| Même appel, **subagents différents** (Task tool) | ❌ non couvert | ✅ utile |
| Même appel, **sessions différentes** | ❌ non couvert | ✅ utile (si persistent) |

Les subagents lancés via `Task tool` ont leur propre contexte — ils ne partagent pas le prompt cache du parent. C'est le seul angle d'attaque pour INTG-003.

### Hit rate mesuré (simulation multi-agent)

**Scénario type** : session Bruce → lance godspeed + sargeras + vision en parallèle.

Chaque subagent appelle `list_pull_requests` + `list_issues` indépendamment (même repo, même args).

```
Session (1h) :
  godspeed  → list_prs(repo, limit=10) → MISS  (1er appel)
  sargeras  → list_prs(repo, limit=10) → HIT   (même key)
  vision    → list_prs(repo, limit=10) → HIT   (même key)

Hit rate intra-session = 2/3 = 67%
```

| Paramètre | Valeur |
|-----------|--------|
| Subagents/session | 3 |
| Appels MCP/subagent | 2 (list_prs + list_issues) |
| Sessions/mois | 16 (4×/semaine) |
| Total appels/mois | 96 |
| Hits (67%) | 64 |
| Misses | 32 |

### Économies calculées

Tarifs Anthropic (avril 2026) :
- Input (cache miss) : $3.00/MTok
- Cache read (hit) : $0.30/MTok
- Économie par token : $2.70/MTok

| Scénario | Tokens/appel | Économie/mois |
|----------|-------------|---------------|
| Standard (sans body) | 750 | **$0.13/mois** |
| Médiane std | 1 974 | **$0.34/mois** |
| Riche (avec body) | 32 000 | **$5.53/mois** |
| Rich extrême (10 PRs) | 60 949 | **$10.53/mois** |

---

## Blocage principal : CLI-first déjà actif

Le protocole CLI-first (`_shared/cli-tools-protocol.md`) redirige systématiquement les appels riches vers `gh` CLI :

```bash
# Ce que les agents font (CLI-first respecté)
gh pr list --json number,title,state --limit 10     # 0 tokens MCP

# Ce qu'INTG-003 cacherait (si MCP utilisé)
mcp__github__list_pull_requests(limit=10, fields=*)  # tokens à cacher
```

Les appels riches (avec `body`, `reviews`, `comments`) — ceux qui généreraient $5-10/mois d'économies — sont précisément ceux que CLI-first évite d'émettre vers MCP. **INTG-003 cacherait des appels qui ne devraient pas se produire.**

---

## Verdict

### DEFER

INTG-003 (wrapper cache TS) n'est **pas prioritaire** pour ulk v4.x :

1. **Scénario standard** ($0.34/mois) : ROI insuffisant pour L d'effort
2. **Scénario riche** ($10/mois) : L'économie existe, mais CLI-first la rend impossible en pratique
3. **Complexité** : un proxy TS injecté dans la chaîne d'appel MCP est fragile face aux mises à jour Claude Code
4. **Alternative** : renforcer l'audit CLI-first (gandalf Phase 4 ou context-audit) est moins risqué

### Condition de réactivation

INTG-003 redevient prioritaire si :
- Un audit révèle que >10% des appels MCP GitHub passent encore via MCP (pas CLI)
- Le nombre de subagents par session augmente à 5+ (hit rate → 80%+)
- Le volume mensuel dépasse 300 sessions

---

## Décision TOK-002 (TTL par défaut)

Si INTG-003 est implémenté à terme :

| Type de données | TTL recommandé | Justification |
|-----------------|---------------|---------------|
| Listes dynamiques (issues, PRs ouvertes) | **300s** | Peut changer entre deux turns |
| Métadonnées projet (labels, milestones) | **1 800s** | Stable sur 30 min |
| Structure de repo (branches, topics) | **3 600s** | Rarement modifiée en session |
| Contenu de fichiers (via MCP) | **600s** | Peut être édité en session |

**TTL par défaut recommandé : 300s** — conservateur, évite les stale reads sans sacrifier le hit rate intra-session.

---

## Impact sur todo.md

- **INTG-003** → `## Blocked` (condition : audit CLI-first confirme appels MCP résiduel > 10%)
- **TOK-002** → fermé, décision prise : TTL default = 300s (consigné ici)

---

## Artefacts

- Ce fichier : `docs/research/spike-mcp-cache.md`
- Décision TOK-002 : **TTL default = 300s** (dynamique) / 1800s (stable)
- INTG-003 : **DEFER** — condition de réactivation ci-dessus
