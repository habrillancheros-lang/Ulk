# Design System Rules

Ce dossier contient la documentation sur le système de design rules utilisé par l'agent brique pour garantir une fidélité pixel-perfect lors de la conversion Figma → shadcn/ui.

## Qu'est-ce qu'une Design System Rule ?

Une **design system rule** est un fichier JSON qui établit un mapping exact entre :
- Les tokens de design Figma (couleurs, spacing, typo)
- Les classes Tailwind / composants shadcn/ui du projet cible

Cela permet à brique de générer du code qui correspond **exactement** au design Figma, sans approximation.

## Comment générer les Design Rules

### Via le skill Claude Code natif (recommandé)

```bash
/figma:create-design-system-rules
```

Ce skill :
1. Se connecte au fichier Figma via le MCP
2. Extrait les variables, styles et composants
3. Analyse la structure du projet cible (React/Vue, Tailwind config)
4. Génère un fichier de mapping adapté

### Emplacement du fichier

Le fichier généré est placé à :
- `.figma/design-system-rules.json` (préféré)
- `.claude/figma-design-system.json` (alternatif)
- `figma-design-rules.json` (racine, dernier recours)

Brique charge automatiquement le premier trouvé en Phase 0.

## Structure du fichier

Le fichier suit le schéma défini dans `/schemas/figma-design-system-rules.schema.json`.

### Sections principales

```json
{
  "version": "1.0.0",
  "metadata": {
    "figmaFileUrl": "https://figma.com/file/...",
    "generatedAt": "2026-02-06T...",
    "targetFrameworks": ["react", "vue"]
  },
  "tokens": {
    "colors": { /* Figma colors → Tailwind classes */ },
    "spacing": { /* Figma spacing → Tailwind spacing */ },
    "typography": { /* Figma text styles → Tailwind typography */ },
    "radii": { /* Figma border radius → Tailwind rounded */ },
    "shadows": { /* Figma shadows → Tailwind shadow */ }
  },
  "components": {
    /* Figma components → shadcn/ui components */
  },
  "layoutPatterns": {
    /* Auto-layout patterns → Flexbox/Grid classes */
  }
}
```

## Utilisation par brique

### Phase 0 : Chargement automatique

Brique charge les design rules au démarrage :

```javascript
// Chercher le fichier
const rulesPath = findDesignRules() // .figma/, .claude/, ou racine

if (rulesPath) {
  // Charger en mémoire
  const rules = JSON.parse(readFile(rulesPath))
  console.log("✓ Design rules chargées")
} else {
  console.log("⚠ Pas de design rules — conversion moins précise")
}
```

### Phase 1-3 : Mapping automatique

Lors de la conversion Figma → code :

**Couleurs** :
```javascript
// Figma : fill color = #0F172A
// Sans rules : approximation → bg-gray-900
// Avec rules : lookup → bg-primary (exact)
```

**Spacing** :
```javascript
// Figma : padding = 16px
// Sans rules : guess → p-4 (16px, mais c'est une approximation)
// Avec rules : lookup → p-4 (confirmé exact depuis rules.tokens.spacing)
```

**Composants** :
```javascript
// Figma : component "Button/Primary"
// Sans rules : guess → <Button variant="default">
// Avec rules : lookup → <Button variant="default"> (confirmé depuis rules.components)
```

**Layouts** :
```javascript
// Figma : auto-layout vertical, itemSpacing=16
// Sans rules : guess → flex flex-col gap-4
// Avec rules : lookup → flex flex-col gap-4 (confirmé depuis rules.layoutPatterns)
```

## Avantages

| Sans design rules | Avec design rules |
|-------------------|-------------------|
| Approximations de couleurs | Couleurs exactes |
| Spacing deviné | Spacing exact mappé |
| Composants génériques | Composants mappés précisément |
| Risque d'incohérence | Cohérence garantie |
| Conversion ~70-80% fidèle | Conversion ~95-100% fidèle |

## Maintenance

### Quand regénérer les rules

Regénérez les design rules quand :
- Le design system Figma évolue (nouvelles couleurs, spacing, composants)
- La config Tailwind du projet change
- De nouveaux composants shadcn/ui sont ajoutés

### Commande de regénération

```bash
/figma:create-design-system-rules
```

Écrase le fichier existant avec les dernières valeurs.

## Validation du schéma

Pour valider manuellement un fichier de rules :

```bash
# Utiliser un validateur JSON Schema
npm install -g ajv-cli
ajv validate -s schemas/figma-design-system-rules.schema.json \
             -d .figma/design-system-rules.json
```

## Exemple complet

Voir `rules.template.json` pour un exemple complet annoté.

## Compatibilité

Les design rules sont **framework-agnostic** :
- Compatible React (shadcn/ui)
- Compatible Vue (shadcn-vue)
- Extensible à d'autres frameworks (Svelte, Solid, etc.)

Le même fichier de rules peut être utilisé quel que soit le framework cible.

## Dépannage

### Fichier de rules non trouvé

Brique cherche dans cet ordre :
1. `.figma/design-system-rules.json`
2. `.claude/figma-design-system.json`
3. `figma-design-rules.json` (racine)

Si aucun n'est trouvé → conversion sans rules (moins précise).

### Erreur de parsing

Si le fichier JSON est invalide :
- Vérifier avec `cat .figma/design-system-rules.json | jq .`
- Regénérer avec `/figma:create-design-system-rules`

### Tokens manquants

Si certains tokens Figma ne sont pas dans les rules :
- Le skill n'a peut-être pas détecté tous les tokens
- Générer les rules à nouveau avec le dernier fichier Figma
- Ajouter manuellement les tokens manquants dans le JSON

## Liens utiles

- Schéma JSON : `/schemas/figma-design-system-rules.schema.json`
- Agent brique : `/agents/15-frontend/01-brique.md`
- Skill Figma : `/figma:create-design-system-rules`
