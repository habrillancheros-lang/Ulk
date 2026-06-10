# vault-memory — Mode Memory de Lovecraft (47)

> Boucle de mémoire automatique entre sessions Claude.
> Utilisé par lovecraft (47), 2b3 (08) phase 5.7, godspeed (00) phase 1.5.
> Référence de spec : `_shared/memory-protocol.md`

---

## Flux global

```
MEMORY.md (staging)
    │ capture
    ▼
docs/_memory/ (vault Obsidian persistant)
    │ distribute
    ▼
docs/_memory/VAULT-DIGEST.md (bloc <!-- vault:begin --> ... <!-- vault:end -->)
    │ surface (lecture — pointé depuis CLAUDE.md, chargé à la demande)
    ▼
Godspeed / Bruce / nouvelle session
```

### Sous-commandes

| Sous-commande | Action | Délègue à |
|---|---|---|
| `lovecraft memory capture` | MEMORY.md → docs/_memory/ | (interne — lovecraft écrit le vault) |
| `lovecraft memory distribute` | docs/_memory/ → docs/_memory/VAULT-DIGEST.md | shuri (01) mode=sync |
| `lovecraft memory surface` | Résumé du vault (lecture seule) | (interne) |
| `lovecraft memory` | Pipeline complet : capture → distribute → surface | les deux ci-dessus |

---

## Sous-commande 1 : `capture`

### Capture-1 — Détecter MEMORY.md

```bash
test -f MEMORY.md && echo "MEMORY_EXISTS" || echo "MEMORY_ABSENT"
wc -l MEMORY.md 2>/dev/null
```

- **Si absent** : afficher `ℹ️ Pas de MEMORY.md à capturer` et passer directement à `distribute`.
- **Si vide (< 5 lignes)** : afficher `ℹ️ MEMORY.md vide, rien à capturer` et skip.

### Capture-2 — Parser MEMORY.md

Lire `MEMORY.md` et identifier les sections :

| Section | Catégorie cible |
|---------|----------------|
| `## Lessons` | `lesson` → `docs/_memory/03-lessons/` |
| `## Patterns` | `pattern` → `docs/_memory/04-patterns/` |
| `## Mistakes` | `mistake` → `docs/_memory/07-mistakes/` |
| `## Insights` | `insight` → `docs/_memory/08-insights/` |
| `## Rules` | `rule` → `docs/_memory/01-rules/` |
| `## Research` | `research` → `docs/_memory/09-research/` |

