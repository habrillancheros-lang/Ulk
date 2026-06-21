# Design System — ulk
> Source de vérité design unique.
> Ne pas éditer manuellement sans passer par Agathe (60) ou Stark (58).

---

## Changelog

- 2026-06-21 · agathe (60) · **`releases.regrets.app` réaligné sur ulk-zed-orange.** Page `scripts/releases-index.html` refondue : light-first + dark via `prefers-color-scheme` (était dark-only), radius zéro (étaient 10/8/4px), Geist Sans titres + Geist Mono labels/données via fontsource CDN (était monospace système), échelle typo tokenisée (`--uz-*`). Finding bloquant corrigé : les 6 liens binaires étaient morts (séparateur `_` au lieu de `-`, + `linux_arm64`/`windows` inexistants) → liste réelle GoReleaser (`darwin-arm64`, `darwin-amd64`, `linux-amd64`, `checksums.txt`). Structure rendue multi-projets (bloc commenté prêt pour apps macOS).
- 2026-06-08 · agathe (60) · **Arcana dark mode dérivé.** Nuit améthyste `#0D0019` fond, givre `#F0E8FF` encre. Glows `#FF00FF`/`#00E5FF` vivides autorisés sur fond sombre. `--ar-magenta-ink` `#E040CA` 5.1:1 AA · `--ar-aqua-ink` `#22D3EE` 11.2:1 AAA. CTA inversé (fond givre, texte nuit). Tokens §1 dark. Maquette `pantheon-da.html#arcana-dark`.
- 2026-06-08 · agathe (60) · **Arcana retenue + mode clair d'abord.** Direction IV (Arcana — tarot nordique, interface moderne, titres Jacquard 24) validée par l'utilisateur. Pivot palette : on **garde** Violet Tempest (`#1A0033`/`#FF00FF`/`#00E5FF`) mais **adaptée en clair** — améthyste = encre, magenta/aqua = joyaux d'accent approfondis (jamais surface ni texte néon). Tokens `--ar-*` spécifiés §1. **Orange `--uz-accent` retiré.** Maquette à jour : `site/public/mockups/pantheon-da.html#arcana`. Handoff Brique pour `tokens.css` + composants.
- 2026-06-08 · agathe (60) · **RESET DA — finding bloquant.** La direction « néon magenta/cyan + pixel art » (Violet Tempest cosmique) contredit le brief (« panthéon divin » ; réfs utilisateur : Empire romain / Courbet-Pokédex / tarot nordique / Hermes). Diagnostic : vocabulaire arcade, pas panthéon — les 9 gravures CC0 doivent porter le grandiose, pas un glow CSS. 4 directions de remplacement produites → `site/public/mockups/pantheon-da.html` : **I Codex Imperii** (manuscrit impérial, parchemin/latin/rubrication pourpre) · **II Le Salon** (Courbet, mur sombre + cadres dorés) · **III Pvrpvra** (blueprint éditorial, pourpre tyrienne, réf. Hermes) · **IV Arcana** (tarot nordique, interface moderne, titres **Jacquard 24** en casse mixte — jamais full caps). En attente d'arbitrage utilisateur avant MAJ des tokens.
- 2026-06-08 · agathe (60) · Pivot palette : VT devient palette principale (pas dark-only, pas orange) + icônes Streamline Pixel (Iconify) + 9 gravures CC0 sourçées (Met Museum + BnF Gallica). Dossier DA : docs/design-site/.
- 2026-06-08 · stark · Refonte Panthéon — ajout sphères, niveaux divins, mortalité ; réconciliation avec tokens.css actuel (ulk-zed-orange)
- 2026-05-18 · task-runner · ajout section TUI/CLI — grille 4 bandes installateur

---

## 1. Thème & principes directeurs

**ARCANA** — un jeu de tarot nordique posé sur une interface moderne. Décision utilisateur 2026-06-08 (Agathe 60), parmi 4 directions maquettées dans `site/public/mockups/pantheon-da.html`.
Réfs : tarot nordique · Empire romain · Courbet-Pokédex · `hermes-agent.nousresearch.com`.

