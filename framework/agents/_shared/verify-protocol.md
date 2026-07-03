# Verify Protocol — implementation matches spec

> Source de vérité pour la **vérification spec ↔ code** : matrice à 3 dimensions
> (completeness × correctness × coherence) × 3 sévérités (CRITICAL / WARNING /
> SUGGESTION), inspirée du workflow `/opsx:verify` d'OpenSpec (Fission-AI, MIT)
> et adaptée à l'écosystème ulk (Faru cards + mode obsidian legacy).
>
> Référence : `framework/agents/session/65-verify.md` (slash command `/ulk:verify`).
>
> **Note Opus 4.8 (2026-05-28)** : Opus 4.8 est ~4× moins susceptible que 4.7 de laisser passer un défaut dans son propre code sans le signaler, et flague plus volontiers les incertitudes. Le filet `/ulk:verify` (et son câblage 2b3 / bruce / task-runner) reste néanmoins **obligatoire** : le modèle est plus honnête, pas infaillible — la matrice de conformité capture les écarts spec ↔ code qu'aucune auto-évaluation ne remplace.

---

## Quand l'invoquer

| Contexte | Moment | Action |
|----------|--------|--------|
| Fin de tâche sur une carte Faru | Avant `bruce` archive ou `task-runner` close | `/ulk:verify <slug>` |
| Checkpoint fin de session | 2b3 Phase 4.7 | Automatique sur cartes touchées |
| Pré-PR | Avant `gh pr create` | `/ulk:verify` (sans arg → liste les cartes en cours) |
| Doute sur conformité | À tout moment | `/ulk:verify <slug>` |

**Ne pas confondre avec** :
- `khadgar (02)` → tests fonctionnels/perf/visuels (le code marche-t-il ?)
- `sargeras (45)` → audit 10 axes scoré (qualité globale du repo)
- `ed209 (52)` → audit sécurité OWASP
- `robocop (11)` → fix erreurs build/CI

`/ulk:verify` répond à **une seule** question : *« le code livré correspond-il à ce qui a été spécifié ? »*.

---

## Cibles supportées

### Mode faru (défaut depuis 2026-05-18)

Carte unique `docs/backlog/YYYY-MM-DD-TYPE-<slug>/CARD.md` contenant les sections :

| Section CARD.md | Sert à vérifier |
|-----------------|-----------------|
| `## Tasks` (cases `- [ ]` / `- [x]`) | **Completeness** |
| `## Requirements` ou `## Specs` ou `## Critères de done` | **Correctness** |
| `## Design` ou `## Architecture` ou `## Décisions` | **Coherence** |
| `## Scénarios` ou `## Acceptance criteria` | **Correctness** (scenarios) |

### Mode obsidian (legacy)

- Tasks : `docs/todo.md` (board Obsidian Kanban — cartes `- [ ]` dans colonne `## In Progress` ou `## Done`)
- Specs : `docs/07-spec/spec.md` (frontmatter Obsidian + wikilinks + callouts)
- Design : `docs/design.md` (source de vérité design, `_shared/design-source-protocol.md`)

L'agent **DOIT** détecter le mode via `grep -m1 '^doc-mode:' CLAUDE.md` (cf. faru-protocol.md § Détection du mode) avant de choisir ses sources.

---

## La matrice 3 × 3

| Dimension | Question | Sources | Méthode |
|-----------|----------|---------|---------|
| **Completeness** | A-t-on fait tout ce qui était prévu ? | `## Tasks` + `## Requirements` | Parse checkboxes · grep requirements → code |
| **Correctness** | Ce qui est fait, est-ce conforme à l'intention ? | `## Requirements` + `## Scénarios` + code | Mapping requirement → file:line · check scenarios → tests |
| **Coherence** | Le code respecte-t-il les décisions design / patterns projet ? | `## Design` + `docs/design.md` + conventions du repo | Extract decisions · vérifier suivi dans le code |

Trois sévérités pour chaque finding :

| Sévérité | Critère | Conséquence |
|----------|---------|-------------|
| 🔴 **CRITICAL** | Bloque l'archive de la carte | Doit être corrigé avant `bruce` archive / `gh pr merge` |
| 🟠 **WARNING** | Devrait être corrigé | Note ajoutée dans le rapport, archive autorisé avec mention |
| 🟡 **SUGGESTION** | Nice-to-fix | Ajouté en backlog ou ignoré |

