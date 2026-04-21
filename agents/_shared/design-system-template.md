# design-system-template — Templates Phase 4 (Agamotto)

> Templates de generation des 6 documents `docs/design-system/` + `DESIGN.md` racine.
> Utilise par agamotto (17). Lire ce fichier au debut de Phase 4 avant toute generation.

---

## 4.0 — `DESIGN.md` (racine projet — standard Stitch)

Format canonique Google Stitch (mars 2026) : Markdown natif LLM, ~2-5K tokens, versionnable Git.

```markdown
# DESIGN.md — [Nom du design system]

> Genere par agamotto (ulk) le [date] depuis [source : Figma fileKey | .pen | Penpot | local]

## Overview

[2-3 phrases : direction visuelle, ton, audience, positionnement]
[Exemple : "Interface B2B minimaliste. Priorite a la lisibilite et a la densite d'information. Palette froide avec un accent chaud pour les actions primaires."]

## Colors

### Palette semantique
- **brand-primary** : `[hex]` — Action principale, liens actifs
- **brand-secondary** : `[hex]` — Actions secondaires
- **surface** : `[hex]` — Fonds de cartes et modales
- **background** : `[hex]` — Fond de page
- **foreground** : `[hex]` — Texte principal
- **muted** : `[hex]` — Texte secondaire
- **border** : `[hex]` — Bordures et separateurs
- **success** : `[hex]` — Confirmation, validation
- **warning** : `[hex]` — Avertissement
- **error** : `[hex]` — Erreur, destructif
- **info** : `[hex]` — Information contextuelle

[Si dark mode detecte : ajouter variantes dark]

## Typography

- **Font principale** : [famille] ([poids : 400, 600, 700])
- **Font code** : [famille ou "inherit"] ([poids : 400])
- **heading-1** : [famille] [taille]px / [line-height] / weight [poids]
- **heading-2** : ...
- **heading-3** : ...
- **body** : [famille] [taille]px / [line-height] / weight [poids]
- **small** : ...
- **caption** : ...
- **code** : ...

## Spacing

Base unit : [4px ou 8px]

- **xs** : [N]px
- **sm** : [N]px
- **md** : [N]px
- **lg** : [N]px
- **xl** : [N]px
- **2xl** : [N]px
- **border-radius-sm** : [N]px (inputs, boutons)
- **border-radius-md** : [N]px (cards)
- **border-radius-lg** : [N]px (modales)
- **border-radius-full** : 9999px (pills)

## Components

### Button
- **Primary** : fond `brand-primary`, texte blanc, radius `border-radius-sm`
- **Secondary** : fond `surface`, texte `foreground`, bordure `border`
- **Ghost** : fond transparent, texte `brand-primary`
- **Danger** : fond `error`, texte blanc
- States : hover (fond assombri 10%), focus (outline 2px `brand-primary`), disabled (opacity 0.4), loading (spinner gauche)
- Tailles : sm ([N]px height), md ([N]px), lg ([N]px)

### Input
- Fond `background`, bordure `border`, texte `foreground`
- Focus : bordure `brand-primary` 2px
- Error : bordure `error`
- Placeholder : `muted`

### Card
- Fond `surface`, bordure `border`, radius `border-radius-md`
- Shadow : [valeur box-shadow si detectee]

[Ajouter les autres composants detectes : Badge, Toast, Modal, etc.]

## Do's and Don'ts

### Faire
- Utiliser `brand-primary` uniquement pour les CTAs principaux
- Respecter l'echelle de spacing (multiples de [base unit])
- [Autres regles detectees dans le design]

### Eviter
- Inventer de nouvelles couleurs hors palette
- Mixer plusieurs familles typographiques non prevues
- [Autres anti-patterns detectes]
```

---

## 4.1 — `docs/design-system/01-design-brief-YYYY-MM-DD.md`

