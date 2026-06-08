# Claude Design — Prompts prêts à l'emploi

> Utiliser dans Claude Design (claude.ai/design) ou comme brief image pour génération.  
> Agathe (60) · 2026-06-08

---

## Comment utiliser ce fichier

Chaque prompt est auto-suffisant — il embarque la DA, la palette et le contexte.
Copier-coller directement dans Claude Design. Adapter `[SPHÈRE]` et `[AGENT]`.

---

## PROMPT 01 — Gravure antique duotone (par sphère)

```
Create a duotone illustration for the "[SPHÈRE]" sphere of a mythological pantheon website.

Style: Engraving style illustration (woodcut or copper engraving aesthetic, XVIth–XVIIIth century).
Subject: [SUJET — ex: "Hephaestus at his forge, hammer raised, cyclops in background"]

Color treatment:
- Shadow tones: #1A0033 (deep amethyst)
- Highlight tones: #00E5FF (electric cyan)
- Background: transparent (PNG)
- No original warm sepia tones — full duotone conversion

Technical:
- High contrast between shadows and highlights
- Hatching lines visible (engraving texture)
- Square crop, 800×800px
- No color other than the duotone palette
- No frame, no decorative border

Usage: background illustration at 8% opacity on dark cosmic background (#1A0033),
mix-blend-mode: screen
```

**Remplacer [SUJET] par :**

| Sphère | Sujet EN |
|--------|----------|
| Souverains | Zeus enthroned, crown, eagle at his feet, thunderbolt |
| Oracles | Pythia on her tripod at Delphi, laurel wreath, vapors rising |
| Forgerons | Hephaestus at his forge, hammer, cyclops, fire |
| Juges | Themis with scales and sword, blindfold |
| Scribes | Egyptian scribe seated cross-legged, papyrus, calamus |
| Gardiens | Janus bifrons, two faces looking forward and backward, gate |
| Messagers | Hermes in flight, winged sandals, caduceus, speed lines |
| Intendants | Roman architect with compass and square, column, blueprint |
| Économes | Plutus with cornucopia, scales, chest of coins |

---

## PROMPT 02 — Hero cosmique homepage

```
Design a dark atmospheric hero section for a mythological AI agent framework website called "ulk".

Concept: "The Divine Pantheon" — 98 AI agents organized as ancient gods.
Aesthetic: Hermetic and scholarly — think academic alchemical manuscripts meets cosmic dark UI.

Visual elements:
- Background: deep amethyst gradient (#1A0033 → #7B0080 → #00E5FF), dark, cosmic
- A faint mythological engraving (Zeus or cosmic deity) as watermark at 8% opacity
- A soft cyan glow/aura at center: rgba(0,229,255,0.12)

Typography (reference only — do not include actual text):
- One large display title area center-aligned
- Geist Sans typeface aesthetic (clean, modern, no serifs)

Two entry gates below the hero title:
- Left gate: "EXPLORER" label — explorer = browse the 9 Spheres
- Right gate: "TROUVER" label — find a specific agent
- Separated by a thin vertical cyan line
- Each gate has a subtle cyan hover border effect

Constraints:
- Radii: 0 (no rounded corners anywhere)
- Neon only as glow, never as solid surface fill
- No rainbow gradients, only amethyst → cyan
- Dark, austere, learned atmosphere — not synthwave, not vaporwave
- Monochrome illustration + cyan/magenta glows only

Format: 1440×640px banner, dark background
```

---

## PROMPT 03 — God Card (Dieu Majeur, Opus)

```
Design a single card UI component for a mythological AI agent.

Card type: "Major God" (highest tier — Claude Opus model)
Style: Editorial-technical design system. No rounded corners. Flat. Grid-based.

Card anatomy (top to bottom):
1. Top row: sphere icon (24px) + rank indicator "★★★" + label "DIEU MAJEUR" in uppercase mono
2. Agent name — large, 20px, weight 700, sans-serif
3. One-line description (epithet) — 15px, muted gray
4. Left border: 2px solid purple #7C3AED (Souverains sphere color)

Visual specs:
- Background: #FFFFFF (light) or #141414 (dark)
- Border: left 2px #7C3AED + outer 1px #E8E8E8
- No shadows, no rounded corners, no decorative elements
- Hover state: left border glows, background rgba(124,58,237,0.08)
- Width: 260–300px, auto height
- Font: Geist Sans (body), Geist Mono (labels)

Show: default state + hover state side by side
Format: component sheet, white background
```

---

## PROMPT 04 — Fiche divinité / Deity page header

