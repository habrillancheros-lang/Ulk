# Direction créative — Site ulk : Le Panthéon
> Stark (58) · 2026-06-08 · Design system complet

---

## Principe directeur

Le design system actuel (ulk-zed-orange) est **juste et conservé**. Le Panthéon ne le remplace pas — il l'étend avec une couche sémantique : les couleurs de sphère, les niveaux de puissance divine, le marquage de mortalité.

**Philosophie de couleur** : le noir, le blanc, l'orange restent les couleurs structurelles. Les couleurs de sphère sont des **accents d'identité** — elles colorent les badges, les bordures latérales, les glows d'état actif. Jamais les fonds de page, jamais le texte courant.

**Radii** : 0 partout, sans exception. Le Panthéon ne négocie pas.

---

## Livrable 1 — Extension `tokens.css` (Panthéon)

CSS prêt à copier après l'existant `tokens.css`. Chaque variable préfixée `--pn-` (pantheon) pour éviter toute collision avec `--uz-`.

```css
/*
 * ulk — Panthéon extension tokens
 * 9 Sphères + niveaux divins + mortalité.
 * Étend ulk-zed-orange sans le remplacer.
 * Stark (58) · 2026-06-08
 */

/* ══════════════════════════════════════════════════════
   COULEURS DES 9 SPHÈRES — Light mode
   
   Principe : teinte distinctive + neutralité à 8% opacity
   pour les fonds de badges. Contraste AA garanti sur
   --uz-surface-1 (#FFFFFF) et --uz-surface-2 (#F4F4F4).
   ══════════════════════════════════════════════════════ */
:root {
  /* Les Souverains — Pourpre impérial
     Commandement, orchestration suprême.
     Hommage au manteau du roi. */
  --pn-souverains:          #7C3AED;
  --pn-souverains-soft:     rgba(124, 58, 237, 0.08);
  --pn-souverains-border:   rgba(124, 58, 237, 0.28);
  --pn-souverains-glow:     rgba(124, 58, 237, 0.18);

  /* Les Oracles — Lapis-lazuli
     Sagesse, conseil, vision du futur.
     La couleur du ciel nocturne des devins. */
  --pn-oracles:             #1D6FA4;
  --pn-oracles-soft:        rgba(29, 111, 164, 0.08);
  --pn-oracles-border:      rgba(29, 111, 164, 0.28);
  --pn-oracles-glow:        rgba(29, 111, 164, 0.18);

  /* Les Forgerons — Cuivre ardent
     Création, fabrication, feu de la forge.
     Distingué de l'orange accent (#FF6B1F) :
     plus chaud, plus saturé, plus terrestre. */
  --pn-forgerons:           #C2410C;
  --pn-forgerons-soft:      rgba(194, 65, 12, 0.08);
  --pn-forgerons-border:    rgba(194, 65, 12, 0.28);
  --pn-forgerons-glow:      rgba(194, 65, 12, 0.18);

  /* Les Juges — Écarlate du verdict
     Audit, sécurité, jugement sans appel.
     Rouge sang, pas rouge erreur. */
  --pn-juges:               #991B1B;
  --pn-juges-soft:          rgba(153, 27, 27, 0.08);
  --pn-juges-border:        rgba(153, 27, 27, 0.28);
  --pn-juges-glow:          rgba(153, 27, 27, 0.18);

  /* Les Scribes — Encre de sépia
     Documentation, mémoire, archive.
     La couleur des manuscrits. */
  --pn-scribes:             #78350F;
  --pn-scribes-soft:        rgba(120, 53, 15, 0.08);
  --pn-scribes-border:      rgba(120, 53, 15, 0.28);
  --pn-scribes-glow:        rgba(120, 53, 15, 0.18);

  /* Les Gardiens — Vert de jade
     Contexte, hygiène, protection du seuil.
     Garde vigilante, calme et stable. */
  --pn-gardiens:            #15803D;
  --pn-gardiens-soft:       rgba(21, 128, 61, 0.08);
  --pn-gardiens-border:     rgba(21, 128, 61, 0.28);
  --pn-gardiens-glow:       rgba(21, 128, 61, 0.18);

  /* Les Messagers — Argent vif
     Sync, déploiement, ponts entre mondes.
     Vitesse et fluidité. Pas blanc — argent. */
  --pn-messagers:           #4B5563;
  --pn-messagers-soft:      rgba(75, 85, 99, 0.08);
  --pn-messagers-border:    rgba(75, 85, 99, 0.28);
  --pn-messagers-glow:      rgba(75, 85, 99, 0.18);

  /* Les Intendants — Bleu acier
     Infrastructure, monde souterrain, VPS.
     Froid, fiable, invisible mais essentiel. */
  --pn-intendants:          #1E40AF;
  --pn-intendants-soft:     rgba(30, 64, 175, 0.08);
  --pn-intendants-border:   rgba(30, 64, 175, 0.28);
  --pn-intendants-glow:     rgba(30, 64, 175, 0.18);

  /* Les Économes — Or de trésor
     Coûts, épargne, optimisation.
     Picsou en personne. */
  --pn-economes:            #B45309;
  --pn-economes-soft:       rgba(180, 83, 9, 0.08);
  --pn-economes-border:     rgba(180, 83, 9, 0.28);
  --pn-economes-glow:       rgba(180, 83, 9, 0.18);

  /* ── Niveaux de puissance divine ──────────────────────
     3 niveaux : majeur (opus) / divinité (sonnet) / messager (haiku)
     Codent luminosité, poids typo, taille.
     ─────────────────────────────────────────────────── */

  /* Majeur — Opus — Dieux primaires */
  --pn-rank-major-size:          var(--uz-heading);        /* 20px */
  --pn-rank-major-weight:        700;
  --pn-rank-major-tracking:      -0.012em;
  --pn-rank-major-label-size:    var(--uz-body-sm);        /* 13px */
  --pn-rank-major-icon-size:     20px;
  --pn-rank-major-border-width:  2px;

  /* Divinité — Sonnet — Dieux secondaires */
  --pn-rank-deity-size:          var(--uz-subheading);     /* 16px */
  --pn-rank-deity-weight:        600;
  --pn-rank-deity-tracking:      -0.008em;
  --pn-rank-deity-label-size:    var(--uz-caption);        /* 12px */
  --pn-rank-deity-icon-size:     16px;
  --pn-rank-deity-border-width:  1px;

  /* Messager — Haiku — Esprits servants */
  --pn-rank-messenger-size:      var(--uz-body-sm);        /* 13px */
  --pn-rank-messenger-weight:    500;
  --pn-rank-messenger-tracking:  0;
  --pn-rank-messenger-label-size: var(--uz-label);         /* 11px */
  --pn-rank-messenger-icon-size: 14px;
  --pn-rank-messenger-border-width: 1px;

  /* ── Mortalité — agents compensatoires ───────────────
     Marquage discret mais lisible.
     Utiliser avec opacité réduite, pas avec une couleur cri.
     ─────────────────────────────────────────────────── */
  --pn-mortal-opacity:           0.60;           /* corps de carte */
  --pn-mortal-name-opacity:      0.80;           /* titre restera lisible */
  --pn-mortal-badge-bg:          rgba(0, 0, 0, 0.04);
  --pn-mortal-badge-text:        var(--uz-text-4);
  --pn-mortal-badge-border:      var(--uz-border);
  --pn-mortal-stripe:            repeating-linear-gradient(
                                   -45deg,
                                   transparent,
                                   transparent 6px,
                                   rgba(0, 0, 0, 0.025) 6px,
                                   rgba(0, 0, 0, 0.025) 7px
                                 );               /* bg subtil sur card mortelle */
}

/* ══════════════════════════════════════════════════════
   DARK MODE — sphères + puissance + mortalité
   Teintes plus lumineuses (+L sur OKLCH) pour
   maintenir le contraste sur fonds sombres.
   ══════════════════════════════════════════════════════ */
[data-theme='dark'] {
  /* Souverains */
  --pn-souverains:          #A78BFA;
  --pn-souverains-soft:     rgba(167, 139, 250, 0.10);
  --pn-souverains-border:   rgba(167, 139, 250, 0.30);
  --pn-souverains-glow:     rgba(167, 139, 250, 0.22);

  /* Oracles */
  --pn-oracles:             #60A5FA;
  --pn-oracles-soft:        rgba(96, 165, 250, 0.10);
  --pn-oracles-border:      rgba(96, 165, 250, 0.30);
  --pn-oracles-glow:        rgba(96, 165, 250, 0.22);

  /* Forgerons */
  --pn-forgerons:           #FB923C;
  --pn-forgerons-soft:      rgba(251, 146, 60, 0.10);
  --pn-forgerons-border:    rgba(251, 146, 60, 0.30);
  --pn-forgerons-glow:      rgba(251, 146, 60, 0.22);

  /* Juges */
  --pn-juges:               #F87171;
  --pn-juges-soft:          rgba(248, 113, 113, 0.10);
  --pn-juges-border:        rgba(248, 113, 113, 0.30);
  --pn-juges-glow:          rgba(248, 113, 113, 0.22);

  /* Scribes */
  --pn-scribes:             #D97706;
  --pn-scribes-soft:        rgba(217, 119, 6, 0.10);
  --pn-scribes-border:      rgba(217, 119, 6, 0.30);
  --pn-scribes-glow:        rgba(217, 119, 6, 0.22);

  /* Gardiens */
  --pn-gardiens:            #4ADE80;
  --pn-gardiens-soft:       rgba(74, 222, 128, 0.10);
  --pn-gardiens-border:     rgba(74, 222, 128, 0.30);
  --pn-gardiens-glow:       rgba(74, 222, 128, 0.22);

  /* Messagers */
  --pn-messagers:           #9CA3AF;
  --pn-messagers-soft:      rgba(156, 163, 175, 0.10);
  --pn-messagers-border:    rgba(156, 163, 175, 0.30);
  --pn-messagers-glow:      rgba(156, 163, 175, 0.22);

  /* Intendants */
  --pn-intendants:          #93C5FD;
  --pn-intendants-soft:     rgba(147, 197, 253, 0.10);
  --pn-intendants-border:   rgba(147, 197, 253, 0.30);
  --pn-intendants-glow:     rgba(147, 197, 253, 0.22);

  /* Économes */
  --pn-economes:            #FCD34D;
  --pn-economes-soft:       rgba(252, 211, 77, 0.10);
  --pn-economes-border:     rgba(252, 211, 77, 0.30);
  --pn-economes-glow:       rgba(252, 211, 77, 0.22);

  /* Mortalité dark */
  --pn-mortal-badge-bg:     rgba(255, 255, 255, 0.06);
  --pn-mortal-badge-text:   var(--uz-text-4);
  --pn-mortal-badge-border: var(--uz-border);
  --pn-mortal-stripe:       repeating-linear-gradient(
                               -45deg,
                               transparent,
                               transparent 6px,
                               rgba(255, 255, 255, 0.03) 6px,
                               rgba(255, 255, 255, 0.03) 7px
                             );
}

/* ── Map utilitaire sphères → variables ──────────────────
   Pour l'implémenteur Astro : utiliser data-sphere="souverains"
   sur le composant racine, lire via var(--sphere-color) etc.
   ─────────────────────────────────────────────────────── */

[data-sphere='souverains'] {
  --sphere-color:  var(--pn-souverains);
  --sphere-soft:   var(--pn-souverains-soft);
  --sphere-border: var(--pn-souverains-border);
  --sphere-glow:   var(--pn-souverains-glow);
}
[data-sphere='oracles'] {
  --sphere-color:  var(--pn-oracles);
  --sphere-soft:   var(--pn-oracles-soft);
  --sphere-border: var(--pn-oracles-border);
  --sphere-glow:   var(--pn-oracles-glow);
}
[data-sphere='forgerons'] {
  --sphere-color:  var(--pn-forgerons);
  --sphere-soft:   var(--pn-forgerons-soft);
  --sphere-border: var(--pn-forgerons-border);
  --sphere-glow:   var(--pn-forgerons-glow);
}
[data-sphere='juges'] {
  --sphere-color:  var(--pn-juges);
  --sphere-soft:   var(--pn-juges-soft);
  --sphere-border: var(--pn-juges-border);
  --sphere-glow:   var(--pn-juges-glow);
}
[data-sphere='scribes'] {
  --sphere-color:  var(--pn-scribes);
  --sphere-soft:   var(--pn-scribes-soft);
  --sphere-border: var(--pn-scribes-border);
  --sphere-glow:   var(--pn-scribes-glow);
}
[data-sphere='gardiens'] {
  --sphere-color:  var(--pn-gardiens);
  --sphere-soft:   var(--pn-gardiens-soft);
  --sphere-border: var(--pn-gardiens-border);
  --sphere-glow:   var(--pn-gardiens-glow);
}
[data-sphere='messagers'] {
  --sphere-color:  var(--pn-messagers);
  --sphere-soft:   var(--pn-messagers-soft);
  --sphere-border: var(--pn-messagers-border);
  --sphere-glow:   var(--pn-messagers-glow);
}
[data-sphere='intendants'] {
  --sphere-color:  var(--pn-intendants);
  --sphere-soft:   var(--pn-intendants-soft);
  --sphere-border: var(--pn-intendants-border);
  --sphere-glow:   var(--pn-intendants-glow);
}
[data-sphere='economes'] {
  --sphere-color:  var(--pn-economes);
  --sphere-soft:   var(--pn-economes-soft);
  --sphere-border: var(--pn-economes-border);
  --sphere-glow:   var(--pn-economes-glow);
}

/* ── Map rang → variables ─────────────────────────────── */
[data-rank='major'] {
  --rank-name-size:    var(--pn-rank-major-size);
  --rank-name-weight:  var(--pn-rank-major-weight);
  --rank-name-track:   var(--pn-rank-major-tracking);
  --rank-label-size:   var(--pn-rank-major-label-size);
  --rank-icon-size:    var(--pn-rank-major-icon-size);
  --rank-border-width: var(--pn-rank-major-border-width);
}
[data-rank='deity'] {
  --rank-name-size:    var(--pn-rank-deity-size);
  --rank-name-weight:  var(--pn-rank-deity-weight);
  --rank-name-track:   var(--pn-rank-deity-tracking);
  --rank-label-size:   var(--pn-rank-deity-label-size);
  --rank-icon-size:    var(--pn-rank-deity-icon-size);
  --rank-border-width: var(--pn-rank-deity-border-width);
}
[data-rank='messenger'] {
  --rank-name-size:    var(--pn-rank-messenger-size);
  --rank-name-weight:  var(--pn-rank-messenger-weight);
  --rank-name-track:   var(--pn-rank-messenger-tracking);
  --rank-label-size:   var(--pn-rank-messenger-label-size);
  --rank-icon-size:    var(--pn-rank-messenger-icon-size);
  --rank-border-width: var(--pn-rank-messenger-border-width);
}
```

