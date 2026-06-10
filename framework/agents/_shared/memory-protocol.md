# Memory Protocol — Knowledge Vault Loop

> Source de vérité pour la **mémoire automatique** ulk : capture des learnings de session,
> stockage en vault Obsidian, distribution dans docs/_memory/VAULT-DIGEST.md (pointé depuis CLAUDE.md).
> Lu par : `47-lovecraft`, `08-2b3`, `00-godspeed`, `34-gandalf`, `01-shuri`.

---

## Vue d'ensemble

```
Session active
   │
   ├── Claude écrit ses learnings → MEMORY.md (projet, racine)
   │
   └── Fin de session (2b3 / hook Stop)
              │
              ▼
       lovecraft memory capture
              │ écrit directement
              ▼
       lovecraft (47) ──► docs/_memory/<categorie>/<entry>.md
              │             (frontmatter + wikilinks)
              ▼
       lovecraft memory distribute
              │ délègue à
              ▼
       shuri (01) mode=sync ──► docs/_memory/VAULT-DIGEST.md (bloc <!-- vault:begin --> ... <!-- vault:end -->)
              │                   (pointé depuis CLAUDE.md, chargé à la demande)
              ▼
       Session suivante
              │
              ▼
       godspeed scan ──► lovecraft memory surface ──► résumé pertinent dans le diagnostic
```

**Invariant leçons (2026-06-10)** : **une leçon = un fichier vault** (`docs/_memory/<categorie>/<entry>.md`). Les runs longs autonomes (thor 74, loki 75, managed agents) écrivent leurs leçons dans `MEMORY.md` (une leçon par entrée) **avant** leur phase Report — lovecraft les capture ensuite en un fichier par leçon.

**Principe** : MEMORY.md est un **staging file** transient. Le vault Obsidian est la **source de vérité persistante**. `docs/_memory/VAULT-DIGEST.md` (pointé depuis CLAUDE.md) est la **surface de distribution** vers les nouvelles sessions.

> **Cycle de consolidation REM-style** : voir `_shared/auto-dream-protocol.md`. **Capture écrit, dream nettoie.**
> Auto Dream est l'étape 4 de la boucle : elle merge les doublons, normalise les horodatages relatifs, archive les obsolètes et reconstruit `00-MOC.md`. Déclenchement automatique (hook) quand 24h écoulées + 5 sessions, ou manuel via `lovecraft memory dream` ou « consolidate my memory files ».

---

## 1. Format `MEMORY.md` (staging projet)

Fichier créé/édité à la racine du projet par Claude pendant la session. Format libre avec sections obligatoires.

### Structure

```markdown
# MEMORY — [nom du projet]

> Staging file pour les learnings de session. Sera capturé par `lovecraft memory capture`.
> Format : sections par catégorie. Une entrée = un bloc `### [titre]` avec frontmatter inline.

## Lessons

### Leptos Router injecte un `<main>` qui casse la chaîne de hauteurs CSS
```yaml
category: lesson
subcategory: architecture
severity: major
tags: [leptos, css, layout]
```

Le router Leptos enveloppe automatiquement les routes dans un `<main>` qui n'a pas
`height: 100%`. Toute chaîne de hauteurs basée sur `html, body { height: 100% }`
casse silencieusement. **Fix** : ajouter `main { height: 100% }` global.

---

## Patterns

### Toujours typer les paramètres d'URL en deux étapes
```yaml
category: pattern
subcategory: typescript
tags: [next, routing, types]
```

Étape 1 : extraire en `string`. Étape 2 : valider via Zod schema. Évite les
erreurs de coercition implicite et donne des messages d'erreur lisibles.

---

## Mistakes

### Tenté un rebase sur une branche partagée — perdu 2h
```yaml
category: mistake
severity: major
corrected: true
tags: [git, workflow]
```

Avais rebasé `feature-x` qui avait déjà été pushée et utilisée par un collègue.
**Correction** : revert + merge classique. **Règle** : `git rebase` uniquement
sur des branches locales jamais pushées.

---

## Insights

### shadcn/ui v4 a cassé l'API `cn()`
```yaml
category: insight
tags: [shadcn, breaking-change]
```