```
Design the header section of a deity detail page for a mythological AI agent framework.

Agent name: "Bruce" (Sovereign Orchestrator — Major God)
Sphere: "Les Souverains" (The Sovereigns) — color #7C3AED purple

Header specs:
- Left border: 2px solid #7C3AED
- Background dark mode: linear-gradient(135deg, #1A0033 0%, rgba(26,0,51,0.4) 100%)
- Top-right corner: large decorative sphere SVG icon (96×96px, opacity 8%)

Content layout:
1. Breadcrumb (small): ulk · Le Panthéon · ◼ Les Souverains
2. Rank indicator: "★★★ Dieu majeur · Opus ◆"
3. Main title: Agent name — 20px, weight 700
4. Subtitle/epithet: description line — 15px, muted

Optional badge (mortal agents only — not for this example):
- "⧗ Mortel · s'éteint quand : [condition]"
- Gray background, mono font

Aesthetic: scholarly, austere, cosmic dark. No neon surfaces.
Format: 680px wide × ~200px, dark background mode
```

---

## PROMPT 05 — Grille 9 Sphères (homepage teaser)

```
Design a 3×3 grid UI section for a website presenting 9 divine spheres of an AI pantheon.

Grid specs:
- 3 columns × 3 rows
- Gaps: 1px (hairline separator, like a catalogue grid or ancient manuscript grid)
- Each cell: equal size, square-ish

Each cell contains:
1. SVG icon — geometric, minimal, 24px (stroke not fill, no rounded corners)
2. Sphere name — e.g. "Les Souverains" — 15px, weight 600, Geist Sans
3. Agent count — e.g. "6 agents" — 11px, uppercase, Geist Mono, muted

Colors per cell (each sphere has its own accent):
- Cell 1 (Souverains): accent #7C3AED purple
- Cell 2 (Oracles): accent #1D6FA4 lapis blue
- Cell 3 (Forgerons): accent #C2410C copper
- Cell 4 (Juges): accent #991B1B scarlet
- Cell 5 (Scribes): accent #78350F sepia
- Cell 6 (Gardiens): accent #15803D jade green
- Cell 7 (Messagers): accent #4B5563 silver
- Cell 8 (Intendants): accent #1E40AF steel blue
- Cell 9 (Économes): accent #B45309 gold

Each cell: white background, accent color used only for the icon and on hover state.
Hover: accent-soft background (8% opacity of accent color).
No rounded corners. No shadows.

Format: 960px wide section, light background
```

---

## PROMPT 06 — Navigation bar

```
Design a minimal navigation bar for a technical documentation website "ulk".

Style: Editorial-technical. Inspired by linear.app, vercel.com, zed.dev.

Left side:
- Logo "ulk" — Geist Mono, 15px, weight 600

Center links (Geist Mono, 13px):
- agents
- panthéon  ← currently active (highlighted in violet #7C3AED)
- skills
- use cases

Right side:
- Dark mode toggle icon (sun/moon, 20px)

Specs:
- Full-width, background #FAFAFA (light) or #0A0A0A (dark)
- Bottom border: 1px solid #E8E8E8
- Height: 52px
- Padding: 0 24px
- No shadows, no rounded corners
- Hover links: color #0A0A0A (darker)
- Active link: color #7C3AED (violet) on light · #00E5FF (cyan) on dark

Format: 1440px wide, both light and dark variants
```

---

## PROMPT 07 — Badge mortalité

```
Design a small status badge component indicating an AI agent is "mortal" (has a finite lifespan).

Text: "⧗ Mortel · s'éteint quand : les context windows dépassent 2M tokens"
(⧗ = hourglass-like symbol, temporal)

Style: understated, neutral, factual. NOT an error state. NOT alarming.
Font: Geist Mono, 11px, weight 500
Color: muted gray text (#A3A3A3 approximately)
Background: very pale gray rgba(0,0,0,0.04)
Border: 1px solid #E8E8E8
Padding: 3px 8px
Radii: 0 (no rounded corners)

Show in context: placed below an agent name inside a dark cosmic header.
The badge should read as informational, archival, matter-of-fact.
Like a museum label, not a warning sign.

Format: component isolated + in context, dark background variant
```

---

## PROMPT 08 — Full page catalogue (overview)

```
Design a full catalogue page for "Le Panthéon ulk" — 98 AI agents organized in 9 spheres.

Page structure (top to bottom):
1. Hero section (narrow): eyebrow "LE PANTHÉON ULK" + title "98 agents. 9 Sphères."
2. Filter bar: row of 9 sphere filter buttons + "Toutes" button
3. Catalogue: sections divided by sphere headers, each containing a grid of agent cards

Section header anatomy:
- Sphere icon (SVG 24px) + Sphere name + count badge
- 2px bottom border in sphere color
- On dark mode: subtle left-to-transparent gradient #1A0033 → transparent

Card grid:
- Auto-fill 260px minimum, 1fr maximum
- 1px hairline gaps (catalogue joint aesthetic)

Aesthetic: scholarly database, dense but structured. Like an ancient catalogue raisonné
or the Rijksmuseum collection browser. Clean, systematic, no decoration.

Format: 1080px wide, full page scroll, light mode default
```