---

## Livrable 2 — Fiche Divinité `/pantheon/[slug]` (spec)

### Logique narrative

La fiche n'est pas une documentation technique. C'est une **audience avec un dieu**. Le visiteur arrive, comprend en 3 secondes qui est ce dieu et ce qu'il peut faire pour lui, puis descend dans le détail s'il choisit d'invoquer.

### Structure HTML sémantique

```html
<main id="main-content">
  <!--
    data-sphere : slug de sphère en minuscules (ex: "souverains")
    data-rank   : "major" | "deity" | "messenger"
    data-mortal : présent uniquement si durability = "compensatory" ou "mixed"
  -->
  <article
    class="deity-page"
    data-sphere="[sphere-slug]"
    data-rank="[major|deity|messenger]"
    data-mortal        <!-- optionnel -->
    aria-labelledby="deity-name"
  >

    <!-- ① IDENTITÉ — au-dessus du pli, toujours visible -->
    <header class="deity-header">

      <!-- Fil d'Ariane contextuel -->
      <nav aria-label="Panthéon">
        <a href="/pantheon/">Le Panthéon</a>
        <span aria-hidden="true">·</span>
        <!-- Badge sphère — couleur sphère + nom double lecture -->
        <a href="/pantheon/#sphere-[slug]" class="sphere-badge">
          <!-- Icône SVG sphère (16px, aria-hidden) -->
          <span class="sphere-badge__name">Les Souverains</span>
          <span class="sphere-badge__subtitle u-label">Orchestration</span>
        </a>
      </nav>

      <!-- Rang + modèle -->
      <div class="deity-rank u-label" aria-label="Rang : Dieu majeur (Opus)">
        <!-- Icône rang (★★★ / ★★ / ★) aria-hidden -->
        <span class="rank-stars" aria-hidden="true">★★★</span>
        <span>Dieu majeur</span>
        <span class="rank-model">· Opus</span>
      </div>

      <!-- NOM — ancre SEO et titre de page -->
      <h1 id="deity-name" class="deity-name">bruce</h1>

      <!-- Épithète — une ligne, jamais plus -->
      <p class="deity-epithet">
        Celui qui tient les rênes du projet
      </p>

      <!-- Badge mortalité — conditionnel -->
      <!-- Visible uniquement si data-mortal présent -->
      <div class="mortality-badge" role="note" aria-label="Dieu mortel — à remplacer">
        <span aria-hidden="true">⧗</span>
        Mortel — s'éteint quand : [sunset_when]
      </div>

    </header>

    <!-- ② RITUELS D'INVOCATION — section principale -->
    <section aria-labelledby="rituals-heading">
      <h2 id="rituals-heading" class="u-label">Rituels d'invocation</h2>
      <ul role="list" class="invocation-list">
        <!-- Chaque invocation est une commande copiable -->
        <li class="invocation-item">
          <code class="invocation-cmd">/ulk:bruce</code>
          <span class="invocation-context">depuis n'importe quel projet</span>
        </li>
        <li class="invocation-item">
          <code class="invocation-cmd">bruce</code>
          <span class="invocation-context">raccourci oral</span>
        </li>
      </ul>
    </section>

    <!-- ③ DOMAINES — ce que ce dieu accomplit -->
    <section aria-labelledby="domains-heading">
      <h2 id="domains-heading" class="u-label">Domaines</h2>
      <!-- Description prose — 2-4 phrases max -->
      <div class="prose deity-prose">
        <p>[description agent]</p>
      </div>
    </section>

    <!-- ④ ALLIANCES — handoffs vers d'autres dieux -->
    <section aria-labelledby="alliances-heading">
      <h2 id="alliances-heading" class="u-label">Alliances</h2>
      <ul role="list" class="alliance-list">
        <li class="alliance-item">
          <a href="/pantheon/shuri" class="alliance-link" data-sphere="scribes">
            <span class="alliance-name">shuri</span>
            <span class="alliance-role u-label">Documentation</span>
          </a>
        </li>
        <!-- … autres alliances -->
      </ul>
    </section>

    <!-- ⑤ MÉTADONNÉES — bas de fiche, discrètes -->
    <footer class="deity-meta u-label">
      <dl class="deity-meta__grid">
        <div>
          <dt>Sphère</dt>
          <dd>Les Souverains</dd>
        </div>
        <div>
          <dt>Modèle</dt>
          <dd>Opus</dd>
        </div>
        <div>
          <dt>Durabilité</dt>
          <dd>Amplificateur ♾</dd>
        </div>
        <div>
          <dt>Phase</dt>
          <dd>Orchestrateur</dd>
        </div>
      </dl>
    </footer>

  </article>
</main>
```