**Règle d'or anti-faux-positifs** (héritée de `base-rules.md` § *Dégradation gracieuse*) :
en cas d'incertitude, préférer **SUGGESTION > WARNING > CRITICAL**. Le but est de
signaler sans bloquer un flux pour un doute.

---

## Ne pas faire confiance au rapport

> Importé de `requesting-code-review` + `task-reviewer-prompt` (obra/superpowers, MIT).
> *« a stated rationale never downgrades a finding's severity »* ·
> *« the plan's authorship does not grade its own work; the human decides »*.

Le reviewer juge **le diff**, pas le récit qui l'accompagne. Le rapport de l'implémenteur,
le rationale d'un plan, les commentaires de code et les messages de commit sont des
**allégations non vérifiées** — ils orientent la lecture, ils ne la concluent pas.

| Règle | Conséquence |
|-------|-------------|
| Un rationale énoncé **ne baisse jamais** la sévérité d'un finding | « laissé tel quel par YAGNI », « simple volontairement » ne neutralisent pas un défaut réel |
| Un travail ne se note pas lui-même | Que le plan ou le code affirme sa propre conformité ne vaut pas vérification ; l'humain tranche |
| Défaut **mandaté par le plan** | Si le brief exige explicitement ce que la grille traite comme défaut (test qui n'assert rien, duplication verbatim) → finding **WARNING** labellisé *plan-mandated* ; ne pas le supprimer, laisser l'humain arbitrer |
| Louange avant issues | Reconnaître les points forts réels **avant** de lister les problèmes — une louange juste rend les critiques crédibles, elle ne les adoucit pas |

**Red Flag de review** : se surprendre à écrire *« le rapport dit que c'est testé, donc OK »*
→ stop, lire le diff et le test soi-même (cf. `base-rules.md` § *Verification Gate*).

### Calibration des sévérités

Reprend les définitions du `task-reviewer-prompt` de Superpowers, mappées sur la
nomenclature ulk (CRITICAL / WARNING / SUGGESTION) :

| Sévérité ulk | Équivalent Superpowers | Définition |
|--------------|------------------------|------------|
| 🔴 **CRITICAL** | Critical | Le code ne fait pas ce que la spec demande, casse un invariant, introduit une faille, ou un test ne teste rien. **Bloque l'archive.** |
| 🟠 **WARNING** | Important | Divergence réelle spec ↔ code, couverture manquante, défaut *plan-mandated*. Devrait être corrigé ; archive autorisé avec mention. |
| 🟡 **SUGGESTION** | Minor | Style, nommage, micro-duplication sans risque. Nice-to-fix. |

La calibration **ne dépend pas** de ce que l'auteur dit de son code — seulement de
l'écart observé entre le diff et l'intention spécifiée.

---

## Pipeline canonique (6 étapes)

### 1. Sélection de la cible

Si `<slug>` fourni → procéder directement.
Si absent → **`AskUserQuestion` obligatoire** (cf. `base-rules.md` § *Sélection ambiguë*). Lister les cartes ayant des `## Tasks` non-vides, marquer `(In Progress)` les cartes avec checkboxes non cochées.

**Jamais d'auto-sélection** ("la plus récente", "celle de la branche", etc.).

### 2. Chargement de la carte + détection du gradient

```bash
# Mode faru
DOC_MODE=$(grep -m1 '^doc-mode:' CLAUDE.md | sed 's/.*:[[:space:]]*//' | tr -d '"' || echo "faru")
CARD="docs/backlog/<slug>/CARD.md"
[ -f "$CARD" ] || { echo "🚨 carte introuvable : $CARD"; exit 2; }

# Détecter les sections présentes
has_tasks=$(grep -qE '^##[[:space:]]+(Tasks|Sous-tâches|Tâches)' "$CARD" && echo 1 || echo 0)
has_reqs=$(grep -qE '^##[[:space:]]+(Requirements|Specs|Critères|Acceptance)' "$CARD" && echo 1 || echo 0)
has_design=$(grep -qE '^##[[:space:]]+(Design|Architecture|Décisions)' "$CARD" && echo 1 || echo 0)
```

**Gradient de vérification** (graceful degradation, cf. `base-rules.md`) :

| Sections présentes | Checks exécutés | Checks sautés |
|---|---|---|
| tasks seules | completeness | correctness, coherence |
| tasks + requirements | completeness + correctness | coherence |
| tasks + requirements + design | les 3 | aucun |
| aucune (carte vide) | 🚨 minimum vital absent → exit 2 | — |

### 3. Vérification **Completeness**

**3.1 — Task completion**
- Parser `## Tasks` → compter `- [ ]` (open) vs `- [x]` (done)
- Pour chaque case non cochée → finding **CRITICAL** : *« Tâche non terminée : <description> »*
- Recommandation : *« Compléter ou marquer fait si déjà implémenté »*

**3.2 — Spec coverage**
- Pour chaque entry de `## Requirements` :
  - Extraire 3-5 mots-clés métier
  - `grep -rE` dans `src/` ou répertoires de code (selon stack)
  - Si 0 match → **CRITICAL** : *« Requirement non trouvé dans le code : <nom> »*
  - Si match faible → **WARNING** : *« Implémentation possible mais ambiguë »*

### 4. Vérification **Correctness**

**4.1 — Requirement → file:line mapping**
- Pour chaque requirement implémenté (étape 3.2) :
  - Identifier les `file:line` de l'implémentation
  - Lire le contexte (fonction, classe)
  - Si l'implémentation semble diverger de l'intention → **WARNING** : *« Possible divergence spec ↔ code à `<file>:<line>` »*

**4.2 — Scenario coverage**
- Pour chaque entry de `## Scénarios` ou `## Acceptance criteria` :
  - Chercher un test couvrant le cas (pattern : nom du scenario en mots-clés dans `*test*`, `*spec*`, `*.test.*`)
  - Si aucun test trouvé → **WARNING** : *« Scénario non couvert par un test : <nom> »*
  - Recommandation : *« Ajouter un test ou un cas manuel documenté »*

### 5. Vérification **Coherence**

**5.1 — Design adherence**
- Extraire les décisions de `## Design` (lignes `Décision:`, `Approach:`, `Architecture:`, ou paragraphes contenant *« on choisit »*, *« on n'utilise pas »*)
- Pour chaque décision → vérifier le suivi dans le code
- Si contradiction → **WARNING** : *« Décision design non respectée : <décision> à `<file>:<line>` »*
- Si `## Design` absent → skip cette section (noter dans rapport : *« design adherence skipped — pas de section Design »*)

**5.2 — Pattern consistency**
- Comparer les fichiers nouveaux/modifiés aux conventions du repo
- Naming (camelCase vs kebab-case selon stack), structure de dossiers, gestion d'erreurs
- Déviations → **SUGGESTION** : *« Pattern divergent : <fichier> n'utilise pas la convention <X> vu dans le reste du repo »*

### 6. Rapport final

Format obligatoire (markdown structuré) :

```markdown
## Verify Report — <slug>

> Carte : `docs/backlog/<slug>/CARD.md`
> Mode : <faru|obsidian> · Gradient : <tasks|tasks+reqs|full>
> Date : YYYY-MM-DD HH:MM

### Scorecard

| Dimension    | Statut                                |
|--------------|---------------------------------------|
| Completeness | X/Y tâches · Z/W requirements couverts|
| Correctness  | M/N requirements mappés · K scénarios |
| Coherence    | <Suivi · ou N issues>                 |

### CRITICAL (bloque l'archive)
- [ ] <description> — *Recommandation : <action>* — `<file>:<line>` si applicable

### WARNING (à corriger)
- [ ] <description> — *Recommandation : <action>* — `<file>:<line>`

### SUGGESTION (nice-to-fix)
- [ ] <description> — *Recommandation : <action>*

### Checks sautés
- <check> — <raison>

### Verdict
- Si CRITICAL > 0 : 🔴 **N critical issue(s)** — fix obligatoire avant archive
- Si WARNING > 0 et CRITICAL = 0 : 🟠 **Ready for archive** (avec N warnings notées)
- Si tout vert : 🟢 **All checks passed** — ready for archive
```

**Emplacement du rapport** :
- Inline (stdout) si invoqué via `/ulk:verify` directement
- `docs/audits/verify-<slug>-YYYYMMDD.md` si invoqué par 2b3 phase 4.7 (archivage)

---

## Heuristiques

### Anti-faux-positifs

| Situation | Préférer |
|-----------|----------|
| Mot-clé absent du code mais sémantique présente | SUGGESTION plutôt que WARNING |
| Pattern dévie mais code fonctionne | SUGGESTION plutôt que CRITICAL |
| Requirement vague (*« doit être performant »*) | Noter *« requirement non testable, skip »*, pas de finding |
| Tâche non cochée mais implémentation visible | WARNING (à cocher) plutôt que CRITICAL |

### Actionabilité

Chaque issue **DOIT** comporter une recommandation concrète. Interdit :
- *« Considérer une revue »*
- *« Améliorer la qualité »*
- *« Optimiser ce code »*

Acceptable :
- *« Cocher la case dans CARD.md ligne 42 si la tâche est faite »*
- *« Ajouter un test couvrant le scénario X dans `tests/billing.test.ts` »*
- *« Renommer `MyClass` en `BillingHandler` pour suivre la convention du module »*

### Recovery / `/rewind`

Si le rapport est trop confus ou si l'agent dérive : `/rewind` au début de la phase 3, demander à l'utilisateur de préciser le scope (ex : *« verify completeness only »*).

---

## Câblage agents

| Agent | Rôle vis-à-vis du verify-protocol |
|-------|-----------------------------------|
| **`/ulk:verify` (65)** | Implémentation directe du protocole (cf. `agents/session/65-verify.md`) |
| **`bruce (25)`** | Avant `archive` d'une carte → invoque `/ulk:verify` ; bloque si CRITICAL |
| **`2b3 (08)`** | Phase 4.7 (après code review, avant commit) → run automatique sur cartes touchées |
| **`task-runner (04)`** | Avant marquage `done` d'une carte → run automatique |
| **`robocop (11)`** | Pas concerné (corrige les builds, pas la conformité spec) |
| **`khadgar (02)`** | Coexiste : QA fonctionnelle ≠ verify spec. Les deux peuvent être enchaînés. |
| **`sargeras (45)`** | Audit transversal ≠ verify carte. Sargeras peut citer verify mais ne le remplace pas. |
| **`sentinel.sh` (hook, W2)** | Point d'entrée **harness** : en cascade pre-push faru + cartes touchées, verify émet une preuve `pass`/`fail` dans `sentinel-log.jsonl` (exit 0 → `pass`, exit 1 → `fail`). En `mode: gate`, un CRITICAL bloque le `git push` hors-prompt. Voir `_shared/sentinel-protocol.md` § *Extension verify*. |

> **Prompt-level vs harness-level** : les câblages 2b3 / bruce / task-runner ci-dessus
> sont *prompt-level* (l'agent choisit de suivre son prompt, override possible). Le point
> d'entrée `sentinel.sh` (W2) est *harness-level* : le hook bloque réellement le push en
> `mode: gate`, sans dépendre du bon vouloir de l'agent. C'est l'axe anti-entropie de
> l'epic `2026-07-01-milestone-anti-entropy-gates` (règle #3 : déplacer la contrainte hors
> du prompt quand elle compte).

---

## Anti-patterns interdits

| Anti-pattern | Pourquoi c'est mauvais | Bonne pratique |
|--------------|------------------------|----------------|
| Auto-sélectionner « la dernière carte » | Risque erreur sur scope (ULK-205 a déjà coûté 4h) | `AskUserQuestion` obligatoire (base-rules.md) |
| Marquer CRITICAL une convention de style | Faux positif → bruit → désensibilisation | SUGGESTION pour le style, CRITICAL pour code manquant |
| Sauter silencieusement les checks impossibles | L'utilisateur ne sait pas ce qui a été vérifié | Section **Checks sautés** obligatoire |
| Reformuler le requirement dans le finding | Tautologie inutile | Citer le requirement par son nom + finding factuel |
| Recommander un refactor non demandé | Hors scope verify | Verify constate, ne refactore pas — escalader à `simplify` |
| Verify sans rapport écrit | Pas d'audit trail | Toujours produire le bloc *Verify Report* (inline ou fichier) |

---

## Évolution

- **v1.0** — protocole de base, slash command, câblage 2b3 phase 4.7
- **v1.1** (cet ajout) — câblage `bruce` Phase 5.0 (pre-audit gate, bloque si CRITICAL)
  + `task-runner` Phase 3.1.5 (pre-done gate, override possible avec motif)
- **v1.2** (2026-07-04, W2) — point d'entrée **harness** : `sentinel.sh` ajoute verify à
  la cascade pre-push (faru + cartes poussées), preuve `pass`/`fail` dans `sentinel-log.jsonl`,
  bloquant en `mode: gate`. Premier gate verify réellement hors-prompt.
- **v2.0** (envisagé) — mode `--ci` (json output, exit code != 0 sur CRITICAL) pour les routines cloud

Source d'inspiration : `src/core/templates/workflows/verify-change.ts` d'OpenSpec
(github.com/Fission-AI/OpenSpec, MIT, ~v1.3.1). Adaptation ulk : Faru cards, mode
obsidian legacy, héritage `base-rules.md` (AskUserQuestion + graceful degradation).
