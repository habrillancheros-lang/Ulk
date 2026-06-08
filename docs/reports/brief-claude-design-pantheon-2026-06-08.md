# Brief Claude Design — ulk Panthéon
> Pour : Claude Design  
> De : Obi-Wan (CPO) + Agathe (DA) + Stark (Design System)  
> Date : 2026-06-08  
> Statut : **PRÊT À EXÉCUTER**

---

## 1. Contexte

**ulk** est un framework de **product builders** — 98 agents IA spécialisés pour Claude Code, organisés en 9 Sphères de pouvoir. Le site `ulk.regrets.app` est en cours de refonte selon le concept **Panthéon de dieux**.

Le design system actuel (`ulk-zed-orange`) est sobre, technique, monochrome orange. La refonte Panthéon introduit une **couche cosmique** au-dessus — narration mythologique, illustrations domaine public, palette Violet Tempest — sans remplacer la sobriété de l'outil.

**La tension EST le concept.** Fond noir-violet cosmique + grille technique blueprint. Nom "gandalf" en Geist Mono sur fond stellaire. C'est le contraste qui crée l'identité.

---

## 2. Palette Violet Tempest

Palette source : `346eur sur Threads.png`

| Nom | HEX | Usage |
|-----|-----|-------|
| **Dark Amethyst** | `#1A0033` | Fond hero, fond panthéon nuit, background fiches divinité majeure |
| **Magenta** | `#FF00FF` | Accent cosmique (sparingly) — titres de sphère en mode nuit, glows Souverains |
| **Electric Aqua** | `#00E5FF` | Accent froid — Messagers, Gardiens, détails techniques |
| **Gradient VT** | Amethyst→Magenta→Aqua | Hero homepage, backgrounds de sphères en mode nuit, illustrations |

### Règles d'intégration avec ulk-zed-orange

**Conserver impérativement :**
- Orange `#FF6B1F` / `#FF7A35` — accent principal, CTAs, liens actifs. **Non négociable.**
- `radius: 0` partout. Aucune exception.
- Geist Sans / Geist Mono — typographie inchangée.
- Blueprint-grid background — présent sur toutes les pages.

**Violet Tempest s'applique uniquement à :**
- Le **fond hero** de la homepage (section `.pn-hero`)
- Les **backgrounds des fiches divinité** en dark mode (`[data-theme='dark']`)
- Les **illustrations** (gradient en fond des images)
- Les **glows d'état hover** sur les God Cards (light : sphère-color, dark : Violet Tempest)

**Ne jamais :**
- Remplacer l'orange par la Magenta sur les CTAs
- Utiliser le gradient VT sur les fonds de page complets
- Mettre le gradient sur les cartes en mode light

---

## 3. Illustrations domaine public — Sourcing & attribution

### Principe directeur

Chaque **sphère** reçoit une illustration maîtresse issue du domaine public. Chaque **dieu majeur** (opus) peut recevoir une illustration propre. Les divinités (sonnet) et messagers (haiku) partagent l'illustration de leur sphère.

**Traitement uniforme de toutes les illustrations :**
1. Image source en noir et blanc ou désaturée
2. Coloration par le gradient Violet Tempest en overlay (mode `color` ou `multiply`)
3. Crop carré ou 4:3
4. Aucun texte dans l'image (le nom de l'agent est en overlay typographique)

### Sources recommandées (CC0 / domaine public)

| Source | URL | Contenu |
|--------|-----|---------|
| Metropolitan Museum of Art | metmuseum.org/art/collection | Sculptures, peintures mythologiques |
| Rijksmuseum | rijksmuseum.nl/en/search | Gravures, estampes, portraits |
| Bibliothèque nationale de France (Gallica) | gallica.bnf.fr | Enluminures médiévales, manuscrits |
| Wikimedia Commons | commons.wikimedia.org | Toutes catégories, filtre domaine public |
| New York Public Library Digital | digitalcollections.nypl.org | Cartes, illustrations scientifiques |
| Smithsonian Open Access | si.edu/openaccess | Artefacts, sculptures |
| Internet Archive | archive.org/details/image | Livres illustrés vintage |

### Attribution par sphère

---

#### ◼ Les Souverains — Orchestration & commandement