### Tokens appliqués par zone

| Zone | Token principal | Note |
|------|----------------|------|
| Bordure gauche `deity-header` | `var(--sphere-border)`, `var(--rank-border-width)` | Signature chromatique de sphère |
| Background header | `var(--sphere-soft)` | Teinte à 8%, jamais opaque |
| `deity-name` | `--uz-text-1`, `--rank-name-weight`, `--rank-name-size` | Varie selon le rang |
| `deity-epithet` | `--uz-text-2`, `--uz-body` | Toujours en Geist Sans |
| Badge sphère | `var(--sphere-color)` texte + `var(--sphere-soft)` bg | Bordure `1px solid var(--sphere-border)` |
| `mortality-badge` | `--pn-mortal-badge-bg`, `--pn-mortal-badge-text` | Discret — texte gris, pas rouge |
| `invocation-cmd` | `--uz-font-mono`, `--uz-surface-2` bg | Copiable, `user-select: all` |
| `alliance-link` hover | `var(--sphere-soft)` de la sphère de la cible | Chaque lien s'allume dans sa couleur |
| Card mortelle (fiche entière) | `opacity: var(--pn-mortal-opacity)` sur `deity-prose` | Le titre reste à `--pn-mortal-name-opacity` |

### Traitement mortalité

La fiche d'un dieu mortel n'est PAS une erreur. C'est de l'honnêteté radicale.
- Opacity globale à 0.60 sur le corps de fiche (pas sur le header)
- Badge `⧗ Mortel` en Geist Mono, 11px, fond gris pâle, aucune couleur d'alerte
- Texte `sunset_when` affiché en entier dans le badge — c'est l'information utile
- Le fond de la card porte `--pn-mortal-stripe` (diagonales quasi-invisibles)
- Pas de croix, pas de rouge, pas de "DEPRECATED" — le ton est descriptif

