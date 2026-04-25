# vault-harmonize — Mode Harmonize de Lovecraft (47)

> Workflow complet d'harmonisation documentaire avec détection d'état automatique.
> Utilisé par lovecraft (47) via `lovecraft harmonize [--dry-run|--auto|--state]`.

---

## Vue d'ensemble

```
docs/ état inconnu
   ▼
Phase 1 : Diagnostic complet
   ▼
Phase 2 : Détection d'état → EMPTY | PARTIAL | DRIFTED | HEALTHY | OBSIDIAN_READY
   ▼
Phase 3 : Construction du plan de migration
   ▼
Phase 4 : Confirmation utilisateur (ou --auto)
   ▼
Phase 5 : Backup → docs/_archive-YYYY-MM-DD-HHMM/
   ▼
Phase 6 : Exécution (délégation à friday/shuri/strange/obsidian-vault)
   ▼
Phase 7 : Validation + diff before/after
   ▼
Phase 8 : Rapport
```

**Différence avec les autres modes lovecraft :**
- `audit` — rapporte, n'agit pas
- `init` — uniquement si doc vide
- `full` — reconstruit mais ne migre pas l'existant
- `harmonize` — triaje l'état, construit un plan explicite, applique avec backup

---

## Phase 1 : Diagnostic complet

> Annoncer : "Phase 1/8 : Diagnostic complet de docs/"

```bash
find docs/ -type f -name "*.md" 2>/dev/null | sort
find docs/ -type d 2>/dev/null | sort
```

Pour chaque fichier, extraire :
- **Présence frontmatter** : `head -1 file.md == "---"`
- **Champs frontmatter** : title, type, category, date, status, tags
- **Nommage** : kebab-case ? date ISO si applicable ? caractères interdits ?
- **Dossier** : cohérent avec le type ?
- **Liens** : markdown `[...](...)` et wikilinks `[[...]]`
- **Liens cassés** : liens internes pointant vers fichiers absents
- **Date dernière modif** : `stat -c %Y` ou `git log -1 --format=%ai`
- **Doublons potentiels** : titres similaires ou contenus redondants

Résultat : table interne `inventory` (une ligne par fichier).

---

## Phase 2 : Détection d'état

> Annoncer : "Phase 2/8 : Classification de l'état"

| État | Critères |
|------|----------|
| **EMPTY** | Pas de `docs/` OR ≤ 2 fichiers .md AND pas de `spec.md` AND pas de `todo.md` |
| **PARTIAL** | Quelques fichiers MAIS manque ≥ 2 essentiels (spec, todo, README) AND pas de MOC |
| **DRIFTED** | >5 fichiers MAIS ≥ 30% sans frontmatter OR ≥ 30% mal nommés OR liens cassés |
| **HEALTHY** | Tous les essentiels présents, frontmatter ≥ 90%, nommage OK, pas de liens cassés |
| **OBSIDIAN_READY** | HEALTHY + `.obsidian/` présent + `_HOME.md` MOC présent |

**Score de migration (0-100) :**
- 40 pts : fichiers avec frontmatter conforme
- 20 pts : nommage conforme
- 20 pts : bonne catégorie/dossier
- 10 pts : pas de liens cassés
- 10 pts : pas de doublons

```
🔍 État détecté : DRIFTED
📊 Score actuel : 42/100

Inventaire :
  • Fichiers .md totaux        : 18
  • Avec frontmatter conforme  : 6 (33%)
  • Mal nommés                 : 4
  • À déplacer                 : 7
  • Liens cassés               : 12
  • Doublons potentiels        : 2

Documents essentiels :
  ✅ spec.md  ❌ todo.md  ✅ README.md  ❌ context.md  ❌ MOC
```

---

## Phase 3 : Construction du plan de migration

> Annoncer : "Phase 3/8 : Construction du plan"

### Stratégie par état

