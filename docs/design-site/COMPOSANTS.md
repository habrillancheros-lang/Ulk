# Specs composants — ulk Panthéon

> Pour le graphiste Figma et le développeur.  
> Agathe (60) · 2026-06-08

---

## 1. Hero cosmique (homepage)

**Zone** : Pleine largeur, fond `#1A0033`, hauteur min 480px.

```
┌─────────────────────────────────────────────────────────┐
│  [ILLUSTRATION DUOTONE — opacité 8%, mix-blend: screen]  │
│                                                           │
│  eyebrow mono uppercase tracking+10    (--uz-text-4)     │
│  TITRE DISPLAY XL 56px / 700 / -0.025em                  │
│  Sous-titre body 15px, max 60ch                          │
│                                                           │
│  [CTA EXPLORER →]    [CTA TROUVER ↓]                     │
└─────────────────────────────────────────────────────────┘
```

**Dégradé fond** : `linear-gradient(135deg, #1A0033 0%, #7B0080 45%, #00E5FF 100%)`  
**Illustration** : Gravure Souverains/Zeus en duotone, `position: absolute`, `opacity: 0.08`  
**Glow** : `radial-gradient(ellipse at center, rgba(0,229,255,.12) 0%, transparent 70%)`  
**CTA** : Geist Mono 11px uppercase, couleur `#00E5FF`, `border: 1px solid rgba(0,229,255,.3)`  

---

## 2. Double porte d'entrée

**Zone** : 2 colonnes 1fr/1fr, fond `rgba(10,0,24,0.70)`, séparateur vertical.

```
┌────────────────┬──┬────────────────┐
│  EXPLORER      │  │  TROUVER       │
│  Le Panthéon   │  │  Un agent      │
│                │  │                │
│  → Voir les    │  │  → Catalogue   │
│    9 Sphères   │  │    searchable  │
└────────────────┴──┴────────────────┘
```

**Séparateur** : `1px solid rgba(0,229,255,.15)`  
**Hover porte** : fond `rgba(0,229,255,.04)`, bordure `rgba(0,229,255,.20)`  
**Pas de hiérarchie** : 2 portes au poids égal, jamais primary/secondary  

---

## 3. God Card

3 variantes selon `data-rank`. Structure commune :

```
┌──────────────────────────────────┐
│ [●] [★★★] DIEU MAJEUR   [⧗]     │  ← rank row, u-label, mono
│                                  │
│ Nom de l'agent                   │  ← 20/16/13px selon rang
│ Description courte (2 lignes)    │  ← body-sm, uz-text-3, clamp 2
│                                  │
└──────────────────────────────────┘
  ↑ bordure gauche sphere-color
```

| Élément | Valeur |
|---------|--------|
| Fond | `--uz-surface-1` |
| Bordure gauche | `var(--rank-border-width)` solid `var(--sphere-color)` |
| Hover fond | `var(--sphere-soft)` |
| Hover shadow | `0 0 0 2px var(--sphere-glow)` |
| Hover transform | `translateY(-1px)` |
| Radii | 0 |
| Grid auto-fill | `minmax(260px, 1fr)` |
| Gap grille catalogue | `1px` (joints) |
| Fond joints | `var(--uz-border)` |

**Variante mortel** : fond `--pn-mortal-stripe`, opacité corpo 0.60, badge `⧗`

---

## 4. En-tête de sphère (SphereHeader)

Barre horizontale séparant les sections du catalogue.

```
┌─────────────────────────────────────────────────────────┐
│ [SVG 24px]  Les Souverains      Orchestration    [ 6 ]  │
│             [──────────────────────────────────────────] │
│             ↑ h2, Geist 16/600  ↑ mono 11px up        ↑ badge count
└─────────────────────────────────────────────────────────┘
```

| Élément | Valeur |
|---------|--------|
| Fond dark mode | `linear-gradient(90deg, rgba(26,0,51,.3) 0%, transparent 70%)` |
| Bordure bas | `2px solid var(--sphere-color)` |
| Icône SVG | 24×24, `currentColor`, `var(--sphere-color)` |
| Icône déco fond | 40×40, même SVG, `opacity: 0.10`, `right: 0`, `top: 50%` |
| Count badge | Geist Mono 11px, `color: var(--sphere-color)`, `background: var(--sphere-soft)` |

