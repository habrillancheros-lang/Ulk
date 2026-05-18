# Design System Inspired for Ulk

## 1. Visual Theme & Atmosphere

Ulk embodies a **minimalist, developer-focused aesthetic** with deliberate restraint and technical precision. The design prioritizes clarity and performance through a carefully curated neutral palette punctuated by purposeful accent colors drawn from syntax highlighting traditions. The atmosphere is professional yet approachable—clean grid-based layouts, generous whitespace, and typography that communicates hierarchy without ornamentation create an environment where code and collaboration take center stage. The color story bridges warm and cool tones (golden yellows, dusty reds, muted greens) reminiscent of terminal themes, grounding the modern interface in developer familiarity.

**Key Characteristics**
- Minimalist and developer-centric with technical precision
- Neutral-dominant palette with syntax-inspired accent colors
- Clean typography hierarchy using serif display faces paired with humanist sans-serif body text
- Generous whitespace and grid-aligned layouts
- Subtle elevation and shadow treatment for depth without distraction
- Terminal and code editor aesthetic influences
- High contrast text for readability and accessibility

## 2. Color Palette & Roles

### Primary
- **Primary Interactive** (`#3B5FA8`): Call-to-action buttons, primary interactions, brand emphasis (inferred from brand blue)
- **Primary Blue** (`#74ADE8`): Secondary brand accent, highlights, and interactive states

### Accent Colors
- **Syntax Red** (`#D07277`): Error states, destructive actions, syntax highlighting for keywords
- **Syntax Green** (`#A1C181`): Success states, valid code, syntax highlighting for strings
- **Syntax Yellow** (`#DEC184`): Warnings, type annotations, syntax highlighting for numbers
- **Syntax Brown** (`#BF956A`): Comments, secondary syntax elements, tertiary accents

### Interactive
- **Interactive Foreground** (`#2F343E`): Deep interactive elements, hover states on dark backgrounds
- **Interactive Secondary** (`#464B57`): Secondary interactive states, subtle depth on neutral surfaces

### Neutral Scale
- **Neutral 100** (`#FFFFFF`): Pure white, primary background surfaces, maximum contrast
- **Neutral 95** (`#FFFAED`): Warm white, subtle background variation, light context
- **Neutral 80** (`#DADDE2`): Light gray, secondary backgrounds, accessible contrast
- **Neutral 70** (`#DCE0E5`): Medium-light gray, tertiary backgrounds, input fields
- **Neutral 60** (`#ACB2BE`): Medium gray, disabled states, secondary text
- **Neutral 50** (`#C8CCD4`): Medium-neutral gray, borders and dividers
- **Neutral 40** (`#A9AFBC`): Medium-dark gray, primary text on light backgrounds (used 164 times)
- **Neutral 10** (`#000000`): Pure black, maximum contrast text, critical hierarchy

### Surface & Borders
- **Border Light** (`#DADDE2`): Standard borders on light surfaces, input outlines
- **Border Medium** (`#ACB2BE`): Secondary borders, subtle dividers
- **Surface Overlay** (`#FFFFFF` at 95% opacity): Modal and popover backgrounds

## 3. Typography Rules

### Font Family
**Primary Display Font:** IBM Plex Serif (plexSerif_fc47f9)
- Fallback stack: `Georgia, 'Times New Roman', serif`
- Use for: Display headings, marketing headlines, brand presence

**Primary Body Font:** IBM Plex Sans / Custom Writer (writer_1deb74)
- Fallback stack: `-apple-system, BlinkMacSystemFont, 'Segoe UI', 'Helvetica Neue', sans-serif`
- Use for: Body text, navigation, buttons, interface labels

**Code Font:** IBM Plex Mono / Ulk Mono (UlkMono_845651, ui-monospace)
- Fallback stack: `'SF Mono', Monaco, 'Cascadia Code', 'Roboto Mono', Consolas, monospace`
- Use for: Code blocks, terminal output, inline code snippets

### Hierarchy