| État | Délégation principale |
|------|-----------------------|
| **EMPTY** | shuri (01) mode=full + strange (16) si code présent |
| **PARTIAL** | shuri (01) modes individuels + friday (09) |
| **DRIFTED** | friday (09) + actions internes |
| **HEALTHY** | obsidian-vault (39) |
| **OBSIDIAN_READY** | obsidian-vault (39) mode=update |

### Verbes d'action atomiques

| Verbe | Description | Délégation |
|-------|-------------|------------|
| `move` | Déplacer vers le bon dossier | (interne) |
| `rename` | Renommer (kebab-case + date) | (interne) |
| `add-frontmatter` | Ajouter le frontmatter manquant | friday (09) |
| `fix-frontmatter` | Compléter les champs manquants | friday (09) |
| `merge` | Fusionner deux fichiers similaires | (interne, avec confirmation) |
| `fix-links` | Réparer les liens cassés | (interne) |
| `generate` | Créer un essentiel manquant | shuri / strange / friday |
| `obsidianize` | Ajouter .obsidian/ + MOC + wikilinks | obsidian-vault (39) |
| `archive` | Déplacer un fichier obsolète | (interne) |

### Affichage du plan

```
📋 PLAN DE MIGRATION (DRY-RUN)
Total : 23 actions sur 18 fichiers

│ #  │ Action          │ Source                    │ Destination                │ Délégation    │
│  1 │ rename          │ docs/Audit Code.md        │ docs/03-audits/audit-...   │ (interne)     │
│  2 │ add-frontmatter │ docs/guide-setup.md       │ (in-place)                 │ friday (09)   │
│  3 │ generate        │ (absent)                  │ docs/todo.md               │ shuri (01)    │
│  4 │ fix-links       │ docs/01-specs/spec.md     │ 4 liens cassés             │ (interne)     │
│  5 │ merge           │ docs/old-readme.md        │ README.md (avec confirm)   │ (interne)     │
│  6 │ obsidianize     │ (toute la doc)            │ docs/.obsidian/ + _HOME.md │ obsidian-vault│

Score projeté après migration : 89/100 (était 42/100, +47)
```

---

## Phase 4 : Confirmation utilisateur

> Annoncer : "Phase 4/8 : Confirmation"

**Mode interactif (défaut)** — via `AskUserQuestionTool` :
```
Options :
  1. Tout appliquer (avec backup)
  2. Sélectif (choisir par catégorie d'action)
  3. Dry-run uniquement (écrire plan dans docs/_meta/)
  4. Annuler
```

**Mode `--auto`** : appliquer tout sauf `merge` (qui devient `archive`).

**Mode `--dry-run`** : sauter phases 5-6, écrire le plan dans `docs/_meta/migration-plan-YYYY-MM-DD-HHMM.md` et stop.

**Mode `--state`** : phases 1+2 uniquement, afficher l'état + score et stop.

---

## Phase 5 : Backup (toujours)

> Annoncer : "Phase 5/8 : Backup avant migration"

```bash
BACKUP_DIR="docs/_archive-$(date +%Y-%m-%d-%H%M)"
mkdir -p "$BACKUP_DIR"
cp -r docs/*.md docs/00-meta docs/01-specs "$BACKUP_DIR/" 2>/dev/null || true

# Snapshot inventory
find docs/ -type f -name "*.md" -not -path "*_archive*" | while read f; do
  echo "$f $(stat -c '%s %Y' "$f" 2>/dev/null || stat -f '%z %m' "$f")"
done > "$BACKUP_DIR/inventory.txt"
```

Toujours dans `docs/` pour rester versionnable par git si l'utilisateur commit.

```
💾 Backup créé : docs/_archive-2026-04-08-1530/
   Fichiers sauvegardés : 18 | Taille : 245 KB
```

---

## Phase 6 : Exécution du plan

> Annoncer : "Phase 6/8 : Application du plan"

### Actions internes (lovecraft direct)

