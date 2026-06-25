# Ulk · Arcana — Design System

> **Arcana** — un tarot nordique posé sur une interface moderne.
> Le système de design de **Ulk**, panthéon de 98 agents IA pour Claude Code.

---

## 1. Contexte produit

**Ulk** est un *AI Development Toolkit* open source pour **Claude Code** : un panthéon de **98 agents** (orchestrateurs, auditeurs, forgerons, scribes…) organisés en **9 sphères de pouvoir**. Bruce, l'orchestrateur principal, tire son nom d'**Ulk**, un Vallhund suédois — « le chien des Vikings ».

La direction artistique **Arcana** transpose cette mythologie en **jeu de tarot** :

- **98 agents = 98 arcanes majeures**, chacune numérotée en chiffres romains (EB Garamond)
- **9 sphères = 9 familles de cartes**, chacune avec son **icône Carbon** (lib d'icônes IBM)
- **9 gravures CC0** (Met Museum + BnF), désaturées en duotone, portent le visuel de chaque carte
- Le grandiose vient des **gravures** et de la **retenue** — **jamais d'un glow CSS**

Site : `ulk.regrets.app` · stack Astro + Tailwind.

### Sources (pour aller plus loin)

Le lecteur n'a pas forcément accès à ces ressources, mais elles sont la source de vérité :

- **GitHub — code & contenu** : [`github.com/izo/Ulk`](https://github.com/izo/Ulk) — le toolkit complet (98 agents, CLI Go, installeur, site Astro). Données d'agents : `site/src/lib/sphere-mapping.ts`. Le site Astro vit dans `site/`.
- **Brief Arcana** : `uploads/CLAUDE-DESIGN-BRIEF.md` (Agathe, 2026-06-08) — la spec complète de cette direction.
- **Mockup de référence** : `uploads/pantheon-arcana.html` — la maquette HTML d'où sont tirés tous les composants.
- **Gravures** : Met Museum + BnF (CC0), versions raw + duotone fournies dans `uploads/`.

> ⚠️ **Note pour les designers** : l'ancien thème du site (`ulk-zed-orange`, accent orange `#FF6B1F`) est **abandonné**. Arcana le remplace intégralement. **PAS D'ORANGE.**

---

## 2. Content fundamentals — la voix d'Ulk

La langue d'Ulk est le **français**, registre **mythologique mais technique** : on parle d'un outil de dev comme on parlerait d'un panthéon.

| Trait | Règle | Exemple |
|-------|-------|---------|
| **Langue** | Français. Termes techniques anglais tolérés (build, audit, sync, offline). | « Sync & déploiement » |
| **Métaphore** | Filée en continu : agents = divinités/arcanes, sphères = familles, invoquer = lancer. | « Tirez la carte, convoquez la divinité, laissez-la œuvrer. » |
| **Ton** | Lapidaire, assuré, un brin oraculaire. Phrases courtes, souvent ternaires. | « Il convoque, dirige, délègue. » |
| **Personne** | Impératif vers l'utilisateur (« Tirez votre panthéon »). Les agents sont décrits à la 3ᵉ personne. | « Tu ne passeras pas les 80 %. » (Gandalf) |
| **Nombres** | **Chiffres romains** pour les arcanes et les comptes de cartes (XCVIII, VI agents). Arabes pour les données techniques (80 %, v6.0.1). | « Quatre-vingt-dix-huit arcanes » |
| **Casse** | Jamais de full caps en titre. Les labels UI sont en `uppercase` + tracking. | `LES 9 SPHÈRES` (label), `Les Souverains` (titre) |
| **Lore d'agent** | Une à deux phrases en *italique* (EB Garamond), évocatrices, jamais une fiche technique sèche. | *« 10 axes d'audit. Auto-détecte le stack. Rien ne lui échappe. »* |
| **Emoji** | **Aucun.** Les marques visuelles sont les **icônes Streamline Pixel** et les **chiffres arabes**. |

**Vibe** : un grimoire de développeur. Sérieux sur le fond, joueur sur la forme. On ne crie jamais ; on grave.

---

## 3. Visual foundations

### Palette — « Violet Tempest » adaptée
L'**améthyste est l'encre** (texte + surfaces), le **magenta** et l'**aqua** sont des **lueurs** décoratives.

- **Encre** : `--ar-ink` #1A0033 (Dark Amethyst) → `--ar-ink-2` #3D2159 → `--ar-ink-3` #7A6A92
- **Surfaces** : `--ar-paper` #F4F0FB · `--ar-surface` #FFFFFF · `--ar-surface-2` #EBE3F7
- **Lignes** : `--ar-line` #E0D5F0 · `--ar-line-strong` #CBB8E6
- **Accents** : `--ar-magenta-ink` #A4128F (texte/lien/numéro) · `--ar-aqua-ink` #0E7490 (icônes de sphère)
- **Lueurs** : `--ar-magenta` #FF00FF · `--ar-aqua` #00E5FF — **glow / bordure décor uniquement**, jamais de remplissage de surface en mode clair.
- **Mode sombre** : nuit améthyste (`--ar-paper` #0D0019), encre givre #F0E8FF, glow magenta/aqua autorisé vivide.

### Typographie
Trois fontes, trois offices (toutes Google Fonts — voir §6 substitutions) :
- **Jacquard 24** (blackletter) — titres, noms d'arcanes, wordmark. **Jamais full caps.**
- **EB Garamond** (serif) — corps, lede, lore. *Italic* pour le descriptif, line-height 1.6.
- **Inter** (sans) — UI, labels, badges, données. 8–13px, tracking +0.04 à +0.3em, souvent uppercase.

Échelle ratio 1.25 : hero `clamp(40px,5vw,66px)` · titre section 32px · nom d'arcane 26px · corps 16px · label 10px.

### Imagerie — les gravures
Cœur visuel du système. Gravures CC0 traitées : `grayscale(1) contrast(1.05) brightness(1.03)` en clair (1.22 en sombre), puis **fondues vers le papier de carte** en bas. Vibe : **monochrome, froide, ancienne**. Aucune image en couleur ; aucune photo moderne. Le duotone lavande (`*-duotone.webp`) sert de variante de fond très douce.

### Espacement, rayons, ombres
- **Espacement** : grille **4px** (4 / 8 / 12 / 16 / 24 / 32 / 48 / 64 / 96).
- **Rayons** : **0** sur les éléments lapidaires (titres, séparateurs, badges texte) ; **3px** sur les contrôles (boutons, champs) ; **6–10px** sur les **cartes uniquement** (8px agent/arc, 10px tarot).
- **Ombres** : froides, teintées améthyste (`rgba(26,0,51,…)`) en clair ; noires + halo magenta discret en sombre. Pas d'ombre dure, pas de neumorphism.
- **Cadres** : double encadrement signature — bordure pleine `--ar-ink` + **liseré inset** `--ar-frame-line` (magenta translucide). Présent sur tarot, arc-card, logo-mark.

### Mouvement & états
- **Transitions** : 120–250ms `cubic-bezier(0.2,0,0.2,1)`. Sobre, jamais de bounce.
- **Hover carte** : `translateY(-8px)` (tarot) / `-4px` (agent) + bordure qui passe au **magenta** + ombre renforcée.
- **Hover bouton primary** : fond → magenta. **Hover ghost** : bordure + texte → aqua. **Hover lien** : couleur → magenta.
- **Press** : pas de shrink ; la couleur suffit.
- **Reduced motion** respecté (transitions neutralisées).

### Glassmorphism
Réservé à la **navbar** : `backdrop-filter: blur(10px)` sur fond translucide (`--ar-glass`, clair/sombre). Pas de blur ailleurs.

### Liseré de page
Tout le site porte un **filet supérieur de 5px** en `--ar-magenta-ink` (clair) / `--ar-magenta` + halo inset (sombre). Marque de fabrique.

---

## 4. Iconographie

### Le sceau (logo primaire)
Le logo d'Ulk est un **médaillon circulaire gravé** : **Ulk**, le Vallhund suédois (« le chien des Vikings »), drapé de dentelle, dans le même langage de gravure que les arcanes. Fichier : `assets/logo/ulk-seal.png` (1024×1024, fond transparent hors du cercle). Toujours **circulaire** et **nu** — ni chiffre, ni rune — cerclé du double anneau encre + liseré magenta ; il passe au filtre `--ar-engraving-filter` donc s'éclaircit en mode sombre. Composant : `LogoMark`. Décliné de 24px (navbar) à 140px+ (hero).

### Le set d'icônes — Streamline Pixel
**Règle cardinale : PAS DE RUNES.** Le système de signes d'Ulk repose sur **Streamline Pixel** (set « Pixel - Free », **CC BY 4.0**, grille 32px, esthétique pixel-art 80's). Les traçés sont **inlinés en SVG** dans le composant `Icon` (viewBox 32, `fill: currentColor`) — pas de dépendance réseau à l'exécution. Source : `@iconify-json/streamline-pixel`. **Attribution requise** : lien vers `streamlinehq.com`.

1. **Icônes de sphère** — une icône Streamline Pixel par sphère, en `--ar-aqua-ink`, dans un coin de carte. Mapping (cf. `tokens/colors.css` `--icon-*` et le composant `Icon`) : souverains → `crown` · oracles → `light-bulb` · forgerons → `hammer` · juges → `scale` · scribes → `open-book` · gardiens → `protect-guard` · messagers → `send-mail` · intendants → `database` · économes → `piggy-bank`.
2. **Icônes d'agent** — utiliser `<Icon name="interface-essential-crown" />` avec n'importe quel nom Streamline Pixel embarqué. Pour ajouter un traçé, copier le SVG du set dans `ICON_BODIES` du composant `Icon`.
3. **Chiffres** — numéraux **arabes** (01–98), en **EB Garamond** (`--ar-font-numeral`), `--ar-magenta-ink`. **Jamais de chiffres romains** ; **jamais en Jacquard** (blackletter illisible pour les numéraux).
4. **Gravures** — l'illustration tient lieu d'iconographie figurative.

**Aucun emoji.** **Aucune rune.** Couleur des icônes : aqua-ink (froid) ou héritée de `currentColor`.

---

## 5. Index du système

### Racine
- `styles.css` — point d'entrée (manifeste d'`@import` uniquement).
- `tokens/` — `fonts.css`, `colors.css`, `typography.css`, `effects.css`.
- `assets/illustrations/` — gravures `raw/` (9), `*-duotone.webp` (9), `thumb/` (9).
- `assets/logo/ulk-seal.png` — le sceau (médaillon du Vallhund).
- `guidelines/` — 14 cartes specimen (Type, Colors, Spacing, Brand).
- `SKILL.md` — wrapper Agent Skill.

### Composants (`components/`)
| Composant | Groupe | Rôle |
|-----------|--------|------|
| `Button` | core | Bouton lapidaire (primary / ghost, sm / md). |
| `Badge` | core | Badge modèle (Opus / Sonnet / Haiku) ou tag. |
| `Icon` | core | Icône Streamline Pixel (set pixel-art), inlinée en SVG. |
| `TarotCard` | cards | Carte tarot d'une sphère (objet sombre, gravure, numéro, icône, reflet). |
| `AgentCard` | cards | Fiche d'arcane individuelle. |
| `LogoMark` | brand | Sceau circulaire gravé (le Vallhund). |
| `Navbar` | navigation | Barre sticky glassmorphism. |

Chaque dossier contient `<Name>.jsx`, `<Name>.d.ts`, `<Name>.prompt.md`, et une carte `*.card.html`.

### UI kit (`ui_kits/site/`)
Recréation multi-page du site `ulk.regrets.app`, contenu réel tiré du repo `izo/Ulk`. Fichiers séparés, navigation réelle, **toggle clair/sombre** persistant sur chaque page.

- **Shell partagé** : `site.jsx` (nav glassmorphism, footer, dark toggle, helpers `Page`/`Kicker`/`SectionTitle`/`Code`), `data.jsx` (9 sphères + agents), `data-site.jsx` (agents enrichis, blog, docs, skills, CLI, multi-LLM, use-cases, crédits), `pages-core.jsx` + `pages-content.jsx` (composants de page).
- **14 pages** : `index.html` (Accueil — hero, pipeline, quick start, use-cases), `pantheon.html` (+ `?sphere=` détail), `agents.html` (index filtrable), `agent.html` (`?slug=` — fiche riche : office, outils, invocation, handoffs), `install.html`, `cli.html`, `skills.html`, `ia.html` (multi-LLM), `use-cases.html`, `docs.html` (+ `doc.html?slug=`), `blog.html` (+ `blog-post.html?slug=`), `credits.html`.

---

## 6. Substitutions & caveats

- **Fontes** : Jacquard 24, EB Garamond et Inter sont chargées depuis **Google Fonts** (`tokens/fonts.css`, `@import`). Aucune n'est une substitution — ce sont les fontes exactes du brief. Le compilateur indique « Fonts: none » car les `@font-face` vivent sur le CDN Google et non en local ; pour vendre les binaires, télécharger les woff2 dans `tokens/fonts/` et remplacer l'`@import` par des règles `@font-face`.
- **Données d'agents** : numéros et modèles tirés de `sphere-mapping.ts` + brief. Les *descriptions* (lore) ont été rédigées dans la voix d'Ulk pour le UI kit ; elles ne proviennent pas toutes du repo.
