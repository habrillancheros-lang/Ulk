# Tokens — ulk-zed-orange

> Single source of truth for all design tokens. Mirror these values exactly when integrating into a new platform.

## CSS Variables (paste-ready)

```css
:root {
  /* ── Colors — Light (default) ── */
  --uz-bg:             #FAFAFA;
  --uz-surface-1:      #FFFFFF;
  --uz-surface-2:      #F4F4F4;
  --uz-surface-3:      #EFEFEF;
  --uz-border:         #E8E8E8;
  --uz-border-strong:  #D4D4D4;
  --uz-text-1:         #0A0A0A;
  --uz-text-2:         #1F1F1F;
  --uz-text-3:         #525252;
  --uz-text-4:         #A3A3A3;

  /* ── Accent — orange (the only saturated color) ── */
  --uz-accent:         #FF6B1F;
  --uz-accent-hover:   #E85D14;
  --uz-accent-soft:    rgba(255, 107, 31, 0.08);
  --uz-accent-border:  rgba(255, 107, 31, 0.32);

  /* ── Status (use sparingly, only when functional) ── */
  --uz-success:        #15803D;
  --uz-warning:        #B45309;
  --uz-error:          #B91C1C;

  /* ── Typography ── */
  --uz-font-sans: 'Geist Sans', 'Geist', ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif;
  --uz-font-mono: 'Geist Mono', ui-monospace, SFMono-Regular, 'SF Mono', Menlo, Consolas, monospace;

  /* ── Type scale ── */
  --uz-display-xl: 56px;
  --uz-display-lg: 40px;
  --uz-display-md: 28px;
  --uz-heading:    20px;
  --uz-subheading: 16px;
  --uz-body:       15px;
  --uz-body-sm:    13px;
  --uz-caption:    12px;
  --uz-label:      11px;

  /* ── Line heights (matched to type scale) ── */
  --uz-lh-display-xl: 60px;
  --uz-lh-display-lg: 44px;
  --uz-lh-display-md: 32px;
  --uz-lh-heading:    26px;
  --uz-lh-subheading: 22px;
  --uz-lh-body:       24px;
  --uz-lh-body-sm:    20px;
  --uz-lh-caption:    16px;
  --uz-lh-label:      14px;

  /* ── Tracking (letter-spacing) ── */
  --uz-tracking-display-xl: -0.025em;
  --uz-tracking-display-lg: -0.02em;
  --uz-tracking-display-md: -0.015em;
  --uz-tracking-heading:    -0.01em;
  --uz-tracking-body:        0;
  --uz-tracking-mono-caps:   0.08em;

  /* ── Spacing — 4px base grid ── */
  --uz-space-2xs: 2px;
  --uz-space-xs:  4px;
  --uz-space-sm:  8px;
  --uz-space-md:  12px;
  --uz-space-lg:  16px;
  --uz-space-xl:  24px;
  --uz-space-2xl: 32px;
  --uz-space-3xl: 48px;
  --uz-space-4xl: 64px;
  --uz-space-5xl: 96px;

  /* ── Radii — sharp by default ── */
  --uz-radius-sm:   4px;
  --uz-radius-md:   6px;
  --uz-radius-lg:   8px;
  --uz-radius-pill: 9999px;

  /* ── Motion ── */
  --uz-motion-fast: 120ms cubic-bezier(0.2, 0, 0.2, 1);
  --uz-motion-base: 200ms cubic-bezier(0.2, 0, 0.2, 1);

  /* ── Focus ── */
  --uz-focus-ring:   2px solid var(--uz-accent);
  --uz-focus-offset: 2px;
}

[data-theme='dark'] {
  --uz-bg:            #0A0A0A;
  --uz-surface-1:     #141414;
  --uz-surface-2:     #1A1A1A;
  --uz-surface-3:     #222222;
  --uz-border:        #262626;
  --uz-border-strong: #404040;
  --uz-text-1:        #FAFAFA;
  --uz-text-2:        #E5E5E5;
  --uz-text-3:        #A3A3A3;
  --uz-text-4:        #525252;
  --uz-accent:        #FF7A35;
  --uz-accent-hover:  #FF8F4F;
  --uz-accent-soft:   rgba(255, 122, 53, 0.12);
  --uz-accent-border: rgba(255, 122, 53, 0.32);
  --uz-success:       #22C55E;
  --uz-warning:       #F59E0B;
  --uz-error:         #EF4444;
}

@media (prefers-reduced-motion: reduce) {
  *, *::before, *::after {
    animation-duration: 0.01ms !important;
    animation-iteration-count: 1 !important;
    transition-duration: 0.01ms !important;
    scroll-behavior: auto !important;
  }
}
```

## Color contrast (WCAG)

| Pair | Light ratio | Dark ratio | Pass |
|---|---|---|---|
| `text-1` on `bg` | 19.7 : 1 | 18.5 : 1 | AAA |
| `text-2` on `bg` | 16.1 : 1 | 14.2 : 1 | AAA |
| `text-3` on `bg` | 7.4 : 1 | 5.8 : 1 | AAA / AA |
| `text-4` on `bg` | 2.9 : 1 | 2.7 : 1 | Decorative only |
| `#FFF` on `accent` | 4.6 : 1 | 4.5 : 1 | AA Large |
| `accent` on `bg` | 4.5 : 1 | 4.6 : 1 | AA Large |

**Rules**:
- Body paragraphs use `text-2` minimum.
- `text-3` is fine for metadata, never for body.
- `text-4` is decorative — never load-bearing for content.
- White text on orange button is AA-Large only — keep button labels ≥ 14px and weight ≥ 500.

## Tailwind v4 / CSS-first equivalents

If you migrate to Tailwind v4, copy the same vars into `@theme` block:

```css
@theme {
  --color-bg: #FAFAFA;
  --color-surface-1: #FFFFFF;
  /* ... etc ... */
  --color-accent: #FF6B1F;

  --font-sans: 'Geist Sans', system-ui, sans-serif;
  --font-mono: 'Geist Mono', monospace;

  --radius-sm: 4px;
  --radius-md: 6px;
  --radius-lg: 8px;
}
```

Then use Tailwind's `bg-accent`, `text-text-1`, `rounded-sm` (which maps to 4px), etc.

## Geist font loading

### Via Google Fonts (zero infra)

```html
<link rel="preconnect" href="https://fonts.googleapis.com">
<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
<link href="https://fonts.googleapis.com/css2?family=Geist:wght@400;500;600;700&family=Geist+Mono:wght@400;500;600&display=swap" rel="stylesheet">
```

### Via @fontsource (npm, self-hosted, recommended for prod)

```bash
npm install @fontsource/geist-sans @fontsource/geist-mono
```

```js
// in your layout/entry
import '@fontsource/geist-sans/400.css';
import '@fontsource/geist-sans/500.css';
import '@fontsource/geist-sans/600.css';
import '@fontsource/geist-sans/700.css';
import '@fontsource/geist-mono/400.css';
import '@fontsource/geist-mono/500.css';
import '@fontsource/geist-mono/600.css';
```

### Via Vercel Font CDN (if hosted on Vercel)

```html
<link rel="stylesheet" href="https://fonts.cdnfonts.com/css/geist" />
```