```markdown
---
title: Design Brief — [Nom du design system]
type: spec
category: design-system
date: [ISO-8601]
updated: [ISO-8601]
status: active
author: agamotto
tags: [reverse-design, brief, design-system]
source: [figma|pencil|penpot|local]
---

# Design Brief — [Nom du design system]

> Reconstitue par analyse du fichier design le [date]
> Source : [URL ou fichier]

## 1. Identite visuelle

### Marque
[Nom, secteur, positionnement — deduit du design]

### Personnalite design
[Ton detecte : minimaliste, expressif, corporate, playful, etc.]
[Justification : elements visuels qui le prouvent]

### Principes detectes
- [Principe 1 : ex. "Hierarchie claire" — deductive des tailles/poids]
- [Principe 2 : ex. "Espacements genereux" — deductif du spacing]
- [Principe 3 : ex. "Couleur fonctionnelle" — palette reduite, accent unique]

## 2. Audience cible

[Deduit du niveau de complexite, du vocabulaire, des patterns UX]
[Confirme ou affine par les reponses utilisateur]

## 3. Perimetre du design system

### Ce qui est concu
[Liste des surfaces : web app, mobile, landing, back-office, etc.]

### Ce qui est absent
[Surfaces mentionnees mais non designees]

### Etat de maturite
| Dimension | Etat | Details |
|-----------|------|---------|
| Tokens | Complet / Partiel / Absent | [N] tokens definis |
| Composants | Complet / Partiel / Absent | [N] composants |
| Documentation | Presente / Absente / Obsolete | [details] |
| Accessibilite | Prevue / Partielle / Absente | [observations] |
| Dark mode | Oui / Non / Partiel | [observations] |
| Responsive | Oui / Non / Partiel | [breakpoints detectes] |

## 4. Intentions de design

[Deduites des annotations, des noms de couches, des commentaires dans le fichier]

## 5. Etat reel vs etat annonce

[Ecarts entre ce que le fichier design semble vouloir etre et ce qu'il est reellement]
```

---

## 4.2 — `docs/design-system/02-tokens-YYYY-MM-DD.md`

