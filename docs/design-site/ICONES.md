# Icônes — Streamline Pixel

> Set : `streamline-pixel` via Iconify  
> 662 icônes pixel art · Licence : vérifier sur iconify.design  
> Agathe (60) · 2026-06-08

---

## Source

```
Iconify : https://icon-sets.iconify.design/streamline-pixel/
API     : https://api.iconify.design/streamline-pixel/[icon-name].svg
NPM     : npm install @iconify/vue  (ou @iconify/react / @iconify/svelte)
Astro   : npm install astro-icon + @iconify-json/streamline-pixel
```

---

## Intégration Astro (actuel)

Le site utilise déjà `astro-icon`. Ajouter le package JSON :

```bash
cd site && npm install @iconify-json/streamline-pixel
```

Usage dans les composants Astro :
```astro
import { Icon } from 'astro-icon/components';

<Icon name="streamline-pixel:interface-essential-crown" width="24" height="24" />
```

Via `<img>` ou CSS (Iconify CDN) :
```html
<img src="https://api.iconify.design/streamline-pixel/interface-essential-crown.svg?color=%237C3AED" width="24" height="24" />
```

Via Iconify JS (client-side) — ne pas utiliser le CDN sans SRI :
```html
<!-- ⚠️ CDN sans SRI = risque supply-chain. Préférer l'import NPM ci-dessus. -->
<!-- Si CDN obligatoire, générer le hash SRI : -->
<!-- curl -s https://code.iconify.design/3/3.1.0/iconify.min.js | openssl dgst -sha384 -binary | openssl base64 -A -->
<!-- puis : -->
<span class="iconify" data-icon="streamline-pixel:interface-essential-crown"></span>
<script src="https://code.iconify.design/3/3.1.0/iconify.min.js"
        integrity="sha384-[HASH_À_GÉNÉRER]"
        crossorigin="anonymous"></script>
```

---

## Mapping 9 Sphères → icônes retenues

| Sphère | Icône retenue | Identifiant Iconify | Backup |
|--------|---------------|---------------------|--------|
| **Les Souverains** | Couronne | `streamline-pixel:interface-essential-crown` | `business-prodect-diamond` |
| **Les Oracles** | Œil magique | `streamline-pixel:design-magic-wand` | `health-brain-1` |
| **Les Forgerons** | Marteau | `streamline-pixel:interface-essential-hammer-1` | `interface-essential-wrench-1` |
| **Les Juges** | Balance | `streamline-pixel:business-product-scale` | `coding-apps-websites-shield-lock` |
| **Les Scribes** | Livre ouvert | `streamline-pixel:content-files-open-book` | `content-files-book-library` |
| **Les Gardiens** | Bouclier | `streamline-pixel:interface-essential-protect-guard` | `interface-essential-home-1` |
| **Les Messagers** | Enveloppe/envoi | `streamline-pixel:email-envelope` | `internet-network-arrow-sync` |
| **Les Intendants** | Serveur | `streamline-pixel:coding-apps-websites-database` | `computers-devices-electronics-memory` |
| **Les Économes** | Pièce | `streamline-pixel:business-money-coin-currency` | `business-products-safe` |

---

## Prévisualisation des URLs

```
Couronne (Souverains)  : https://api.iconify.design/streamline-pixel/interface-essential-crown.svg
Marteau (Forgerons)   : https://api.iconify.design/streamline-pixel/interface-essential-hammer-1.svg
Balance (Juges)       : https://api.iconify.design/streamline-pixel/business-product-scale.svg
Livre (Scribes)       : https://api.iconify.design/streamline-pixel/content-files-open-book.svg
Bouclier (Gardiens)   : https://api.iconify.design/streamline-pixel/interface-essential-protect-guard.svg
Enveloppe (Messagers) : https://api.iconify.design/streamline-pixel/email-envelope.svg
Base de données (Int.): https://api.iconify.design/streamline-pixel/coding-apps-websites-database.svg
Pièce (Économes)      : https://api.iconify.design/streamline-pixel/business-money-coin-currency.svg
```

