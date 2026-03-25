# HEYA Design System — Référence Claude Code

> Document de référence pour l'intégration des maquettes Figma dans le codebase HEYA.
> Fichier Figma : `WNshBxMl5hjQvNmkOsUdEs` (Heya App V2 – rework)
> Stack : Next.js + React + TypeScript + @fluentui/react-icons (PAS lucide-react)

---

## 1. Design Tokens

### 1.1 Couleurs

| Token       | Hex       | Usage                                          |
|-------------|-----------|------------------------------------------------|
| `color1`    | `#FBF9E3` | Beige clair — fond principal (body background)  |
| `color1-50` | `#FBF9E3` | Variante 50% opacité du beige                  |
| `color2`    | `#F1D5BC` | Peach — fonds de cards, accents doux            |
| `color3`    | `#FA8073` | Coral/Peach vif — boutons primaires, accents    |
| `color4`    | `#184F51` | Teal/Vert foncé — textes, sidebar, icônes       |
| `color5`    | `#171717` | Noir quasi-pur — texte body principal           |

### 1.2 Dégradés

| Nom        | CSS                                                                      |
|------------|--------------------------------------------------------------------------|
| `degrade1` | `linear-gradient(87deg, #092F30 0.26%, #08585A 51.19%, #FFFFFF 99.26%)` |
| `degrade2` | `linear-gradient(87deg, #FCD9BA 0.26%, #FBF9E3 99.26%)`                |

### 1.3 Typographie

Font family : **Google Sans Flex** (importée via Google Fonts ou fichier local)

| Style                    | Weight  | Size | Line Height | Usage                           |
|--------------------------|---------|------|-------------|---------------------------------|
| `Heading 1`              | 800     | 35px | 45px        | Noms de profil, titres majeurs  |
| `Heading 2`              | 700     | 25px | 35px        | Sous-titres de sections         |
| `Heading 3`              | 700     | 20px | 25px        | Titres de cards                 |
| `Text 1 - Bold`          | 700     | 18px | 25px        | Labels importants               |
| `Text 2 - Medium`        | 500     | 14px | 100%        | Texte courant medium            |
| `Text 2 - Bold`          | 700     | 14px | 18px        | Texte courant bold              |
| `Text 2 - Light`         | 300     | 14px | 18px        | Texte secondaire                |
| `Button`                 | 800     | 15px | 100%        | Texte des boutons               |
| `Button Off`             | 200     | 12px | 18px        | Boutons désactivés/secondaires  |

### 1.4 Grille / Layout

- **Viewport** : 1440px
- **Colonnes** : 12
- **Gouttière** : 20px
- **Marges latérales** : 80px
- **Zone de contenu** : 1280px (1440 - 2×80)
- **Déclinaisons colonnes** : 88px (×12), 197px (×6), 305px (×4), 413px (×3), 630px (×2), 1280px (×1)

### 1.5 Icônes

- **Bibliothèque** : `@iconify-json/fluent` via `unplugin-icons` (statique) ou `@iconify/react` (dynamique)
- **Import statique** : `import CheckIcon from '~icons/fluent/checkmark-24-regular'`
- **Import dynamique** : `<Icon icon="fluent:checkmark-24-regular" />`
- **JAMAIS** : lucide-react, @fluentui/react-icons, tabler, heroicons, phosphor
- **Taille par défaut** : 20px
- **Nommage** : `{name}-{size}-{variant}` — Sizes: 16/20/24/28/32/48, Variants: regular/filled
- **Couleur primaire** : `var(--heya-green)` / `#184F51` (teal)
- **Couleur secondaire** : `var(--heya-peach)` / `#FA8073` (coral)
- **Badges réseaux sociaux** : 25×25px, border-radius 7px, fond coral
- **Browse** : https://icon-sets.iconify.design/fluent/

---

## 2. Composants UI

### 2.1 Sidebar (305px)

