---
title: Epic — Durcir les gates anti-entropie (hors-prompt, infalsifiables, auto-vérifiés)
type: milestone
status: todo
assigned: bruce
description: Suite à l'analyse du post « L'IA code vite… parfois trop vite » (Marc Tallec) — transformer les gardes anti-entropie ulk (verify 65, sentinel) de discipline prompt-level en contraintes harness-level tamper-evident, et se prémunir contre l'entropie interne (divergence doc↔code) par un test de conformité.
created: 2026-07-01
edited: 2026-07-01
links:
  - "[[2026-07-01-FEAT-sentinel-mode-gate]]"
  - "[[2026-07-01-FEAT-verify-in-pre-push-cascade]]"
  - "[[2026-07-01-FEAT-hook-doc-conformance-test]]"
priority: high
effort: L
tags: [ulk, hooks, sentinel, verify, anti-entropy, discipline, quality]
---

# Epic — Durcir les gates anti-entropie

> Déclencheur : post LinkedIn de Marc Tallec — *« L'IA code vite. Très vite. Parfois
> trop vite… On ne génère pas seulement du code. On génère de l'entropie au km. »*
> Audit du câblage ulk existant (verify 65 + sentinel.sh) → trois trous.

## Constat de l'audit (2026-07-01)

| Garde | Existe ? | Anti-entropie ? | Contraignant ? |
|---|---|---|---|
| verify (65) — task-runner 3.1.5 / bruce 5.0 | ✅ matrice 3×3 réelle | ✅ spec↔code, KISS, cohérence | ❌ **prompt-level** — l'agent suit son propre prompt, override partout |
| hook `sentinel.sh` (PreToolUse) | ✅ vrai code harness, `decision: block` | ❌ garde sécu/contexte/coût, **jamais** verify | ⚠️ **mou** — flag auto-`touch`é par le même agent, 3 bypass, opt-in |
| `mode: gate` (durcissement documenté) | ❌ **documenté, pas codé** | — | — |

Le seul rempart réellement hors-prompt (`sentinel.sh`) ne protège pas contre l'entropie
décrite dans le post : il garde secrets/coût, pas la dérive produit / l'usine à gaz.
Et ulk accumule **sa propre entropie** : `sentinel-protocol.md:118` documente un
`mode: gate` (« le flag seul ne suffit pas — exige une preuve que les checks ont tourné »)
que `sentinel.sh` n'implémente pas. Une option qui ne fait pas ce qu'elle dit — exactement
le mal dénoncé.

## Principe directeur — comment éviter l'entropie

L'entropie n'est pas un problème d'IA, c'est un problème de **divergence silencieuse entre
trois surfaces qui devraient s'accorder** :

```
Intention  (specs, CLAUDE.md, protocoles _shared/)
Implémentation  (code, hooks Go/bash)
Interface  (options exposées : flags, modes, frontmatter)
```

L'entropie croît quand **ajouter une option est gratuit et la laisser diverger est indolore**.
La parade n'est pas un « système magique » (le post s'en moque à raison) ni plus d'options —
c'est rendre la divergence **détectable et coûteuse à créer**. Cinq règles, appliquées à ulk
lui-même :

1. **Aucune option sans enforcement testé** — tout mode/flag documenté doit avoir un test
   qui prouve qu'il se comporte comme écrit. `mode: gate` en est le contre-exemple vivant.
   → W3 (test de conformité doc↔code des hooks).
2. **Un gate doit être infalsifiable, pas bavard** — un gate que le même agent peut
   `touch`-clear est du théâtre. Exiger une preuve-de-travail (proof-of-work) fraîche.
   → W1 (`mode: gate` réel).
3. **Déplacer la contrainte hors du prompt quand elle compte** — un hook harness bat une
   instruction de prompt qui peut être ignorée ou sur-écrite. → W2 (verify dans la cascade).
4. **Soustraction par défaut (KISS)** — avant d'ajouter une option, vérifier qu'un mécanisme
   existant ne la couvre pas. ulk le pratique déjà (21 agents archivés) — le maintenir.
5. **Source de vérité unique + dérivés testés** — `design.md`, `registry.json` sont déjà
   des sources uniques. Étendre la logique : les modes du sentinel définis une fois,
   testés contre leur doc.

**Méta-principe** : *l'entropie est un problème de conformité.* verify (65) vérifie déjà
spec↔code pour les projets utilisateurs. L'insight de cet epic : **appliquer la philosophie
de verify à l'outillage de ulk lui-même** — ulk doit se vérifier (dogfooding). W3 est cette
brique.

## Non-objectifs

- Ne pas casser le flux rapide : W1 et W2 restent **opt-in** (`.ulk/config.json`, `mode`).
- Ne pas transformer ulk en usine à gaz de gates (règle 4) : trois cartes ciblées, pas un
  framework de policy.