---

## Livrable 3 — Card Dieu (spec)

### Principe

La card est le **point d'entrée** dans le catalogue. En 4 lignes : sphère, nom, épithète, modèle. Le reste se découvre sur la fiche.

### 3 variantes selon le rang

```
MAJEUR (opus)
┌──────────────────────────────────────┐  ← bordure gauche 2px sphere-color
│ [BADGE SPHÈRE]     [★★★ Opus]       │
│                                      │
│  bruce                               │  ← 20px / 700 / tracking -0.012em
│  Celui qui tient les rênes           │  ← 15px / 400
│                                      │
│  /ulk:bruce                          │  ← Geist Mono 13px, texte muted
└──────────────────────────────────────┘

DIVINITÉ (sonnet)
┌──────────────────────────────────────┐  ← bordure gauche 1px sphere-color
│ [BADGE SPHÈRE]     [★★ Sonnet]      │
│                                      │
│  shuri                               │  ← 16px / 600 / tracking -0.008em
│  Celle qui consigne le projet        │  ← 13px / 400
│                                      │
│  /ulk:shuri                          │  ← Geist Mono 12px, texte muted
└──────────────────────────────────────┘

MESSAGER (haiku)
┌──────────────────────────────────────┐  ← bordure gauche 1px sphere-color, muted
│ [BADGE SPHÈRE]     [★ Haiku]        │
│                                      │
│  godspeed                            │  ← 13px / 500 / tracking 0
│  L'éclaireur                         │  ← 12px / 400
│                                      │
│  /ulk:godspeed                       │  ← Geist Mono 11px, texte muted
└──────────────────────────────────────┘
```