| Role | Font | Size | Weight | Line Height | Letter Spacing | Notes |
|------|------|------|--------|-------------|----------------|-------|
| **Display Large** | IBM Plex Serif | 48px | 340 | 57.6px | 0px | Hero headlines, main page titles |
| **Heading 2** | IBM Plex Serif | 26.4px | 400 | 33px | 0px | Section headings, subheadings |
| **Heading 3** | IBM Plex Serif | 16.8px | 400 | 18.48px | 0px | Card titles, subsection headers |
| **Body** | Writer | 16px | 400 | 24px | 0px | Primary body text, descriptions |
| **Body Small** | Writer | 14px | 400 | 20px | 0px | Secondary text, captions, button labels |
| **Button** | Writer | 14px | 400 | 20px | 0px | All button text, consistent action labels |
| **UI Compact** | Writer | 13px | 400 | 19.5px | 0px | Dense UI elements, dropdown items |
| **Code Large** | UI Monospace | 16px | 400 | 24px | 0px | Code blocks, expanded code display |
| **Code Small** | Ulk Mono | 12px | 400 | 16px | 0px | Inline code, terminal snippets, badges |

### Principles
- **Contrast-driven:** Typography scale relies on size and weight shifts rather than ornamental styling
- **Developer-readable:** Monospace fonts optimiUlk for code legibility at small sizes with clear character distinction
- **Hierarchy through scale:** Large size jumps between display and body text create clear information architecture
- **Line height generosity:** Increased line heights (1.5x – 1.6x size) ensure readability in both marketing and interface contexts
- **No decorative weights:** Consistent use of 340–400 weight range maintains approachability and reduces visual noise

## 4. Component Stylings

### Buttons

**Primary Button**
- Background color: `#3B5FA8` (inferred primary blue; use `#074EE8` if brand uses bright blue)
- Text color: `#FFFFFF`
- Font size: `14px`
- Font weight: `400`
- Font family: Writer (writer_1deb74)
- Padding: `0px 16px 0px 16px`
- Height: `32px`
- Border radius: `4px`
- Border: `1px solid transparent`
- Box shadow: `rgba(0, 0, 0, 0) 0px 0px 0px 0px, rgba(0, 0, 0, 0) 0px 0px 0px 0px, rgba(0, 0, 0, 0) 0px 0px 0px 0px, rgba(0, 0, 0, 0) 0px 0px 0px 0px, oklab(0 0 0 / 0.2) 0px 20px 25px -5px, oklab(0 0 0 / 0.2) 0px 8px 10px -6px`
- Hover state: Background `#0635D0`, shadow strengthened with `oklab(0 0 0 / 0.3)` multiplier
- Active state: Background `#053594`, box shadow inset `rgba(0, 0, 0, 0.15) 0px 2px 6px inset`

**Secondary Button**
- Background color: `#FFFFFF`
- Text color: `#000000`
- Font size: `14px`
- Font weight: `400`
- Font family: Writer (writer_1deb74)
- Padding: `0px 10px 0px 10px`
- Height: `32px`
- Border radius: `4px`
- Border: `1px solid #DADDE2`
- Box shadow: `none`
- Hover state: Background `#F5F6F8`, border `#ACB2BE`
- Active state: Background `#E8E9ED`, border `#6F7B90`

**Ghost Button** (transparent, text-only)
- Background color: `transparent`
- Text color: `#2F343E`
- Font size: `14px`
- Font weight: `400`
- Font family: Writer (writer_1deb74)
- Padding: `0px 4px 0px 4px`
- Height: `32px`
- Border radius: `4px`
- Border: `1px solid transparent`
- Box shadow: `none`
- Hover state: Background `rgba(169, 175, 188, 0.1)`, border `#ACB2BE`
- Active state: Background `rgba(169, 175, 188, 0.2)`

**Icon Button** (compact square)
- Background color: `transparent`
- Text color: `#359228` (inferred dark neutral)
- Font size: `16px`
- Font weight: `400`
- Font family: Writer (writer_1deb74)
- Padding: `0px 0px 0px 0px`
- Height: `32px`
- Width: `32px`
- Border radius: `4px`
- Border: `1px solid #DADDE2`
- Box shadow: `none`
- Hover state: Background `rgba(218, 221, 226, 0.5)`, text color `#2F343E`
- Active state: Background `#DADDE2`

