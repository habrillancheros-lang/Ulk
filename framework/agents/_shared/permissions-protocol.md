# Permissions Protocol — ULK-242

> Mécanisme de déclaration du périmètre d'écriture autorisé par agent.
> Complémentaire à `refuses:` (ULK-241) — évalué après dans le même hook PreToolUse.

---

## Principe

`refuses:` = blocklist (ce que l'agent ne doit jamais faire, quelles que soient les circonstances).
`permissions:` = allowlist sur les chemins de fichiers (seuls les chemins listés sont autorisés en écriture).

Les deux mécanismes sont indépendants et cumulatifs. Un fichier peut être autorisé par `permissions:`
et quand même bloqué par `refuses:` (refuses gagne toujours).

**Scope** : `permissions:` s'applique uniquement aux outils de mutation fichier (Edit, Write, MultiEdit).
Les commandes Bash restent sous la responsabilité de `refuses:`.

---

## Frontmatter — Champs `permissions:` et `permissions_scope:`

```yaml
permissions: read-only         # Bloque tout Edit/Write/MultiEdit
# OU
permissions: scoped-write      # Autorise seulement les chemins listés dans permissions_scope:
permissions_scope:
  - "docs/**"
  - "CLAUDE.md"
  - "README.md"
# OU
permissions: full              # Aucune restriction (défaut implicite)
```

### Valeurs de `permissions:`

| Valeur | Outils bloqués | Outils autorisés |
|--------|----------------|-----------------|
| `read-only` | Edit, Write, MultiEdit (tous) | Read, Bash, Glob, Grep, WebFetch, Task |
| `scoped-write` | Edit/Write/MultiEdit hors `permissions_scope:` | Edit/Write dans les chemins autorisés |
| `full` | Aucun (pas de restriction fichier) | Tous |

### `permissions_scope:` (requis si `permissions: scoped-write`)

Liste de globs Unix (mêmes règles que `refuses:`). Appliquée sur le `file_path` de l'outil.

```yaml
permissions_scope:
  - "docs/**"              # Tout sous docs/
  - "CLAUDE.md"            # Fichier exact à la racine
  - "framework/agents/**"  # Agents uniquement
  - "*.md"                 # Tout fichier .md à la racine
```

---

## Relation avec `refuses:` (ULK-241)

Ordre d'évaluation dans le hook :

```
Tool call reçu
      │
      ▼
1. refuses: match? ─── OUI ──→ Bloquer/Log (refuses gagne)
      │ NON
      ▼
2. permissions: check?
      │
      ├── read-only + tool mutation? ──→ Bloquer
      │
      ├── scoped-write + file hors scope? ──→ Bloquer
      │
      └── full (ou pas de permissions:) ──→ Autoriser
```

---

## Override

Les mêmes mécanismes que `refuses:` s'appliquent :

1. `ULK_REFUSAL_BYPASS=1` — bypass session complet (refuses + permissions)
2. `[BYPASS: raison]` dans le prompt — one-shot
3. `permissions: full` dans le frontmatter — désactive pour cet agent

---

## Catalogue par catégorie d'agent

### Agents read-only stricts (audit/review — jamais d'écriture)
```yaml
permissions: read-only
```
Agents : `godspeed`, `sargeras`, `frodo`, `agathe`, `astride`, `vision mode=audit`

### Agents docs-only
```yaml
permissions: scoped-write
permissions_scope:
  - "docs/**"
  - "CLAUDE.md"
  - "README.md"
```
Agents : `shuri`, `tony`, `friday`, `strange`

### Agents audit avec rapport
```yaml
permissions: scoped-write
permissions_scope:
  - "docs/audits/**"
  - "docs/reports/**"
```
Agents : `vision`, `ed209`, `ci-guard`

### Agents framework (modifient les agents eux-mêmes)
```yaml
permissions: scoped-write
permissions_scope:
  - "framework/agents/**"
  - "framework/tools/**"
  - "docs/**"
```
Agents : `task-runner` (quand il travaille sur ulk lui-même)

### Agents full (orchestrateurs, deploy)
```yaml
permissions: full
```
Agents : `bruce`, `blackemperor`, `killbill`, `isaac`, `andreide`, `2b3`

---

## Lot A — Déploiement initial (10 agents)

| Agent | `permissions:` | `permissions_scope:` |
|-------|----------------|----------------------|
| godspeed (00) | `read-only` | — |
| shuri (01) | `scoped-write` | `docs/**`, `CLAUDE.md`, `README.md` |
| vision (05) | `scoped-write` | `docs/audits/**`, `docs/reports/**` |
| tony (50) | `scoped-write` | `docs/**` |
| sargeras (45) | `read-only` | — |
| ed209 (52) | `scoped-write` | `docs/audits/**` |
| frodo (62) | `read-only` | — |
| agathe (60) | `read-only` | — |
| stark (58) | `scoped-write` | `docs/**`, `site/**`, `framework/community-skills/**` |
| killbill (56) | `full` | — |

---

## Mise à jour `agents-authoring.md`

Ajouter dans la section **Champs optionnels** :

```yaml
permissions: read-only | scoped-write | full   # Périmètre d'écriture (ULK-242)
permissions_scope:                              # Requis si permissions: scoped-write
  - "docs/**"
  - "CLAUDE.md"
```

Et dans `extends:` : `permissions-protocol.md` pour tous les agents avec `permissions:` déclaré.