### CSS spec card

```css
/* ── God Card ────────────────────────────────────────── */
.god-card {
  display: flex;
  flex-direction: column;
  gap: var(--uz-space-sm);                   /* 8px */
  padding: var(--uz-space-xl);               /* 24px */
  background: var(--uz-surface-1);
  border: 1px solid var(--uz-border);
  border-left: var(--rank-border-width, 1px) solid var(--sphere-color);
  /* Pas de border-radius — principe ulk */
  transition:
    border-color var(--uz-motion-fast),
    background   var(--uz-motion-fast);
  cursor: pointer;
  text-decoration: none;
  color: inherit;
}

/* État hover */
.god-card:hover,
.god-card:focus-visible {
  background: var(--sphere-soft);
  border-color: var(--uz-border-strong);
  border-left-color: var(--sphere-color);
  /* outline focus via :focus-visible global */
}

/* État active / selected */
.god-card[aria-selected='true'],
.god-card:active {
  background: var(--sphere-soft);
  border-left-width: calc(var(--rank-border-width, 1px) + 1px);
}

/* ── Card header : sphère + rang ── */
.god-card__header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--uz-space-sm);
}

/* Badge sphère */
.sphere-badge {
  display: inline-flex;
  align-items: center;
  gap: var(--uz-space-xs);                   /* 4px */
  font-family: var(--uz-font-mono);
  font-size: var(--uz-label);               /* 11px */
  font-weight: 500;
  color: var(--sphere-color);
  background: var(--sphere-soft);
  border: 1px solid var(--sphere-border);
  padding: 2px var(--uz-space-sm);           /* 2px 8px */
  text-transform: uppercase;
  letter-spacing: var(--uz-tracking-mono-caps);
}

/* Badge rang */
.rank-badge {
  font-family: var(--uz-font-mono);
  font-size: var(--uz-label);               /* 11px */
  font-weight: 500;
  color: var(--uz-text-4);
  text-transform: uppercase;
  letter-spacing: var(--uz-tracking-mono-caps);
  white-space: nowrap;
}

/* ── Nom du dieu ── */
.god-card__name {
  font-family: var(--uz-font-sans);
  font-size:   var(--rank-name-size);
  font-weight: var(--rank-name-weight);
  letter-spacing: var(--rank-name-track);
  color: var(--uz-text-1);
  margin: 0;
  line-height: 1.2;
}

/* ── Épithète ── */
.god-card__epithet {
  font-family: var(--uz-font-sans);
  font-size:   var(--rank-label-size);
  font-weight: 400;
  color: var(--uz-text-3);
  margin: 0;
  line-height: 1.4;
}

/* ── Invocation rapide ── */
.god-card__cmd {
  font-family: var(--uz-font-mono);
  font-size:   var(--rank-label-size);
  color: var(--uz-text-4);
  margin: 0;
}

/* ── Mortalité sur card ──────────────────────────────── */
.god-card[data-mortal] .god-card__name {
  opacity: var(--pn-mortal-name-opacity);  /* 0.80 */
}
.god-card[data-mortal] .god-card__epithet,
.god-card[data-mortal] .god-card__cmd {
  opacity: var(--pn-mortal-opacity);       /* 0.60 */
}
.god-card[data-mortal] {
  background-image: var(--pn-mortal-stripe);
}

/* ── Mortal badge sur card (petit, dans header) ── */
.god-card[data-mortal] .god-card__header::after {
  content: '⧗';
  font-size: var(--uz-caption);
  color: var(--uz-text-4);
  flex-shrink: 0;
}

/* ── Grille catalogue ────────────────────────────────── */
.gods-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: 1px;                                 /* Joints serrés — pas de gouttières */
  background: var(--uz-border);            /* Background = lignes de grille */
  border: 1px solid var(--uz-border);
}

.gods-grid .god-card {
  border: none;                             /* La grille gère les bordures */
  border-left: var(--rank-border-width, 1px) solid var(--sphere-color);
}
```

