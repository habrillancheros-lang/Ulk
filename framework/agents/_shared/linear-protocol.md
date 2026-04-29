---
name: linear-protocol
type: reference
description: Protocole d'accès Linear — CLI-first (linear.sh), fallback MCP. Utilisé par brigitte (24) et blackemperor (18).
---

# Linear Protocol

## Priorité des outils

**CLI-first** : `framework/tools/linear.sh` (wrapper GraphQL, requiert `$LINEAR_API_KEY` + `jq`)
**Fallback MCP** : `mcp__claude_ai_Linear__*` si `LINEAR_API_KEY` absent ou pour les opérations complexes

## Détection au démarrage

```bash
if [ -n "${LINEAR_API_KEY:-}" ] && command -v jq >/dev/null 2>&1; then
  LINEAR_TOOL="cli"
else
  LINEAR_TOOL="mcp"
  echo "⚠️  LINEAR_API_KEY absent ou jq manquant — fallback MCP."
fi
```

## Auth

```bash
# Générer une clé sur https://linear.app/settings/api
export LINEAR_API_KEY="lin_api_..."   # ajouter dans ~/.zshrc ou ~/.bashrc
```

## Commandes CLI essentielles

| Action | Commande |
|--------|----------|
| Lister les équipes | `linear.sh list-teams` |
| Lister les issues | `linear.sh list-issues --team ENG [--state "In Progress"] [--limit 50]` |
| Voir une issue | `linear.sh get-issue ENG-42` |
| Créer une issue | `linear.sh create-issue --team ENG --title "Titre" [--description "..." --priority 2]` |
| Commenter | `linear.sh add-comment --issue ENG-42 --body "Texte"` |
| Lister les projets | `linear.sh list-projects` |
| Lister les cycles | `linear.sh list-cycles [--team ENG] [--active]` |

## Chemin absolu

```bash
TOOLS_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../tools" && pwd)"
LINEAR="$TOOLS_DIR/linear.sh"
```

## Exemples courants

```bash
# États actifs de l'équipe ENG
./framework/tools/linear.sh list-issues --team ENG --state "In Progress"

# Détail d'une issue
./framework/tools/linear.sh get-issue ENG-42

# Créer une issue haute priorité
./framework/tools/linear.sh create-issue \
  --team ENG --title "Fix auth regression" --priority 2

# Commenter une issue
./framework/tools/linear.sh add-comment \
  --issue ENG-42 --body "Fix déployé sur staging, en attente validation."

# Cycle actif de l'équipe
./framework/tools/linear.sh list-cycles --team ENG --active
```

## Priorités Linear

| Valeur | Label |
|--------|-------|
| 0 | Aucune |
| 1 | Urgent |
| 2 | High |
| 3 | Medium |
| 4 | Low |

## Fallback MCP

Si `LINEAR_TOOL="mcp"`, utiliser les outils MCP disponibles :
`mcp__claude_ai_Linear__list_issues` · `mcp__claude_ai_Linear__get_issue` · `mcp__claude_ai_Linear__save_issue` · `mcp__claude_ai_Linear__save_comment` · `mcp__claude_ai_Linear__list_projects` · `mcp__claude_ai_Linear__list_cycles`

Le MCP reste préférable pour les opérations complexes (filtres combinés, requêtes GraphQL custom).