Le panthéon de 98 agents est lu comme un **jeu de tarot** : chaque agent est un **arcane** numéroté, illustré par une gravure CC0, porteur d'un office. Le grandiose vient des **gravures** (Met Museum, 9 sphères) et de la **retenue**, jamais d'un glow.

**Mode clair en premier** (décision utilisateur 2026-06-08). Le dark mode est dérivé, secondaire.

**Palette — Violet Tempest adaptée en clair.** On garde les 3 couleurs de marque (`#1A0033` / `#FF00FF` / `#00E5FF`) mais domptées : l'améthyste devient l'**encre**, magenta et aqua deviennent des **joyaux d'accent** (approfondis quand ils servent de texte, purs uniquement en glow/bordure).

| Token (proposé) | Hex | Rôle |
|-----------------|-----|------|
| `--ar-paper` | `#F4F0FB` | Fond de page (papier teinté améthyste) |
| `--ar-surface` | `#FFFFFF` | Cartes, panels |
| `--ar-surface-2` | `#EBE3F7` | Surfaces surélevées |
| `--ar-line` | `#E0D5F0` | Bordure standard |
| `--ar-line-strong` | `#CBB8E6` | Bordure forte |
| `--ar-ink` | `#1A0033` | **Encre** — texte/titres primaires (= Dark Amethyst) |
| `--ar-ink-2` | `#3D2159` | Texte secondaire |
| `--ar-ink-3` | `#7A6A92` | Texte tertiaire / muted |
| `--ar-magenta-ink` | `#A4128F` | Accent **texte/lien/numéro** (magenta approfondi, lisible sur clair) |
| `--ar-magenta` | `#FF00FF` | Glow / bordure décor uniquement — jamais surface ni texte |
| `--ar-aqua-ink` | `#0E7490` | Accent secondaire texte (runes, hover, highlights) |
| `--ar-aqua` | `#00E5FF` | Glow froid / highlight uniquement — jamais surface ni texte |

**Principes inviolables** :
- Radii : **0** sur les éléments lapidaires (titres, séparateurs, badges) ; radius doux (6–10px) toléré sur les **cartes-arcanes** uniquement
- **Pas de néon en aplat, pas de pixel art.** Magenta `#FF00FF` et aqua `#00E5FF` ne remplissent **aucune surface** et ne sont **jamais du texte** (illisibles) — glow/bordure ≤ ~12 % seulement. Streamline Pixel **banni**
- **Pas d'orange.** `#FF6B1F` banni de tout le système ; l'ancien `--uz-accent` orange est **retiré** au profit de `--ar-magenta-ink`
- **Titres en Jacquard 24** (Google Fonts) — **toujours casse mixte / bas-de-casse, JAMAIS full majuscule** (illisible en caps). Réservée titres, noms d'arcanes, wordmark
- Corps : EB Garamond (texte long) · UI/labels/données : Inter
- Les gravures portent le visuel ; duotone clair (grayscale + contraste, fondu vers le papier pour la lisibilité du texte)
- Runes elder futhark (ᛟ ᚨ ᛗ ᚠ…) en marques discrètes `--ar-aqua-ink`, jamais en texte courant
- **Dark mode dérivé** (2026-06-08). Nuit `#0D0019` fond, givre `#F0E8FF` encre, glows vivides. Tokens ci-dessous.

### Mode sombre — tokens `--ar-*` (nuit)

