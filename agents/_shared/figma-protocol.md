# Figma Protocol — MCP + Skills

> Référence pour tous les agents qui interagissent avec Figma.
> Source : github.com/figma/mcp-server-guide (Figma Terms)

## Serveur MCP Figma

URL : `https://mcp.figma.com/mcp`  
Config Claude Code : `claude mcp add --transport http figma https://mcp.figma.com/mcp`

### Outils disponibles (15+)

| Outil | Usage | Accès |
|-------|-------|-------|
| `get_design_context` | Design Figma → React+Tailwind | Tous |
| `get_screenshot` | Capture visuelle du nœud | Tous |
| `get_variable_defs` | Extraire tokens (couleurs, spacing, typo) | Tous |
| `get_metadata` | XML léger (IDs, noms, positions) | Tous |
| `get_code_connect_map` | Mapping Figma node → composant code | Tous |
| `add_code_connect_map` | Créer un mapping Code Connect | Tous |
| `get_code_connect_suggestions` | Suggestions de mappings automatiques | Tous |
| `send_code_connect_mappings` | Confirmer les suggestions Code Connect | Tous |
| `search_design_system` | Chercher composants/variables dans les librairies | Tous |
| `create_design_system_rules` | Générer fichier de règles projet | Tous |
| `create_new_file` | Créer un fichier Figma vierge | Tous |
| `generate_diagram` | FigJam depuis syntaxe Mermaid | Tous |
| `get_figjam` | Métadonnées FigJam + screenshots | Tous |
| `use_figma` | Écrire sur le canvas (créer/modifier) | Remote + plan payant |
| `generate_figma_design` | Web → Figma (capture d'interface) | Remote + clients spécifiques |
| `whoami` | Identité utilisateur authentifié | Remote |

### Rate limits

- Plan Starter / siège View : 6 appels/mois
- Siège Dev ou Full (Professional/Org/Enterprise) : limites par minute (tier 1 REST API)

## Skills Figma (7)

Installées dans `~/.claude/skills/figma-*/` par `./install.sh`.

| Skill | Invocation | Rôle |
|-------|-----------|------|
| `figma-use` | `/figma-use [demande]` | Écrire sur le canvas Figma (Plugin API) |
| `figma-implement-design` | `/figma-implement-design [url]` | Design → code production (7 étapes) |
| `figma-code-connect` | `/figma-code-connect` | Lier composants Figma ↔ composants code |
| `figma-generate-library` | `/figma-generate-library` | Créer un design system complet |
| `figma-generate-design` | `/figma-generate-design` | Construire des écrans depuis le DS |
| `figma-create-design-system-rules` | `/figma-create-design-system-rules` | Générer règles projet (CLAUDE.md/rules) |
| `figma-create-new-file` | `/figma-create-new-file [type] [nom]` | Créer fichier Figma vierge |

## Règles d'utilisation (pour tous les agents)

### Assets (images, SVGs)
```
- Si le MCP Figma retourne une URL localhost pour une image ou un SVG → utiliser directement
- NE PAS importer de nouveaux packages d'icônes (assets dans le payload Figma)
- NE PAS créer de placeholders si une source localhost est fournie
```

### Workflow recommandé (design → code)
1. `get_design_context` → représentation React+Tailwind du nœud
2. Si réponse trop grande → `get_metadata` pour la carte haut niveau, puis re-fetch nœuds spécifiques
3. `get_screenshot` → référence visuelle pour validation finale
4. Télécharger les assets nécessaires
5. Implémenter avec les composants et conventions du projet
6. Valider visuellement contre le screenshot Figma avant de terminer

### Pour le code généré
- Traiter la sortie `get_design_context` (React+Tailwind) comme représentation de design, PAS comme code final
- Remplacer les classes Tailwind par les tokens du projet
- Réutiliser les composants existants au lieu de dupliquer
- Viser la parité visuelle 1:1 avec le design Figma

## Agents ulk qui utilisent Figma

| Agent | Skill(s) utilisées | Rôle |
|-------|-------------------|------|
| `brique` (frontend/01) | figma-implement-design · figma-use · figma-create-design-system-rules | Figma → shadcn/ui |
| `agamotto` (17) | get_design_context · get_variable_defs · get_screenshot | Reverse design system |
| `vision` (05) | get_design_context (audit visuel) | Audit code vs design |

## Configuration MCP (dans CLAUDE.md projet)

```markdown
# MCP Servers

## Figma MCP server rules

- The Figma MCP server provides an assets endpoint which can serve image and SVG assets
- IMPORTANT: If the Figma MCP server returns a localhost source for an image or an SVG, use that image or SVG source directly
- IMPORTANT: DO NOT import/add new icon packages, all the assets should be in the Figma payload
- IMPORTANT: do NOT use or create placeholders if a localhost source is provided
```

## Prérequis

- Compte Figma (gratuit = 6 appels/mois, Dev/Full = illimité)
- MCP Figma configuré : `claude mcp add --transport http figma https://mcp.figma.com/mcp`
- Pour `figma-use` (écriture canvas) : siège Full ou Dev sur plan payant
- Pour `figma-code-connect` : plan Organisation ou Enterprise