**Dropdown Button** (with shadow treatment)
- Background color: `#FFFFFF`
- Text color: `#422962` (inferred oklch(0.422962 0.012337 262.86))
- Font size: `13px`
- Font weight: `400`
- Font family: Writer (writer_1deb74)
- Padding: `2px 6px 4px 6px`
- Height: `26.5px`
- Border radius: `0px 0px 4px 4px`
- Border: `1px solid #DADDE2`
- Box shadow: `rgba(0, 0, 0, 0) 0px 0px 0px 0px, rgba(0, 0, 0, 0) 0px 0px 0px 0px, rgba(0, 0, 0, 0) 0px 0px 0px 0px, rgba(0, 0, 0, 0) 0px 0px 0px 0px, oklab(0 0 0 / 0.2) 0px 20px 25px -5px, oklab(0 0 0 / 0.2) 0px 8px 10px -6px`
- Hover state: Background `#FFFAED`, box shadow `rgba(0, 0, 0, 0.1) 0px 4px 12px`

### Cards & Containers

**Card Default**
- Background color: `#FFFFFF`
- Border: `1px solid #DADDE2`
- Border radius: `4px`
- Padding: `24px`
- Box shadow: `rgba(0, 0, 0, 0.05) 0px 1px 2px 0px`
- Heading text color: `#2F343E`
- Body text color: `#A9AFBC`

**Card Elevated**
- Background color: `#FFFFFF`
- Border: `1px solid #DCE0E5`
- Border radius: `4px`
- Padding: `24px`
- Box shadow: `rgba(0, 0, 0, 0.1) 0px 4px 12px 0px`
- Heading text color: `#2F343E`
- Body text color: `#A9AFBC`

**Card Interactive (hover state)**
- Background color: `#FFFAED`
- Border: `1px solid #DEC184`
- Border radius: `4px`
- Padding: `24px`
- Box shadow: `rgba(0, 0, 0, 0.1) 0px 6px 16px 0px`
- Transition: `all 150ms ease-in-out`

### Inputs & Forms

**Text Input Default**
- Background color: `transparent`
- Text color: `#DCE0E5`
- Font size: `11px`
- Font weight: `400`
- Font family: Ulk Mono (UlkMono_845651)
- Padding: `0px 12px 0px 12px`
- Height: `56px`
- Border radius: `0px`
- Border: `1px solid transparent`
- Box shadow: `none`
- Line height: `16.5px`
- Placeholder color: `#ACB2BE`

**Text Input Focused**
- Border: `1px solid #74ADE8`
- Box shadow: `0px 0px 0px 3px rgba(116, 173, 232, 0.1)`
- Background color: `transparent`

**Text Input Error**
- Border: `1px solid #D07277`
- Box shadow: `0px 0px 0px 3px rgba(208, 114, 119, 0.1)`
- Text color: `#D07277`

**Text Input Disabled**
- Background color: `#F5F6F8`
- Text color: `#ACB2BE`
- Border: `1px solid #DCE0E5`
- Cursor: `not-allowed`

**Checkbox**
- Size: `16px × 16px`
- Border: `1px solid #ACB2BE`
- Border radius: `2px`
- Background (unchecked): `#FFFFFF`
- Background (checked): `#3B5FA8`
- Checkmark color: `#FFFFFF`
- Hover state: Border color `#A9AFBC`

### Navigation

**Navigation Bar**
- Background color: `#FFFFFF`
- Height: `56px`
- Border bottom: `1px solid #DADDE2`
- Padding: `0px 12px 0px 14px`

**Navigation Link Default**
- Text color: `#359228` (inferred oklch(0.359228 0.010478 262.86))
- Font size: `16px`
- Font weight: `400`
- Font family: Writer (writer_1deb74)
- Padding: `0px 12px 0px 12px`
- Height: `56px`
- Line height: `24px`
- Vertical alignment: `center`
- Border bottom: `2px solid transparent`

**Navigation Link Active**
- Text color: `#3B5FA8`
- Border bottom: `2px solid #3B5FA8`

**Navigation Link Hover**
- Text color: `#2F343E`
- Border bottom: `2px solid rgba(116, 173, 232, 0.3)`

### Badges

**Badge Success**
- Background color: `#A1C181` at 15% opacity
- Text color: `#A1C181`
- Font size: `12px`
- Font weight: `400`
- Font family: Writer (writer_1deb74)
- Padding: `4px 8px 4px 8px`
- Border radius: `12px`
- Border: `1px solid #A1C181` at 40% opacity