---

## Livrable 4 — Homepage : structure de la double porte d'entrée

### Ce que voit-on en premier

**Une phrase + deux portes + les Souverains.**

La page ne présente pas le toolkit. Elle présente le Panthéon et laisse l'utilisateur choisir son angle d'entrée.

```
╔══════════════════════════════════════════════════════════════╗
║  HÉROS                                                       ║
║                                                              ║
║  [eyebrow mono]  98 dieux · 9 Sphères · un seul framework   ║
║                                                              ║
║  ulk                              ← titre orange accent      ║
║                                                              ║
║  Le Panthéon des agents Claude Code                          ║
║  pour les product builders.                                  ║
║                                                              ║
╚══════════════════════════════════════════════════════════════╝

╔═══════════════════════════╦══════════════════════════════════╗
║  PORTE A                  ║  PORTE B                         ║
║                           ║                                  ║
║  Explorer le Panthéon     ║  Trouver un outil                ║
║  Les Sphères · les dieux  ║  Chercher par nom, sphère,       ║
║  majeurs · les alliances  ║  modèle ou durabilité.           ║
║                           ║                                  ║
║  → Entrer dans l'Olympe   ║  → Ouvrir l'index               ║
╚═══════════════════════════╩══════════════════════════════════╝

╔══════════════════════════════════════════════════════════════╗
║  LES SOUVERAINS — Ils orchestrent tout                       ║
║                                                              ║
║  [Card bruce] [Card blackemperor] [Card thor] [Card loki]    ║
║  [Card lovecraft]                                            ║
║                                                              ║
║  → Voir les 9 Sphères                                        ║
╚══════════════════════════════════════════════════════════════╝
```

