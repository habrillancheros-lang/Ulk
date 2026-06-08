---
title: Régime du CLAUDE.md — sortir de l'anti-pattern #1 (contexte saturé à chaque tâche)
type: task
status: done
priority: high
assigned: Mathieu Drouet
created: 2026-06-05
edited: 2026-06-05
source: "Olivier Wulveryck — See, Act, Correct: three levers for working with a code agent (2026-06-04), § 2 + Appendice anti-patterns"
related: CLAUDE.md, .claude/rules/install-reference.md, .claude/rules/session-practices.md, framework/agents/_shared/context-manifest-protocol.md
description: Le CLAUDE.md racine de ulk est devenu massif et chargé intégralement à chaque session — exactement l'anti-pattern #1 de l'article (« 50K tokens de docs injectés sur chaque tâche → contexte épuisé avant que le travail commence »). Restructurer en cœur amplificateur (invariants stables) + corps lazy-loadé (catalogues volatils scopés), sans rien perdre.
---

# Régime du CLAUDE.md — sortir de l'anti-pattern #1

## Contexte

L'article *See, Act, Correct* (§ 2 « Context is a physical resource » + appendice) pose deux règles et un anti-pattern qui visent **directement** le CLAUDE.md de ulk :

- **Règle 1** — *Ne paie pas pour ce que tu n'utilises pas.* Anti-pattern documenté : « une équipe injecte 50 000 tokens de doc d'architecture sur chaque tâche, y compris un simple renommage de variable. Le contexte est saturé avant même que l'agent commence. »
- **Règle 2** — *Stable en haut, volatile en bas* (économie du KV-cache : modifier le haut invalide tout le bas).
- **Anti-pattern #1 de l'appendice** : « 50K tokens de docs injectés à chaque tâche → SEE saturé → fix : lazy loading, scoping par répertoire. »

> **L'ironie méta** : ulk *prêche* l'hygiène de contexte (`session-practices.md`, les 5 règles, caveman, token-efficient, context-manifest) mais **expédie un CLAUDE.md racine énorme**, chargé en entier à chaque session. Le contenu mêle deux natures :
> - **amplificateur / stable** : invariants archi (monorepo, build/test/lint, modèle SEE/ACT/CORRECT implicite, conventions) — *doit rester en haut, toujours chargé* ;
> - **compensateur / volatile** : catalogue des 95 agents, ~60 flags `install.sh`, longue liste de skills opt-in, descriptions CLI détaillées — *change souvent, n'est utile que ponctuellement, devrait être lazy-loadé*.

Un CLAUDE.md amplificateur contient les invariants ; un CLAUDE.md compensateur liste 95 agents et 60 flags. Aujourd'hui le nôtre penche lourdement du second côté.

## Pourquoi cette tâche