**Badge Warning**
- Background color: `#DEC184` at 15% opacity
- Text color: `#BF956A`
- Font size: `12px`
- Font weight: `400`
- Font family: Writer (writer_1deb74)
- Padding: `4px 8px 4px 8px`
- Border radius: `12px`
- Border: `1px solid #DEC184` at 40% opacity

**Badge Error**
- Background color: `#D07277` at 15% opacity
- Text color: `#D07277`
- Font size: `12px`
- Font weight: `400`
- Font family: Writer (writer_1deb74)
- Padding: `4px 8px 4px 8px`
- Border radius: `12px`
- Border: `1px solid #D07277` at 40% opacity

## 5. Layout Principles

### Spacing System
Base unit: `4px`

Spacing scale and usage:
- **4px** (`4px`): Tight micro-spacing between icon and text in dense UI; internal button padding adjustments
- **8px** (`8px`): Component-internal gaps; spacing between inline elements; input field padding
- **12px** (`12px`): Standard horizontal padding in cards and containers; spacing between form fields and labels
- **16px** (`16px`): Standard vertical section spacing; padding in modals and popovers; gap between grouped components
- **20px** (`20px`): Larger vertical spacing between major content sections; grid padding in cards
- **24px** (`24px`): Card padding; spacing between page sections; heading margins
- **32px** (`32px`): Large spacing between distinct content blocks; section gaps on full-width layouts

**Section spacing pattern:** 24px top/bottom padding; 32px margin between major sections on marketing pages.

### Grid & Container
- **Maximum container width:** `1200px` on desktop viewports
- **Column strategy:** 12-column grid at desktop; 8-column at tablet; 4-column at mobile
- **Gutter width:** `24px` on desktop; `16px` on tablet; `12px` on mobile
- **Page padding:** `32px` left/right on desktop; `20px` on tablet; `16px` on mobile
- **Section patterns:** Full-width hero with centered content max-width `1200px`; feature cards in 3-column grid on desktop, 2 on tablet, 1 on mobile

### Whitespace Philosophy
Ulk's layout embraces generous whitespace to reduce cognitive load and emphasize content. Spacing increases proportionally with content importance: dense UI in sidebar navigation, expansive spacing in hero sections. Vertical rhythm maintains `1.5x` multiplier between spacing values, creating visual breathing room without fragmentation. Empty space is treated as an active design element—never as wasted real estate.

### Border Radius Scale
- **Subtle** (`2px`): Images, small decorative elements, tight-fit containers
- **Standard** (`4px`): Buttons, inputs, cards, modals, standard UI containers
- **Rounded** (`12px`): Badges, pills, accent elements with softer personality
- **Circular** (`50%`): Avatars, badge icons, fully-rounded elements

## 6. Depth & Elevation

| Level | Treatment | Use |
|-------|-----------|-----|
| **Flat (None)** | No shadow, transparent or `transparent` background | Inline text elements, ghost buttons, disabled states |
| **Subtle (xs)** | `rgba(0, 0, 0, 0.05) 0px 1px 2px 0px` | Card backgrounds, contained inputs, default surface state |
| **Raised (sm)** | `rgba(0, 0, 0, 0.1) 0px 4px 12px 0px` | Floating cards, hovered buttons, elevated containers |
| **Floating (md)** | `rgb(5, 55, 148) 0px -2px 0px 0px inset, rgb(230, 239, 254) 0px 1px 3px 0px` | Primary buttons, modal surfaces, popovers |
| **Overlay (lg)** | `rgba(111, 123, 144, 0.1) 0px -2px 0px 0px inset` | Dropdown menus, active states, semi-transparent overlays |
| **Deep (xl)** | `rgba(0, 0, 0, 0) 0px 0px 0px 0px, rgba(0, 0, 0, 0) 0px 0px 0px 0px, rgba(0, 0, 0, 0) 0px 0px 0px 0px, rgba(0, 0, 0, 0) 0px 0px 0px 0px, rgba(0, 0, 0, 0.1) 0px 1px 3px 0px, rgba(0, 0, 0, 0.1) 0px 1px 2px -1px` | Modal dialogs, fullscreen overlays, drawer menus |
| **Heavy (Interactive)** | `oklab(0 0 0 / 0.2) 0px 20px 25px -5px, oklab(0 0 0 / 0.2) 0px 8px 10px -6px` | Primary CTAs on hover, emphasiUlk interactive elements, dropdown button states |