```markdown
---
title: Design Tokens — [Nom du design system]
type: guide
category: design-system
date: [ISO-8601]
updated: [ISO-8601]
status: active
author: agamotto
tags: [reverse-design, tokens, couleurs, typographie, spacing]
source: [figma|pencil|penpot|local]
---

# Design Tokens — [Nom du design system]

> Reconstitue par analyse du fichier design le [date]

## Format

Les tokens sont listes avec :
- **Nom design** : nom dans Figma/Pencil
- **Valeur** : valeur brute
- **CSS var** : nom de variable CSS equivalent recommande
- **Usage** : contexte d'utilisation

## 1. Couleurs

### Palette de base

| Nom design | Valeur | CSS var | Usage |
|-----------|--------|---------|-------|
| [nom] | #RRGGBB | --color-[nom] | [usage] |

### Couleurs semantiques

| Nom design | Valeur | CSS var | Signification |
|-----------|--------|---------|--------------|
| primary | [valeur] | --color-primary | Action principale |
| secondary | [valeur] | --color-secondary | Action secondaire |
| success | [valeur] | --color-success | Confirmation |
| warning | [valeur] | --color-warning | Avertissement |
| error | [valeur] | --color-error | Erreur |
| info | [valeur] | --color-info | Information |

### Dark mode (si detecte)

| Token | Mode clair | Mode sombre |
|-------|-----------|------------|
| [token] | [valeur] | [valeur] |

### Accessibilite couleurs

| Paire | Ratio | WCAG AA | WCAG AAA |
|-------|-------|---------|---------|
| primary sur white | [ratio] | Passe / Echoue | Passe / Echoue |
| [autres paires critiques] | | | |

## 2. Typographie

### Familles de polices

| Role | Famille | Poids disponibles | Source |
|------|---------|------------------|--------|
| Principale | [famille] | [400, 600, 700] | Google / Local / Custom |
| Code | [famille] | [400] | [source] |

### Styles de texte

| Nom | Famille | Taille | Poids | Line-height | Letter-spacing | CSS class |
|-----|---------|--------|-------|-------------|----------------|-----------|
| Display XL | | [px/rem] | | | | .text-display-xl |
| Heading 1 | | | | | | .text-h1 |
| Heading 2 | | | | | | .text-h2 |
| Body | | | | | | .text-body |
| Small | | | | | | .text-sm |
| Caption | | | | | | .text-caption |

### Echelle typographique

```
Display XL  → [N]px / [N]rem
Heading 1   → [N]px / [N]rem
Body        → [N]px / [N]rem
Caption     → [N]px / [N]rem
```

## 3. Spacing

### Echelle de base

| Token | Valeur px | Valeur rem | CSS var |
|-------|-----------|-----------|---------|
| spacing-1 | 4px | 0.25rem | --spacing-1 |
| spacing-2 | 8px | 0.5rem | --spacing-2 |
| [etc.] | | | |

Pattern detecte : [Multiple de 4px / 8px / autre]

### Usage semantique du spacing

| Nom | Valeur | Usage |
|-----|--------|-------|
| gap-xs | [N]px | Espacement interne mini (icone + texte) |
| gap-sm | [N]px | Espacement entre elements proches |
| gap-md | [N]px | Espacement standard |
| gap-lg | [N]px | Espacement entre sections |
| gap-xl | [N]px | Espacement macro |

## 4. Borders & Radius

### Border radius

| Token | Valeur | Usage |
|-------|--------|-------|
| radius-sm | [N]px | Boutons, inputs |
| radius-md | [N]px | Cards |
| radius-lg | [N]px | Modales, drawers |
| radius-full | 9999px | Pills, badges |

### Border width & couleur

| Token | Valeur | Usage |
|-------|--------|-------|
| border-default | 1px solid [couleur] | Inputs, cards |
| border-focus | 2px solid [couleur] | Etat focus |

## 5. Shadows / Elevation

| Token | Valeur | Usage |
|-------|--------|-------|
| shadow-sm | [valeur CSS box-shadow] | Cards au repos |
| shadow-md | [valeur] | Dropdowns |
| shadow-lg | [valeur] | Modales |
| shadow-xl | [valeur] | Overlays |

## 6. Breakpoints (si detectes)

| Nom | Valeur | Utilisation |
|-----|--------|------------|
| mobile | < [N]px | Layout colonne |
| tablet | [N]px - [N]px | Layout adapte |
| desktop | > [N]px | Layout full |

## 7. Autres tokens

### Z-index (si detectes)

| Token | Valeur | Element |
|-------|--------|---------|
| z-base | 0 | Contenu normal |
| z-dropdown | 100 | Dropdowns |
| z-modal | 1000 | Modales |
| z-toast | 1100 | Notifications |

### Animation / Transitions (si detectes)

| Token | Valeur | Usage |
|-------|--------|-------|
| duration-fast | [N]ms | Micro-interactions |
| duration-normal | [N]ms | Transitions standards |
| easing-default | [cubic-bezier] | Easing general |

## 8. Export tokens

### Format JSON (W3C Design Token Community Group)

```json
{
  "color": {
    "primary": { "$value": "[valeur]", "$type": "color" },
    ...
  }
}
```

### Format CSS Custom Properties

```css
:root {
  --color-primary: [valeur];
  --font-sans: [famille];
  --spacing-4: 1rem;
  ...
}
```
```

---

## 4.3 — `docs/design-system/03-composants-YYYY-MM-DD.md`

```markdown
---
title: Composants — [Nom du design system]
type: guide
category: design-system
date: [ISO-8601]
updated: [ISO-8601]
status: active
author: agamotto
tags: [reverse-design, composants, variants, etats]
source: [figma|pencil|penpot|local]
---

# Composants — [Nom du design system]

> Reconstitue par analyse du fichier design le [date]

## Organisation

[Atoms → Molecules → Organisms, ou autre organisation detectee]

## Vue d'ensemble

| Composant | Variantes | Etats | Complexite | Statut |
|-----------|-----------|-------|-----------|--------|
| [nom] | [N] | [hover, focus, disabled] | Simple | Complet |

---

## Atoms

### [Nom du composant — ex: Button]

**Description** : [Ce que fait ce composant]

**Variants :**
| Variant | Apparence | Usage |
|---------|-----------|-------|
| Primary | [description] | Action principale |
| Secondary | [description] | Action secondaire |
| Ghost | [description] | Action tertiaire |
| Danger | [description] | Action destructive |

**Etats :**
| Etat | Modifications visuelles |
|------|------------------------|
| Default | [description] |
| Hover | [ex: background s'assombrit de 10%] |
| Focus | [ex: outline 2px primary, offset 2px] |
| Active | [ex: scale 0.98] |
| Disabled | [ex: opacity 0.4, cursor not-allowed] |
| Loading | [ex: spinner a gauche du texte] |

**Tailles :**
| Taille | Height | Padding | Font size |
|--------|--------|---------|-----------|
| sm | [N]px | [N]px [N]px | [N]px |
| md | [N]px | [N]px [N]px | [N]px |
| lg | [N]px | [N]px [N]px | [N]px |

**Props deduites :**
```
variant: "primary" | "secondary" | "ghost" | "danger"
size: "sm" | "md" | "lg"
disabled: boolean
loading: boolean
icon?: "left" | "right" | "only"
```

**Tokens utilises :**
- Background : `--color-primary`
- Text : `--color-white`
- Radius : `--radius-md`
- Padding : `--spacing-3 --spacing-6`

**Accessibilite :**
- [ ] Role ARIA : `button`
- [ ] Focus visible documente
- [ ] Contraste verifie : [ratio texte/fond]
- [ ] Etat disabled via `aria-disabled` ou `disabled`

---

[Repeter pour chaque composant]

## Molecules

[Composants composes d'atoms]

## Organisms

[Composants complexes, sections, layouts]

## Templates / Pages

[Si des templates de pages sont definis dans le design]
```

