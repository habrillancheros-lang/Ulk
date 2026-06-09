---
title: Epic — Consolidation & maturité ulk (v7)
type: milestone
status: todo
assigned: bruce
description: ulk grossit plus vite qu'il ne se consolide (171 fichiers d'agents, 3 chiffres de comptage divergents, collisions de numéros). Cet epic inverse la tendance — soustraction, automatisation des invariants, preuve par la mesure, abaissement de la barrière d'entrée.
created: 2026-06-01
edited: 2026-06-01
links:
  - "[[2026-06-01-FEAT-agent-usage-stats]]"
  - "[[2026-06-01-FEAT-agent-id-automation]]"
  - "[[2026-06-01-FEAT-token-benchmark-harness]]"
  - "[[2026-06-01-FEAT-ulk-init-onboarding]]"
  - "[[2026-06-01-SPEC-declarative-workflows]]"
  - "[[2026-06-01-FEAT-dogfooding-self-optimization]]"
  - "[[2026-06-01-TASK-coordinate-detachment-maturity]]"
  - "[[2026-06-01-FEAT-backlog-grooming-routine]]"
  - "[[2026-06-01-SPEC-agent-behavioral-verify]]"
priority: high
effort: XL
tags: [ulk, consolidation, governance, maturity, epic]
spec: consolidation-maturite
---

# Epic — Consolidation & maturité ulk (v7)

> **Thèse** : ulk est une preuve par l'implémentation du harness à 7 couches
> (Theory Ventures / Tunguz). Sa force — documenter le harness en Markdown
> plutôt que le coder dans un SDK — est devenue son risque : le harness
> lui-même est en train de devenir le truc qu'il faut maîtriser. Le luxe,
> maintenant, c'est la **soustraction**.

## Contexte — le signal observé dans le repo (2026-06-01)

Diagnostic factuel au moment de l'ouverture de l'epic :

| Symptôme | Preuve | Couche harness touchée |
|---|---|---|
| Comptage incohérent | `CLAUDE.md` dit « 95 agents » · registry dit « prochain #76 » · **171 fichiers `.md`** | Orchestration, Cost & Workflow |
| Numérotation manuelle saturée | Collision `harvey #73` / `thor #73` → commit « renumber to resolve #73 collision » | Governance |
| Expansion = mode par défaut | 5 derniers commits ajoutent des agents (loki, thor, harvey, obiwan) | — |
| Backlog qui s'accumule | Cards du 30 avril encore ouvertes au 1er juin | — |
| Promesses non mesurées en continu | « −79% », « −40-74% », « cache hit 0.1× » affirmés, pas mesurés | Cost & Workflow |
| Barrière d'entrée raide | CLAUDE.md ~300 lignes + 40 flags d'install | Adoption |
| Orchestration non déterministe | bruce orchestre par convention Markdown, sans graphe d'exécution | Orchestration & Loop |

La lesson `harness > modèle` est déjà capturée en mémoire. Cet epic en tire les
conséquences opérationnelles.

## Les 5 chantiers (par ordre d'impact)

```
🔴 #1 agent-usage-stats     →  mesurer l'usage réel → archiver la traîne morte (171 → ~40)
🔴 #2 agent-id-automation   →  tuer la numérotation manuelle (auto-ID + golden test collision)
🟠 #3 token-benchmark        →  prouver la valeur par un benchmark reproductible versionné
🟠 #4 ulk-init-onboarding    →  abaisser la barrière d'entrée (init interactif 3 questions)
🟡 #5 declarative-workflows  →  combler le trou orchestration déterministe
```

| # | Card | Sévérité | Effort |
|---|------|----------|--------|
| 1 | [[2026-06-01-FEAT-agent-usage-stats]] | 🔴 critical | M |
| 2 | [[2026-06-01-FEAT-agent-id-automation]] | 🔴 critical | S |
| 3 | [[2026-06-01-FEAT-token-benchmark-harness]] | 🟠 warning | M |
| 4 | [[2026-06-01-FEAT-ulk-init-onboarding]] | 🟠 warning | L |
| 5 | [[2026-06-01-SPEC-declarative-workflows]] | 🟡 suggestion | L → **DEFER** (2026-06-09) |
| 6 | [[2026-06-01-FEAT-dogfooding-self-optimization]] | 🔴 critical | M |
| 7 | [[2026-06-01-TASK-coordinate-detachment-maturity]] | 🟠 warning | S |
| 8 | [[2026-06-01-FEAT-backlog-grooming-routine]] | 🟠 warning | S |
| 9 | [[2026-06-01-SPEC-agent-behavioral-verify]] | 🟡 suggestion | M |

**Second lot (2026-06-01, findings « tu vois autre chose ? »)** — #6 dogfooding
est le plus rentable et le meilleur coup de com ; #7 coordonne l'epic avec le
thread détachement (5 cards OPS du 31/05) ; #8 corrige la discipline de flow ;
#9 étend verify aux agents eux-mêmes (après #1).

## Décision de gouvernance — la règle d'or

> **À partir de cet epic : un nouvel agent ne peut entrer que si un agent
> existant sort, ou si l'usage réel (mesuré par #1) prouve un manque.**

C'est la discipline d'une brigade de cuisine étoilée : on n'ajoute pas un commis
à chaque service ; on optimise la brigade existante jusqu'à ce qu'un poste
manque *vraiment*.

## Séquencement

- #1 et #2 sont **indépendants** et peuvent partir en parallèle (les deux 🔴).
- #1 **débloque** la décision de consolidation (quels agents archiver).
- #3 est autonome.
- #4 dépend de la consolidation #1 (n'exposer qu'un sous-ensemble pertinent).
- #5 est le plus exploratoire — à cadrer en spec avant tout code.

## Critères de sortie de l'epic

- [x] Comptage d'agents réconcilié : source unique `registry.json` (98) = CLAUDE.md (98) — via #2
- [ ] **Traîne morte archivée** (objectif : ≤ ~40 agents actifs, justifié par la donnée d'usage) — **SEUL CRITÈRE OUVERT** : l'outil de mesure (#1 `ulk agents stats --dead`) est livré, mais l'archivage effectif n'a pas eu lieu (98 agents). Décision de gouvernance distincte — croiser les transcripts avant d'archiver (cf. règle absolue `agents-authoring.md`)
- [x] Numérotation impossible à casser à la main (CI bloque les collisions) — via #2
- [x] Un benchmark tokens reproductible et versionné dans le repo — via #3
- [x] `ulk init` interactif livré et documenté — via #4
- [x] Spec workflow déclaratif validée (implémentation hors scope) — via #5 (**DEFER** documenté)
- [x] Règle d'or « un entre = un sort » inscrite dans `.claude/rules/agents-authoring.md` (2026-06-09)

## État de clôture (2026-06-09)

**9/9 chantiers traités** (8 done + #5 defer). **6/7 critères de sortie remplis.**

Le seul critère ouvert — *archivage de la traîne morte (≤40 agents)* — n'est PAS
un chantier-card mais le résultat de gouvernance attendu de #1. Il requiert une
décision humaine (lancer `ulk agents stats --dead --usage`, croiser les
transcripts, trancher quels agents archiver). L'epic **reste ouvert** jusqu'à
cette décision — ne pas clôturer à l'aveugle.
