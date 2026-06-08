# Palette — ulk Panthéon

> Source de vérité : `site/src/styles/tokens.css`  
> Agathe (60) · 2026-06-08

---

## Violet Tempest — palette principale

Trois couleurs fondamentales. Magenta et cyan ne remplissent **aucune surface** — glows et hautes lumières duotone uniquement.

| Couleur | Hex | Rôle |
|---------|-----|------|
| Amethyste cosmique | `#1A0033` | Fond hero, ombres duotone, fond sphères dark |
| Magenta | `#FF00FF` | Glow accent uniquement — max 15 % opacité |
| Cyan électrique | `#00E5FF` | Hautes lumières duotone, glow froid, liens actifs dark |

**Pas d'orange.** `#FF6B1F` est banni de l'ensemble du système.

---

## Système éditorial — fonds, surfaces, texte

### Fonds & surfaces (light mode)

| Token CSS | Hex | Usage |
|-----------|-----|-------|
| `--uz-bg` | `#FAFAFA` | Fond de page principal |
| `--uz-surface-1` | `#FFFFFF` | Surface primaire (cards, panels) |
| `--uz-surface-2` | `#F4F4F4` | Surface secondaire (zones surélevées) |
| `--uz-surface-3` | `#EFEFEF` | Surface tertiaire (inputs, tags) |
| `--uz-border` | `#E8E8E8` | Bordure standard — joints de grille |
| `--uz-border-strong` | `#D4D4D4` | Bordure forte — séparateurs |

### Texte (light mode)

| Token CSS | Hex | Usage |
|-----------|-----|-------|
| `--uz-text-1` | `#0A0A0A` | Texte primaire — titres, corps principal |
| `--uz-text-2` | `#1F1F1F` | Texte secondaire — corps régulier |
| `--uz-text-3` | `#525252` | Texte tertiaire — descriptions, labels |
| `--uz-text-4` | `#A3A3A3` | Texte muted — métadonnées, placeholders |

### Accent (light mode)

| Token CSS | Hex | Usage |
|-----------|-----|-------|
| `--uz-accent` | `#7C3AED` | CTA, liens actifs, focus ring — violet Violet Tempest |
| `--uz-accent-hover` | `#6D28D9` | Hover sur accent |
| `--uz-accent-soft` | `rgba(124,58,237, 0.08)` | Fond accent subtil |
| `--uz-accent-border` | `rgba(124,58,237, 0.32)` | Bordure accent |

### Fonds & texte (dark mode)

| Token CSS | Hex | Usage |
|-----------|-----|-------|
| `--uz-bg` dark | `#0A0A0A` | Fond de page dark |
| `--uz-surface-1` dark | `#141414` | Surface primaire dark |
| `--uz-surface-2` dark | `#1A1A1A` | Surface secondaire dark |
| `--uz-surface-3` dark | `#222222` | Surface tertiaire dark |
| `--uz-border` dark | `#262626` | Bordure dark |
| `--uz-border-strong` dark | `#404040` | Bordure forte dark |
| `--uz-text-1` dark | `#FAFAFA` | Texte primaire dark |
| `--uz-text-2` dark | `#E5E5E5` | Texte secondaire dark |
| `--uz-text-3` dark | `#A3A3A3` | Texte tertiaire dark |
| `--uz-text-4` dark | `#525252` | Texte muted dark |
| `--uz-accent` dark | `#00E5FF` | Lien actif dark — cyan Violet Tempest |

### Statuts

| Token CSS | Light | Dark | Usage |
|-----------|-------|------|-------|
| `--uz-success` | `#15803D` | `#22C55E` | Succès — jamais réutilisé pour les sphères |
| `--uz-warning` | `#B45309` | `#F59E0B` | Avertissement |
| `--uz-error` | `#B91C1C` | `#EF4444` | Erreur — jamais pour les agents mortels |

---

## Couche cosmique Violet Tempest

Tokens CSS à ajouter dans `tokens.css` :

