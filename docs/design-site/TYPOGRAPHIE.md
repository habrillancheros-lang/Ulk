# Typographie — ulk Panthéon

> Source de vérité : `site/src/styles/tokens.css` + `global.css`  
> Agathe (60) · 2026-06-08

---

## Familles — 2 uniquement

| Famille | Token | Source | Usage |
|---------|-------|--------|-------|
| **Geist Sans** | `--uz-font-sans` | Vercel / Google Fonts | Corps, titres, navigation, boutons, noms des dieux |
| **Geist Mono** | `--uz-font-mono` | Vercel / Google Fonts | Labels, badges, données, code CLI, commandes d'invocation |

**Règle absolue** : 2 familles, pas une de plus. Pas de serif. Jamais.

---

## Échelle de taille

| Token | Px | Interlignage | Tracking | Usage |
|-------|----|-------------|---------|-------|
| `--uz-display-xl` | 56px | 60px | −0.025em | Hero titre principal (homepage) |
| `--uz-display-lg` | 40px | 44px | −0.020em | Titre catalogue panthéon, section majeure |
| `--uz-display-md` | 28px | 32px | −0.015em | Titre de page (h1), portes homepage |
| `--uz-heading` | 20px | 26px | −0.010em | Titre de bloc (h2), nom dieu majeur (Opus) |
| `--uz-subheading` | 16px | 22px | 0 | Titre sous-section (h3), nom divinité (Sonnet) |
| `--uz-body` | 15px | 24px | 0 | Corps de texte standard |
| `--uz-body-sm` | 13px | 20px | 0 | Corps secondaire, nom dieu messager (Haiku) |
| `--uz-caption` | 12px | 16px | 0 | Légendes, métadonnées |
| `--uz-label` | 11px | 14px | +0.08em | Labels mono UPPERCASE, badges — toujours Geist Mono |

---

## Hiérarchie divine — niveaux de puissance

Les 3 rangs se différencient par la taille, la graisse et le tracking.
**Jamais par la couleur seule** — la hiérarchie typographique prime.

| Rang | Taille | Graisse | Tracking | Bordure carte |
|------|--------|---------|---------|--------------|
| **Dieu majeur** (Opus) | 20px (`--uz-heading`) | 700 | −0.012em | 2px |
| **Divinité** (Sonnet) | 16px (`--uz-subheading`) | 600 | −0.008em | 1px |
| **Messager** (Haiku) | 13px (`--uz-body-sm`) | 500 | 0 | 1px |

---

## Labels mono — classe `.u-label`

```css
font-family: var(--uz-font-mono);
font-size: 11px;
font-weight: 500;
letter-spacing: 0.08em;
text-transform: uppercase;
```

Usages : badges sphère, ranking stars, invocations CLI, métadonnées footer.

---

## Titres display — classes

```css
/* Hero homepage */
.pn-hero-title {
  font-family: var(--uz-font-sans);
  font-size: clamp(40px, 6vw, 56px);
  font-weight: 700;
  letter-spacing: -0.025em;
  line-height: 1.05;
}

/* Catalogue panthéon */
.pantheon-title {
  font-family: var(--uz-font-sans);
  font-size: clamp(32px, 5vw, 40px);
  font-weight: 700;
  letter-spacing: -0.02em;
  line-height: 1.15;
}
```

---

## Polices — chargement & disponibilité

**Geist Sans** et **Geist Mono** sont les polices officielles de Vercel.

- Google Fonts : `https://fonts.google.com/` → Geist, Geist Mono
- NPM : `npm install geist` (package officiel Vercel)
- Figma : disponibles dans le plugin Google Fonts
- Licence : Open Font License (OFL) — libre pour tous usages commercial/print/web

**Glyphes disponibles** : latin étendu complet, accentués français (é, è, ê, ç, à…), guillemets typographiques.

---

## Réglages pour Figma

```
Geist Sans
  Display XL  : Size 56 · Weight Bold (700) · Tracking -25 (Figma) · LH 60
  Display LG  : Size 40 · Weight Bold (700) · Tracking -20 · LH 44
  Display MD  : Size 28 · Weight SemiBold (600) · Tracking -15 · LH 32
  Heading     : Size 20 · Weight SemiBold (600) · Tracking -10 · LH 26
  Subheading  : Size 16 · Weight Medium (500) · Tracking 0  · LH 22
  Body        : Size 15 · Weight Regular (400) · Tracking 0  · LH 24
  Body SM     : Size 13 · Weight Regular (400) · Tracking 0  · LH 20

Geist Mono
  Label       : Size 11 · Weight Medium (500) · Tracking +80 · Uppercase · LH 14
  Caption     : Size 12 · Weight Regular (400) · Tracking 0  · LH 16
  Code        : Size 13 · Weight Regular (400) · Tracking 0  · LH 20
```

---

## Anti-patterns typographiques

- ❌ Jamais de serif — même pour les titres de sphère mythologiques
- ❌ Jamais d'italique sur Geist Mono (pas de vraie italique disponible)
- ❌ Jamais de `text-transform: uppercase` sur du corps — labels uniquement
- ❌ Jamais plus de 3 tailles différentes dans un même composant
- ❌ Hiérarchie par couleur seule sans différence de taille/graisse