Structure verticale fixe à gauche :

```
┌─────────────────────────┐
│  logo full (137×65)     │  ← heya. logo, 30px de marge
│                         │
│  🔍 Rechercher          │  ← Input 235×40, fond color4, texte blanc
│                         │
│  🏠 Accueil             │  ← Item nav : icône 20px + texte 18px
│  🔔 Notifications      │
│                         │
│  Mon espace (label)     │  ← Section label : color3, font 14px Medium
│    👤 Mon profil        │  ← Items : padding-left 10px, gap 35px vertical
│    📋 Mes projets       │
│    🎨 Médiathèque       │
│                         │
│  Communauté (label)     │
│    📰 Fil communautaire │
│    🧭 Découverte        │
│    🌐 Réseau            │
│    🤝 Collaborations    │
│                         │
│  Ressources (label)     │
│    🎁 Avantages         │
│    ⚖️ Aide juridique    │
│                         │
│  Actions rapides (label)│
│    👤 Mon profil        │
│    📄 Les offres        │
│    🌐 Mon réseau        │
│    ⚡ À compléter       │
│                         │
│  ┌─────────────────┐   │  ← Card feedback 222×115
│  │ ⭐ Donnez nous   │   │     fond color2, border-radius 15px
│  │ votre avis       │   │
│  │ [Faire un retour]│   │  ← Bouton color3
│  └─────────────────┘   │
│                         │
│  [Avatar] Prénom Nom ⋮  │  ← 40×40 avatar + texte + menu dots
│           Email         │
└─────────────────────────┘
```

