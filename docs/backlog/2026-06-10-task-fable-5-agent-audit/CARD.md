---
title: Audit Fable 5 du roster — alléger les prompts, purger les triggers, réévaluer effort
type: task
status: done
priority: high
assigned: Mathieu Drouet
created: 2026-06-10
edited: 2026-06-10
source: "Sortie Claude Fable 5 (2026-06-09) — guide d'adaptation prompts + kata durabilité run #3 (même événement déclencheur)"
related: 2026-06-05-kata-agent-durability-audit, framework/agents/_shared/model-policy.md, docs/audits/durability-2026-06-09.md
description: Passe unique sur les 77 agents fusionnant l'adaptation Fable 5 (alléger les instructions prescriptives, purger les triggers reasoning_extraction, réévaluer effort xhigh généralisé) avec le kata durabilité run #3 (SUNSET-CANDIDATES + candidats model fable). Référence canonique - model-policy.md § Adaptation des prompts à Fable 5.
---

# Audit Fable 5 du roster (fusionné avec kata durabilité run #3)

## Pourquoi une seule passe

La sortie de Fable 5 déclenche **deux** revues qui parcourent les mêmes 77 fichiers : le kata durabilité (règle de gouvernance 4 de `model-policy.md`) et l'adaptation des prompts (Fable 5 suit les instructions plus littéralement — les prompts sur-prescriptifs écrits pour Opus le dégradent). Une passe fusionnée évite de lire le roster deux fois.

Référence canonique des règles : `framework/agents/_shared/model-policy.md` § *Adaptation des prompts à Fable 5*.

## Procédure (par agent)

1. **Alléger** — repérer les instructions énumératives prescriptives (« CRITICAL: tu DOIS… », micro-étapes, listes de garde-fous hérités d'Opus ≤ 4.6). Les retirer ; ne réintroduire que si un test du comportement par défaut montre une dégradation mesurable. Les golden tests (`framework/tests/agents/*.golden.md`) protègent les sections structurelles — les mettre à jour en même temps.
2. **Purger les triggers `reasoning_extraction`** — toute instruction « explique/justifie ton raisonnement dans la réponse » (risque : refus + fallback silencieux Opus 4.8). Scan baseline 2026-06-10 : 1 seule occurrence, vendorée (`community-skills/figma/figma-code-connect/SKILL.md:92`, upstream Figma — ne pas modifier, signaler au prochain vendor update). Re-scanner avec des patterns élargis (EN + FR, « show your work », « détaille ta logique »).
3. **Réévaluer `effort`** — la surcharge `effort: xhigh` sur les 22 agents opus est héritée d'Opus 4.8. Sur Fable 5 : `high` défaut, `xhigh` réservé au critique. Mesurer sur 2-3 agents représentatifs (bruce, sargeras, 2b3) avant de trancher la règle générale.
4. **Durabilité (kata run #3)** — pour chaque `compensatory`/`mixed` : la `sunset_when` est-elle atteinte par un modèle 2× plus capable ? Re-tester en priorité les SUNSET-CANDIDATES du run #2 (gandalf 34 ; code-graph 63 archivé depuis).
5. **Candidats `model: fable`** — thor (74) et loki (75) uniquement : bench coût/gain (run identique opus vs fable) avant toute attribution frontmatter.
6. **Runs longs** (thor, loki, managed agents) — ajouter au corps des agents : audit de chaque claim contre un résultat d'outil réel · rappel « tu opères en autonomie, ne demande pas de permission » · note timeouts clients longs (tours de minutes à heures).
7. **Mémoire leçons** — câbler « un fichier `.md` de leçons par run, une leçon par fichier » dans le protocole mémoire (lovecraft 47, `docs/_memory/`).

## Critères d'acceptation

- [x] Rapport `docs/audits/durability-<date>.md` (run #3) — verdicts KEEP/WATCH/SUNSET-NOW, mode RESOLVED/NEW → `docs/audits/durability-2026-06-10.md`
- [x] Rapport d'allègement : agents modifiés + instructions retirées + justification (ou « défaut OK ») → **verdict « défaut OK »**, voir Journal
- [x] Scan reasoning_extraction élargi : 0 occurrence non-vendorée (2 occurrences vendorées Figma, dont 1 contenu utilisateur — inoffensives)
- [x] Décision documentée dans `model-policy.md` : effort xhigh généralisé conservé/abandonné — **conservé, tranché par analyse** (la règle Fable 5 vise l'effort de session ; les agents opus restent sur Opus 4.8 où la surcharge xhigh reste la décision documentée de 2026-05-28). Bench devenu sans objet tant que l'alias `opus` ne bascule pas
- [x] Décision thor/loki `model: fable` : bench joint ou explicitement différée → **tranchée : rester `opus`** ; le bench devient condition de réouverture (documenté dans `model-policy.md` § fable + rapport run #3)
- [x] Golden tests + `generate-registry.cjs` verts après modifications

## Journal

**2026-06-10 — passe exécutée (sauf benchs) :**

- **Étape 1 (alléger) — verdict « défaut OK »** : le scan de densité prescriptive est un faux positif massif — les marqueurs `CRITICAL` sont des labels de sévérité d'audit, pas des instructions au modèle. Les `OBLIGATOIRE` restants (~15) sont des contraintes de contrat légitimes (prérequis VPS, double confirmation picsou avant kill, source de vérité design, handoff Ranma sur migration). Les passes antérieures (chirurgical, concision) avaient déjà retiré le hand-holding Opus. **Aucun allègement de masse nécessaire.**
- **Étape 2 (reasoning_extraction)** : scan élargi FR+EN — 0 occurrence dans les agents ulk.
- **Étape 4 (durabilité run #3)** : rapport produit. Fait clé : 5 des 6 WATCH et 1 des 2 SUNSET-CANDIDATES du run #2 ont été archivés le 2026-06-09 — file WATCH réduite à godspeed + xavier, gandalf seul SUNSET-CANDIDATE. 0 SUNSET-NOW (Fable 5 ne change pas le runtime par défaut ; coût inversé en session fable).
- **Étape 6 (runs longs)** : claim-audit + autonomie + leçons ajoutés aux garde-fous de thor (74) et règles strictes de loki (75) ; § 3bis « Runs longs » dans `managed-agents-protocol.md` (timeouts clients minutes→heures).
- **Étape 7 (mémoire leçons)** : invariant « une leçon = un fichier vault » explicité dans `memory-protocol.md` + câblage MEMORY.md avant phase Report pour thor/loki/managed.

**2026-06-10 — clôture (étapes 3 et 5 tranchées par analyse) :**

- **Étape 3 (effort)** : la tension flaguée se dissout — la règle « high défaut, xhigh critique » s'applique à l'effort **de session** fable (`/effort` par prompt), pas au frontmatter des 22 agents opus qui tournent sur Opus 4.8 (alias inchangé par Fable 5). La gradation roster implémente déjà le mapping routinier/défaut/critique (haiku `low` · sonnet `high` · opus `xhigh`). **Surcharge conservée**, réévaluation conditionnée à un bump de l'alias `opus`. Documenté dans `model-policy.md` § Adaptation point 2.
- **Étape 5 (thor/loki fable)** : **rester `opus`**. La bascule frontmatter devient une condition de réouverture (bench mesuré opus vs fable, ou prix fable ÷ 2) — documenté dans `model-policy.md` § fable.

Carte close. Conditions de réouverture portées par `model-policy.md` (gouvernance) + triggers du rapport durabilité run #3.
