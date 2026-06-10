---
title: Audit Fable 5 du roster — alléger les prompts, purger les triggers, réévaluer effort
type: task
status: todo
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
4. **Durabilité (kata run #3)** — pour chaque `compensatory`/`mixed` : la `sunset_when` est-elle atteinte par un modèle 2× plus capable ? Re-tester en priorité les SUNSET-CANDIDATES (caveman-output, caveman-compress, session-defaults, gandalf).
5. **Candidats `model: fable`** — thor (74) et loki (75) uniquement : bench coût/gain (run identique opus vs fable) avant toute attribution frontmatter.
6. **Runs longs** (thor, loki, managed agents) — ajouter au corps des agents : audit de chaque claim contre un résultat d'outil réel · rappel « tu opères en autonomie, ne demande pas de permission » · note timeouts clients longs (tours de minutes à heures).
7. **Mémoire leçons** — câbler « un fichier `.md` de leçons par run, une leçon par fichier » dans le protocole mémoire (lovecraft 47, `docs/_memory/`).

## Critères d'acceptation

- [ ] Rapport `docs/audits/durability-<date>.md` (run #3) — verdicts KEEP/WATCH/SUNSET-NOW, mode RESOLVED/NEW
- [ ] Rapport d'allègement : agents modifiés + instructions retirées + justification (ou « défaut OK »)
- [ ] Scan reasoning_extraction élargi : 0 occurrence non-vendorée
- [ ] Décision documentée dans `model-policy.md` : effort xhigh généralisé conservé/abandonné (avec mesure)
- [ ] Décision thor/loki `model: fable` : bench joint ou explicitement différée
- [ ] Golden tests + `generate-registry.cjs` verts après modifications