### Règles de la double porte

**Les deux portes ont le même poids visuel.** Aucune ne domine l'autre. Ce sont deux `<a>` ou `<button>` identiques dans leur structure CSS — la différence est uniquement dans le contenu textuel.

Ce n'est **pas** un CTA primaire vs secondaire. C'est un **choix entre deux modes de lecture** du même contenu. Techniquement : deux blocs côte à côte en CSS grid 1fr 1fr, séparés par une ligne verticale `--uz-border`, pas par une hiérarchie de taille ou de couleur.

**Les Souverains entrent dans le récit** comme première section sous les portes parce qu'ils sont la preuve immédiate de la promesse : voilà des dieux par leurs noms, avec leurs épithètes. C'est la section d'accroche narrative. Elle montre 5 cards (les 5 Souverains), pas les 98. Elle dit "et il y en a 93 autres".

### Structure HTML conceptuelle

```
<main>
  <section class="pn-hero">        <!-- eyebrow + titre + lede -->
  <section class="pn-gates">       <!-- double porte -->
  <section class="pn-sovereigns">  <!-- 5 cards Souverains + CTA sphères -->
  <section class="pn-spheres">     <!-- optionnel : grille 9 sphères en tuiles -->
</main>
```

### La section `pn-gates` en détail

```css
.pn-gates {
  display: grid;
  grid-template-columns: 1fr 1fr;
  border: 1px solid var(--uz-border);
  border-top: none; /* héros en flush */
}

.pn-gate {
  display: flex;
  flex-direction: column;
  gap: var(--uz-space-sm);
  padding: var(--uz-space-3xl) var(--uz-space-2xl);
  text-decoration: none;
  color: inherit;
  transition: background var(--uz-motion-fast);
}

.pn-gate:first-child {
  border-right: 1px solid var(--uz-border);
}

.pn-gate:hover {
  background: var(--uz-surface-2);
}

/* Titre porte */
.pn-gate__title {
  font-family: var(--uz-font-sans);
  font-size: var(--uz-display-md);   /* 28px */
  font-weight: 600;
  letter-spacing: var(--uz-tracking-display-md);
  color: var(--uz-text-1);
  margin: 0;
}

/* Description porte */
.pn-gate__desc {
  font-family: var(--uz-font-sans);
  font-size: var(--uz-body);
  color: var(--uz-text-3);
  margin: 0;
  line-height: 1.5;
}

/* Lien action */
.pn-gate__cta {
  font-family: var(--uz-font-mono);
  font-size: var(--uz-label);
  color: var(--uz-accent);
  text-transform: uppercase;
  letter-spacing: var(--uz-tracking-mono-caps);
  margin-top: auto;
  padding-top: var(--uz-space-lg);
}

/* Mobile — portes empilées */
@media (max-width: 640px) {
  .pn-gates {
    grid-template-columns: 1fr;
  }
  .pn-gate:first-child {
    border-right: none;
    border-bottom: 1px solid var(--uz-border);
  }
}
```