---

## 4.4 — `docs/design-system/04-patterns-YYYY-MM-DD.md`

```markdown
---
title: Patterns UI — [Nom du design system]
type: guide
category: design-system
date: [ISO-8601]
updated: [ISO-8601]
status: active
author: agamotto
tags: [reverse-design, patterns, layouts, flows, templates]
source: [figma|pencil|penpot|local]
---

# Patterns UI — [Nom du design system]

> Reconstitue par analyse du fichier design le [date]

## 1. Patterns de layout

### [Pattern 1 — ex: Page avec sidebar]

```
┌─────────┬──────────────────────────┐
│ Sidebar │     Contenu principal    │
│ [N]px   │                          │
└─────────┴──────────────────────────┘
```

- **Usage** : [quand l'utiliser]
- **Breakpoints** : [comportement responsive]
- **Tokens** : `--spacing-[N]` pour le gap, `--color-[surface]` pour le fond

## 2. Patterns de formulaires

### Structure d'un formulaire type
[Label + Input + Helper text + Error message]
[Disposition : vertical / horizontal / inline]

### Validation
- Inline : oui / non
- A la soumission : oui / non
- Format des messages d'erreur : [exemple]

## 3. Navigation

### Navigation principale
[Type : topbar / sidebar / bottom nav / tabs]
[Elements : logo, items, actions, profil]
[Comportement mobile : hamburger / drawer / tabs]

### Navigation secondaire
[Fil d'Ariane / Tabs / Stepper / etc.]

## 4. Feedback & Notifications

| Pattern | Composant | Duree | Position |
|---------|-----------|-------|----------|
| Succes | Toast | 3s | Top-right |
| Erreur | Alert inline | Permanente | Au-dessus du form |
| Chargement | Skeleton / Spinner | Jusqu'au chargement | In-place |
| Page vide | Empty state | Permanente | Centre |

## 5. Modales & Overlays

| Type | Largeur | Deconnectable | Usage |
|------|---------|--------------|-------|
| Modal | [N]px | Oui (backdrop) | Actions importantes |
| Drawer | [N]px | Oui (backdrop) | Formulaires |
| Tooltip | auto | Non (hover) | Aide contextuelle |
| Popover | [N]px | Oui (clic hors) | Options |

## 6. Flows utilisateur identifies

### [Flow 1 — ex: Onboarding]

```
[Etape 1] → [Etape 2] → [Etape 3] → [Confirmation]
  Email      Profil      Plan         Dashboard
```

- **Frames design** : [liste des frames dans Figma/Pencil]
- **Completude** : Toutes les etapes concues | Certaines manquantes
```

---

## 4.5 — `docs/design-system/05-guidelines-YYYY-MM-DD.md`