| Token | Hex | Rôle |
|-------|-----|------|
| `--ar-paper` | `#0D0019` | Fond de page (nuit améthyste profonde) |
| `--ar-surface` | `#160028` | Cartes, panels |
| `--ar-surface-2` | `#200035` | Surfaces surélevées |
| `--ar-line` | `#2E1456` | Bordure standard |
| `--ar-line-strong` | `#4A2080` | Bordure forte |
| `--ar-ink` | `#F0E8FF` | **Givre** — texte/titres primaires (AAA sur `#0D0019`) |
| `--ar-ink-2` | `#C9B8E8` | Texte secondaire (lavande claire) |
| `--ar-ink-3` | `#8B76A8` | Texte tertiaire / muted |
| `--ar-magenta-ink` | `#E040CA` | Accent texte/lien sur sombre — 5.1:1 AA |
| `--ar-magenta` | `#FF00FF` | Glow vivide — autorisé en décoration sur fond nuit |
| `--ar-aqua-ink` | `#22D3EE` | Accent secondaire sur sombre — 11.2:1 AAA |
| `--ar-aqua` | `#00E5FF` | Glow froid — autorisé en décoration sur fond nuit |

CTA primaire inversé en sombre : fond `--ar-ink` (#F0E8FF givre), texte `--ar-paper` (#0D0019 nuit). Gravures : `brightness(1.22)` pour tenir sur fond nuit.

---

## 2. Palette — tokens CSS

### Base (ulk-zed-orange) — `--uz-*`

Définie dans `site/src/styles/tokens.css`. Source de vérité : le fichier CSS.

| Token | Light | Dark | Rôle |
|-------|-------|------|------|
| `--uz-bg` | #FAFAFA | #0A0A0A | Fond de page |
| `--uz-surface-1` | #FFFFFF | #141414 | Surface primaire |
| `--uz-surface-2` | #F4F4F4 | #1A1A1A | Surface secondaire |
| `--uz-surface-3` | #EFEFEF | #222222 | Surface tertiaire |
| `--uz-border` | #E8E8E8 | #262626 | Bordure standard |
| `--uz-border-strong` | #D4D4D4 | #404040 | Bordure forte |
| `--uz-text-1` | #0A0A0A | #FAFAFA | Texte primaire |
| `--uz-text-2` | #1F1F1F | #E5E5E5 | Texte secondaire |
| `--uz-text-3` | #525252 | #A3A3A3 | Texte tertiaire |
| `--uz-text-4` | #A3A3A3 | #525252 | Texte muted |
| `--uz-accent` | #FF6B1F | #FF7A35 | Accent orange — UNIQUE |
| `--uz-accent-hover` | #E85D14 | #FF8F4F | Hover accent |
| `--uz-accent-soft` | rgba(255,107,31,0.08) | rgba(255,122,53,0.12) | Fond accent subtil |

### Sphères du Panthéon — `--pn-*`

Définie dans l'extension Panthéon (à insérer dans `tokens.css` après la section dark mode).
Chaque sphère a 4 variables : couleur principale, fond soft (8%), bordure (28%), glow (18%).

| Sphère | Couleur light | Couleur dark | Teinte |
|--------|--------------|-------------|--------|
| Souverains | #7C3AED | #A78BFA | Pourpre impérial |
| Oracles | #1D6FA4 | #60A5FA | Lapis-lazuli |
| Forgerons | #C2410C | #FB923C | Cuivre ardent |
| Juges | #991B1B | #F87171 | Écarlate du verdict |
| Scribes | #78350F | #D97706 | Encre de sépia |
| Gardiens | #15803D | #4ADE80 | Vert de jade |
| Messagers | #4B5563 | #9CA3AF | Argent vif |
| Intendants | #1E40AF | #93C5FD | Bleu acier |
| Économes | #B45309 | #FCD34D | Or de trésor |

**Usage des couleurs sphère** : badges, bordures latérales, états hover de card, teintes de fond (soft uniquement). Jamais : fonds de page, texte courant, bordures structurelles.

**Pattern `data-sphere`** : appliquer `data-sphere="[slug]"` sur le composant racine, lire via `var(--sphere-color)`, `var(--sphere-soft)`, `var(--sphere-border)`, `var(--sphere-glow)`. Les variables de map sont déclarées dans l'extension Panthéon.

---

## 3. Typographie

### Polices

| Famille | Variable token | Usage |
|---------|---------------|-------|
| Geist Sans | `--uz-font-sans` | Corps, titres, navigation, boutons |
| Geist Mono | `--uz-font-mono` | Labels, données, code, commandes CLI |

Pas de serif. Pas de polices supplémentaires pour le Panthéon.

### Échelle de taille

| Token | Valeur | Usage |
|-------|--------|-------|
| `--uz-display-xl` | 56px | Hero titre principal |
| `--uz-display-lg` | 40px | Titre de section majeure |
| `--uz-display-md` | 28px | Titre de page (.u-h1), portes homepage |
| `--uz-heading` | 20px | Titre de bloc (.u-h2), nom dieu majeur |
| `--uz-subheading` | 16px | Titre sous-section (.u-h3), nom dieu deity |
| `--uz-body` | 15px | Corps de texte standard |
| `--uz-body-sm` | 13px | Corps secondaire, nom dieu messager |
| `--uz-caption` | 12px | Légendes, métadonnées |
| `--uz-label` | 11px | Labels mono uppercase, badges |

### Niveaux de puissance divine

Déterminés par le modèle de l'agent. Appliqués via `data-rank="[major|deity|messenger]"`.

| Rang | Modèle | Taille nom | Poids | Tracking |
|------|--------|-----------|-------|---------|
| Majeur | Opus | `--uz-heading` (20px) | 700 | -0.012em |
| Divinité | Sonnet | `--uz-subheading` (16px) | 600 | -0.008em |
| Messager | Haiku | `--uz-body-sm` (13px) | 500 | 0 |

Haiku = 3 agents (godspeed, gandalf, tools-checker). Tout le reste = Sonnet ou Opus.

---

## 4. Composants

### Badge Sphère

Structure : icône SVG (aria-hidden) + nom mythologique + sous-titre technique (`.u-label`).
Couleurs : `var(--sphere-color)` texte + `var(--sphere-soft)` bg + `1px solid var(--sphere-border)`.
Radii : 0.

Double lecture obligatoire :
```
LES JUGES           ← Geist Sans, variable selon contexte
Audit & Sécurité    ← Geist Mono, 11px, uppercase, --uz-text-3
```

### God Card

3 variantes selon `data-rank`. Spec complète dans `docs/reports/stark-site-pantheon-2026-06-08.md`.

Structure :
```
[header : badge sphère + badge rang]
[nom du dieu]
[épithète]
[commande d'invocation]
```

Bordure gauche : `var(--rank-border-width)` solid `var(--sphere-color)`.
Fond hover : `var(--sphere-soft)`.
Grille catalogue : joints 1px, `background: var(--uz-border)`, cards sans bordure propre.

### Fiche Divinité `/pantheon/[slug]`

Structure HTML complète dans `docs/reports/stark-site-pantheon-2026-06-08.md`.

Sections : identité → rituels d'invocation → domaines → alliances → métadonnées.

Zones clés :
- `deity-header` : fond `var(--sphere-soft)`, bordure gauche `var(--sphere-border)`
- `deity-name` : taille et poids selon `data-rank`
- `mortality-badge` : visible uniquement si `data-mortal` présent
- `alliance-link` hover : couleur sphère de la cible

### Double porte d'entrée (homepage)

CSS grid 1fr/1fr, poids égal, aucune hiérarchie primaire/secondaire.
Spec complète dans `docs/reports/stark-site-pantheon-2026-06-08.md`.

---

## 5. Mortalité — agents compensatoires et mixed

**Principe** : honnêteté radicale. Un dieu mortel n'est pas cassé — il a une durée de vie documentée.

| Élément | Traitement |
|---------|-----------|
| Corps de card/fiche | `opacity: 0.60` |
| Nom du dieu | `opacity: 0.80` (reste lisible) |
| Badge mortalité | `⧗` + texte `sunset_when`, fond gris pâle, police mono 11px |
| Fond de card | `--pn-mortal-stripe` (diagonales quasi-invisibles) |
| Couleur | Aucune couleur d'alerte. Gris. Descriptif, jamais alarmiste. |

**Agents mortels actuels (2026-06-08)** :
- `code-graph` · compensatory · "Context windows ≥ 2M + native repo-wide retrieval…"
- `tools-checker` · compensatory · "Runtime exposes installed-CLI/skill state natively…"
- `context-audit` · compensatory · "Per-token cost drops + native setup introspection…"
- `gandalf` · compensatory · "Context windows ≥ 2M tokens + native context-budget management…"

**Agents mixed** (partiellement mortels) : `friday`, `claude-md-optimizer`, `godspeed`, `xavier`. Traitement identique aux compensatoires — le `sunset_when` documente quelle moitié disparaît.

---

## 5bis. Couche cosmique — Violet Tempest

> **Registre assumé : hermétique érudit.** Réf. : `hermes-agent.nousresearch.com`.
> Violet Tempest n'est **pas un thème** — c'est une **couche** qui ne s'active que sur fond sombre. Le divin ne vient pas de la couleur, il vient de la gravure antique. Le néon n'est qu'un *glow*, jamais une surface.

### Palette cosmique

| Token | Hex | Rôle |
|-------|-----|------|
| `--pn-cosmic-deep` | `#1A0033` | Fond cosmique, ombres des gravures duotone |
| `--pn-cosmic-magenta` | `#FF00FF` | Glow d'accent — halos uniquement, jamais surface |
| `--pn-cosmic-aqua` | `#00E5FF` | Hautes lumières des gravures duotone, glow froid |

### Règle d'or — périmètre strict

Violet Tempest n'existe **que sur fond sombre**. Sur `--uz-bg` clair (papier), c'est orange et noir, sans exception.

| Zone | Cosmique autorisé | Règle |
|------|-------------------|-------|
| Hero homepage | ✅ | Dégradé fond + glow + gravure filigrane |
| Fiche deity **dark mode** | ✅ | Header cosmique + glow sphère |
| Illustrations antiques | ✅ | **Duotone** obligatoire — jamais couleurs d'origine |
| Glows / halos | ✅ | Dark mode uniquement |
| Catalogue clair · doc · nav · body | ❌ **Interdit** | Reste `ulk-zed-orange` éditorial |

### Illustrations antiques — traitement

Les gravures domaine public **ne gardent jamais leur sépia d'origine**. Duotone systématique :

- **Ombres** : `--pn-cosmic-deep` (#1A0033) · **Hautes lumières** : `--pn-cosmic-aqua` (#00E5FF), ou `--pn-cosmic-magenta` selon la sphère.
- **Opacité** : 8–12 % en filigrane de fond (hero, deity header) · 100 % en vignette cadrée (illustration de sphère).
- **Blend** : `mix-blend-mode: screen` ou `luminosity` sur fond cosmique.
- **Glow** : halo `0 0 60px` à 20 % max, dark mode only. Discret — le glow accompagne, ne domine pas.

### Sources domaine public (CC0, sourçables)

| Source | Contenu | Licence |
|--------|---------|---------|
| Met Museum Open Access | Gravures mythologiques, statuaire gréco-romaine | CC0 |
| Rijksmuseum | Gravures cuivre XVIᵉ–XVIIᵉ, dieux antiques | CC0 / PD |
| BnF Gallica | Planches alchimiques, hermétisme, blasons | Domaine public |
| NYPL Digital Collections | Engravings classiques HD | Domaine public |
| Wikimedia Commons | Domaine public vérifiable | PD |

Une gravure par sphère, choisie pour le mythe : Héphaïstos (Forgerons), balance (Juges), messager ailé (Messagers), oracle/pythie (Oracles), couronne (Souverains)…

### Anti-pattern à proscrire

- ❌ Magenta ou cyan en **surface** (fond de bloc, texte). Glow uniquement.
- ❌ Gravure en couleurs sépia d'origine sur fond cosmique → collage, pas système.
- ❌ Violet Tempest sur fond clair → vire vaporwave subi.
- ❌ Néon dominant → trahit le registre hermétique érudit choisi.

---

## 6. Layout

### Container

| Classe | Max-width | Usage |
|--------|----------|-------|
| `.u-container` | 816px | Contenu éditorial, prose |
| `.u-container-wide` | 1080px | Catalogue, grilles |

### Blueprint grid

Grille 24px en fond de page. Toujours active. Intensité différente light/dark.
Les cartes et espacements snappent sur la grille (multiples de 24px ou 12px).

### Espacement — tokens `--uz-space-*`

Base 4px. Valeurs : 2 · 4 · 8 · 12 · 16 · 24 · 32 · 48 · 64 · 96px.

---

## 7. Statuts et états système

| Token | Light | Dark | Rôle |
|-------|-------|------|------|
| `--uz-success` | #15803D | #22C55E | Succès |
| `--uz-warning` | #B45309 | #F59E0B | Avertissement |
| `--uz-error` | #B91C1C | #EF4444 | Erreur |

Ces couleurs ne sont **pas** réutilisées pour les sphères — les sphères ont leurs propres tokens `--pn-*`.

---

## 8. Motion

| Token | Valeur | Usage |
|-------|--------|-------|
| `--uz-motion-fast` | 120ms cubic-bezier(0.2,0,0.2,1) | Hover cards, badges |
| `--uz-motion-base` | 200ms cubic-bezier(0.2,0,0.2,1) | Transitions de page |

Pas d'animations d'entrée sur les cards. Hover uniquement. `prefers-reduced-motion` géré dans `tokens.css`.

---

## 9. Accessibilité

**Focus ring** : `2px solid var(--uz-accent)`, offset 2px. Uniforme sur tout le site — pas de focus ring de couleur sphère.

**Contraste** : toutes les couleurs sphère ont été choisies pour atteindre AA (4.5:1) sur `--uz-surface-1` en light mode et sur `--uz-surface-2` en dark mode.

**Mortalité** : le badge `⧗` est accompagné d'un `aria-label` explicite. L'opacité réduite des cards mortelles n'affecte pas la lisibilité du titre (maintenu à 0.80).

**Double lecture** : le sous-titre technique des sphères est toujours visible — jamais masqué visuellement ni uniquement en `aria-label`.

---

## 10. TUI / CLI

L'installateur `ulk install` rend son wizard interactif selon une **grille à 4 bandes** (contexte / corps / révélation / touches) et un mapping couleur dérivé de la palette syntaxique. L'anatomie complète — bandes, étiquettes du panneau RÉVÉLATION, tokens couleur (`cText`, `cSubtext0`, `cMauve`, `cSurface2`, Peach pour les échecs) — est consignée dans la carte wireframe `docs/design-wireframe/tui-install/CARD.md`.

---

## 11. Anti-patterns

- **Ne pas utiliser les couleurs sphère comme couleurs de texte courant** — uniquement badges, bordures, états hover
- **Ne pas mélanger les niveaux de rang** — un agent a un seul rang, déterminé par son modèle
- **Ne pas arrondir** — radii = 0 partout, toujours
- **Ne pas créer de 10e sphère** sans validation Agathe + mise à jour de ce fichier
- **Ne pas afficher la mortalité comme une erreur** — ton descriptif uniquement
- **Ne pas utiliser `--uz-error` pour les agents mortels** — utiliser `--pn-mortal-*`
- **Ne pas omettre le sous-titre technique** d'un badge sphère

---

## 12. Fichiers source

| Fichier | Contenu |
|---------|---------|
| `site/src/styles/tokens.css` | Tokens CSS base + dark mode |
| `site/src/styles/global.css` | Typo, layout primitives, prose, hero |
| `site/src/styles/reset.css` | Reset minimal |
| `docs/reports/stark-site-pantheon-2026-06-08.md` | Specs CSS Panthéon complètes (à intégrer dans tokens.css) |
| `framework/agents/registry.json` | Source de données agents (model, durability, sphere) |

Les CSS du rapport Stark sont des **specs** — ils ne sont pas encore dans les fichiers site. L'implémenteur copie depuis le rapport vers `tokens.css` et les composants Astro.