---

## Règles d'usage

### Tailles

| Contexte | Taille | Notes |
|----------|--------|-------|
| SphereHeader / filtre | 24×24px | Couleur `var(--sphere-color)` |
| Breadcrumb deity | 13×13px | Même couleur |
| Grille homepage teaser | 24×24px | Couleur `var(--sphere-color)` |
| Fond décoratif bg-icon | 40–96px | Opacité 8–18 %, `currentColor` |

### Couleur

- `currentColor` en CSS — la couleur est héritée du contexte
- Sur fond clair : `var(--sphere-color)` (violet, lapis, cuivre…)
- Sur fond cosmique dark : `var(--sphere-color)` dark + glow `var(--sphere-glow)`
- Jamais de couleur hardcodée sur l'icône elle-même

### Pixel art et radii

Les icônes pixel art Streamline ont un rendu pixelisé délibéré.
Elles ne doivent **pas** être affichées avec `image-rendering: auto` — conserver le rendu pixelisé :

```css
.sphere-icon svg,
.sphere-icon img {
  image-rendering: pixelated;  /* ou crisp-edges */
}
```

À **taille standard 24px**, le rendu naturel est propre. En dessous de 16px ou au-dessus de 48px,
appliquer `image-rendering: pixelated` pour préserver l'esthétique pixel art.

### Pas d'animation

Pas d'animation sur les icônes. Hover sur la card = hover sur la card, pas sur l'icône seule.

---

## Icônes catalogue complet — référence par catégorie

Pour choisir des variantes ou des icônes supplémentaires :

```bash
# Lister toutes les icônes du set via API
curl -s "https://api.iconify.design/collection?prefix=streamline-pixel" | python3 -c "
import json,sys; d=json.load(sys.stdin)
for k,v in d.get('categories',{}).items():
    print(f'\n## {k}')
    for icon in v: print(f'  {icon}')
"
```

### Icônes utiles identifiées (par catégorie)

**Interface Essential (190 icônes)** — le plus riche
- Contrôles : `alarm-bell`, `clock`, `home-1`, `lock`, `settings-toggle-*`
- Actions : `send`, `download-1`, `upload-1`, `check`, `close`, `delete`
- Navigation : `arrow-*`, `chevron-*`
- Statut : `alert`, `check-circle`, `information-circle`
- **Pour ulk** : `crown`, `trophy`, `hammer-1`, `hammer-2`, `wrench-1`, `protect-guard`, `protect-rubber-ring`, `lock-door-out`

**Business (29 icônes)**
- `business-product-scale` ← Juges
- `business-prodect-diamond` ← Souverains backup
- `business-products-safe` ← Économes backup
- `business-products-treasure` ← Économes
- `business-money-coin-currency` ← Économes

**Content Files (27 icônes)**
- `content-files-open-book` ← Scribes
- `content-files-book-library` ← Scribes backup
- `content-files-archive-books-*`
- `content-files-write-note`

**Coding Apps Websites (27 icônes)**
- `coding-apps-websites-database` ← Intendants
- `coding-apps-websites-shield-lock` ← Juges backup
- `coding-apps-websites-programming-*`

**Computers Devices Electronics (30 icônes)**
- `computers-devices-electronics-memory` ← Intendants backup
- `computers-devices-electronics-monitor`
- `computers-devices-electronicsmicrochip-board`

---

## Remplacement des SVG custom actuels

Les SVG géométriques actuels (dans `sphere-mapping.ts`) seront remplacés par les icônes Streamline Pixel.

Migration :
1. Supprimer le champ `icon: string` (SVG inline) de `SphereInfo` dans `sphere-mapping.ts`
2. Ajouter `iconName: string` avec l'identifiant Iconify (ex. `streamline-pixel:interface-essential-crown`)
3. Dans les composants Astro, remplacer `set:html={info.icon}` par `<Icon name={info.iconName} />`
4. Installer le package : `npm install @iconify-json/streamline-pixel -w @ulk/site`