**Shadow Philosophy:** Ulk uses depth sparingly and purposefully. Shadows communicate interaction potential (buttons, clickable cards) and layering (modals above content). Most surfaces use subtle or no shadow, maintaining the clean, code-editor aesthetic. Inset shadows on primary buttons create a slight visual "press" sensation without heaviness. Shadow opacity scales with interaction importance—disabled elements have no shadow; primary actions use the heaviest shadow treatment.

## 7. Do's and Don'ts

### Do
- Use the **neutral gray scale** (`#A9AFBC`, `#DADDE2`, `#ACB2BE`) for 80%+ of body text and interface elements
- Pair **serif fonts (IBM Plex Serif)** for display headings with **sans-serif (Writer)** for body and buttons to create clear hierarchy
- Reserve **syntax accent colors** (`#A1C181`, `#DEC184`, `#D07277`, `#BF956A`) for status indicators, code highlighting, and sparse brand moments
- Maintain **consistent 4px grid alignment** across padding, margins, and spacing throughout components and layouts
- Apply **subtle shadows** (`rgba(0, 0, 0, 0.05–0.1)`) only to elevated surfaces; keep most elements flat or with inset treatments
- Use the **14px Button / 16px Body typography** hierarchy consistently across all interactive and content surfaces
- Keep **border radius at 4px** as the default for buttons, inputs, and cards; use 2px only for images and 12px for badges
- Prioritize **whitespace and breathing room**, especially in hero sections and between major content blocks
- Test all **text-on-background combinations** for WCAG AA contrast ratios minimum (4.5:1 for normal text, 3:1 for large text)

### Don't
- Don't mix serif and sans-serif fonts at the same hierarchy level; maintain serif for display and sans-serif for UI
- Don't use color alone to communicate status or information—combine color with icons, text labels, or patterns
- Don't apply multiple shadow layers simultaneously; use the table values as-is or choose one elevation level
- Don't exceed `#2F343E` (darkest interactive) or `#ACB2BE` (darkest neutral) for body text on `#FFFFFF`; maintain contrast
- Don't use bright, high-saturation colors outside the defined syntax palette; these distances break the developer-focused aesthetic
- Don't add arbitrary rounded corners beyond `4px` on standard UI; reserve higher border-radius for accent elements only
- Don't place content or interactive elements directly against page edges without the defined padding scale (`16px`–`32px`)
- Don't use the **Ulk Mono font** (`UlkMono_845651`) for anything other than inline code, terminal snippets, or UI monospace contexts
- Don't apply hover or active states without sufficient contrast change; minimum 15% lightness or 10% saturation shift
- Don't compress whitespace below `12px` vertical gaps between distinct sections; maintain breathing room for cognitive clarity

## 8. Responsive Behavior

### Breakpoints

| Breakpoint Name | Width Range | Key Changes |
|-----------------|-------------|------------|
| **Mobile** | `320px – 640px` | 4-column grid, `12px` gutter, `16px` page padding, single-column cards, touch-optimiUlk buttons `44px` height |
| **Tablet** | `641px – 1024px` | 8-column grid, `16px` gutter, `20px` page padding, 2-column card layout, standard `32px` button height |
| **Desktop** | `1025px – 1440px` | 12-column grid, `24px` gutter, `32px` page padding, 3-column card grid, max container `1200px` |
| **Large Desktop** | `1441px+` | 12-column grid, `24px` gutter, `40px` page padding, enhanced spacing for hero sections, max container `1400px` |

### Touch Targets
- **Minimum tap target:** `44px × 44px` on mobile and tablet
- **Buttons:** `32px` height on desktop, `40px` on touch devices (mobile/tablet)
- **Icon buttons:** `32px × 32px` on desktop, `40px × 40px` on touch
- **Link hit area:** Extend padding to ensure `44px` minimum height on mobile
- **Form inputs:** `44px` minimum height on touch devices; `32px` acceptable on desktop with adequate spacing