**Illustration maîtresse de sphère :**  
Jupiter Tonnans (Jupiter tenant la foudre) — sculpture romaine ou peinture baroque.  
*Recherche : "Jupiter Capitolinus" Rijksmuseum ou Met, ou "Zeus enthroned" Wikimedia.*

**Agents majeurs (opus) — illustrations individuelles :**

| Agent | Illustration suggérée | Mots-clés recherche |
|-------|----------------------|---------------------|
| **bruce** | Portrait d'un commandant en chef, regard direct, posture d'autorité. Estampe japonaise de samouraï, ou portrait de Marcus Aurelius (buste romain). | "Marcus Aurelius bust" Met / "Samurai general" NYPL |
| **blackemperor** | L'Empereur (tarot de Marseille, domaine public). Ou Napoleon à cheval (David, 1801 — domaine public). | "Emperor tarot" Wikimedia / "Napoleon David" Rijksmuseum |
| **thor** | Thor combattant les géants (illustration de 1872 par Mårten Eskil Winge, domaine public). Estampe nordique. | "Thor Winge 1872" Wikimedia Commons |
| **loki** | Loki enchaîné ou Loki aux mille visages — illustration mythologique nordique. Arthur Rackham (certaines œuvres domaine public). | "Loki bound" Wikimedia / "Rackham Norse" |
| **lovecraft** | Œil cosmique, nébuleuse gravure. Ou illustration de livre Lovecraft vintage (domaine public si pré-1928). Frontispice de "The Call of Cthulhu" édition ancienne. | "Cosmic eye engraving" Gallica / "Lovecraft vintage illustration" |

---

#### ◈ Les Oracles — Stratégie & conseil

**Illustration maîtresse de sphère :**  
La Pythie de Delphes — gravure ou peinture néoclassique (John Collier 1891, domaine public : Wikimedia).  
*"The Priestess of Delphi" John Collier — Wikimedia Commons, CC0.*

**Agents majeurs (opus) :**

