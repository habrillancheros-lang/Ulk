---
title: Spec — Workflows déclaratifs pour orchestration déterministe
type: spec
status: defer
assigned: tony
decision: defer
deferred: 2026-06-09
reopen_when: "≥3 demandes mesurées (via #1 agent-usage-stats) de rejouer un workflow nommé identique que blackemperor (18) ne couvre pas — OU le tool Workflow natif régresse/se ferme"
description: Combler le seul vrai trou technique d'ulk vs LangGraph — bruce orchestre par convention Markdown, sans graphe d'exécution ni retry policy. Spécifier un mini-format de workflow déclaratif (étapes, dépendances, stop, fallback) que bruce exécute de façon prévisible.
created: 2026-06-01
edited: 2026-06-01
links:
  - "[[2026-06-01-milestone-consolidation-maturite]]"
priority: low
effort: L
tags: [ulk, orchestration, workflows, spec, determinism, bruce]
spec: declarative-workflows
---

# Spec — Workflows déclaratifs pour orchestration déterministe

**CONSOLIDATION-5** · [P2] · 🟡 suggestion

Chantier le plus exploratoire de l'epic
[[2026-06-01-milestone-consolidation-maturite]]. **À cadrer en spec avant tout
code** — ne pas réécrire un moteur d'orchestration.

## Pourquoi

C'est la faiblesse réelle d'ulk face aux frameworks à runtime (LangGraph,
CrewAI) : bruce « orchestre » via des conventions Markdown + le Task tool de
Claude Code. Il n'y a **pas** de graphe d'exécution typé, pas de retry policy
programmable, pas de parallélisme garanti, pas de condition de stop déclarée.
C'est de l'orchestration *par prompt*, plus souple mais moins déterministe.

L'objectif n'est pas de devenir LangGraph — c'est de fermer l'écart juste assez
pour les chantiers où la reproductibilité compte (migrations multi-fichiers,
audits dépôt entier), en s'appuyant sur la primitive Dynamic Workflows déjà
disponible (Opus 4.8, Claude Code ≥ 2.1.154).

## Quoi faire (spec, pas implémentation)

### 1. Définir le format

Un mini-format déclaratif (YAML ou frontmatter étendu) décrivant un workflow :

```yaml
workflow: audit-repo-complet
steps:
  - id: scan
    agent: godspeed
    stop_on: error
  - id: audit
    agent: sargeras
    depends_on: [scan]
    retry: { max: 2, backoff: exponential }
  - id: security
    agent: ed209
    depends_on: [scan]        # parallèle à audit
  - id: report
    agent: shuri
    depends_on: [audit, security]
fallback: 2b3                  # checkpoint si interruption
```

### 2. Comparer aux primitives existantes

- Dynamic Workflows (Opus 4.8) : qu'apporte-t-il déjà ? que manque-t-il ?
- blackemperor (18, multi-mode orchestrator) et thor (74, pipeline overnight) :
  recouvrement ? ce format les remplace-t-il ou les nourrit-il ?
- Documenter le **delta** à construire, pas plus.

### 3. Trancher build vs reuse

Décision explicite : implémenter un exécuteur léger côté CLI Go ? s'appuyer
entièrement sur Dynamic Workflows ? format purement documentaire interprété par
bruce ? La spec doit recommander une option avec ses tradeoffs.

## Critères d'acceptation (de la spec)

- [ ] Format déclaratif spécifié avec exemples (étapes, dépendances, retry, stop, fallback)
- [ ] Comparaison documentée vs Dynamic Workflows / blackemperor / thor
- [ ] Recommandation build vs reuse argumentée (tradeoffs)
- [ ] Périmètre d'implémentation chiffré (peut sortir de l'epic si trop lourd)
- [ ] Décision : go / no-go / defer — notée dans le CARD

## Notes

Sévérité 🟡 délibérée : c'est le chantier au plus fort risque de
sur-ingénierie. La souplesse Markdown d'ulk est un *choix*, pas un défaut. Ne
fermer l'écart que si la spec prouve un besoin réel mesuré — sinon, defer.

## Décision (2026-06-09 · Tony, mode audit)

**DEFER** — spec complète dans [`SPEC.md`](./SPEC.md).

Le tool `Workflow` natif (Opus 4.8, CC ≥ 2.1.154) couvre **10/13 capacités** du
format YAML proposé (étapes, depends_on, parallel+barrière, retry, stop, fallback,
schémas, isolation worktree, budget, reprise) et en dépasse une (vérification
adversariale). Le delta réel = **~2,5 capacités cosmétiques** (registre versionné
de workflows nommés rejouables + revue PR du graphe) — déjà comblé en Markdown par
**blackemperor (18)** (catalogue 5 modes) et **thor (74)** (pipeline 8 phases).

- **Build exécuteur Go (Option A, XL)** → rejeté : compensateur déjà obsolète.
- **Reuse natif (Option B)** → défaut actuel, suffisant, 0 ligne.
- **Format documentaire mince interprété par bruce (Option C, ~L)** → seule option
  build défendable, **sort de l'epic**, en defer conditionnel.

Sort du périmètre de l'epic consolidation-maturité. Réveil selon `reopen_when`.
