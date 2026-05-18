---
title: "SPIKE-004 — Caveman Output Mode sur 2b3"
date: 2026-04-29
status: DONE
verdict: ADOPT-CONDITIONAL
epic: Token Optimizers
debloque: INTG-006 (skill /caveman) · TOK-003 (décision invocation)
tags: [spike, tokens, caveman, 2b3, output]
---

# SPIKE-004 — Caveman Output Mode sur 2b3

## Objectif

Mesurer la réduction de tokens de *sortie* obtenue en forçant 2b3 (08) à émettre ses rapports dans un style télégraphique ("caveman"), sur 5 scénarios de checkpoint représentatifs.

Distinct de `caveman-compress` (INTG-110) qui comprime les fichiers d'*entrée*. Ce spike cible l'output.

---

## Prompt Caveman ulk (v1)

```
Output style: terse. No preambles, no transitions, no meta-commentary.
Phase reports: one-liner or table. Status: emoji only (✅ ⚠️ ❌ 🚨).
Final report: compact table. No section headers unless structurally needed.
Commit message: conventional format, ≤72 chars, no filler line.
No "Bonne continuation", no trailing summaries, no "I will now...".
On errors/blocks: preserve technical details (file, line, pattern). Do not compress.
```

> Règle critique : en présence d'une issue bloquante (Phase 1 BLOQUÉE, 🚨 sécurité), désactiver le mode caveman pour cette phase. La lisibilité prime sur l'économie en cas d'alerte.

---

## Méthodologie

5 scénarios construits à partir du format de rapport défini dans `framework/agents/session/08-2b3.md` §§ 5.4 et rapports de phase.

Mesure : nombre de caractères (output) / 4 = tokens approximatifs.
Scope mesuré : Phase 0 annonce → Phase 5.4 rapport final (hors phases 5.5-5.7 obsidian/mobile/memory).

---

## Mesures

### S1 — Checkpoint clean (3 fichiers .md, 0 issue)

**Mode normal (1 108 chars ≈ 277 tokens)**
```
🔍 2b3 — Fin de session
Fichiers dans le scope : 3 fichiers
  • framework/agents/audit/05-vision.md
  • framework/agents/audit/45-sargeras.md
  • framework/agents/session/11-robocop.md

Démarrage des 5 étapes...

✅ Phase 1 terminée
  Typecheck : OK  |  Lint : OK  |  Tests : SKIP  |  Scan : 0 TODO/FIXME

✅ Phase 1.5 terminée — Conformité CLAUDE.md
  Règles vérifiées : 8 · Conformes : 8 ✅ · Violations : 0

✅ Phase 2 terminée
  Docs mises à jour : aucune mise à jour requise

✅ Phase 3 : 0 tâches → Done | 0 tâches → In Progress | 0 TODOs ajoutés

✅ Phase 4 : /simplify Skippé — fichiers .md uniquement

✅ Phase 4.5 : /pr-review-toolkit Skippé (docs only)

✅ Phase 4.6 : Secrets : Aucun  |  Injection : Aucun

═══════════════════════════════════════
  2b3 — Session terminée ✅
═══════════════════════════════════════

📝 Commit : 0ec591d — feat(agents): INTG-011 — hint /symbols dans vision, sargeras, robocop

Résumé de session :
  Phase 1 (Code)          : OK
  Phase 1.5 (CLAUDE.md)   : OK
  Phase 2 (Docs)          : aucune mise à jour
  Phase 3 (Todo)          : 0 cochés / 0 ajoutés
  Phase 4 (Simplification): Skippé
  Phase 4.5 (Code Review) : Skippé (docs only)
  Phase 4.6 (Sécurité)    : OK
  Phase 5 (Commit)        : feat(agents): INTG-011

Fichiers commités : 05-vision.md · 45-sargeras.md · 11-robocop.md

À faire ensuite :
  • git push

Bonne continuation 🐺
```

**Mode caveman (184 chars ≈ 46 tokens)**
```
3 fichiers .md · 1-4.6: ✅✅—— skip skip ✅
0ec591d feat(agents): INTG-011 — hint /symbols dans vision, sargeras, robocop
files: 05-vision.md 45-sargeras.md 11-robocop.md
next: git push
```

**Gain S1 : −277 → −46 = −83%**

---

### S2 — Checkpoint doc-only (CLAUDE.md + README, 0 issue)