| Token | Hex | Usage strict |
|-------|-----|-------------|
| `--pn-cosmic-deep` | `#1A0033` | Fond hero, ombres duotone |
| `--pn-cosmic-magenta` | `#FF00FF` | Glow accent — halo uniquement (max 15 % opacité) |
| `--pn-cosmic-aqua` | `#00E5FF` | Hautes lumières duotone, glow froid |

**Dégradé hero** :
```css
background: linear-gradient(135deg, #1A0033 0%, #7B0080 45%, #00E5FF 100%);
```

**Halo deity dark** :
```css
box-shadow: 0 0 60px rgba(0, 229, 255, 0.15), 0 0 120px rgba(255, 0, 255, 0.08);
```

---

## Les 9 Sphères — tokens `--pn-*`

Chaque sphère génère 4 variables via le pattern `data-sphere`.

### Light mode

| Sphère | `--pn-[sphere]` | soft (8%) | border (28%) | glow (18%) |
|--------|-----------------|-----------|--------------|------------|
| souverains | `#7C3AED` | `rgba(124,58,237,.08)` | `rgba(124,58,237,.28)` | `rgba(124,58,237,.18)` |
| oracles | `#1D6FA4` | `rgba(29,111,164,.08)` | `rgba(29,111,164,.28)` | `rgba(29,111,164,.18)` |
| forgerons | `#C2410C` | `rgba(194,65,12,.08)` | `rgba(194,65,12,.28)` | `rgba(194,65,12,.18)` |
| juges | `#991B1B` | `rgba(153,27,27,.08)` | `rgba(153,27,27,.28)` | `rgba(153,27,27,.18)` |
| scribes | `#78350F` | `rgba(120,53,15,.08)` | `rgba(120,53,15,.28)` | `rgba(120,53,15,.18)` |
| gardiens | `#15803D` | `rgba(21,128,61,.08)` | `rgba(21,128,61,.28)` | `rgba(21,128,61,.18)` |
| messagers | `#4B5563` | `rgba(75,85,99,.08)` | `rgba(75,85,99,.28)` | `rgba(75,85,99,.18)` |
| intendants | `#1E40AF` | `rgba(30,64,175,.08)` | `rgba(30,64,175,.28)` | `rgba(30,64,175,.18)` |
| economes | `#B45309` | `rgba(180,83,9,.08)` | `rgba(180,83,9,.28)` | `rgba(180,83,9,.18)` |

### Dark mode

| Sphère | `--pn-[sphere]` dark |
|--------|---------------------|
| souverains | `#A78BFA` |
| oracles | `#60A5FA` |
| forgerons | `#FB923C` |
| juges | `#F87171` |
| scribes | `#D97706` |
| gardiens | `#4ADE80` |
| messagers | `#9CA3AF` |
| intendants | `#93C5FD` |
| economes | `#FCD34D` |

---

## Palette mortalité

| Token | Valeur | Usage |
|-------|--------|-------|
| `--pn-mortal-opacity` | `0.60` | Corps de card/fiche mortel |
| `--pn-mortal-name-opacity` | `0.80` | Nom du dieu mortel |
| `--pn-mortal-badge-bg` | `rgba(0,0,0,.04)` light / `rgba(255,255,255,.06)` dark | Fond badge ⧗ |
| `--pn-mortal-badge-text` | `var(--uz-text-4)` | Texte badge |
| `--pn-mortal-badge-border` | `var(--uz-border)` | Bordure badge |

---

## Règles palette (non négociables)

1. **Violet Tempest est la palette principale.** Accent light = `#7C3AED` (violet). Accent dark = `#00E5FF` (cyan).
2. **Pas d'orange.** `#FF6B1F` est banni. `--uz-accent` n'est jamais orange.
3. **Magenta `#FF00FF` et cyan `#00E5FF` ne remplissent aucune surface.** Glows et duotone uniquement.
4. **Violet Tempest fonctionne sur fond clair et fond cosmique** — ce n'est pas une couche dark-only.
5. **Les couleurs sphère ne sont jamais du texte courant** — badges, bordures, hover uniquement.
6. **Pas de dégradé arc-en-ciel, pas de multi-couleurs sur une même surface.**
