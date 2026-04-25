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

## DESIGN.md — Format [google-labs-code/design.md](https://github.com/google-labs-code/design.md)

**DESIGN.md** est un fichier racine qui encode le design system pour les agents IA. Format **design.md** (Google Labs Code) : YAML front-matter lisible machine + corps Markdown pour le rationale. Versionnable Git, framework-agnostic, CLI de lint/export officiel. ~3-6K tokens.

### Structure canonique

```markdown
---
name: [Nom du design system]
colors:
  primary: "#2563EB"
  on-primary: "#FFFFFF"
  surface: "#FFFFFF"
  # … tokens sémantiques (vocabulaire Material 3 quand pertinent)
typography:
  body-md:
    fontFamily: Inter
    fontSize: 16px
    fontWeight: "400"
    lineHeight: 24px
  # … display, headline, body, label, code
rounded:
  md: 0.75rem
  full: 9999px
spacing:
  unit: 8px
  md: 16px
components:
  button-primary:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.on-primary}"
    rounded: "{rounded.md}"
    height: 40px
---

## Brand & Style
[Direction visuelle, ton, audience]

## Colors
[Strategie + rôle des familles, paires on-*/surface]

## Typography
[Philosophie + hiérarchie]

## Layout & Spacing
[Base grid, conteneurs, breakpoints]

## Elevation & Depth
[Niveaux d'élévation]

## Shapes
[Langage de formes]

## Components
[États non exprimés en YAML : hover, focus, disabled, loading]

## Do's and Don'ts
[Contraintes explicites]
```

**Refs inter-tokens** : `"{colors.primary}"`, `"{typography.label-sm}"`, `"{rounded.md}"`, `"{spacing.lg}"` — résolues par les consommateurs (brique) et par le CLI officiel.

### Génération et sources

| Source | Méthode |
|--------|---------|
| Figma / Pencil / Penpot | agamotto (17) génère DESIGN.md en Phase 4.0 |
| Google Stitch | Export natif (peut nécessiter une conversion vers le format design.md) |
| Stitch MCP | `get_design_context` → synthèse agamotto |
| Manuel | Templates officiels : [google-labs-code/design.md/examples](https://github.com/google-labs-code/design.md/tree/main/examples) ou [awesome-design-md](https://github.com/VoltAgent/awesome-design-md) |

### Utilisation dans ulk

- **agamotto (17)** : génère `DESIGN.md` à la racine en Phase 4.0 (avant les docs/design-system/)
- **brique (01)** : lit `DESIGN.md` en priorité en Phase 0 — parse le YAML front-matter pour les tokens, lit le Markdown pour les états non-YAML
- **Tous les agents frontend** : si `DESIGN.md` existe, le référencer pour la cohérence des tokens

### CLI officiel (optionnel)

```bash
# Lint structurel + WCAG
npx @google-labs-code/design.md lint DESIGN.md

# Export vers Tailwind
npx @google-labs-code/design.md export --format tailwind DESIGN.md > tailwind.tokens.js

# Export vers W3C DTCG
npx @google-labs-code/design.md export --format w3c DESIGN.md > tokens.json

# Diff entre versions
npx @google-labs-code/design.md diff DESIGN.md DESIGN.old.md
```

### Relation avec design-system-rules.json

| DESIGN.md (format design.md) | .figma/design-system-rules.json |
|------------------------------|--------------------------------|
| YAML tokens + Markdown rationale | JSON structuré pour outillage |
| Framework-agnostic (export Tailwind/W3C via CLI) | Tailwind/shadcn spécifique |
| 3-6K tokens | Variable (peut être plus dense) |
| Source : agamotto / design.md CLI | Source : skill figma-create-design-system-rules |
| Complémentaires — les deux peuvent coexister | |

### MCP Stitch (optionnel)

```bash
# Configurer via install.sh (demande la clé API)
./install.sh --with-stitch-mcp

# Ou manuellement (clé API générée dans Stitch → Settings)
claude mcp add stitch --transport http https://stitch.googleapis.com/mcp \
  --header "X-Goog-Api-Key: VOTRE_CLE_API" -s user
```

## Prérequis

- Compte Figma (gratuit = 6 appels/mois, Dev/Full = illimité)
- MCP Figma configuré : `claude mcp add --transport http figma https://mcp.figma.com/mcp`
- Pour `figma-use` (écriture canvas) : siège Full ou Dev sur plan payant
- Pour `figma-code-connect` : plan Organisation ou Enterprise