**`move`** : `git mv "$SRC" "$DEST"` (préfère `git mv` pour préserver l'historique)

**`rename`** : calculer kebab-case + date ISO → `git mv "$OLD" "$NEW"` → mettre à jour les références

**`fix-links`** : si la cible a été renommée/déplacée → mettre à jour le lien ; sinon signaler

**`merge`** : garder frontmatter du plus récent + corps fusionné avec section "## Contenu fusionné depuis [autre fichier] (YYYY-MM-DD)" → archiver l'autre

**`archive`** : `git mv "$FILE" docs/_archive/`

### Actions déléguées

**`add-frontmatter` / `fix-frontmatter`** → déléguer friday (09) avec liste précise des fichiers.

**`generate`** — selon le type cible :

| Fichier à générer | Agent | Mode |
|---|---|---|
| `docs/spec.md` | shuri (01) | mode=spec |
| `docs/todo.md` | shuri (01) | mode=todo |
| `docs/context.md` | friday (09) | mode=context |
| `docs/README.md` | shuri (01) | mode=sync |
| `docs/00-meta/index.md` | friday (09) | mode=index |
| `docs/_HOME.md` | obsidian-vault (39) | mode=moc |
| `docs/01-cahier-des-charges-*.md` | strange (16) | mode=full |

**`obsidianize`** → obsidian-vault (39) mode=full ou update.

### Mise à jour des références après rename/move

Grep tous les `.md` du projet (y compris `CLAUDE.md`, `README.md`, `agents/**/*.md`) pour mettre à jour les liens vers les anciens paths.

### Continue on error

Si une action échoue → signaler, passer à la suivante. **Ne jamais rollback automatiquement** — le backup est là pour ça.

---

## Phase 7 : Validation + diff

> Annoncer : "Phase 7/8 : Validation post-migration"

Re-faire un mini-diagnostic et calculer le nouveau score :

```
SCORE       : 42/100 → 89/100 (+47)
FICHIERS    : 18 → 23 (+5 générés)
FRONTMATTER : 6 → 22 (+16 OK)
LIENS CASSÉS: 12 → 0 (-12)
DOUBLONS    : 2 → 0 (-2)
```

Lister les actions qui ont échoué s'il y en a.

---

## Phase 8 : Rapport final

```
╔══════════════════════════════════════════════╗
║       HARMONIZE — lovecraft ✅               ║
╚══════════════════════════════════════════════╝

📊 État avant : DRIFTED (42/100) → après : OBSIDIAN_READY (89/100) (+47)

✅ Renommés : 4 | Déplacés : 7 | Frontmatter : 12 | Liens fixés : 10
✅ Générés  : 4 (todo.md, context.md, _HOME.md, index)
✅ Archivés : 1 | Obsidianisé : .obsidian/ + MOC + wikilinks
⚠️ Échecs   : 3 (voir détails)

💾 Backup : docs/_archive-2026-04-08-1530/

Prochaines étapes :
  • git add docs/ && git commit -m "docs(harmonize): migrate to ulk structure"
  • lovecraft requirements | lovecraft memory
```

---

## Règles absolues du mode harmonize

1. **Backup avant tout** — toujours créer `docs/_archive-YYYY-MM-DD-HHMM/` avant d'appliquer
2. **Pas de rollback auto** — continuer en cas d'échec ; le backup est la safety net
3. **Délégation max** — friday/shuri/strange/obsidian-vault font le travail spécialisé
4. **`merge` jamais en auto** — confirmer ou archiver à la place
5. **Préserve l'historique git** — `git mv` plutôt que `mv`
6. **Mise à jour des références** — grep les autres fichiers après rename/move
7. **Plan explicite** — afficher le plan AVANT d'agir, sauf `--auto`
8. **Idempotent** — sur un état HEALTHY, juste sync (ne rien casser)
9. **Non destructif** — `archive` plutôt que `delete`, jamais `rm`