| Question | Réponse |
|----------|---------|
| **Pourquoi maintenant ?** | Coût direct (tokens facturés à chaque session) + coût indirect (place volée à la tâche réelle + dégradation d'attention du transformer). Le test de l'article : *« est-ce que ça tient si le projet ×10 ? »* — réponse non, on ajoute des agents/flags en continu, le fichier ne fait que croître. |
| **Quels risques ?** | Perte d'info de routage si on déplace trop agressivement (un agent que Claude ne « voit » plus → moins bien routé). Mitigation : ne déplacer que ce qui est déjà lazy-chargeable (rules path-scopées, skills opt-in catalogue) et garder un **index minimal** des agents en racine. |
| **Impact aval ?** | Préfixe stable → meilleur taux de cache hit (0.1× vs miss), sessions moins chères, contexte de départ plus net. Cohérence : ulk pratiquerait enfin ce qu'il prêche. |

## Démarche

### Phase 0 — Mesurer (baseline)
- Compter les tokens du `CLAUDE.md` racine actuel (et de `install-reference.md` déjà `@`-référencé).
- Catégoriser chaque section : `STABLE-CORE` (garder en haut) vs `VOLATILE-CATALOG` (candidat lazy-load) vs `REDONDANT` (déjà couvert par une rule path-scopée).
- Output : `docs/audits/claude-md-diet-<timestamp>.md`.

### Phase 1 — Découpe « stable en haut / volatile en bas »
Cible de structure :
- **Cœur amplificateur (reste dans CLAUDE.md)** : Project Overview, Build/Test/Lint, modèle d'agents *en index court* (entrée `/ulk:bruce` + tableau réduit aux pivots), State Files, hygiène de contexte (résumé + lien), invariants (model-policy en 3 lignes + lien).
- **Catalogues déportés (lazy-load via `@.claude/rules/…` ou doc dédiée)** :
  - liste exhaustive des 95 agents → déjà dans `registry.json` / `registry.md` (ne pas dupliquer en prose) ;
  - ~60 flags `install.sh` → déjà dans `.claude/rules/install-reference.md` (vérifier qu'aucune prose ne les redouble dans CLAUDE.md) ;
  - longue énumération de skills opt-in → condenser en pointeur vers `install-reference.md` + `ulk skills list`.

### Phase 2 — Dé-duplication
- Tout ce qui est déjà couvert par une rule path-scopée (`.claude/rules/*.md`) doit être **référencé**, pas recopié.
- Appliquer la Règle 2 : ordonner les sections du plus stable (haut) au plus volatil (bas) pour préserver le KV-cache.

### Phase 3 — Garde-fous anti-regrossissement
- Ajouter à `.claude/rules/agents-authoring.md` (ou cheatheet) une règle : *un nouvel agent s'enregistre dans `registry.json`, PAS en prose dans CLAUDE.md* (l'index racine se régénère, borné aux pivots).
- (Optionnel) cible de budget tokens pour le CLAUDE.md racine + check dans `ulk check` qui warn au dépassement.

## Critères d'acceptation

- [ ] Baseline tokens mesurée et consignée (`docs/audits/claude-md-diet-<timestamp>.md`)
- [ ] CLAUDE.md racine réduit de façon mesurable (cible indicative : −30 à −50% de tokens) **sans perte d'information** (tout le contenu déplacé reste atteignable via rule/registry/skills list)
- [ ] Sections réordonnées selon « stable en haut, volatile en bas »
- [ ] Zéro duplication entre CLAUDE.md et `.claude/rules/*.md` (catalogues référencés, pas recopiés)
- [ ] Garde-fou documenté contre la re-croissance (nouvel agent → registry, pas prose)
- [ ] `node framework/cheatheet/generate-registry.cjs` régénéré si l'index agents racine devient généré

## Agents impliqués

| Agent | Rôle |
|-------|------|
| **claude-md-optimizer (42)** | Maître d'œuvre |
| **gandalf (34)** | Mesure tokens / health check avant-après |
| **shuri (01)** mode=sync | Propagation rules + registry |
| **2b3 (08)** | Checkpoint + commit |

## Estimation effort

- Phase 0 (mesure + catégorisation) : 1h
- Phase 1-2 (découpe + dé-dup) : 2-3h
- Phase 3 (garde-fous) : 1h

**Total : ~4-5h**

## Notes

> La cible n'est PAS « un CLAUDE.md court » pour la beauté du geste — c'est « un préfixe stable et amplificateur ». L'invariant qui doit survivre 10 générations de modèles reste ; le catalogue qui change chaque semaine se charge à la demande. Le bon réflexe pour chaque ligne : *« est-ce un invariant que le modèle doit toujours avoir sous les yeux, ou un catalogue qu'il ne consulte qu'au besoin ? »*

> ⚠️ Coordination avec la card `2026-06-05-task-agent-amplifier-audit` : l'audit amplificateur peut révéler des agents à retirer, ce qui allège mécaniquement l'index agents du CLAUDE.md. Faire l'audit *avant* ou *en parallèle* de la Phase 1.

## Changelog

- 2026-06-05 · claude · création depuis lecture de l'article See/Act/Correct (§ 2 + anti-pattern #1)