**Normal (858 chars ≈ 215 tokens)**
```
🔍 2b3 — Fin de session
Fichiers dans le scope : 2 fichiers
  • CLAUDE.md
  • README.md

✅ Phase 1 terminée
  Typecheck : SKIP (pas de TS/JS)  |  Lint : SKIP  |  Scan : 0 TODO/FIXME

✅ Phase 1.5 terminée — Conformité CLAUDE.md
  Règles vérifiées : 5 · Conformes : 5 ✅

✅ Phase 2 terminée
  CLAUDE.md mis à jour (section Skill /symbols) · README.md mis à jour

✅ Phase 3 : 1 tâche → Done (INTG-010) | 0 TODOs ajoutés

✅ Phase 4 : /simplify Skippé (docs only)

✅ Phase 4.5 : Skippé (docs only)

✅ Phase 4.6 : Skippé (docs only)

═══════════════════════════════════════
  2b3 — Session terminée ✅
═══════════════════════════════════════

📝 Commit : f64438f — feat(tokens): SPIKE-003 + INTG-010 — /symbols skill

Résumé de session :
  Phase 1 (Code)          : SKIP (docs)
  Phase 1.5 (CLAUDE.md)   : OK
  Phase 2 (Docs)          : 2 fichiers mis à jour (CLAUDE.md, README.md)
  Phase 3 (Todo)          : 1 coché / 0 ajoutés
  Phase 4-4.6             : Skippé (docs only)
  Phase 5 (Commit)        : feat(tokens): SPIKE-003 + INTG-010

Fichiers commités : CLAUDE.md · README.md

À faire ensuite :
  • git push

Bonne continuation 🐺
```

**Caveman (163 chars ≈ 41 tokens)**
```
2 fichiers doc · skip 1/4/4.5/4.6
2: CLAUDE.md README.md MAJ · 3: 1→Done
f64438f feat(tokens): SPIKE-003 + INTG-010 — /symbols skill
files: CLAUDE.md README.md · next: git push
```

**Gain S2 : −215 → −41 = −81%**

---

### S3 — Checkpoint avec lint warnings + TODOs (3 fichiers .ts)

**Normal (1 612 chars ≈ 403 tokens)**
```
🔍 2b3 — Fin de session
Fichiers dans le scope : 3 fichiers
  • src/parser.ts
  • src/utils.ts
  • src/index.ts

✅ Phase 1 terminée
  Typecheck : OK
  Lint : 3 warnings
    - no-unused-vars: src/utils.ts:42
    - no-unused-vars: src/utils.ts:87
    - no-unused-vars: src/index.ts:12
  Tests : SKIP (pas de tests)
  Scan qualité :
    TODOs/FIXMEs : 2
      - TODO: src/parser.ts:156 "handle edge case for empty arrays"
      - FIXME: src/utils.ts:42 "remove debug log before prod"
    console.log : 1 (src/utils.ts:42) ← warning signalé

✅ Phase 1.5 terminée — Conformité CLAUDE.md
  Règles vérifiées : 6 · Conformes : 6 ✅ · Violations : 0

✅ Phase 2 terminée
  docs/spec.md mis à jour (section parser)

✅ Phase 3 : 2 tâches → Done | 0 → In Progress
  TODOs ajoutés au Backlog :
    - [ ] TODO src/parser.ts:156 "handle edge case empty arrays" <!--added:2026-04-29-->
    - [ ] FIXME src/utils.ts:42 "remove debug log" <!--added:2026-04-29-->

✅ Phase 4 : /simplify OK — 2 modifications mineures (src/utils.ts, src/parser.ts)
  Tests : SKIP

✅ Phase 4.5 : /pr-review-toolkit OK — aucune issue détectée

✅ Phase 4.6 : Secrets : Aucun  |  Injection : Aucun

═══════════════════════════════════════
  2b3 — Session terminée ✅
═══════════════════════════════════════

📝 Commit : abc1234 — feat(parser): improve spec parser robustness

Résumé de session :
  Phase 1 (Code)          : OK (3 warnings lint — non bloquants)
  Phase 1.5 (CLAUDE.md)   : OK
  Phase 2 (Docs)          : 1 fichier mis à jour (docs/spec.md)
  Phase 3 (Todo)          : 2 cochés / 2 TODOs ajoutés
  Phase 4 (Simplification): 2 modifications mineures
  Phase 4.5 (Code Review) : OK — aucune issue
  Phase 4.6 (Sécurité)    : OK
  Phase 5 (Commit)        : feat(parser): improve spec parser robustness

Fichiers commités : src/parser.ts · src/utils.ts · src/index.ts · docs/spec.md

À faire ensuite :
  • [ULK-XXX] NEXT P0 task
  • git push

Bonne continuation 🐺
```

