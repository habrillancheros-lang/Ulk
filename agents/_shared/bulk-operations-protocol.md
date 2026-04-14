# Bulk Operations Protocol — Token Optimization via MCP

> Protocole pour réduire la consommation de tokens lors d'opérations multi-fichiers.
> Utilise un MCP server dédié au filesystem bulk pour remplacer N appels Read/Write séquentiels par un seul appel MCP.

## Pourquoi

Les agents ulk qui traitent de nombreux fichiers (audit, checkpoint, doc, registre) consomment
beaucoup de tokens en lecture séquentielle. Un MCP bulk filesystem permet de :

- **Lire N fichiers en 1 appel** au lieu de N appels Read (economie : ~200 tokens/appel de overhead)
- **Ecrire N fichiers en 1 appel** au lieu de N appels Write
- **Filtrer cote serveur** (glob, regex) avant de retourner le contenu — moins de bruit dans le contexte

## MCP Server recommande

**filesystem-operations-mcp** (strawgate)
- Source : `github.com/strawgate/filesystem-operations-mcp`
- Install : `uvx filesystem_operations_mcp` ou `pip install filesystem_operations_mcp`
- Config Claude Code :

```bash
claude mcp add filesystem-bulk -- uvx filesystem_operations_mcp
```

### Outils disponibles

| Outil | Usage | Remplace |
|-------|-------|----------|
| `bulk_read_files` | Lire N fichiers en 1 appel | N x Read |
| `bulk_create_files` | Creer N fichiers en 1 appel | N x Write |
| `bulk_delete_files` | Supprimer N fichiers en 1 appel | N x rm |
| `bulk_move_files` | Deplacer/renommer N fichiers | N x mv |
| `read_all_in_folder` | Lire tout un dossier (avec filtre glob) | find + cat |
| `call_tool_bulk` | Appeler un outil N fois en 1 requete | N appels sequentiels |
| `call_tools_bulk` | Appeler N outils differents en 1 requete | N appels sequentiels |

## Regles d'utilisation

### Quand utiliser le bulk MCP

```
Nombre de fichiers a lire/ecrire >= 5   → utiliser bulk MCP si disponible
Nombre de fichiers < 5                   → Read/Write natifs suffisent
Audit de dossier entier (docs/, agents/) → read_all_in_folder
```

### Detection de disponibilite

Avant d'utiliser, verifier si le MCP est configure :

```bash
# Verifier via /mcp ou en tentant un appel
# Si absent → fallback sur Read/Write sequentiels (comportement actuel)
```

**Regle d'or** : le bulk MCP est une **optimisation**, pas une dependance.
Tous les agents doivent fonctionner sans (fallback Read/Write natif).

### Pattern d'integration dans un agent

```markdown
## Phase N : Lecture des fichiers

### Avec bulk MCP (si disponible)
→ `bulk_read_files` avec la liste des chemins du scope

### Sans bulk MCP (fallback)
→ Read sequentiel fichier par fichier
```

## Agents concernes (par gain de tokens estime)

| Agent | Operation | Fichiers | Gain estime |
|-------|-----------|----------|-------------|
| **lovecraft** (47) Phase 1 | Audit docs/ | 20-100 .md | 4-20K tokens |
| **2b3** (08) Phase 1.4 | Scan qualite fichiers modifies | 5-30 | 1-6K tokens |
| **godspeed** (00) | Diagnostic projet | 10-20 configs | 2-4K tokens |
| **generate-registry** | Parse YAML frontmatter agents | 70+ .md | 14K tokens |
| **strange** (16) | Reverse doc (lecture codebase) | 50-200 | 10-40K tokens |
| **sargeras** (45) | Audit omniscient | 100+ | 20-40K tokens |
| **friday** (09) mode=audit | Inventaire docs/ | 20-50 .md | 4-10K tokens |
| **vision** (05) mode=audit | Audit code 8 dimensions | 50-100 | 10-20K tokens |

## Gains cumules

Pour une session typique (bruce → godspeed → audit → 2b3) :
- **Sans bulk** : ~80-120K tokens de lecture de fichiers
- **Avec bulk** : ~30-50K tokens (reduction ~50-60%)

Le gain principal vient de l'elimination du overhead par appel (schema tool, JSON wrapper, 
round-trip) et de la possibilite de filtrer cote serveur.

## Configuration

### Via install.sh

```bash
./install.sh --with-bulk-mcp    # Configure le MCP filesystem-bulk automatiquement
```

### Manuelle

```bash
# Option 1 : uvx (recommande, pas d'install globale)
claude mcp add filesystem-bulk -- uvx filesystem_operations_mcp

# Option 2 : pip install global
pip install filesystem_operations_mcp
claude mcp add filesystem-bulk -- filesystem_operations_mcp
```

### Prerequis

- Python 3.10+ (pour uvx/pip)
- `uvx` (recommande) ou `pip`
