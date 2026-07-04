---
title: "Alignment AIDD — Être iso avec le Manifeste AI-Driven Development"
type: task
status: done
created: 2026-07-04
edited: 2026-07-04
issue: 232
description: "Carte générée depuis GH issue #232."
priority: P2
effort: M
tags: [ulk]
---

# Alignment AIDD — Être iso avec le Manifeste AI-Driven Development

## Contexte

Généré automatiquement depuis [#232]() par `sync-issues.sh`.

## Contexte
Ulk doit être complètement iso avec le manifeste **AIDD (AI-Driven Development)** — https://www.ai-driven-development.org/

## Les 4 Valeurs
1. **Method over Model** — Miser sur la méthode, pas sur le modèle
2. **Ownership over Delegation** — Tu possèdes ce que tu livres, même écrit par l'IA
3. **Understanding over Acceptance** — N'accepte pas ce que tu ne comprends pas
4. **Outcome over Output** — Écrire du code est facile. Construire un produit ne l'est pas

## Les 12 Principes
1. Ship in verified increments
2. Start from a clear spec
3. Plan before generation
4. Decompose until delegable
5. Craft context with the care we give code
6. Capture learning for reuse
7. Own every shipped change
8. Do not delegate what you cannot evaluate
9. Improve the system before forcing the model
10. Rebuild context when coherence drops
11. Treat AI failure as a signal
12. Make the practice transferable

## Objectif
Auditer et aligner Ulk sur ces valeurs et principes — que le projet incarne pleinement la méthode AIDD plutôt que du "vibe coding".

## Périmètre (détaillé 2026-07-04)

Audit de conformité **matrice 16 items** (4 valeurs + 12 principes) × 4 colonnes :
*mécanisme ulk existant · preuve `fichier:ligne` · verdict (🟢 iso / 🟠 partiel / 🔴 gap) · action*.

Règle anti-complaisance : un verdict 🟢 exige ≥ 2 preuves `fichier:ligne` vérifiées ;
chercher activement les contre-preuves avant de conclure.

**Hors scope** (décision 2026-07-04) : signature publique du manifeste
(PR YAML sur `ai-driven-dev/manifest`) — décision personnelle séparée.

## Tâches

- [x] Vérifier le manifeste à la source (`curl.md https://www.ai-driven-development.org/`) — texte de l'issue fidèle
- [x] Détailler le périmètre (matrice 16 items, règle anti-complaisance, hors scope signature)
- [x] Audit de conformité 16 items → `docs/audits/aidd-alignment-2026-07-04.md` — **13 🟢 / 3 🟠 / 0 🔴**
- [x] Prioriser les gaps → 4 cartes filles (`fix-aidd-v2-defaults-accountability-sentinel` [P2/S] · `fix-aidd-p11-failure-signal-loop` [P2/S] · `feat-aidd-v4-outcome-field-faru` [P2/M] · `chore-aidd-p02-document-spec-gate` [P3/XS]) + gap #2 fixé inline (resync `.git/hooks/pre-push`, hors git)
- [x] Référencer AIDD dans la doc canonique — ligne ajoutée `CLAUDE.md` § Important Notes
- [x] Fermer l'issue #232 avec lien vers le rapport d'audit

## Definition of Done

- Rapport `docs/audits/aidd-alignment-2026-07-04.md` livré — 16/16 items avec verdict et preuves
- Gaps 🔴/🟠 convertis en cartes filles priorisées (ou explicitement acceptés avec justification)
- Issue [#232]() résolue et fermée avec lien vers le rapport