**Caveman (408 chars ≈ 102 tokens)**
```
3 fichiers TS

1: ✅ lint:3warn utils.ts:42,87 index.ts:12 · 2×todo parser.ts:156 utils.ts:42 · 1×console.log
1.5: ✅ · 2: spec.md MAJ · 3: 2→Done +2todo backlog · 4: 2 simp · 4.5: ✅ · 4.6: ✅
abc1234 feat(parser): improve spec parser robustness
files: parser.ts utils.ts index.ts spec.md
todo+: parser.ts:156 utils.ts:42
next: [ULK-XXX] · git push
```

**Gain S3 : −403 → −102 = −75%**

*Note : les données techniques (fichier:ligne) sont préservées en mode caveman — règle critique respectée.*

---

### S4 — Checkpoint avec violation CLAUDE.md (2 fichiers .ts)

**Normal — extrait Phase 1.5 uniquement (740 chars ≈ 185 tokens)**
```
⚠️ Phase 1.5 — Violations CLAUDE.md détectées

  1. ⚠️ src/components/UserProfile.tsx — Convention de nommage
     Attendu  : PascalCase pour les composants React (défini dans CLAUDE.md § Architecture)
     Trouvé   : userProfile.tsx (camelCase)

  2. ⚠️ src/hooks/useAuth.ts — Import layers
     Attendu  : les hooks ne doivent pas importer depuis pages/ (règle layers CLAUDE.md § Architecture)
     Trouvé   : import { useRouter } from '../pages/auth' (violation layer UI→page)

Rapport Phase 1.5 :
  Règles vérifiées : 7 · Conformes : 5 ✅ · Violations : 2 ⚠️

(Correction ⚠️ triviale appliquée : renommage proposé, import corrigé)
```

**Caveman Phase 1.5 (178 chars ≈ 45 tokens)**
```
1.5: 2⚠️
  UserProfile.tsx: nommage→PascalCase (CLAUDE.md §Archi)
  useAuth.ts: import layer violation pages/→hooks/ interdit
  → fix proposé: renommage + import corrigé
```

**Gain S4 phase 1.5 : −185 → −45 = −76%**
*(les informations de correction restent lisibles)*

---

### S5 — Checkpoint avec tâches todo cochées (2 fichiers agents .md)

**Normal (1 148 chars ≈ 287 tokens)**
```
🔍 2b3 — Fin de session
Fichiers dans le scope : 2 fichiers
  • framework/tools/cli-registry.json
  • docs/todo.md

✅ Phase 1 terminée
  Typecheck : SKIP  |  Lint : SKIP  |  Tests : SKIP  |  Scan : 0 TODO/FIXME

✅ Phase 1.5 terminée — Conformité CLAUDE.md
  Règles vérifiées : 3 · Conformes : 3 ✅

✅ Phase 2 terminée
  Docs mises à jour : aucune mise à jour requise

✅ Phase 3 : 7 tâches → Done (ULK-227..233)
  Mouvements :
    ULK-227 → Done <!--done:2026-04-29-->
    ULK-228 → Done <!--done:2026-04-29-->
    ULK-229 → Done <!--done:2026-04-29-->
    ULK-230 → Done <!--done:2026-04-29-->
    ULK-232 → Done <!--done:2026-04-29-->
    ULK-233 → Done <!--done:2026-04-29-->
    ULK-234 → Done <!--done:2026-04-29-->

✅ Phase 4 : /simplify Skippé (docs only)

✅ Phase 4.5 : Skippé (docs only)  |  Phase 4.6 : Skippé (docs only)

═══════════════════════════════════════
  2b3 — Session terminée ✅
═══════════════════════════════════════

📝 Commit : 05b2207 — feat(registry): ULK-227..234 — 14 CLIs ajoutées

Résumé de session :
  Phase 1 (Code)          : SKIP
  Phase 1.5 (CLAUDE.md)   : OK
  Phase 2 (Docs)          : aucune
  Phase 3 (Todo)          : 7 cochés / 0 ajoutés
  Phase 4-4.6             : Skippé (docs only)
  Phase 5 (Commit)        : feat(registry): ULK-227..234

Fichiers commités : cli-registry.json · docs/todo.md

À faire ensuite :
  • [INTG-011] Hint /symbols dans agents code-heavy
  • git push

Bonne continuation 🐺
```

