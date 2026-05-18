---
name: ulk-zed-design
description: Design system for ulk — light-first, Geist Sans/Mono, single orange accent (#FF6B1F), sharp 4px radii, no shadows, editorial-technical density inspired by zed.dev. Use whenever you generate UI for the ulk site, dashboard, or any front-end that should match the ulk brand. Triggers on prompts mentioning ulk site, ulk frontend, ulk dashboard, design tokens for ulk, or "make this look like the ulk design system".
---

# ulk-zed-design

> "Un éditeur de code transposé en site doc. La page est un canvas blanc cassé, l'orange est le seul signal qui tape." — Stark (58)

## When to invoke

Use this skill whenever you need to generate, edit, or audit UI for the **ulk** project (open-source AI dev toolkit). Specifically:

- Editing files in `site/src/` (Astro)
- Generating new components for the ulk dashboard or registry
- Writing documentation pages that should match ulk's visual identity
- Auditing existing UI for compliance (no shadows, single accent, sharp radii)
- Producing screenshots, diagrams, or visual references for ulk

**Skip this skill** when working on third-party project UI, agent definition Markdown (which has no UI), or pure backend code.

## Philosophy (3 falsifiable principles)

### 1. Single saturated color — orange.
The system has **exactly one** saturated color: `#FF6B1F` (orange). Everything else lives in the neutral grayscale.
- ✅ Linear violates this with indigo + violet + cyan in feature pills.
- ✅ Vercel violates this with green + blue + purple gradients.
- The ulk system never does. If you find yourself wanting another saturated color, use a neutral text-3 or surface-2 instead.

### 2. No shadows. Depth via 1px border + surface change.
Cards stand out because their `surface_1` is 1px-bordered against the page's `bg`. Modals stand out because they sit on `surface_1` over a dim overlay. Never `box-shadow: 0 4px 12px rgba(0,0,0,.1)`.
- ✅ Apple/macOS violates this with cascading shadows on every elevation level.
- The ulk system uses `border-strong` for emphasized dividers and `surface_2` to nest hierarchies.

### 3. Typography is the decoration.
No 3D illustrations, no gradients, no glassmorphism, no decorative emoji. Hierarchies are built with type scale + weight + tracking + color contrast.
- ✅ Vercel violates this with animated gradient hero backgrounds.
- The ulk system relies on `Geist Sans` weight 400 → 600 + `Geist Mono` for technical labels.

## Anti-patterns (forbidden)

| ❌ Don't | ✅ Do instead |
|---|---|
| `border-radius: 12px` on a button | `border-radius: 4px` (sharp) |
| `box-shadow: 0 4px 12px rgba(0,0,0,0.1)` | `border: 1px solid var(--uz-border)` |
| `linear-gradient(135deg, #FF6B1F, #FFD700)` | Solid `var(--uz-accent)` |
| Multiple saturated colors per screen | Orange only + neutral grayscale |
| `font-family: 'Doto', monospace` (pixel font) | `font-family: var(--uz-font-mono)` (Geist Mono) |
| Pill buttons (`border-radius: 9999px`) | Sharp 4px buttons |
| Decorative emoji 🚀 in headings | Mono caps tracked label above |
| `transition: all 500ms ease-in-out` | `transition: ... 120ms cubic-bezier(0.2, 0, 0.2, 1)` |
| `backdrop-filter: blur(20px)` | Opaque `var(--uz-surface-1)` |
| `letter-spacing: 0.02em` on body text | `tracking: 0` on body, only mono caps gets tracking |

## Craft rules

### Layer hierarchy

| Layer | Background | Border | When to use |
|---|---|---|---|
| Page | `--uz-bg` | none | Default page background |
| Card / panel | `--uz-surface-1` | `1px solid --uz-border` | Standalone block (article, card) |
| Nested / sidebar | `--uz-surface-2` | `1px solid --uz-border` | Code block, sidebar, secondary zone |
| Deep nested | `--uz-surface-3` | `1px solid --uz-border` | Inset within surface-2 (rare) |

### Text hierarchy

| Token | Use case |
|---|---|
| `--uz-text-1` | Display, H1-H2, hero text |
| `--uz-text-2` | Body, paragraphs, primary UI |
| `--uz-text-3` | Metadata, captions, secondary labels, table cell secondary |
| `--uz-text-4` | Disabled, placeholders, timestamps, very tertiary |

**Rule**: Body paragraphs are `text-2`, not `text-1`. Reserve `text-1` for headings and emphasized inline text.

### Where the orange goes

| Element | Color |
|---|---|
| Hero H1 (homepage only) | `--uz-accent` |
| Primary CTA button (filled) | `bg: --uz-accent`, `color: white` |
| Links in body text | `--uz-accent` (no underline by default, underline on hover) |
| Focus ring | `2px solid --uz-accent` |
| Active tab/nav indicator | 2px bottom border `--uz-accent` |
| Active status dot | `--uz-accent` (8x8 px circle) |
| Selected row in a table | `bg: --uz-accent-soft` |
| Active filter chip | `bg: --uz-accent-soft`, `color: --uz-accent` |

**Rule**: At most ONE primary orange element per visual area. If you have a primary button, the H1 should be `text-1`. If you have an orange H1 (hero), the primary button below it can still be orange because they're hierarchically connected — but no third orange thing in the same viewport.

### Typography rules

```text
Display XL (56px/60px, -0.025em, weight 600)  → ONLY hero H1, ONLY in accent orange
Display LG (40px/44px, -0.02em, weight 600)   → Section heroes, in text-1
Display MD (28px/32px, -0.015em, weight 600)  → Page sections, modals
Heading    (20px/26px, -0.01em, weight 600)   → Card titles, list section heads
Subheading (16px/22px, weight 500)            → Sub-titles, button labels
Body       (15px/24px, weight 400)            → Paragraphs (line-height 1.6)
Body SM    (13px/20px, weight 400)            → Dense lists, table rows
Caption    (12px/16px, weight 400)            → Footnotes, timestamps
Label MONO (11px/14px, +0.08em, uppercase)    → Section indicators, axis labels
```

**Geist Mono is reserved for**: code blocks, mono caps tracked labels (LIKE THIS), technical metadata (versions, hashes, durations, file sizes), table column headers in technical tables.

**Geist Mono is forbidden for**: body paragraphs, CTAs, marketing copy, decorative use.

### Spacing rhythm

- 4px grid base. Use only `--uz-space-*` tokens.
- Inside a card: `padding: var(--uz-space-lg)` (16px).
- Between paragraphs: 16px (single body rhythm).
- Between sections of an editorial page: 96px.
- Between sections of a dense dashboard: 32-48px.
- Bento grid gap: 4px (yes, just 4) for hyper-dense layouts. 8px for breathable. Never 16+.

### Borders

- Decorative dividers: `1px solid var(--uz-border)` (very subtle).
- Intentional dividers (e.g. between header and content): `1px solid var(--uz-border-strong)`.
- Active/focus borders: `2px solid var(--uz-accent)` (rings) or `1px solid var(--uz-accent)` (highlighted).
- Never `border-style: dashed` or `dotted` — too playful.

### Motion

- Hover transitions: 120ms `cubic-bezier(0.2, 0, 0.2, 1)`.
- Modal/drawer open: 200ms.
- Never animate `box-shadow` (we don't use them).
- Animate `background-color`, `color`, `border-color`, `transform`, `opacity`.
- Always wrap in `@media (prefers-reduced-motion: reduce)` reset.

## Component patterns

### Button

```html
<!-- Primary (orange filled) -->
<button class="uz-btn uz-btn-primary">Install →</button>

<!-- Secondary (outline) -->
<button class="uz-btn uz-btn-secondary">Browse agents</button>

<!-- Tertiary (ghost link with arrow) -->
<a class="uz-btn uz-btn-tertiary">See more →</a>
```

```css
.uz-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 32px;
  padding: 0 14px;
  border-radius: 4px;
  font: 500 14px/1 var(--uz-font-sans);
  letter-spacing: -0.005em;
  cursor: pointer;
  transition: background-color 120ms cubic-bezier(0.2,0,0.2,1),
              border-color 120ms cubic-bezier(0.2,0,0.2,1);
}
.uz-btn-primary {
  background: var(--uz-accent);
  color: #FFFFFF;
  border: 1px solid var(--uz-accent);
}
.uz-btn-primary:hover { background: var(--uz-accent-hover); border-color: var(--uz-accent-hover); }
.uz-btn-secondary {
  background: transparent;
  color: var(--uz-text-1);
  border: 1px solid var(--uz-border-strong);
}
.uz-btn-secondary:hover { background: var(--uz-surface-2); }
.uz-btn-tertiary {
  background: transparent;
  color: var(--uz-accent);
  padding: 0;
  border: none;
  height: auto;
}
```

### Card

```html
<article class="uz-card">
  <span class="uz-label">REGISTRY</span>
  <h3 class="uz-card-title">80 agents available</h3>
  <p class="uz-card-body">From diagnostic to deployment. One toolkit.</p>
</article>
```

```css
.uz-card {
  background: var(--uz-surface-1);
  border: 1px solid var(--uz-border);
  border-radius: 6px;
  padding: 16px;
}
.uz-card-title {
  font: 600 20px/26px var(--uz-font-sans);
  letter-spacing: -0.01em;
  color: var(--uz-text-1);
  margin: 8px 0 4px;
}
.uz-card-body {
  font: 400 15px/24px var(--uz-font-sans);
  color: var(--uz-text-2);
}
```

### Mono caps tracked label

```html
<span class="uz-label">REGISTRY · v4.1.0</span>
```

```css
.uz-label {
  font: 500 11px/14px var(--uz-font-mono);
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--uz-text-3);
}
```

### Input

```css
.uz-input {
  height: 36px;
  padding: 0 12px;
  background: var(--uz-surface-1);
  border: 1px solid var(--uz-border-strong);
  border-radius: 4px;
  font: 400 14px/1 var(--uz-font-sans);
  color: var(--uz-text-1);
  transition: border-color 120ms, box-shadow 120ms;
}
.uz-input:focus {
  outline: none;
  border-color: var(--uz-accent);
  box-shadow: 0 0 0 3px var(--uz-accent-soft);
}
.uz-input::placeholder { color: var(--uz-text-4); }
```

### Top navigation

```html
<nav class="uz-nav">
  <a class="uz-nav-logo" href="/">ulk</a>
  <ul class="uz-nav-links">
    <li><a class="uz-nav-link" href="/agents">AGENTS</a></li>
    <li><a class="uz-nav-link" href="/docs">DOCS</a></li>
    <li><a class="uz-nav-link" href="/install">INSTALL</a></li>
    <li><a class="uz-nav-link" href="https://github.com/izo/ulk">GITHUB</a></li>
  </ul>
  <div class="uz-nav-actions">
    <input class="uz-input" placeholder="/" />
    <button class="uz-btn uz-btn-primary">Install →</button>
  </div>
</nav>
```

```css
.uz-nav {
  display: flex; align-items: center; justify-content: space-between;
  height: 56px; padding: 0 24px;
  background: var(--uz-surface-1);
  border-bottom: 1px solid var(--uz-border);
  position: sticky; top: 0; z-index: 10;
}
.uz-nav-logo {
  font: 600 18px/1 var(--uz-font-sans);
  letter-spacing: -0.02em;
  color: var(--uz-text-1);
}
.uz-nav-links { display: flex; gap: 24px; list-style: none; }
.uz-nav-link {
  font: 500 11px/1 var(--uz-font-mono);
  letter-spacing: 0.08em;
  color: var(--uz-text-3);
}
.uz-nav-link:hover { color: var(--uz-text-1); }
.uz-nav-link.is-active { color: var(--uz-accent); }
```

### Code block

```css
.uz-code {
  background: var(--uz-surface-2);
  border: 1px solid var(--uz-border);
  border-radius: 6px;
  padding: 16px;
  font: 400 13px/22px var(--uz-font-mono);
  color: var(--uz-text-2);
  overflow-x: auto;
}
.uz-code .comment { color: var(--uz-text-3); font-style: italic; }
.uz-code .string  { color: var(--uz-accent); }
.uz-code .keyword { color: var(--uz-text-1); font-weight: 500; }
```

## Hero stage (required pattern for landing pages)

Every public-facing landing page (homepage, install, agents index) must use the **editorial-dense hero stage**:

```
[mono caps label]                 v4.1.0 · MIT · macOS · Linux · Windows
[H1 in orange display-xl]         80 agents for Claude Code.
[subheadline body, max 60ch]      An open-source toolkit. From diagnostic
                                  to deployment. Orchestrated by Bruce.
[dual CTA]                        [Install →] [Browse agents]
[tiny mono caption]               git clone github.com/izo/ulk
```

Optional below the hero: 3 columns of pillars (NO cards — just text columns separated by 1px vertical dividers).

## Files in this skill

- `references/tokens.md` — every CSS variable with its computed value
- `references/components.md` — full component spec sheet (props, variants, states)
- `references/platform-mapping.md` — how to apply this design system on Astro / SwiftUI / React Native (since ulk is multi-platform)

## Verification checklist

Before committing UI work, verify:

- [ ] No `box-shadow` in any new CSS (grep your diff).
- [ ] No `linear-gradient` in any new CSS (grep your diff).
- [ ] Border-radius ≤ 8px everywhere except `--uz-radius-pill`.
- [ ] Only `--uz-accent` for accent — no other saturated colors.
- [ ] All text uses `var(--uz-text-N)` tokens (no hex hardcoded).
- [ ] All fonts via `--uz-font-sans` and `--uz-font-mono`.
- [ ] Body paragraphs use `text-2`, not `text-1`.
- [ ] Mono caps labels use Geist Mono + `letter-spacing: 0.08em` + `uppercase`.
- [ ] Light + dark both work (toggle `[data-theme="dark"]` on `<html>` in dev tools).
- [ ] `prefers-reduced-motion` is respected.
- [ ] Focus rings are visible on every interactive element.

## Source

- Design model: `docs/design-system/ulk-zed/design-model.yaml`
- Generated by: agent **Stark (58)** + skill **Hue**
- Date: 2026-04-25
- Reference: zed.dev visual analysis (light mode, IBM Plex Serif → translated to Geist Sans, blue accent → orange #FF6B1F)