Pour chaque entrée `### [titre]` dans une section, extraire :
- Titre (→ `title:` frontmatter + nom de fichier slugifié)
- Bloc YAML inline (```yaml ... ```) qui suit immédiatement
- Contenu markdown (jusqu'à `---` ou prochain `###`)

Enrichir le frontmatter : `title`, `category`, `project` (depuis `package.json`/`Cargo.toml`/nom dossier), `date` (aujourd'hui ISO), `captured_from: MEMORY.md`, `status: active`.

**Confidence scoring** — ajouter `confidence:` (entier 0-100) + `entry_type:` selon la nature de l'entrée :

| `entry_type` | Confidence initiale | Signification |
|---|---|---|
| `Pattern` | 70 | Comportement récurrent observé (≥2 occurrences) |
| `Pitfall` | 80 | Erreur avérée avec impact documenté |
| `Decision` | 60 | Choix architectural — peut être révisé |
| `Learning` | 65 | Observation nouvelle, moins éprouvée |

Si `entry_type` absent → déduire depuis `category` : `rule` → `Pattern/75`, `mistake` → `Pitfall/80`, `lesson`/`insight` → `Learning/65`, `research` → `Decision/60`.

**Règles de scoring** (appliquées par `lovecraft memory dream` et `lovecraft memory surface`) :
- **Decay** : `-1` par semaine depuis `date` (plancher : `20`)
- **Boost** : `+5` chaque fois que l'entrée est référencée dans `surface` ou chargée dans une session (plafonné à `confidence_initial + 25`)
- Stocker les deux valeurs : `confidence_initial:` (immuable) + `confidence:` (vivant)

Exemple de frontmatter complet :
```yaml
---
title: Ne jamais mocker la base de données dans les tests
category: rule
entry_type: Pitfall
confidence_initial: 80
confidence: 78
date: 2026-05-01
project: ulk
captured_from: MEMORY.md
status: active
---
```

### Capture-3 — Vérifier le vault

```bash
test -d docs/_memory && echo "VAULT_EXISTS" || echo "VAULT_ABSENT"
```

**Si absent**, créer la structure + `00-MOC.md` :

```bash
mkdir -p docs/_memory/{01-rules,03-lessons,04-patterns,07-mistakes,08-insights,09-research}
```

```markdown
---
title: Memory Vault — [Nom du projet]
type: meta | category: meta | date: YYYY-MM-DD | tags: [moc, memory]
---

# Memory Vault — [Nom du projet]
> Source : MEMORY.md capturé via 2b3 ou hooks.

- [[01-rules|Règles]] · [[03-lessons|Lessons]] · [[04-patterns|Patterns]]
- [[07-mistakes|Mistakes]] · [[08-insights|Insights]] · [[09-research|Research]]

Stats : Total [N] · Dernière capture [date]
```

### Capture-4 — Créer/merger les entrées

Écrire chaque entrée directement (lovecraft) :
- Créer `<slug>.md` avec frontmatter + contenu
- Si titre similaire existe (>0.85) → merger : garder frontmatter récent + section "## MAJ YYYY-MM-DD"

**Slug** : kebab-case du titre, max 60 chars.

### Capture-5 — Mettre à jour le MOC

Ajouter la nouvelle entrée dans `docs/_memory/00-MOC.md` sous la section appropriée.

### Capture-6 — Archiver MEMORY.md

```bash
mkdir -p .claude/memory-archive
mv MEMORY.md .claude/memory-archive/MEMORY-$(date +%Y-%m-%d-%H%M).md
```

MEMORY.md est archivé (jamais supprimé) pour traçabilité.

### Capture-7 — Rapport capture

```
✅ Memory capture terminée

📥 Entrées capturées : [N]  (Lessons [N] · Patterns [N] · Mistakes [N] · Insights [N] · Rules [N])
   Merges : [N] | Nouvelles : [N]

📁 Archive : .claude/memory-archive/MEMORY-YYYY-MM-DD-HHMM.md
🗺️  MOC mis à jour : docs/_memory/00-MOC.md

→ Prochaine étape suggérée : lovecraft memory distribute
```

---

## Sous-commande 2 : `distribute`

### Distribute-1 — Vérifier le vault

```bash
test -d docs/_memory && echo "OK" || echo "MISSING"
find docs/_memory -name "*.md" -not -name "00-MOC.md" 2>/dev/null | wc -l
```

Si vault absent ou vide → `ℹ️ Pas de vault à distribuer` et stop.

### Distribute-2 — Détecter le projet courant

```bash
basename "$PWD"
test -f package.json && cat package.json | grep '"name"' | head -1
test -f Cargo.toml && grep '^name' Cargo.toml | head -1
```

Extraire `project_name` + `project_stack` (ts, rust, swift, python…).

### Distribute-3 — Filtrer les entrées

Pour chaque `*.md` dans `docs/_memory/**` (sauf MOC), inclure si :
- `frontmatter.project == project_name`
- OR `frontmatter.project == "global"` / `frontmatter.scope == "global"`
- OR `frontmatter.severity == "critical"`
- OR (`frontmatter.category == "rule"` AND `frontmatter.enforcement == "strict"`)
- OR `intersection(frontmatter.tags, [project_stack, ...]) != empty`

Trier par `severity desc` → `date desc`. Limiter à **20 entrées max** (anti-bloat VAULT-DIGEST.md).

### Distribute-4 — Construire le bloc VAULT-DIGEST.md

```markdown
<!-- vault:begin -->
# Knowledge Vault — Digest (auto-généré par lovecraft)

> Synthèse des entrées pertinentes de `docs/_memory/`. Dernière MAJ : YYYY-MM-DD.
> Ne pas éditer manuellement — régénéré à chaque `lovecraft memory distribute`.

### 🔴 Lessons critiques (severity: critical)
- **[Titre](03-lessons/slug.md)** — Résumé en 1 phrase (max 120 chars).

### ⚠️ Mistakes à éviter
- **[Titre](07-mistakes/slug.md)** — Résumé en 1 phrase.

### 🧩 Patterns recommandés
- **[Titre](04-patterns/slug.md)** — Résumé en 1 phrase.

### 📏 Rules actives
- **[Titre](01-rules/slug.md)** — Résumé en 1 phrase.

### 💡 Insights récents
- **[Titre](08-insights/slug.md)** — Résumé en 1 phrase.
<!-- vault:end -->
```

**Résumé en 1 phrase** : première phrase du contenu jusqu'au premier point, max 120 caractères.

### Distribute-5 — Injection idempotente dans VAULT-DIGEST.md

Cible depuis 2026-06-01 : `docs/_memory/VAULT-DIGEST.md` (externalisé de CLAUDE.md
pour alléger le contexte toujours-chargé ; CLAUDE.md garde un pointeur
`@docs/_memory/VAULT-DIGEST.md`).

Déléguer à `shuri (01) mode=sync` :
```
Action : injecter ou remplacer le bloc <!-- vault:begin -->...<!-- vault:end -->
         dans docs/_memory/VAULT-DIGEST.md.
Règles :
  1. Fichier/bloc existant → remplacer son contenu
  2. Fichier absent → le créer avec le bloc complet
  3. Hash identique → NE PAS réécrire
  4. Vérifier que CLAUDE.md contient bien le pointeur @docs/_memory/VAULT-DIGEST.md
     (l'ajouter dans la section « Knowledge Vault » sinon)
```

### Distribute-6 — Rapport distribute

```
✅ Memory distribute terminée

📤 docs/_memory/ → docs/_memory/VAULT-DIGEST.md
   Entrées dans le vault : [N total]
   Retenues : [N] (Critical [N] · Project [N] · Stack [N])
   VAULT-DIGEST.md : [bloc remplacé | créé | identique, skip] · pointeur CLAUDE.md : [ok]
```

---

## Sous-commande 3 : `surface`

> Lecture seule — conçu pour être appelé par godspeed/bruce/gandalf. Ne pose pas de questions, n'écrit rien.

```bash
find docs/_memory/01-rules -name "*.md" | wc -l   # etc. pour chaque catégorie
```

Pour chaque catégorie, lister les 5 entrées les plus récentes (par mtime ou `date:` frontmatter).

```
VAULT MEMORY — résumé
━━━━━━━━━━━━━━━━━━━━━
stats:
  total: [N]  rules: [N]  lessons: [N] ([N critical])
  patterns: [N]  mistakes: [N]  insights: [N]  research: [N]

derniere_capture:      [date]
derniere_distribution: [date | "jamais"]

top_recent:
  - [lesson|critical] Titre court (date)
  - [mistake|corrected] Titre court (date)
  - [pattern] Titre court (date)

alerts:
  - MEMORY.md > 100 lignes → "capture nécessaire"
  - vault > 30 jours sans MAJ → "potentiellement obsolète"
  - CLAUDE.md sans bloc vault → "distribute jamais lancé"
━━━━━━━━━━━━━━━━━━━━━
```

---

## Pipeline complet (`lovecraft memory`)

```
1. Annoncer "Phase 1 : Memory capture"
2. Exécuter capture (si MEMORY.md présent)
3. Annoncer "Phase 2 : Memory distribute"
4. Exécuter distribute
5. Annoncer "Phase 3 : Memory surface (rapport)"
6. Exécuter surface
7. Rapport global :
   ╔══════════════════════════════════════╗
   ║   MEMORY LOOP — lovecraft ✅        ║
   ╚══════════════════════════════════════╝
   📥 Capture    : [N entrées | skip]
   📤 Distribute : [N entrées dans CLAUDE.md | skip]
   🔍 Surface    : [stats du vault]

   Prochaine session : Godspeed lira automatiquement le résumé.
```

---

## Règles absolues du mode memory

1. **Écriture directe** — lovecraft (47) crée les fichiers du vault ; shuri (01) injecte le digest. Lovecraft orchestre, filtre et écrit le vault.
2. **Non destructif** — MEMORY.md est archivé, jamais supprimé.
3. **Idempotent** — relancer `memory distribute` ne crée pas de noise git si le bloc est identique.
4. **Filtrage strict** — max 20 entrées dans CLAUDE.md.
5. **Surface en lecture seule** — ne écrit jamais.
6. **Compatible avec hooks** — sous-commandes non-interactives (pour `Stop` hook et `SessionStart` hook).
7. **Pas de question utilisateur** — sauf si `memory` sans sous-commande ET vault absent.