**Caveman (196 chars ≈ 49 tokens)**
```
2 fichiers doc · skip 1/4/4.5/4.6
3: 7→Done ULK-227..233
05b2207 feat(registry): ULK-227..234 — 14 CLIs ajoutées
files: cli-registry.json docs/todo.md
next: INTG-011 · git push
```

**Gain S5 : −287 → −49 = −83%**

---

## Tableau récapitulatif

| Scénario | Normal (tokens) | Caveman (tokens) | Gain |
|----------|----------------|------------------|------|
| S1 Clean (3 .md) | 277 | 46 | **−83%** |
| S2 Doc-only (2 .md) | 215 | 41 | **−81%** |
| S3 Lint warnings + TODOs (3 .ts) | 403 | 102 | **−75%** |
| S4 Violation CLAUDE.md (phase 1.5) | 185* | 45* | **−76%** |
| S5 Todo cochées (7 tâches) | 287 | 49 | **−83%** |
| **Moyenne** | **273** | **57** | **−79%** |

*S4 : phase 1.5 seulement (scénario partiel pour isoler la phase la plus sensible)*

---

## Lisibilité des messages de commit

Les messages de commit en mode caveman restent en format conventionnel standard — aucune dégradation :

| Normal | Caveman | Δ |
|--------|---------|---|
| `feat(agents): INTG-011 — hint /symbols dans vision, sargeras, robocop` | identique | 0 |
| `feat(registry): ULK-227..234 — 14 CLIs ajoutées` | identique | 0 |

Conclusion : le mode caveman ne touche pas au contenu du commit, uniquement aux rapports verbaux entre phases.

---

## Règles d'application

À partir des mesures, les règles suivantes s'imposent :

| Contexte | Mode | Justification |
|----------|------|---------------|
| Rapport final Phase 5.4 (tout OK) | Caveman ✅ | −79% tokens, lisibilité suffisante |
| Rapports de phase intermédiaires (tout OK) | Caveman ✅ | |
| Phase 1 BLOQUÉE (erreurs compilation) | Normal ❌ | Préserver la lisibilité de la stack trace |
| Phase 1.5 violation ⚠️ (warning) | Caveman semi ⚠️ | Garder fichier:ligne + règle, supprimer prose |
| Phase 4.6 🚨 secret détecté | Normal ❌ | Alerte critique — verbosité intentionnelle |
| Messages de commit | Conventionnel toujours | Consommés par git log, PR descriptions |

---

## Gain estimé sur la session 2b3 complète

Les rapports représentent ~30% des output tokens d'une session 2b3 (le reste : lecture de fichiers, analyse, corrections). Gain global estimé sur une session 2b3 :

- **Checkpoints clean** : −79% sur 30% = **−24% tokens totaux session**
- **Checkpoints avec issues** : −50% sur 30% = **−15% tokens totaux session**
- Moyenne : **−18 à −24% sur les sessions 2b3**

Ramené au budget : sessions 2b3 ≈ 5% du budget total → **−1 à −2% budget global** (~$3-7/mois sur baseline $353).

Modeste en valeur absolue, mais sans coût d'implémentation : le prompt est déclaratif, pas de code.

---

## Verdict : ADOPT-CONDITIONAL

**Adopté avec conditions :**

1. **Appliquer caveman à 2b3 uniquement en "mode clean"** (aucun issue bloquant détecté en Phase 1 / 4.6)
2. **Le rapport final (Phase 5.4) est toujours caveman** — c'est le plus verbeux et le moins critique
3. **Préserver la verbosité sur** : Phase 1 BLOQUÉE, Phase 4.6 🚨, commit messages
4. **Décision TOK-003** : implémenter comme flag `caveman: true` dans le frontmatter agent + skill `/caveman` opt-in globale (les deux — voir INTG-006/007)

**Débloque :**
- INTG-006 : skill `/caveman` — system prompt opt-in global
- INTG-007 : frontmatter `caveman: true` sur 2b3 (08) en première implémentation
- TOK-003 : décision fermée (les deux modes, voir règle ci-dessus)
