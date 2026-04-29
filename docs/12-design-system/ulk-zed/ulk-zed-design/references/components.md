# Components — ulk-zed-orange

> Component spec sheet. Each entry: anatomy, variants, states, sizes, tokens, accessibility notes.

## Button

### Anatomy
`[icon? · label · arrow?]`

### Variants

| Variant | Background | Text | Border | Use case |
|---|---|---|---|---|
| `primary` | `--uz-accent` | `#FFFFFF` | `--uz-accent` | Main CTA — one per visual area |
| `secondary` | `transparent` | `--uz-text-1` | `1px solid --uz-border-strong` | Secondary action |
| `tertiary` | `transparent` | `--uz-accent` | none | Inline link with arrow `→` |
| `destructive` | `transparent` | `--uz-error` | `1px solid --uz-error` | Delete, remove |
| `ghost` | `transparent` | `--uz-text-2` | none | Toolbar icon buttons |

### Sizes

| Size | Height | Padding | Font size | Weight |
|---|---|---|---|---|
| `xs` | 24px | 0 8px | 12px | 500 |
| `sm` | 28px | 0 12px | 13px | 500 |
| `md` (default) | 32px | 0 14px | 14px | 500 |
| `lg` | 40px | 0 18px | 15px | 500 |

### States

- **Hover**: primary → `--uz-accent-hover`. Secondary → `bg: --uz-surface-2`. Tertiary → underline appears.
- **Active (pressed)**: scale `0.98` for 80ms.
- **Focus**: `outline: 2px solid var(--uz-accent); outline-offset: 2px;`.
- **Disabled**: `opacity: 0.4; cursor: not-allowed; pointer-events: none;`.

### Tokens
- `border-radius: 4px`
- `font-family: var(--uz-font-sans)`
- `letter-spacing: -0.005em`
- `gap: 6px` (between icon + label + arrow)
- `transition: var(--uz-motion-fast)` on `bg`, `border`, `color`

### Accessibility
- Min height 32px (44px on touch targets via `lg` size).
- Always include accessible label. Icon-only buttons need `aria-label`.

---

## Input

### Anatomy
`[leading-icon? · placeholder/value · trailing-action?]`

### Variants

| Variant | Description |
|---|---|
| `text` | Default single-line input |
| `search` | With leading magnifier SVG |
| `email`, `password`, `number` | Same shape, different `type` |
| `select` (dropdown) | Native `<select>` styled to match |
| `textarea` | Multi-line, min-height 80px |

### Sizes

| Size | Height | Padding | Font size |
|---|---|---|---|
| `sm` | 28px | 0 10px | 13px |
| `md` (default) | 36px | 0 12px | 14px |
| `lg` | 44px | 0 14px | 15px |

### Tokens
- `bg: var(--uz-surface-1)`
- `border: 1px solid var(--uz-border-strong)`
- `border-radius: 4px`
- `color: var(--uz-text-1)`
- `font-family: var(--uz-font-sans)`
- Placeholder: `var(--uz-text-4)`

### States
- **Focus**: `border-color: var(--uz-accent); box-shadow: 0 0 0 3px var(--uz-accent-soft);`
- **Error**: `border-color: var(--uz-error)`. Inline error message below in `--uz-error`, `font-size: 12px`.
- **Disabled**: `bg: var(--uz-surface-2); color: var(--uz-text-4); cursor: not-allowed;`

---

## Card

### Variants

#### `card.base`
Standalone block — feature, article, stat.
```css
background: var(--uz-surface-1);
border: 1px solid var(--uz-border);
border-radius: 6px;
padding: 16px;
```

#### `card.list-item`
Row in a stacked list — agents, files, history.
```css
background: var(--uz-surface-1);
border: 0;
border-bottom: 1px solid var(--uz-border);
border-radius: 0;
padding: 12px 16px;
display: grid;
grid-template-columns: auto 1fr auto;
gap: 12px;
```

Anatomy: `[avatar/number] [title + meta] [action]`

#### `card.feature`
With code snippet inline (for landing pages).
```css
background: var(--uz-surface-1);
border: 1px solid var(--uz-border);
border-radius: 6px;
padding: 24px;
display: grid;
grid-template-rows: auto auto auto;
gap: 12px;
```

Internal structure:
```
[mono caps label]
[heading-sized title]
[body description]
[code block surface-2 inset]
```

#### `card.stat`
Single KPI — value + label.
```css
background: var(--uz-surface-1);
border: 1px solid var(--uz-border);
border-radius: 6px;
padding: 16px;
```

Anatomy:
```
[mono caps label, text-3]
[display-md value, text-1]
[trend, body-sm, text-3 OR accent if delta]
```

---

## Tabs

### Underlined tabs (default)

```css
.uz-tabs { display: flex; gap: 24px; border-bottom: 1px solid var(--uz-border); }
.uz-tab {
  padding: 12px 0;
  font: 500 14px/1 var(--uz-font-sans);
  color: var(--uz-text-3);
  border-bottom: 2px solid transparent;
  margin-bottom: -1px; /* overlap parent border */
}
.uz-tab.is-active {
  color: var(--uz-text-1);
  border-bottom-color: var(--uz-accent);
}
.uz-tab:hover:not(.is-active) { color: var(--uz-text-2); }
```

### Pill tabs (for filters)

```css
.uz-pill-tab {
  padding: 6px 12px;
  border-radius: 4px;
  background: transparent;
  font: 500 13px/1 var(--uz-font-sans);
  color: var(--uz-text-3);
}
.uz-pill-tab.is-active {
  background: var(--uz-accent-soft);
  color: var(--uz-accent);
}
```