```markdown
---
title: Guidelines — [Nom du design system]
type: guide
category: design-system
date: [ISO-8601]
updated: [ISO-8601]
status: active
author: agamotto
tags: [reverse-design, guidelines, accessibilite, responsive, do-dont]
source: [figma|pencil|penpot|local]
---

# Guidelines — [Nom du design system]

> Reconstitue par analyse du fichier design le [date]

## 1. Principes d'usage

### Do / Don't — Couleurs

| A faire | A eviter |
|---------|----------|
| Utiliser `primary` pour les CTAs principaux | Utiliser `primary` pour les liens de navigation |
| [autres regles deduites du design] | |

### Do / Don't — Typographie
[...]

### Do / Don't — Composants
[...]

## 2. Accessibilite

### Bilan detecte

| Critere WCAG | Niveau | Etat | Details |
|-------------|--------|------|---------|
| Contraste texte normal | AA (4.5:1) | Passe / Echoue | [details] |
| Contraste texte large | AA (3:1) | Passe / Echoue | |
| Contraste composants UI | AA (3:1) | Passe / Echoue | |
| Focus visible | AA | Documente / Absent | |
| Labels formulaires | AA | Presents / Absents | |

### Recommandations

- [ ] [Recommandation 1 basee sur ce qui est absent ou incorrect]
- [ ] [Recommandation 2]

## 3. Responsive

### Strategie detectee
- [ ] Mobile-first
- [ ] Desktop-first
- [ ] Hybride

### Comportements par composant

| Composant | Mobile | Tablet | Desktop |
|-----------|--------|--------|---------|
| Navigation | [comportement] | [comportement] | [comportement] |
| Cards grid | 1 colonne | 2 colonnes | 3 colonnes |

## 4. Naming conventions detectees

### Composants
[PascalCase / kebab-case / BEM / autre]

### Layers Figma/Pencil
[Convention detectee : Component/Variant/Size, etc.]

### Tokens
[Convention detectee : category/attribute/modifier, etc.]

## 5. Lacunes identifiees

### Documentation absente
- [ ] [Element present dans le design mais non documente]
- [ ] [Comportement ambigu sans annotation]

### Design incomplet
- [ ] [Etat manquant : ex. bouton sans etat focus]
- [ ] [Composant ebauche]
- [ ] [Responsive non concu]

### Ecarts design/code
- [ ] [Token en code different du design]
- [ ] [Composant en code sans equivalent design]
```

---

## 4.6 — `docs/design-system/00-index-YYYY-MM-DD.md`

```markdown
---
title: Reverse Design Documentation — [Nom du design system]
type: meta
category: design-system
date: [ISO-8601]
updated: [ISO-8601]
status: active
author: agamotto
tags: [reverse-design, index, design-system]
---

# Reverse Design Documentation — [Nom du design system]

> Generee le [date] par analyse du fichier design
> Agent : Agamotto (ulk 17-agamotto)
> Source : [Figma fileKey: XXXXX | fichier .pen: path/to/file | Penpot: URL]

## Documents generes

| # | Document | Description | Lignes |
|---|----------|-------------|--------|
| 01 | [Design Brief](01-design-brief-YYYY-MM-DD.md) | Identite, audience, maturite du design system | [N] |
| 02 | [Tokens](02-tokens-YYYY-MM-DD.md) | Couleurs, typo, spacing, shadows, breakpoints | [N] |
| 03 | [Composants](03-composants-YYYY-MM-DD.md) | Inventaire complet avec variants et etats | [N] |
| 04 | [Patterns](04-patterns-YYYY-MM-DD.md) | Layouts, flows, templates | [N] |
| 05 | [Guidelines](05-guidelines-YYYY-MM-DD.md) | Do/don't, a11y, responsive, naming | [N] |

## Methodologie

1. **Design-First** : Analyse complete du fichier avant toute lecture de doc
2. **Token-Driven** : Les tokens sont la source de verite, pas les valeurs individuelles
3. **Component-Aware** : Chaque composant analyse avec ses variants ET ses etats
4. **Gap-Tracked** : Les ecarts design/code/doc sont identifies et documentes
5. **A11y-Checked** : Contraste et accessibilite evalues sur chaque token critique

## Resume des ecarts detectes

### Ecarts design vs documentation
- Conforme : [N] elements
- Decale : [N] elements
- Non documente : [N] elements
- Doc fantome : [N] elements

### Ecarts design vs code
- Tokens alignes : [N]
- Tokens desallignes : [N]
- Tokens absents du code : [N]
- Tokens en code sans equivalent design : [N]

## Avertissement

Cette documentation est **reconstituee par analyse du fichier design**. Elle reflete l'etat reel du fichier au moment de l'analyse. Les intentions originales des designers peuvent differer — les ecarts sont documentes quand detectes.
```