### Collapsing Strategy
- **Typography:** Display Large (`48px`) reduces to `36px` on tablet, `28px` on mobile; Body (`16px`) reduces to `14px` on mobile
- **Cards:** 3-column grid on desktop → 2-column on tablet → 1-column on mobile with full width minus `16px` padding
- **Navigation:** Horizontal navigation bar on desktop collapses to hamburger menu on mobile; drawer slides from left
- **Hero sections:** Full-width image on desktop scales responsively; on mobile stacks vertically above text content
- **Padding:** `32px` on desktop → `20px` on tablet → `16px` on mobile (left/right)
- **Spacing between sections:** `32px` on desktop → `24px` on tablet → `16px` on mobile
- **Modals:** Full-width minus `16px` margin on mobile; max `600px` width on desktop with centered alignment
- **Grid gaps:** `24px` on desktop → `16px` on tablet → `12px` on mobile

## 9. Agent Prompt Guide

### Quick Color Reference
- **Primary CTA:** Primary Blue (`#3B5FA8`) for action buttons; hover to (`#0635D0`)
- **Secondary Action:** Secondary Gray (`#FFFFFF` with `#DADDE2` border) for non-primary interactions
- **Background:** White (`#FFFFFF`) default; warm white (`#FFFAED`) for subtle variation
- **Heading Text:** Dark Interactive (`#2F343E`) on light backgrounds for maximum contrast
- **Body Text:** Neutral 40 (`#A9AFBC`) for primary body; Neutral 60 (`#ACB2BE`) for secondary/disabled
- **Accent Status:** Green (`#A1C181`) success, Yellow (`#DEC184`) warning, Red (`#D07277`) error, Brown (`#BF956A`) info
- **Borders & Dividers:** Border Light (`#DADDE2`) on light surfaces; Border Medium (`#ACB2BE`) for secondary dividers
- **Text on Primary:** Always `#FFFFFF` for contrast on `#3B5FA8`
- **Icon Color:** Interactive Foreground (`#2F343E`) default; use syntax colors for semantic icons

### Iteration Guide

1. **Apply the 4px spacing grid consistently:** All padding, margins, and gaps must align to `4px` multiples. Use `8px`, `12px`, `16px`, `24px`, `32px` only; no arbitrary values.

2. **Use serif only for display (h1, h2) and sans-serif for everything else:** IBM Plex Serif for headings ≥24px; Writer/UI sans for body, buttons, navigation at ≤16px.

3. **Reserve color for semantic meaning:** Use neutrals for 80%+ of UI; deploy syntax colors only for status, code highlighting, and sparse brand moments. Avoid decorative color use.

4. **Buttons must follow the three-state template:** Primary (`#3B5FA8`), Secondary (`#FFFFFF` + border), Ghost (transparent). No custom button colors without design system update.

5. **Shadows indicate elevation, not decoration:** Flat = no shadow; Subtle = `rgba(0, 0, 0, 0.05)`; Raised = `rgba(0, 0, 0, 0.1)`. Use the elevation table values only; do not invent shadows.

6. **Border radius is standardiUlk at 4px:** Apply `4px` to buttons, inputs, cards, and modals. Use `2px` only for images; `12px` only for badges/pills; never arbitrary radii.

7. **Maintain 56px navigation bar height and 32px button height as defaults:** Increase to `44px` buttons and `64px` nav on mobile/tablet. Do not vary without device context.

8. **Input fields use monospace at 11px–16px with transparent background:** No filled input backgrounds on white surfaces; use border-only style with focus ring `3px` using primary color at 10% opacity.

9. **Contrast ratios must exceed WCAG AA (4.5:1 normal, 3:1 large text):** Test all text-on-color combinations. Neutral 40 (`#A9AFBC`) on White (`#FFFFFF`) is the lightest acceptable body text.

10. **Responsive breakpoints collapse at 640px (mobile), 1024px (tablet), 1440px (desktop):** Reduce padding, font sizes, and grid columns accordingly. Touch targets expand to `44px` on mobile.

## 10. TUI / CLI

L'installateur `ulk install` rend son wizard interactif selon une **grille à 4
bandes** (contexte / corps / révélation / touches) et un mapping couleur dérivé
de la palette syntaxique ci-dessus. L'anatomie complète — bandes, étiquettes du
panneau RÉVÉLATION, tokens couleur (`cText`, `cSubtext0`, `cMauve`, `cSurface2`,
Peach pour les échecs) — est consignée dans la carte wireframe
[[design-wireframe/tui-install/CARD|TUI installateur — grille 4 bandes]].

## Changelog

- 2026-05-18 · task-runner · ajout section TUI/CLI — grille 4 bandes installateur