`cn()` ne prend plus de tableaux imbriqués. Migration : aplatir tous les appels.
```

### Catégories valides

| Section MEMORY.md | category dans frontmatter | Va dans le vault |
|---|---|---|
| `## Lessons` | `lesson` | `docs/_memory/03-lessons/` |
| `## Patterns` | `pattern` | `docs/_memory/04-patterns/` |
| `## Mistakes` | `mistake` | `docs/_memory/07-mistakes/` |
| `## Insights` | `insight` | `docs/_memory/08-insights/` |
| `## Rules` | `rule` | `docs/_memory/01-rules/` |
| `## Research` | `research` | `docs/_memory/09-research/` |

### Champs frontmatter

| Champ | Obligatoire | Valeurs |
|---|---|---|
| `category` | ✅ | `lesson` / `pattern` / `mistake` / `insight` / `rule` / `research` |
| `subcategory` | ⚪ | Libre (`architecture`, `debugging`, `workflow`, `typescript`…) |
| `severity` | ⚪ (lessons + mistakes) | `critical` / `major` / `minor` |
| `tags` | ✅ | Array (min 1, max 8) |
| `corrected` | ⚪ (mistakes) | `true` / `false` |
| `scope` | ⚪ (patterns) | `global` / `project` / `stack:nuxt` / etc. |
| `enforcement` | ⚪ (rules) | `strict` / `advisory` |

`title`, `date`, `project` sont **dérivés automatiquement** par lovecraft à la capture (pas besoin de les écrire dans MEMORY.md).

---

## 2. Vault Obsidian — Structure `docs/_memory/`

Le vault de mémoire est un sous-dossier dédié dans le vault Obsidian existant (`docs/`). Il **cohabite** avec les autres documents (`docs/01-specs/`, `docs/03-audits/`, etc.) sans interférer.

```
docs/
├── _memory/                    # ← Vault de mémoire Claude (NOUVEAU)
│   ├── 00-MOC.md              # Map of Content du memory vault
│   ├── 01-rules/              # Règles comportementales
│   ├── 03-lessons/            # Lessons hard-won
│   │   ├── architecture/
│   │   ├── debugging/
│   │   ├── performance/
│   │   └── workflow/
│   ├── 04-patterns/           # Patterns réutilisables
│   ├── 07-mistakes/           # Erreurs corrigées
│   ├── 08-insights/           # Observations
│   └── 09-research/           # Investigations
│
├── 00-meta/                    # Existant (non touché)
├── 01-specs/                   # Existant
├── _HOME.md                    # MOC racine du vault Obsidian (existant)
└── todo.md                     # Existant
```

**Pourquoi `_memory/` (préfixé underscore)** :
- Trié en haut (comme `_HOME.md`)
- Distinct visuellement de la doc projet
- N'entre pas en collision avec `00-meta`, `01-specs` etc.

### Format d'une entrée vault

Chaque entrée est un fichier `.md` standalone avec frontmatter complet :

```markdown
---
title: Leptos Router injecte un <main> qui casse la chaîne de hauteurs CSS
category: lesson
subcategory: architecture
project: rustynotes
severity: major
tags: [leptos, css, layout]
date: 2026-04-08
captured_from: MEMORY.md
status: active
---

# Leptos Router injecte un `<main>` qui casse la chaîne de hauteurs CSS

Le router Leptos enveloppe automatiquement les routes dans un `<main>` qui n'a pas
`height: 100%`. Toute chaîne de hauteurs basée sur `html, body { height: 100% }`
casse silencieusement.

**Fix** : ajouter `main { height: 100% }` global.

## Voir aussi
- [[../04-patterns/css-height-chains|CSS Height Chains pattern]]
```

### Règles de nommage des fichiers

- **kebab-case** : `leptos-router-main-height-chain.md`
- Dérivé automatiquement du titre par lovecraft (slugification)
- Si collision : suffixe `-2`, `-3`, …
- Max 60 caractères

### Dédup

À la capture, lovecraft compare le titre normalisé (lowercase, sans ponctuation) contre les entrées existantes de la même catégorie. Si match :
- **Score similarité ≥ 0.85** : merge (ajoute le contenu en bas avec date)
- **Score < 0.85** : nouvelle entrée distincte

---

## 3. Distribution dans `docs/_memory/VAULT-DIGEST.md`

Lovecraft `memory distribute` injecte un bloc dans `docs/_memory/VAULT-DIGEST.md`,
**toujours au même endroit**, délimité par des marqueurs HTML. Depuis 2026-06-01
le digest est **externalisé** de `CLAUDE.md` (qui ne garde qu'un pointeur
`@docs/_memory/VAULT-DIGEST.md`) pour ne pas charger le vault à chaque session.

