---
name: notion-protocol
type: reference
description: Protocole d'accès Notion — CLI-first (notion-cli v0.5.0+), fallback MCP. Utilisé par brigitte (24) et bifrost (21).
---

# Notion Protocol

## Priorité des outils

**CLI-first** : `notion` (`brew install notion-cli` + `notion auth`)
**Fallback MCP** : `mcp__plugin_Notion_notion__*` si CLI absent ou non authentifié

## Détection au démarrage

```bash
if command -v notion >/dev/null 2>&1; then
  if notion user me >/dev/null 2>&1; then
    NOTION_TOOL="cli"
  else
    NOTION_TOOL="mcp"
    echo "⚠️  notion CLI présent mais non authentifié — exécuter \`notion auth\`. Fallback MCP."
  fi
else
  NOTION_TOOL="mcp"
fi
```

## Commandes CLI essentielles

| Action | CLI |
|--------|-----|
| Info utilisateur | `notion user me` |
| Rechercher | `notion search "[query]" --format json` |
| Lister les databases | `notion db list --format table` |
| Voir une page | `notion page view [id] --format md` |
| Propriétés d'une page | `notion page props [id]` |
| Pages enfants | `notion page list --parent [id] --format json` |
| Créer une page | `notion page create [parent-id] "[titre]"` |
| Lire une database | `notion db view [id]` |
| Requêter une database | `notion db query [id] --format json` |
| Créer une database | `notion db create [parent-id] "[titre]"` |
| Ajouter une ligne | `notion db add [db-id] --name "[titre]"` |
| Ajouter en masse | `notion db add-bulk [db-id] --input rows.json` |
| Exporter une database | `notion db export [id] --format json` |

## Formats de sortie

```bash
notion --format json   [cmd]   # machine-readable
notion --format md     [cmd]   # markdown human-readable
notion --format table  [cmd]   # tableau formaté (terminal)
```

## Extraire l'ID depuis une URL Notion

```bash
# URL : https://www.notion.so/Workspace/Page-Title-abc123def456
# ID  : abc123def456 (32 hex chars)
PAGE_ID=$(echo "$NOTION_URL" | grep -oE '[a-f0-9]{32}$' | sed 's/\(.\{8\}\)\(.\{4\}\)\(.\{4\}\)\(.\{4\}\)/\1-\2-\3-\4-/')
```

## Auth

```bash
notion auth          # OAuth Notion — stocke le token dans ~/.notion/config
notion user me       # Vérifier l'auth + workspace
```

Si CLI non authentifié → informer l'utilisateur et passer au fallback MCP.

## Fallback MCP

Si `NOTION_TOOL="mcp"`, utiliser les outils MCP disponibles :
- `mcp__plugin_Notion_notion__authenticate` / `mcp__plugin_Notion_notion__complete_authentication`
- Plugin officiel Notion Claude Code (Skills `Notion:find`, `Notion:search`, etc.)