---

## 5. Fiche divinité `/pantheon/[slug]`

Page individuelle, `max-width: 680px`, layout colonne.

### Fil d'Ariane
```
ulk · Le Panthéon · [ICÔNE 13px] Les Souverains
```
Geist Mono 11px, `var(--uz-text-4)`. Icône de sphère 13×13px inline.

### Badge de rang
```
★★★ Dieu majeur · Opus ◆
```
Flex row, `var(--uz-text-4)`, étoiles en `var(--sphere-color)`.

### Header cosmique

```
┌──────────────────────────────────────────────────────┐
│ ░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░[ICÔNE 96px]  │  ← deco bg
│                                                       │
│  Nom de la divinité                                   │  ← 20–13px
│  Description (épithète)                               │  ← body
│  [⧗ Mortel · s'éteint quand : ...]                   │  ← si mortel
└──────────────────────────────────────────────────────┘
  ↑ bordure gauche rank-border-width, sphere-color
```

**Light mode fond** : `var(--sphere-soft)`  
**Dark mode fond** : `linear-gradient(135deg, #1A0033 0%, rgba(26,0,51,.4) 100%)`  
**Icône déco** : 96×96px SVG, `opacity: 0.08` (light) / `0.18` (dark), bottom-right  

### Alliés naturels (même sphère)

Grille 3 colonnes, joints 1px, cards simples nom + étoiles rang.

```
┌──────────┬──────────┬──────────┐
│ ★★ Nom   │ ★ Nom    │ ★★★ Nom  │
└──────────┴──────────┴──────────┘
```

### Footer métadonnées

2 colonnes : Sphère · Modèle · Phase · Durabilité.  
Geist Mono 11px, `var(--uz-text-4)` labels, `var(--uz-text-2)` valeurs.

---

## 6. Grille sphères (homepage teaser)

Section "LES 9 SPHÈRES" — 3×3 cartes liées à `/pantheon/?sphere=X`.

```
┌─────────┬─────────┬─────────┐
│ [SVG]   │ [SVG]   │ [SVG]   │
│ Nom     │ Nom     │ Nom     │
│ N agents│ N agents│ N agents│
├─────────┼─────────┼─────────┤
│ ...     │ ...     │ ...     │
└─────────┴─────────┴─────────┘
```

| Élément | Valeur |
|---------|--------|
| Grid | `repeat(3, 1fr)`, gap `1px`, fond joints `var(--uz-border)` |
| Fond cell | `var(--uz-surface-1)` |
| Hover fond | `var(--sphere-soft)` |
| Icône SVG | 24×24, `var(--sphere-color)` |
| Nom | Geist Sans 15px / 600 |
| Count | Geist Mono 11px, `var(--uz-text-4)` |

---

## 7. Navigation

Barre horizontale, fond `var(--uz-bg)`, bordure bas `1px solid var(--uz-border)`.

```
[ulk]        agents   panthéon   skills   use cases        [●]
```

- Logo : Geist Mono 15px / 600
- Liens : Geist Mono 13px, `var(--uz-text-3)`, hover `var(--uz-text-1)`
- Lien actif : `#7C3AED` (violet, fond clair) · `#00E5FF` (cyan, fond cosmique)
- Toggle dark mode : icône 20px
- Padding : `14px var(--uz-space-xl)`

---

## 8. Badge mortalité `⧗`

```
[⧗] Mortel · s'éteint quand : [condition]
```

| Propriété | Valeur |
|-----------|--------|
| Font | Geist Mono 11px / 500 |
| Color | `var(--pn-mortal-badge-text)` = `var(--uz-text-4)` |
| Background | `var(--pn-mortal-badge-bg)` = gris très pâle |
| Border | `1px solid var(--pn-mortal-badge-border)` |
| Padding | `3px 8px` |
| Radii | 0 |
| Jamais | rouge / orange / couleur d'alerte |