### Marqueurs

```markdown
<!-- vault:begin -->
# Knowledge Vault — Digest (auto-généré par lovecraft)

> Synthèse des entrées pertinentes du `docs/_memory/`. Dernière MAJ : 2026-04-08.
> Ne pas éditer manuellement — régénéré à chaque `lovecraft memory distribute`.

### Lessons critiques (severity: critical)
- **[Leptos Router <main> Breaks Height Chain](03-lessons/architecture/leptos-router-main-height-chain.md)** — Le router Leptos enveloppe automatiquement les routes dans un `<main>` sans `height: 100%`. Fix : `main { height: 100% }` global.

### Mistakes à éviter (corrected)
- **[Rebase sur branche partagée](07-mistakes/rebase-shared-branch.md)** — Ne jamais rebaser une branche déjà pushée.

### Patterns recommandés
- **[Two-step URL param typing](04-patterns/two-step-url-param-typing.md)** — Extract en string, valider en Zod.

### Rules actives
- **[Always test at three layers](01-rules/test-three-layers.md)** — Unit + integration + e2e.

<!-- vault:end -->
```

### Règles de filtrage

`distribute` ne pousse PAS tout. Il filtre par pertinence :

| Critère | Action |
|---|---|
| `project: <projet courant>` | ✅ Toujours inclure |
| `project: global` ou `scope: global` | ✅ Toujours inclure |
| `severity: critical` | ✅ Toujours inclure (cross-project) |
| `category: rule` ET `enforcement: strict` | ✅ Toujours inclure |
| `category: mistake` ET `corrected: true` | ✅ Inclure si tag matche stack projet |
| Autres | ⚪ Inclure si tag matche stack projet (sinon skip) |

**Quota** : max 20 entrées dans le bloc. Au-delà, lovecraft sélectionne par recency × severity.

### Idempotence

- Si le bloc `<!-- vault:begin -->...<!-- vault:end -->` existe déjà dans `docs/_memory/VAULT-DIGEST.md` → remplacer son contenu
- Si le fichier n'existe pas → le créer avec le bloc complet (+ vérifier le pointeur dans `CLAUDE.md`)
- Hash de contenu : si le nouveau bloc est identique à l'ancien → ne pas réécrire (évite git noise)

---

## 4. Intégration agents

### `47-lovecraft` (orchestrateur)

Mode `memory` avec sous-commandes :
- `lovecraft memory capture` → lit MEMORY.md, écrit les entrées dans `docs/_memory/<cat>/`, archive MEMORY.md
- `lovecraft memory distribute` → lit `docs/_memory/`, filtre, délègue à `shuri (01) mode=sync`
- `lovecraft memory surface` → lit `docs/_memory/`, retourne un résumé court (10-20 entrées) pour Godspeed/Bruce
- `lovecraft memory dream [--force] [--dry-run]` → **(AUTO-DREAM)** consolidation REM-style : merge doublons (similarité ≥ 0.85), normalise horodatages relatifs en dates absolues, archive obsolètes (`> 90j` + non-référencées), promeut patterns récurrents en règles, reconstruit `00-MOC.md`. Conditions auto : 24h + 5 sessions (`.claude/state/auto-dream.json`). Sandbox d'écriture stricte : `docs/_memory/**` (inclut le bloc `VAULT-DIGEST.md`) uniquement. Lock file pour concurrence multi-instances. Voir `_shared/auto-dream-protocol.md`.
- `lovecraft memory curate [--dry-run] [--threshold-days N]` → scan vault, scoring pertinence, déduplication (similarité ≥ 0.85), archivage entrées obsolètes (score ≤ 0 + date > N jours, défaut 90) vers `docs/_memory/archive/` ; `--dry-run` par défaut (simulation sans écriture)
- `lovecraft memory audit [--since YYYY-MM-DD] [--verbose]` → liste les archives `.claude/memory-archive/MEMORY-*.md` avec méta-data (date, nb entrées `###`, catégories `##`) ; tableau Markdown + résumé statistique ; `--since` filtre par date ; `--verbose` ajoute les titres des entrées
- `lovecraft memory redact <target> [--dry-run] [--reason "..."]` → purge le contenu d'une archive (`archive:YYYY-MM-DD`) ou d'une entrée vault (`vault:<slug>`) pour PII/secret leak ; backup dans `.claude/memory-archive/redacted/` avant modification ; log dans `.ulk-reports/redact-log.jsonl` ; `--dry-run` par défaut (sécurité)
- `lovecraft memory sync [--dry-run] [--category <cat>] [--force]` → **(MEM-MA-001)** pousse `docs/_memory/` vers le `memory_store` du workspace Managed Agents ; pipeline S1-S5 (scan local sha256 → fetch workspace → diff → PUT avec `precondition` → log `.ulk-reports/memory-sync-<ts>.json`) ; gère les conflits `409` sans bloquer ; `--dry-run` affiche le diff sans pousser ; `--force` ignore la précondition
- `lovecraft memory pull [--dry-run] [--resolve-conflicts overwrite|skip|prompt] [--threshold N]` → **(MEM-MA-002)** tire le `memory_store` workspace vers `docs/_memory/` local ; pipeline P1-P5 (fetch paginé → compare sha256 → conflict detection → write fichiers → auto-PR suggérée si N_changes > seuil) ; défaut conflit = `skip` (jamais silencieux) ; `--threshold N` déclenche la suggestion `gh pr create` au-delà de N fichiers modifiés (défaut 10)

