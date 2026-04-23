# Claude Design Protocol

> Protocole d'ingestion des exports Claude Design dans les agents ulk.
> Ref: ULK-111 · Agents concernés : brique (01-frontend), agamotto (17)

## Qu'est-ce qu'un export Claude Design ?

Claude Design (claude.ai/design) produit deux formats d'export :

| Format | Extension | Description |
|--------|-----------|-------------|
| **Bundle JSON** | `.claude-design.json` | Tokens, composants, structure JSON structurée |
| **HTML standalone** | `.html` avec `data-claude-design` | Page HTML auto-contenue, embedded assets |

Ces exports sont distincts des URLs Figma et doivent être détectés et traités séparément.

## Détection (Phase 0 des agents)

```bash
# Détection bundle JSON
if [[ -f "$input" && "$input" == *.claude-design.json ]]; then
  MODE="claude-design-bundle"
fi

# Détection HTML standalone
if [[ -f "$input" && "$input" == *.html ]]; then
  if grep -q 'data-claude-design' "$input" 2>/dev/null; then
    MODE="claude-design-html"
  fi
fi

# Détection URL Figma (inchangée)
if [[ "$input" =~ figma\.com/(design|file|board)/ ]]; then
  MODE="figma"
fi
```

## Extraction des données

### Bundle JSON (`.claude-design.json`)

```json
{
  "version": "1.0",
  "name": "Nom du projet",
  "tokens": { "colors": {}, "typography": {}, "spacing": {} },
  "components": [ { "name": "Button", "variants": [], "props": {} } ],
  "screens": [ { "name": "Home", "components": [] } ]
}
```

Extraction pour brique :
1. Lire `tokens.colors` → CSS variables / Tailwind config
2. Lire `components[]` → mapping vers shadcn/ui existants
3. Lire `screens[]` → pages React à générer

### HTML Standalone

1. Parser le HTML → extraire les `data-*` attributes
2. Identifier les classes CSS utilisées (pattern Tailwind)
3. Convertir comme `tw2shad` mode HTML

## Intégration par agent

### brique (01-frontend)

**Phase 0 — Détection étendue :**

```
Si input est un export Claude Design :
  → Lire le format (bundle JSON ou HTML)
  → Extraire tokens + composants
  → Continuer comme mode html avec les données extraites

Si input est une URL Figma → workflow figma normal
Si input est du HTML/Tailwind → workflow html normal
```

**Invocation avec export Claude Design :**
```
/ulk:brique exports/mon-design.claude-design.json
/ulk:brique exports/mon-design.html
```

### agamotto (17)

**Mode `--export claude-design` :**

```
agamotto --export claude-design

Phase 0 : Chercher fichiers *.claude-design.json dans le répertoire
Phase 1 : Extraire tokens + composants + screens
Phase 2 : Générer :
  - DESIGN.md (racine) au format google-labs-code/design.md
    (YAML front-matter avec colors/typography/rounded/spacing/components
     + corps Markdown avec les 8 sections canoniques)
  - docs/design-system/*.md (brief, tokens, composants, patterns, guidelines)
```

**Mapping bundle Claude Design → YAML front-matter design.md :**

| Source (bundle) | Cible (front-matter) |
|-----------------|---------------------|
| `tokens.colors.{name}` | `colors.{name}: "#hex"` |
| `tokens.typography.{style}` | `typography.{style}: { fontFamily, fontSize, fontWeight, lineHeight, letterSpacing }` |
| `tokens.spacing.{name}` | `spacing.{name}: {N}px` |
| `tokens.radii.{name}` | `rounded.{name}: {N}rem` |
| `components[].name + props` | `components.{kebab-name}: { backgroundColor: "{colors.x}", ... }` |

## Installation (opt-in)

```bash
./install.sh --with-claude-design-skills
```

Active le support des exports Claude Design dans brique et agamotto.
Sans ce flag, les exports .claude-design.json sont ignorés silencieusement
et un message d'aide est affiché.

## Avant d'implémenter

> ⚠️ Le format d'export Claude Design n'est pas encore stable (beta).
> Tester sur un export réel avant de finaliser les specs.
> Ce protocole est basé sur les formats attendus — adapter si l'export réel diffère.

Référence : issue #89 (Ref ULK-111)