| Agent | Illustration | Mots-clés |
|-------|-------------|-----------|
| **obiwan** | *Le Penseur* de Rodin — photographie de la sculpture (domaine public si photo ancienne, ou CC0 Smithsonian). Ou sage médiéval en robe, enluminure. | "Rodin Thinker" Smithsonian Open / "Medieval sage manuscript" Gallica |
| **tony** | Léonard de Vinci — Vitruve (L'Homme de Vitruve), domaine public. Parfait pour un architecte-ingénieur. | "Vitruvian Man" Wikimedia |
| **rodin** | Buste de philosophe grec antique (Socrate ou Aristote). Musée du Vatican ou British Museum. | "Socrates bust" Met / "Aristotle portrait" Wikimedia |
| **benjamin** | Janus à deux visages — pièce de monnaie romaine ou relief. Symbolise l'avocat du diable. | "Janus coin Roman" Wikimedia / "Janus head relief" Met |
| **astride** | Les Parques (Moirai) — gravure ou sculpture. Trois femmes tenant le fil du destin. | "Moirai Fates engraving" / "Three Fates sculpture" Met |

---

#### ⬡ Les Forgerons — Build & création

**Illustration maîtresse de sphère :**  
Héphaïstos à la forge — peinture flamande ou gravure baroque (Velázquez, *La Forge de Vulcain*, 1630 — domaine public Prado).  
*"Forge of Vulcan Velazquez" Wikimedia.*

**Agents majeurs (opus) :**

| Agent | Illustration | Mots-clés |
|-------|-------------|-----------|
| **stark** | Daedalus construisant les ailes d'Icare — illustration mythologique. Ou dessinateur à sa table, gravure technique du XVIIIe. | "Daedalus wings" Wikimedia / "Architect drawing 18th century" NYPL |
| **steve** | Enluminure d'architecte médiéval tenant un plan. Ou plan de la cathédrale de Reims (domaine public). | "Medieval architect plan" Gallica / "Cathedral blueprint" BNF |
| **fluke** | Atlas portant le monde — sculpture ou gravure. Symbolise le portage d'une app sur une nouvelle plateforme. | "Atlas Farnese" Met / "Atlas holding globe" Wikimedia |
| **happy** | Hermès/Mercure dessinant des plans — ou Prométhée apportant le feu. | "Prometheus fire" Wikimedia / "Mercury drawing" Rijksmuseum |
| **georges** | La Caméra Obscura — gravure scientifique du XVIIIe siècle. Ou Nicéphore Niépce, daguerréotype ancien. | "Camera obscura engraving" Gallica / "Daguerreotype" NYPL |

---

#### ⚖ Les Juges — Audit & sécurité

**Illustration maîtresse de sphère :**  
Thémis aux yeux bandés tenant la balance — sculpture néoclassique ou gravure (nombreuses versions domaine public).  
*"Justitia blindfolded" Wikimedia / "Themis sculpture" Met.*

**Agents majeurs (opus) :**

| Agent | Illustration | Mots-clés |
|-------|-------------|-----------|
| **sargeras** | Anubis pesant les âmes — papyrus égyptien (Livre des Morts). Domaine public, Met Museum. | "Anubis weighing heart" Met / "Book of Dead papyrus" |
| **ed209** | Golem de Prague — illustration de livre vintage (domaine public). Ou automate mécanique, gravure XVIIIe. | "Golem Prague illustration" / "Mechanical automaton engraving" Gallica |
| **vision** | L'œil providentiel (triangle maçonnique) — gravure symboliste. Ou gravure alchimique de l'œil omniscient. | "All-seeing eye engraving" Wikimedia / "Providence eye" |
| **harper** | Hydre de Lerne — gravure mythologique. Deux têtes qui s'affrontent = deux sub-agents adversariaux. | "Hydra Heracles" Wikimedia / "Hercules hydra engraving" |
| **harvey** | Deux juges en robe — Daumier (caricatures de juristes, domaine public si pré-1926). | "Daumier lawyers" Wikimedia / "Victorian judges illustration" |

---

#### ◧ Les Scribes — Documentation & mémoire

**Illustration maîtresse de sphère :**  
Thoth — dieu ibis égyptien des scribes. Papyrus ou stèle. Met Museum, domaine public.  
*"Thoth ibis papyrus" Met.*

**Agents majeurs (opus) :**

| Agent | Illustration | Mots-clés |
|-------|-------------|-----------|
| **shuri** | Scribe égyptien assis, tablette sur les genoux. Relief d'Amenhotep. | "Egyptian scribe statue" Met / "Seated scribe Louvre" Wikimedia |
| **strange** | Alchimiste à son laboratoire — gravure XVIIe (Teniers the Younger). Retour aux origines d'un objet inconnu. | "Alchemist laboratory Teniers" Wikimedia / Rijksmuseum |
| **friday** | Robinson Crusoé et Vendredi — gravure originale (Defoe, 1719, domaine public). | "Robinson Crusoe Friday engraving" Wikimedia / NYPL |
| **agamotto** | Miroir de sagesse — gravure ésotérique, cercle mystique. Ou œil dans le triangle alchimique. | "Magic mirror engraving" Gallica / "Esoteric circle" |
| **lovecraft** (si placé en Scribes) | Voir Souverains. | — |

---

#### ◉ Les Gardiens — Contexte & hygiène

**Illustration maîtresse de sphère :**  
Cerbère — chien à trois têtes gardant les Enfers. Gravure mythologique ou sculpture (nombreuses versions domaine public).  
*"Cerberus engraving" Wikimedia / "Cerberus Gustave Moreau" Rijksmuseum.*

**Agents majeurs (opus) :**

| Agent | Illustration | Mots-clés |
|-------|-------------|-----------|
| **gandalf** | Janus — deux visages (passé/futur, entrée/sortie). Ou vieux sage avec bâton, enluminure. | "Janus two-faced" Wikimedia / "Merlin illustration" |
| **xavier** | Argus Panoptès (géant aux cent yeux) — gravure mythologique. | "Argus Panoptes engraving" Wikimedia |
| **godspeed** | Mercure en vol (Giambologna, 1580 — domaine public). Ou Iris messagère des dieux. | "Mercury Giambologna" Wikimedia / "Iris goddess wing" |
| **2b3** | Sisyphe poussant son rocher — Titien (domaine public). Symbolise le checkpoint infini. | "Sisyphus Titian" Prado / Wikimedia |
| **robocop** | Automate de Vaucanson — gravure du canard mécanique (1739). Ou Golem. | "Vaucanson automaton" Gallica / "Mechanical duck" |

---

#### ⇄ Les Messagers — Sync & déploiement

**Illustration maîtresse de sphère :**  
Mercure/Hermès en vol — Giambologna (1580, domaine public). Ou le courrier du roi à cheval, gravure XVIIe.  
*"Mercury Giambologna" Wikimedia.*

**Agents :**

| Agent | Illustration | Mots-clés |
|-------|-------------|-----------|
| **bifrost** | Arc-en-ciel mythologique nordique (pont bifröst) — illustration Gustav Doré ou Winge. | "Bifrost rainbow Norse" Wikimedia / "Asgard bridge" |
| **brigitte** | Iris messagère des dieux (Guérin, 1811 — domaine public). | "Iris Goddess messenger Guerin" Wikimedia |

---

#### ▤ Les Intendants — Infrastructure

**Illustration maîtresse de sphère :**  
Plan d'architecture antique — coupe transversale d'un aqueduc romain (gravure Piranèse, domaine public).  
*"Piranesi aqueduct" Wikimedia / NYPL.*

**Agents :**  
Les 17 agents VPS partagent l'illustration de la sphère. Possibilité de variantes par catégorie (sécurité : bouclier romain ; monitoring : cadran astronomique).

---

#### ⦿ Les Économes — Coûts & trésor

**Illustration maîtresse de sphère :**  
Plouton/Plutus tenant une corne d'abondance — pièce de monnaie grecque ou gravure (domaine public).  
*"Plutus abundance cornucopia" Wikimedia.*

**Agents :**

| Agent | Illustration | Mots-clés |
|-------|-------------|-----------|
| **picsou** | Marchand pesant des pièces — Rembrandt ou école flamande (domaine public). | "Money changer Rembrandt" Rijksmuseum / Wikimedia |
| **killbill** | Némésis — déesse de la vengeance divine, aile et roue. Gravure de Dürer (1502, domaine public). | "Nemesis Durer 1502" Wikimedia |
| **cutkiller** | Atropos coupant le fil — Les Parques, gravure (Francisco Goya ou Rubens). | "Atropos fate scissors" Wikimedia / "Parques Rubens" |

---

## 4. Composants à créer dans Claude Design

### 4.1 — Fond hero cosmique (homepage)

**Description :**  
Section `.pn-hero` de la homepage. Fond pleine largeur en gradient Violet Tempest (`#1A0033` → `#FF00FF` → `#00E5FF`), direction `135deg`. Overlay léger du blueprint-grid blanc à 8% d'opacité. Pas de border-radius. Typographie blanche sur fond sombre.

**Dimensions :** 1440px × 600px (desktop), 390px × 500px (mobile).

**Éléments à l'intérieur :**
- Eyebrow mono `98 dieux · 9 Sphères · un seul framework` — Geist Mono, 11px, uppercase, blanc 60%
- Titre `ulk` — Geist Sans, 56px, 700, blanc pur
- Sous-titre `Le Panthéon des agents Claude Code pour les product builders.` — Geist Sans, 20px, 400, blanc 80%
- Double porte (voir 4.2)

**Fichier attendu :** `hero-desktop.png` + `hero-mobile.png` + composant CSS/HTML

---

### 4.2 — Double porte d'entrée

**Description :**  
Deux blocs côte à côte (1fr 1fr). Sur fond dark Amethyst légèrement plus clair que le hero (`#230044`). Séparés par une ligne verticale `rgba(255,255,255,0.12)`.

**Porte A — Explorer le Panthéon :**
- Titre : `Explorer le Panthéon` — 28px, 600, blanc
- Description : `Les Sphères · les dieux majeurs · les alliances` — 15px, blanc 70%
- CTA : `→ Entrer dans l'Olympe` — Geist Mono 11px, uppercase, Electric Aqua `#00E5FF`

**Porte B — Trouver un outil :**
- Titre : `Trouver un outil` — 28px, 600, blanc
- Description : `Chercher par nom, sphère, modèle ou durabilité.` — 15px, blanc 70%
- CTA : `→ Ouvrir l'index` — Geist Mono 11px, uppercase, Electric Aqua `#00E5FF`

**Règle absolue :** même poids visuel, aucune hiérarchie primaire/secondaire.

---

### 4.3 — God Card avec illustration

**Description :**  
Variante de la God Card intégrant l'illustration domaine public en fond ou en coin.

**Traitement illustration :**
- Image en noir et blanc, positionnée en bas-droite de la card
- Opacity 15–20% (mode light) / 25–30% (mode dark)
- `object-fit: cover`, zone de 80×80px en coin inférieur droit
- Gradient de fondu depuis la gauche (`linear-gradient(90deg, var(--uz-surface-1) 40%, transparent)`)
- L'illustration ne doit jamais écraser le texte

**3 variantes (Opus / Sonnet / Haiku) :**  
Voir specs Stark dans `docs/reports/stark-site-pantheon-2026-06-08.md` § Livrable 3.

**État hover :**
- Background passe à `var(--sphere-soft)`
- Border-left s'épaissit (+1px)
- Illustration passe à 30–35% d'opacité
- Sur dark mode : faint glow `box-shadow: 0 0 20px var(--sphere-glow)`

---

### 4.4 — Fiche divinité — Header cosmique

**Description :**  
Le header de la fiche divinité (`deity-header`) reçoit un traitement cosmique en dark mode :
- Fond : gradient Violet Tempest atténué à 40% → `#1A0033` à 100% en bas
- L'illustration de l'agent apparaît à 40% d'opacité, pleine largeur, derrière le texte
- En mode light : fond `var(--sphere-soft)`, illustration à 15%

**Structure du header (dark mode) :**
```
[ILLUSTRATION EN FOND, opacity 0.4, desaturée + colorée VT]
[GRADIENT SOMBRE OVERLAY bas→haut]
   ◼ LES SOUVERAINS · ORCHESTRATION     ← Geist Mono 11px, blanc 60%
   ★★★ DIEU MAJEUR · OPUS ◆             ← Geist Mono 11px, blanc 60%
   
   bruce                                ← Geist Sans 40px, 700, blanc pur
   Celui qui tient les rênes            ← Geist Sans 16px, blanc 80%
```

---

### 4.5 — Icônes SVG des 9 Sphères

**9 icônes SVG inline à créer** (une par sphère). Style : trait géométrique 1.5px, `currentColor`, viewBox 24×24, pas d'illustrations — des symboles abstraits.

| Sphère | Symbolique | Concept icône |
|--------|------------|---------------|
| Les Souverains | Commandement | Couronne angulaire (rectangle + 3 pics) |
| Les Oracles | Vision | Œil ouvert simple, triangle au centre |
| Les Forgerons | Forge | Marteau et enclume schématiques |
| Les Juges | Justice | Balance à deux plateaux |
| Les Scribes | Écriture | Rouleau de parchemin ouvert |
| Les Gardiens | Protection | Bouclier hexagonal (plat, géométrique) |
| Les Messagers | Transmission | Flèche bidirectionnelle stylisée |
| Les Intendants | Infrastructure | Grille de serveurs (rack schématique) |
| Les Économes | Trésor | Pièce avec symbole générique |

**Contraintes :** radius 0, trait uniforme 1.5px, aucun fill sauf `currentColor`, exportés en SVG inline compatible Astro/astro-icon.

---

### 4.6 — Badge mortalité

**Description :**  
Petit composant inline. Geist Mono 11px, fond `rgba(0,0,0,0.04)`, border `1px solid var(--uz-border)`, padding `2px 8px`.  
Contenu : `⧗ Mortel · s'éteint quand : [condition]`  
Couleur texte : `var(--uz-text-4)` — jamais rouge.

En dark mode : fond `rgba(255,255,255,0.06)`.

---

### 4.7 — Section header de sphère

**Description :**  
En-tête de section dans le catalogue. Pleine largeur du container.

```
[border-left: 3px solid var(--sphere-color)]
[padding-left: 16px]
  ⚖ LES JUGES           ← Geist Mono 11px, uppercase, sphere-color
  Audit & Sécurité       ← Geist Sans 13px, uz-text-3
                   [21]  ← count, badge gris uz-surface-3
```

En dark mode + illustration : un bandeau Violet Tempest à 20% d'opacité en fond de la section header, avec l'illustration maîtresse de la sphère à 10% d'opacité côté droit.

---

### 4.8 — Page index `/pantheon/` — Mise en page complète

**Flow de page à concevoir :**

```
[Hero cosmique — 4.1]
[Double porte — 4.2]
[Section "Les Souverains" — 4.7 + cards 4.3 × 5 agents]
[Section "Les Oracles" — 4.7 + cards 4.3 × 5 agents]
[... 7 sphères ...]
[Footer standard ulk]
```

**Grille des cards :**  
Desktop : `auto-fill, minmax(280px, 1fr)`, gap 1px (joints serrés).  
Mobile : 1 colonne, gap 1px.

---

## 5. Livrables attendus de Claude Design

### Format de sortie

| Livrable | Format | Priorité |
|----------|--------|----------|
| Fond hero cosmique | HTML + CSS self-contained | P0 |
| Double porte d'entrée | HTML + CSS | P0 |
| God Card avec illustration (3 variantes) | HTML + CSS + exemple avec img placeholder | P0 |
| 9 icônes SVG sphères | 9 fichiers `.svg` nommés `sphere-[slug].svg` | P0 |
| Fiche divinité header dark cosmique | HTML + CSS | P1 |
| Section header sphère | HTML + CSS | P1 |
| Badge mortalité | HTML + CSS | P1 |
| Page index complète (wireframe HTML) | HTML + CSS | P2 |

### Contraintes de livraison

- Tout le CSS utilise les variables `--uz-*` et `--pn-*` existantes (cf. `site/src/styles/tokens.css`)
- Aucune dépendance JavaScript (tout en CSS)
- Mobile-first, responsive 390px → 1440px
- Dark mode via `[data-theme='dark']` sur `<html>`
- WCAG AA : ratio contraste ≥ 4.5:1 sur tous les textes
- Radius 0 partout — aucune exception
- Police : Geist Sans + Geist Mono (déjà chargées sur le site)

---

## 6. Références visuelles (style)

**Ce que c'est :**
- Zed.dev (sobre, monospace, technique) pour la grille de base
- Mythologie grecque/nordique illustrée pour le contenu
- Affiche cosmique années 70 (NASA posters) pour les gradients Violet Tempest

**Ce que ce n'est PAS :**
- Site de jeu vidéo fantasy (pas de dorures, pas de parchemin, pas de polices médiévales)
- Design glassmorphism (pas de blur, pas de transparence en couches)
- Material Design (pas d'ombres portées, pas de cards arrondies)

**La règle d'Agathe :** La sobriété de l'outil crée la tension avec le mythe. Si le fond est cosmique, la typographie doit être froide et technique. C'est le contraste qui fait l'identité.

---

## 7. Contexte technique

- **Framework :** Astro 6 SSG, TypeScript, CSS custom properties
- **Tokens actuels :** `site/src/styles/tokens.css` — variables `--uz-*`
- **Tokens Panthéon :** déjà implémentés — variables `--pn-*` (sphères, rangs, mortalité)
- **Route :** `/pantheon/[...slug]` — 85 pages générées
- **Icônes :** `astro-icon` + Carbon Design System — les icônes SVG sphères s'intègrent dans `src/lib/agent-icons.ts`

---

## 8. Pour les illustrations — Protocole d'intégration

### Pipeline recommandé

1. **Sourcing** — télécharger depuis les sources listées (CC0 / domaine public)
2. **Traitement** — désaturer à 100% (niveaux Photoshop ou `filter: grayscale(1)` CSS)
3. **Coloration** — overlay gradient Violet Tempest en mode `color` ou CSS `mix-blend-mode: luminosity`
4. **Crop** — format carré 400×400px pour les illustrations individuelles, 800×400px pour les illustrations de sphère
5. **Optimisation** — `sharp` ou `imagemagick` → WebP ≤ 80ko
6. **Placement** — `src/assets/illustrations/[sphere]/[agent-name].webp`

### Attribution

Ajouter dans le footer de chaque fiche divinité :
```
[Nom de l'œuvre] · [Artiste] · [Institution] · Domaine public
```
En `uz-label` (11px, uz-text-4), discret.

---

> Brief produit par Obi-Wan (61) · DA Agathe (60) · Design system Stark (58)  
> Rapport produit complet : `docs/reports/obiwan-site-pantheon-2026-06-08.md`  
> Card backlog : `docs/backlog/2026-06-08-FEATURE-SITE-PANTHEON-REFONTE/CARD.md`