### `08-2b3` (checkpoint fin de session)

Nouvelle Phase 5.7 (après commit, avant rapport final) :
- Si `MEMORY.md` existe ET non vide → invoquer `lovecraft memory capture`
- Puis invoquer `lovecraft memory distribute` si nouvelles entrées capturées
- Non bloquant : si lovecraft échoue, continuer le checkpoint

### `00-godspeed` (diagnostic)

Nouvelle Phase 1.5 (après scan) :
- Si `docs/_memory/` existe → invoquer `lovecraft memory surface`
- Inclure le résumé dans le rapport `GODSPEED DIAGNOSTIC` sous une nouvelle clé `vault:`

### `34-gandalf` (health check)

Nouvelle Phase 5 (vault health) :
- Si `MEMORY.md` existe et > 100 lignes → alerte "MEMORY.md déborde, lance `lovecraft memory capture`"
- Si `docs/_memory/` existe et dernière modif > 30 jours → alerte "vault potentiellement obsolète"
- Si `docs/_memory/VAULT-DIGEST.md` absent (ou pointeur manquant dans CLAUDE.md) alors que vault existe → alerte "distribute jamais lancé"
- Si `.claude/state/auto-dream.json#last_run_at` > 7 jours alors que conditions remplies → alerte "Auto Dream désactivé ou cassé, lance `~/.claude/hooks/auto-dream.sh status`"

---

## 4.5. Curation du vault (ULK-244)

La curation maintient le signal/bruit optimal pour `lovecraft memory surface`. Deux niveaux :

### Curation LLM (lovecraft memory dream)

Consolidation sémantique avec LLM : merge doublons (similarité ≥ 0.85), normalisation horodatages, promotion patterns récurrents. Déclenché automatiquement (24h + 5 sessions) ou via `lovecraft memory dream`. Voir `auto-dream-protocol.md`.

### Curation Bash (vault-curate.sh)

Archivage mécanique sans LLM — utilisable en CI, hooks, cron. Outil : `framework/tools/vault-curate.sh`.

```bash
# Simulation (défaut — aucune écriture)
./framework/tools/vault-curate.sh --verbose

# Exécution réelle
./framework/tools/vault-curate.sh --execute

# Options
./framework/tools/vault-curate.sh --threshold-days=60   # seuil d'archivage
./framework/tools/vault-curate.sh --category=03-lessons # cibler une catégorie
```

**Règles d'archivage** : une entrée est archivée vers `05-archive/` si :
- âge > seuil (90j par défaut) **ET** `confidence` ≤ 20 (plancher decay), ou
- âge > 2× seuil (indépendamment du confidence)

**Déduplication** : entrées avec titre identique (insensible à la casse) → la plus ancienne est archivée.

**Hook post-session** : `.claude/hooks-examples/vault-curation.json` — curation silencieuse à chaque `Stop`.

### Catégories du vault

| Dossier | Usage |
|---------|-------|
| `01-rules/` | Conventions strictes, règles d'architecture ulk |
| `03-lessons/` | Apprentissages post-implémentation |
| `04-patterns/` | Patterns récurrents recommandés |
| `05-archive/` | Entrées archivées (auto-curate) — ne pas éditer manuellement |
| `07-mistakes/` | Erreurs à éviter, anti-patterns |
| `08-insights/` | Insights techniques et produit |
| `09-research/` | Explorations générales |
| `10-agents/` | Learnings spécifiques aux agents ulk (ex: robocop échoue sur X) |
| `11-decisions/` | Décisions architecturales et produit (ADR informels) |
| `12-spikes/` | Résultats de spikes de recherche ulk |
| `13-ops/` | Apprentissages opérationnels (install, CI, hooks) |