### Double lecture systématique

Sur **chaque titre de sphère** visible dans le site, la règle est absolue :

```
LES JUGES
Audit & Sécurité        ← sous-titre en Geist Mono 11px uppercase
```

Le titre mythologique vient en premier (sens, mémorabilité). Le sous-titre technique vient en second (clarté, recherche). Les deux sont présents en permanence — jamais l'un sans l'autre.

---

## Décisions de design transverses

**Iconographie sphères** : pas d'emojis, pas d'icônes FontAwesome. SVG inline, 1 par sphère, trait 1.5px, style géométrique (pas illustratif). Palette : `currentColor`. Taille standard : `--rank-icon-size`. Ces SVG ne sont pas spécifiés ici — c'est une tâche de création à part.

**Animation** : aucune animation d'entrée sur les cards. Hover uniquement. `prefers-reduced-motion` déjà géré dans `tokens.css`.

**Focus** : le focus ring orange existant (`--uz-focus-ring`) est conservé sur toutes les cards et liens du Panthéon. Pas de focus ring de couleur sphère — cela créerait 9 comportements focus différents, illisible pour l'accessibilité.

**Index filtrable** : le filtre par sphère utilise `data-sphere` comme attribut de filtre JS. Aucune lib de filtre — JS vanilla `querySelectorAll('[data-sphere="juges"]')`. L'URL reflète le filtre : `/pantheon/?sphere=juges`.

**Performances** : pas de framework réactif. Les cards sont rendues en SSG par Astro. Le filtre JS est additionnel, progressif — sans JS, toutes les cards sont visibles.