- **Largeur totale** : 305px
- **Padding interne** : 30px latéral
- **Background** : blanc (#FFFFFF)
- **Border-radius** : 20px (coin arrondi sur le container)
- **Items de navigation** :
  - Hauteur : 25px par item
  - Gap vertical : 35px entre items
  - Icône : 20px, alignée verticalement
  - Texte : Google Sans Flex, 18px, weight 500, color4
  - **Item sélectionné** : fond color2 (peach), border-radius, texte bold
- **Labels de section** : color3 (#FA8073), font 14px Medium, pas d'icône

### 2.2 Cards

Style général des cards :

- **Background** : `#FBF9E3` (beige) à 50% opacité OU `#F1D5BC` (peach) selon contexte
- **Border** : 1px solid, couleur légèrement plus foncée que le fond
- **Border-radius** : 15px
- **Padding** : 15-25px selon la taille

#### Card tailles :
| Taille | Largeur | Hauteur variable | Usage                    |
|--------|---------|-----------------|--------------------------|
| M      | 413px   | 155-300px       | Dashboard cards           |
| L      | 846px   | 185-271px       | Profil sections           |

### 2.3 Boutons

#### Bouton primaire (Button M / Button L)
- **Fond** : `#184F51` (color4, teal)
- **Texte** : blanc, Google Sans Flex ExtraBold 15px
- **Border-radius** : 20px (pill shape)
- **Hauteur** : 40px
- **Padding horizontal** : 25px
- **Icône** : 20px, blanc, à gauche du texte

#### Bouton secondaire / Add
- **Fond** : `#FA8073` (color3, coral)
- **Texte** : blanc
- **Mêmes dimensions**

#### Bouton "Modifier"
- **Fond** : blanc
- **Border** : 1px solid color4
- **Texte** : color4
- **Icône** : edit-20-filled
- **Hauteur** : 35px

#### Bouton S (small)
- **Hauteur** : 35px
- **Font** : 12px

### 2.4 Inputs

| Taille | Largeur | Hauteur | Usage                 |
|--------|---------|---------|------------------------|
| S      | 345px   | 38px    | Dialogs, formulaires   |
| M      | 385px   | 38px    | Formulaires profil     |
| L      | 790px   | 40px    | Pleine largeur         |

- **Border** : 1px solid #E0E0E0
- **Border-radius** : 10px
- **Background** : blanc
- **Padding** : 10px 25px
- **Icône** : 20px, alignée à gauche, color3 ou color4
- **Placeholder** : color5 à 50% opacité, font Light 14px

### 2.5 Tabs Group

- **Onglets horizontaux** : texte 14px, espacement 20px
- **Onglet actif** : underline 2px color4, font Bold
- **Onglets** : À propos, Attribut, Disciplines, Compétences, Galerie, Expériences, Formations, Distinctions

### 2.6 Card Profil (en-tête)

```
┌─────────────────────────────────────────────────────┐
│  [Avatar 195×195]  Prénom Nom (H1 - 35px Bold)     │
│                    aka Pseudo (H2 - 25px Bold)       │
│                    [🔗][📸][🔗][📘][🌐][➕]         │  ← Social badges 25px
│                    🧳 Mon·mes métier·s               │
│                    📍 Localisation                    │
└─────────────────────────────────────────────────────┘
```

- Avatar : 195×195px, border-radius 15px, border dashed 2px color3
- Social media badges : 25×25px, fond color3, border-radius 7px, icône blanche

### 2.7 Progress Bar

- Hauteur : fine (2-3px)
- Variantes : 25%, 50%, 75%, 100%
- Couleur remplie : color3 ou color4

### 2.8 Separator

- Ligne horizontale fine
- Couleur : #E0E0E0 ou color2

### 2.9 Combobox / Select

- Input S avec icône caret-down
- Dropdown : fond blanc, shadow légère, liste scrollable (max 330px hauteur)
- Items : 18px, hover fond color1

---

## 3. Pages de l'application

### 3.1 Structure générale

Toutes les pages authentifiées suivent ce layout :

```
┌──────────┬────────────────────────────────────────┐
│          │                                        │
│ Sidebar  │        Zone de contenu                 │
│ (305px)  │        (starts at x=484)               │
│          │        max-width: ~846px                │
│          │                                        │
│          │        Cards en grille                  │
│          │        2 colonnes de 413px              │
│          │        gap: 20px                        │
│          │                                        │
└──────────┴────────────────────────────────────────┘
```

- **Background page** : dégradé subtil beige (color1)
- **Sidebar** : fixe à gauche, 305px, fond blanc, border-radius 20px
- **Contenu** : commence à x=484 (81px marge + 305px sidebar + ~98px gap)
- **Cards dashboard** : grille 2 colonnes × 413px, gap 20px

### 3.2 Page Accueil (`/hey/dashboard` ou racine)

Node Figma : `6573:2167`

Layout 2 colonnes de cards M (413px chaque) :

| Colonne gauche            | Colonne droite          |
|--------------------------|-------------------------|
| Messages (413×300)       | Activités profil (413×155) |
| Nouvelles Heya (413×155) | Actions (413×175)       |
| Découverte (413×225)     | Offres d'emploi (413×155) |

### 3.3 Page Mon Profil — À propos

Node Figma : `6576:1828`

- Card Profil en haut (avatar + infos)
- Tabs group sous le profil
- Cards empilées verticalement (846px large) :
  1. Biographie (846×185)
  2. Informations personnelles (846×271) — grille 2×2 inputs M + 1 input L
  3. Presse & médias (846×205) — galerie horizontale de cards image

### 3.4 Page Mon Profil — Attributs

Node Figma : `6571:2843`

- Card Profil en haut
- Tabs group (onglet "Attribut" actif)
- 2 cards M côte à côte :
  - Card métiers M (413×185)
  - Card langues M (413×185)

### 3.5 Pages à implémenter (pas encore dans Figma en écrans complets)

Les pages suivantes réutilisent le **même layout** (sidebar + zone contenu) mais n'ont peut-être pas encore de maquette dédiée :

- `/hey/collaborations` — Réutilise le pattern card M avec liste de collaborations
- `/hey/discover` — Grille de "card membre M" (413×433) avec avatar, nom, métier, localisation, bouton "Ajouter"
- `/hey/network` — Liste/grille de profils connectés
- `/hey/benefits` — Cards descriptives des avantages membres
- `/hey/legal-help` — Cards informatives d'aide juridique
- `/hey/equipment` — Cards ressources matériel

---

## 4. Mapping Figma Node IDs → Écrans

| Node ID      | Nom dans Figma                        | Page/composant                |
|-------------|---------------------------------------|-------------------------------|
| `6524:862`  | Page - Mon profil (conteneur parent) | Toute la section profil + accueil |
| `6573:2167` | Heya - Accueil                        | **Dashboard / page d'accueil** |
| `6576:1828` | Heya - Mon profil (À propos)         | **Profil → onglet À propos**  |
| `6571:2843` | Heya - Mon profil - Attribut         | Profil → onglet Attribut      |
| `6573:7259` | Heya - Accueil (clean)               | Accueil sans overlay          |
| `6573:7025` | Accueil › Découvrir nouveaux profils  | Modal découverte sur accueil  |
| `6573:4545` | sidebar                               | **Composant sidebar complet** |
| `6576:3660` | Formulaire                            | Dialogs et formulaires        |
| `6573:7987` | Blocs                                 | **Bibliothèque de composants**|

---

## 5. Règles d'implémentation pour Claude Code

### 5.1 CSS Variables (déjà dans globals.css — ne pas dupliquer)

Les variables suivantes sont déjà définies dans `globals.css`. Les utiliser partout :

```css
/* Existant dans globals.css — NE PAS recréer */
--heya-green: #184F51;       /* color4 — teal — texte, sidebar, boutons primaires */
--heya-peach: #FA8073;       /* color3 — coral — accents, boutons secondaires */
--heya-beige: #FBF9E3;       /* color1 — fond principal */
--heya-beige-warm: #FCD9BA;  /* départ dégradé 2, hover states */
--heya-black: #171717;       /* color5 — texte body */

/* Aliases sémantiques */
--primary: var(--heya-green);
--secondary: var(--heya-peach);
--background: var(--heya-beige);
```

**Utilisation Tailwind v4 :**
```tsx
// ✅ CORRECT — variables CSS
<div className="bg-[var(--heya-beige)] text-[var(--heya-green)]" />
<button className="bg-[var(--heya-peach)] text-[var(--heya-beige)]" />

// ❌ INTERDIT — hex hardcodé
<div className="bg-[#FBF9E3] text-[#184F51]" />
```

**Variables additionnelles pour le layout (à ajouter si manquantes) :**

```css
--heya-sidebar-width: 305px;
--heya-content-start: 484px;
--heya-card-m: 413px;
--heya-card-l: 846px;
--heya-gap: 20px;
--heya-margin: 80px;

--heya-radius-sm: 7px;
--heya-radius-md: 10px;
--heya-radius-lg: 15px;
--heya-radius-xl: 20px;
--heya-radius-pill: 9999px;

--heya-gradient-dark: linear-gradient(235.83deg, #092F30 20.67%, #08585A 88.23%);
--heya-gradient-warm: linear-gradient(235.83deg, #FCD9BA 29.3%, #FBF9E3 86.45%);
```

### 5.2 Icônes — Import pattern

```tsx
// ✅ STATIQUE (préféré) — via unplugin-icons
import HomeIcon from '~icons/fluent/home-24-filled'
import AlertIcon from '~icons/fluent/alert-48-filled'
import PersonIcon from '~icons/fluent/person-48-filled'
import SearchIcon from '~icons/fluent/search-12-filled'
import GiftIcon from '~icons/fluent/gift-24-filled'
import ScalesIcon from '~icons/fluent/scales-20-filled'
import HandshakeIcon from '~icons/fluent/handshake-20-filled'
import LightbulbPersonIcon from '~icons/fluent/lightbulb-person-48-filled'
import PersonHeartIcon from '~icons/fluent/person-heart-28-filled'
import NewsIcon from '~icons/fluent/news-24-filled'
import BriefcaseIcon from '~icons/fluent/briefcase-20-filled'
import LocationIcon from '~icons/fluent/location-48-filled'

// ✅ DYNAMIQUE (quand le nom est variable)
import { Icon } from '@iconify/react'
<Icon icon="fluent:home-24-filled" />

// ✅ Icônes brand/social
<Icon icon="simple-icons:instagram" />

// ❌ INTERDIT
import { Home } from 'lucide-react'                    // WRONG
import { HomeEmpty24Filled } from '@fluentui/react-icons' // WRONG
```

### 5.3 Layout pattern commun

```tsx
export default function HeyaPageLayout({ children }: { children: React.ReactNode }) {
  return (
    <div className="min-h-screen" style={{ backgroundColor: 'var(--heya-color1)' }}>
      <div className="flex">
        <HeyaSidebar />
        <main className="flex-1 ml-[var(--heya-content-start)] p-[var(--heya-gap)]">
          {children}
        </main>
      </div>
    </div>
  );
}
```

### 5.4 Pattern Card

```tsx
function HeyaCard({ 
  size = 'M', 
  children 
}: { 
  size?: 'M' | 'L'; 
  children: React.ReactNode 
}) {
  return (
    <div 
      className={`rounded-[var(--heya-radius-lg)] border p-6 ${
        size === 'M' ? 'w-[var(--heya-card-m)]' : 'w-[var(--heya-card-l)]'
      }`}
      style={{ 
        backgroundColor: 'rgba(251, 249, 227, 0.5)',
        borderColor: 'rgba(241, 213, 188, 0.5)' 
      }}
    >
      {children}
    </div>
  );
}
```

---

## 6. Sidebar — Specs exactes (extrait Figma node `6573:4545`)

### 6.1 Container

```css
.sidebar {
  width: 305px;
  height: 1084px; /* ou min-height: 100vh */
  padding: 35px 30px;
  border-radius: 15px;
  display: flex;
  flex-direction: column;
  gap: 25px;
  background: linear-gradient(235.83deg, #FCD9BA 29.3%, #FBF9E3 86.45%);
}
```

### 6.2 Barre de recherche

```css
.sidebar-search {
  width: 235px;
  height: 40px;
  padding: 10px;
  border-radius: 15px;
  background: #184F51; /* color4 */
  display: flex;
  align-items: center;
  gap: 10px;
}
.sidebar-search input::placeholder {
  color: #FBF9E3; /* color1 */
  font: 200 12px 'Google Sans Flex'; /* ExtraLight */
}
```

### 6.3 Items de navigation

Chaque item suit ce pattern :

```css
.sidebar-item {
  width: 235px;
  height: 25px;
  padding: 10px 5px;
  border-radius: 15px;
  display: flex;
  align-items: center;
  gap: 5px;
}
.sidebar-item-text {
  font: 500 14px 'Google Sans Flex'; /* Medium */
  color: #184F51; /* color4 */
}
.sidebar-item--selected {
  background: rgba(251, 249, 227, 0.5); /* color1 50% */
}
.sidebar-section-label {
  font: 500 14px 'Google Sans Flex';
  color: #FA8073; /* color3 — labels de section */
  padding: 10px;
}
```

### 6.4 Mapping icônes navigation → imports

| Item sidebar          | Nom Fluent                   | Import statique                                |
|----------------------|------------------------------|------------------------------------------------|
| Accueil              | `home-empty-24-filled`       | `~icons/fluent/home-empty-24-filled`           |
| Notifications        | `alert-48-filled`            | `~icons/fluent/alert-48-filled`                |
| Mon profil           | `person-48-filled`           | `~icons/fluent/person-48-filled`               |
| Mes projets          | `table-48-filled`            | `~icons/fluent/table-48-filled`                |
| Médiathèque          | `image-28-filled`            | `~icons/fluent/image-28-filled`                |
| Fil communautaire    | `news-24-filled`             | `~icons/fluent/news-24-filled`                 |
| Découverte           | `lightbulb-person-48-filled` | `~icons/fluent/lightbulb-person-48-filled`     |
| Réseau               | `person-heart-28-filled`     | `~icons/fluent/person-heart-28-filled`         |
| Collaborations       | `handshake-20-filled`        | `~icons/fluent/handshake-20-filled`            |
| Avantages            | `gift-24-filled`             | `~icons/fluent/gift-24-filled`                 |
| Aide juridique       | `scales-20-filled`           | `~icons/fluent/scales-20-filled`               |
| Les offres           | `document-folder-20-filled`  | `~icons/fluent/document-folder-20-filled`      |
| Mon réseau           | `person-heart-28-filled`     | `~icons/fluent/person-heart-28-filled`         |
| À compléter          | `person-lightning-20-filled` | `~icons/fluent/person-lightning-20-filled`      |
| Rechercher           | `search-12-filled`           | `~icons/fluent/search-12-filled`               |
| Menu dots            | `re-order-dots-vertical-24-filled` | `~icons/fluent/re-order-dots-vertical-24-filled` |

### 6.5 Card feedback (bas de sidebar)

```css
.sidebar-feedback-card {
  width: 222px;
  height: 115px;
  padding: 11px 10px;
  border-radius: 15px;
  background: linear-gradient(10.89deg, #092F30 20.67%, #08585A 88.23%);
  display: flex;
  flex-direction: column;
  gap: 12px;
  align-items: center;
}
/* Texte : color1, Bold 14px, line-height 18px */
/* Bouton : color3 fond, color1 texte, ExtraBold 15px, border-radius 15px, h40 */
```

### 6.6 Avatar user (bas de sidebar)

```css
.sidebar-avatar {
  width: 225px;
  display: flex;
  align-items: center;
  gap: 10px;
}
/* Photo : 40×40 rounded-[15px] */
/* Nom : Bold 14px, Email : Medium 14px */
/* Dots menu : re-order-dots-vertical-24-filled, 30×30 */
```

---

## 7. Sections de navigation → Routes

| Section sidebar     | Route app                    |
|--------------------|------------------------------|
| Accueil            | `/hey/dashboard`             |
| Mon profil         | `/hey/profile`               |
| Mes projets        | `/hey/projects`              |
| Médiathèque        | `/hey/media`                 |
| Fil communautaire  | `/hey/feed`                  |
| Découverte         | `/hey/discover`              |
| Réseau             | `/hey/network`               |
| Collaborations     | `/hey/collaborations`        |
| Avantages          | `/hey/benefits`              |
| Aide juridique     | `/hey/legal-help`            |
| Les offres         | `/hey/offers`                |
| Mon réseau         | `/hey/network`               |
| À compléter        | `/hey/complete-profile`      |

---

## 8. Checklist avant dev d'une page

- [ ] Le layout utilise `HeyaPageLayout` (sidebar + zone contenu)
- [ ] Le background est `color1` (#FBF9E3)
- [ ] Les cards utilisent `border-radius: 15px` et fond semi-transparent beige/peach
- [ ] Les boutons primaires sont en `color4` (teal) avec `border-radius: 20px`
- [ ] Les boutons d'action/ajout sont en `color3` (coral)
- [ ] La typo est Google Sans Flex avec les bons weights
- [ ] Les icônes viennent de `@fluentui/react-icons` (PAS lucide-react)
- [ ] Les inputs ont `border-radius: 10px`, border 1px, padding 10px 25px
- [ ] Les labels de section sidebar sont en `color3` (coral), 14px Medium
- [ ] Les items nav sidebar sont en `color4` (teal), 18px Medium