> **Règle** : pas de `SPEC.md` satellite dans le vault. Chaque entrée = un seul fichier `.md` avec frontmatter (`title`, `date`, `category`, `confidence`, `entry_type`).

---

## 5. Hooks (optionnels, installables via `install.sh --with-memory-loop`)

Trois recettes dans `.claude/hooks-examples/memory-loop.json` :

| Hook | Trigger | Action |
|---|---|---|
| `SessionStart` | Démarrage de session | `godspeed` (qui surface maintenant le vault) |
| `Stop` | Fin de session | `2b3` (qui capture maintenant dans le vault) |
| `PostToolUse` (errors) | Erreur d'outil | grep dans `docs/_memory/07-mistakes/` |

Les hooks ne sont **jamais activés par défaut**. L'utilisateur les copie dans son `~/.claude/settings.json`.

---

## 6. Règles absolues

1. **MEMORY.md est transient** — toujours archivé après capture (déplacé en `.claude/memory-archive/MEMORY-YYYY-MM-DD.md`)
2. **Le vault est versionné** — `docs/_memory/` est commité dans git, partageable en équipe
3. **Pas de duplication** — une entrée vit au vault, pas dans MEMORY.md ET dans le vault
4. **Distribute est idempotent** — relancer ne crée pas de noise git
5. **Surface n'écrit jamais** — lecture seule, retourne du texte
6. **Écriture directe** — lovecraft (47) écrit lui-même les entrées du vault (`docs/_memory/`) ; la distribution du digest passe par `shuri (01) mode=sync`
7. **Non bloquant** — la mémoire est un bonus, jamais un blocker pour 2b3 ou godspeed
8. **Le format frontmatter ulk reste compatible** — voir `_shared/base-rules.md`

---

## 7. Mapping rapide pour les agents

```
MEMORY.md ── parser ──> entrées catégorisées
                              │
                              ▼
lovecraft (47) ── crée ──> docs/_memory/<cat>/<slug>.md
                            (frontmatter complet, wikilinks)
                              │
                              ▼
shuri (01) mode=sync ── injecte ──> docs/_memory/VAULT-DIGEST.md (bloc vault:begin/end)
                              │
                              ▼
godspeed (00) ── lit ──> rapport diagnostic enrichi
gandalf (34) ── audite ──> alerte si vault stale
```

---

---

## 8. Rédaction des descriptions `memory_store` — MEM-MA-004

> Applicable aux agents portés sur Managed Agents qui utilisent `memory_store`.

### Règle fondamentale

La description d'une entrée `memory_store` est **un prompt destiné à Claude**, pas une étiquette pour l'humain.

Claude utilise la description pour décider si une mémoire est pertinente sans lire son contenu entier. Une description vague = mémoire jamais utilisée.

### Structure recommandée

```
<action que Claude doit faire> quand <condition d'activation>
```

**Mauvais :**
```
"auth_decision" : "Décision d'authentification du projet"
```

**Bon :**
```
"auth_decision" : "Lire avant de modifier tout code lié à l'auth, la session ou les tokens JWT — contient la décision d'architecture (Lucia v3, Redis sessions, pas de JWT stateless)"
```

### Patterns fréquents

| Pattern | Exemple |
|---------|---------|
| Décision architecturale | `"Lire avant de <toucher X> — contient la décision <Y> et les raisons"` |
| Contexte projet | `"Surface ce contexte à l'orchestrateur au début de chaque session sur <repo>"` |
| Erreur récurrente | `"Vérifier avant de <faire Z> — évite l'erreur <W> (reproduite 3 fois)"` |
| Préférence utilisateur | `"Appliquer quand l'utilisateur demande <type de tâche>"` |

### Anti-patterns

- ❌ Noms de fichiers génériques (`"spec_notes"`, `"context"`)
- ❌ Descriptions qui dupliquent le nom (`"auth_notes" : "Notes sur l'auth"`)
- ❌ Temps passé (`"utilisé lors du spike JWT"` — caduc après 1 semaine)

> Protocole défini le 2026-04-08. MEM-MA-004 ajouté 2026-04-30.