---

## Badge / Chip

### Sizes
- `sm`: padding `2px 6px`, font 11px
- `md`: padding `4px 8px`, font 12px

### Variants

| Variant | Background | Text | Use |
|---|---|---|---|
| `neutral` | `--uz-surface-2` | `--uz-text-3` | Default tag, metadata |
| `active` | `--uz-accent-soft` | `--uz-accent` | Active filter, current state |
| `success` | `rgba(21,128,61,0.08)` | `--uz-success` | Healthy, passing |
| `warning` | `rgba(180,83,9,0.08)` | `--uz-warning` | Stale, pending |
| `error` | `rgba(185,28,28,0.08)` | `--uz-error` | Failing, blocked |

All badges use Geist Mono caps tracked: `font: 500 11px/14px var(--uz-font-mono); letter-spacing: 0.05em; text-transform: uppercase; border-radius: 4px;`.

---

## Navigation

### Top nav

```
[logo] [nav-links MONO CAPS] ............ [search "/"] [Install →]
```

```css
.uz-nav {
  display: flex; align-items: center; justify-content: space-between;
  height: 56px; padding: 0 24px;
  background: var(--uz-surface-1);
  border-bottom: 1px solid var(--uz-border);
  position: sticky; top: 0; z-index: 10;
  backdrop-filter: none; /* explicitly disabled */
}
```

### Breadcrumbs

```
WORKSPACE / REGISTRY / AGENT-25-BRUCE
```

Mono caps tracked, separator `/`, last item is `--uz-text-1`, others `--uz-text-3`.

### Pagination

```
‹  1  2  3  4  5  …  7  ›
```

Each page is a 32x32px button. Active is `bg: var(--uz-accent-soft); color: var(--uz-accent); border: 1px solid var(--uz-accent-border);`. Others are `transparent` with hover `bg: var(--uz-surface-2)`.

---

## Feedback

### Alert / Inline notice

Anatomy: `[icon] [title bold] [body] [close x]`

```css
.uz-alert {
  display: grid;
  grid-template-columns: 20px 1fr auto;
  gap: 12px;
  padding: 12px 16px;
  border-radius: 6px;
  border: 1px solid;
  font: 400 14px/20px var(--uz-font-sans);
}
.uz-alert-info { border-color: var(--uz-accent-border); background: var(--uz-accent-soft); color: var(--uz-text-1); }
.uz-alert-success { border-color: rgba(21,128,61,.32); background: rgba(21,128,61,.08); color: var(--uz-text-1); }
.uz-alert-warning { border-color: rgba(180,83,9,.32); background: rgba(180,83,9,.08); color: var(--uz-text-1); }
.uz-alert-error { border-color: rgba(185,28,28,.32); background: rgba(185,28,28,.08); color: var(--uz-text-1); }
```

The icon inherits the variant color. The title is `font-weight: 600`.

### Toast

Same as alert but positioned `position: fixed; bottom: 24px; right: 24px; max-width: 360px; z-index: 100;` with a fade-in 200ms.

---

## Code block

### Inline `<code>`

```css
code {
  font: 400 0.92em/1.4 var(--uz-font-mono);
  background: var(--uz-surface-2);
  border: 1px solid var(--uz-border);
  border-radius: 4px;
  padding: 1px 5px;
  color: var(--uz-text-1);
}
```

### Block `<pre><code>`

```css
.uz-code-block {
  background: var(--uz-surface-2);
  border: 1px solid var(--uz-border);
  border-radius: 6px;
  padding: 16px;
  font: 400 13px/22px var(--uz-font-mono);
  overflow-x: auto;
}
.uz-code-block .line-number {
  display: inline-block;
  width: 32px;
  color: var(--uz-text-4);
  user-select: none;
}
.uz-code-block .comment { color: var(--uz-text-3); }
.uz-code-block .string  { color: var(--uz-accent); }
.uz-code-block .keyword { color: var(--uz-text-1); font-weight: 500; }
.uz-code-block .number  { color: var(--uz-text-2); }
.uz-code-block .function { color: var(--uz-text-1); }
```

A `[copy]` button appears on hover in the top-right (small, ghost variant, mono caps "COPY").

---

## Modal / Dialog

```css
.uz-modal-backdrop {
  position: fixed; inset: 0;
  background: rgba(10, 10, 10, 0.5);
  z-index: 50;
}
.uz-modal {
  background: var(--uz-surface-1);
  border: 1px solid var(--uz-border-strong);
  border-radius: 8px;
  padding: 24px;
  max-width: 480px;
  width: calc(100% - 48px);
  /* No box-shadow — depth via border + backdrop */
}
.uz-modal-title { font: 600 20px/26px var(--uz-font-sans); letter-spacing: -0.01em; margin-bottom: 8px; }
.uz-modal-body  { font: 400 15px/24px var(--uz-font-sans); color: var(--uz-text-2); margin-bottom: 24px; }
.uz-modal-actions { display: flex; gap: 8px; justify-content: flex-end; }
```

Open animation: 200ms fade + 4px translateY. Close: instant.

---

## Status indicator

A 8x8px circle:

```css
.uz-status-dot {
  width: 8px; height: 8px;
  border-radius: 9999px;
  display: inline-block;
}
.uz-status-active   { background: var(--uz-accent); }
.uz-status-idle     { background: var(--uz-text-4); }
.uz-status-success  { background: var(--uz-success); }
.uz-status-warning  { background: var(--uz-warning); }
.uz-status-error    { background: var(--uz-error); }
```

Use for table row status, agent state in sidebar, build status.
