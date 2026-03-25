# CLAUDE.md

This file provides guidance to Claude Code when working in this repository.

## Project Overview

HEYA (Here You Art) - Professional cultural/artistic community platform for Belgium.

**Production:** https://hereyouart.com | Vercel cdg1 region | Root: `apps/web`

**Stack:** Next.js 16.1.6 (App Router + React 19.2.4) | TypeScript 5.9.3 | shadcn/ui + Tailwind CSS 4.x | PostgreSQL + Drizzle ORM 0.45.x | NextAuth.js v5 (beta.25) | next-intl 4.x (FR_be/NL_be/EN) | TipTap 3.x | Zod 4.x | highlight.io (@highlight-run/next)

**Runtime:** Node.js >= 22.0.0 | Bun >= 1.1.0 (packageManager: bun@1.3.8)

**Design source of truth:** Figma V2 UI Kit — `WNshBxMl5hjQvNmkOsUdEs` node `6156:16`
https://www.figma.com/design/WNshBxMl5hjQvNmkOsUdEs/Heya-App-V2--rework-?node-id=6156-16

**Design token checker:** `node .claude/scripts/check-design-tokens.js apps/web/src/ --fix`

## Design System — Figma V2 UI Kit (STRICT)

Pour les specs de design, consulte ./HEYA-DESIGN-SYSTEM.md

Sources: https://www.figma.com/design/WNshBxMl5hjQvNmkOsUdEs — Node `6156:16`

@https://www.figma.com/design/WNshBxMl5hjQvNmkOsUdEs/Heya-App-V2--rework-?node-id=6158-1482&m=dev
@https://www.figma.com/design/WNshBxMl5hjQvNmkOsUdEs/Heya-App-V2--rework-?node-id=6158-57&m=dev
@https://www.figma.com/design/WNshBxMl5hjQvNmkOsUdEs/Heya-App-V2--rework-?node-id=6158-69&m=dev
@https://www.figma.com/design/WNshBxMl5hjQvNmkOsUdEs/Heya-App-V2--rework-?node-id=6157-136&m=dev
@https://www.figma.com/design/WNshBxMl5hjQvNmkOsUdEs/Heya-App-V2--rework-?node-id=6157-303&m=dev
@https://www.figma.com/design/WNshBxMl5hjQvNmkOsUdEs/Heya-App-V2--rework-?node-id=6552-116&m=dev
@https://www.figma.com/design/WNshBxMl5hjQvNmkOsUdEs/Heya-App-V2--rework-?node-id=6158-1412&m=dev
@https://www.figma.com/design/WNshBxMl5hjQvNmkOsUdEs/Heya-App-V2--rework-?node-id=6573-8207&m=dev
@https://www.figma.com/design/WNshBxMl5hjQvNmkOsUdEs/Heya-App-V2--rework-?node-id=6573-7987&m=dev
@https://www.figma.com/design/WNshBxMl5hjQvNmkOsUdEs/Heya-App-V2--rework-?node-id=6576-3660&m=dev

@https://www.figma.com/design/WNshBxMl5hjQvNmkOsUdEs/Heya-App-V2--rework-?node-id=6524-862&m=dev

## Regles non negociables

Ce projet utilise **Tailwind CSS v4** et Shadcn/UI. Toute violation de ces règles rend le code inutilisable.

### JAMAIS

- Creer `tailwind.config.ts`, `tailwind.config.js`, `tailwind.config.mjs`
- Ecrire `@tailwind base`, `@tailwind components`, `@tailwind utilities`
- Ecrire `@layer utilities { }` ou `@layer components { }` pour du custom
- Utiliser `theme()` dans le CSS
- Utiliser `@apply` dans les fichiers composants (`.tsx`)
- Installer ou importer `tailwindcss-animate`
- Installer `postcss-import` ou `autoprefixer`
- Importer depuis `@radix-ui/react-*` (packages individuels)
- Utiliser `React.forwardRef`

### TOUJOURS

- Configurer le theme via `@theme` / `@theme inline` dans le CSS
- Utiliser `@import "tailwindcss"` comme point d'entree
- Utiliser `@utility mon-utilitaire { }` pour les classes custom
- Utiliser `var(--spacing-4)`, `var(--color-primary)` dans le CSS custom
- Utiliser `tw-animate-css` pour les animations
- Importer depuis `"radix-ui"` (package unifie)
- Passer `ref` comme prop directe (React 19)
- Specifier une couleur sur `border` (`border border-border`)
- Utiliser le suffixe `!` pour important (`bg-red-500!`, pas `!bg-red-500`)
- Utiliser la modifier syntax pour l'opacite (`bg-black/50`, pas `bg-opacity-50`)

> Detail des classes renommees v3->v4 : `docs/08-guides/tailwind-v4-migration.md`

---

## Resume pour le LLM

```
TAILWIND = v4.2+ -> @import "tailwindcss" . @theme inline . @utility . var() . OKLCH
TAILWIND != v3 -> tailwind.config . @tailwind . @layer . theme() . HSL . bg-gradient-to-*
SHADCN = new-york . radix-ui unifie . tw-animate-css . data-slot . sonner . OKLCH
REACT = 19 -> pas de forwardRef . ref comme prop
NEXT = 16+ App Router -> RSC par defaut . "use client" si interactivite
DRIZZLE = 0.45+ -> operators from 'drizzle-orm' . schema from '@heya/database'
ICONS = @iconify-json/fluent . ~icons/fluent/* (static) . @iconify/react (dynamic)
TESTS = Vitest (unit) . Playwright (e2e) . bun test:run . bun test:e2e
```

## Rules

- **CRITICAL**: Toutes les pages de `/hey` doivent etre conformes au design system Figma V2 : https://www.figma.com/design/WNshBxMl5hjQvNmkOsUdEs/Heya-App-V2--rework-?node-id=6156-16
- Documentation goes in `docs/` (Mintlify) -- mandatory
- **CRITICAL**: Import Drizzle operators directly from `drizzle-orm`, NEVER via re-exports from `@heya/database`
- **CRITICAL**: Use `@iconify-json/fluent` exclusively for icons. NEVER use lucide-react, lucide, tabler, heroicons, phosphor, or ANY other icon library. The `LucideIcon` type is banned -- use `IconComponent` from `@/types/icons`
- **CRITICAL**: `components/ui/` is RESERVED for shadcn/ui primitives ONLY. Custom composed components go in their domain subdirectory (`components/admin/`, `components/member/`, `components/heya/`, etc.)
- **CRITICAL**: All UI primitives MUST come from shadcn/ui. NEVER build a custom primitive when shadcn/ui provides one. Custom components MUST be compositions of shadcn/ui primitives, not raw HTML replacements
- **CRITICAL**: NEVER import `vaul`, `@radix-ui/*`, or any Radix primitive directly in application code. Always use the shadcn/ui wrapper from `components/ui/`. Note: `cmdk` has been removed -- `components/ui/command.tsx` is a custom implementation
- TypeScript strict mode, no `any` types (`@typescript-eslint/no-explicit-any: error`)
- ESLint max 75 warnings
- No Emojis
- Single quotes, no semicolons, trailing commas in multiline
- Unused vars prefixed with `_` are allowed
- Always filter deleted users: `ne(users.status, 'deleted')`
- Commits: `type(scope): message` (feat, fix, refactor, test, docs, chore)

## Critical Drizzle Import Pattern

Re-exporting operators causes Vercel serverless crash: `ReferenceError: and is not defined`.

```typescript
// CORRECT - operators directly from drizzle-orm
import { and, eq, sql, desc, isNull, ne } from 'drizzle-orm'
import { db, users, posts } from '@heya/database'
import type { SQL } from 'drizzle-orm'

// WRONG - causes production crashes (tree-shaking removes operators)
import { and, eq, db, users } from '@heya/database'
```

Historical: Incident MDR-266 (2026-01-09), fixed in commit d01b646e after refactoring 172 files.

## Critical Icon Pattern

Uses `unplugin-icons` for static imports and `@iconify/react` for dynamic icons.

```typescript
// Static import (preferred)
import CheckIcon from '~icons/fluent/checkmark-24-regular'

// Dynamic icon (when icon name is variable)
import { Icon } from '@iconify/react'
<Icon icon="fluent:checkmark-24-regular" />

// Brand/social icons (Instagram, LinkedIn, Facebook, etc.)
<Icon icon="simple-icons:instagram" />

// BANNED - causes dependency bloat and inconsistency
import { Check } from 'lucide-react'           // WRONG
import { IconCheck } from '@tabler/icons-react' // WRONG
```

**Naming:** `{name}-{size}-{variant}` - Size: 16/20/24/28/32/48 - Variant: regular/filled

**Browse:** https://icon-sets.iconify.design/fluent/

**Note:** `components.json` declares `iconLibrary: "none"`. If a component needs icons, add Fluent equivalents manually.

## Critical Component Pattern

Two layers:

```
components/ui/          <- shadcn/ui primitives ONLY (Radix-based, CLI-managed)
components/<domain>/    <- Composed components (admin/, member/, heya/, landing/, etc.)
```

```typescript
// CORRECT - compose from shadcn/ui primitives
import { Card, CardContent, CardHeader } from '@/components/ui/card'
import { Progress } from '@/components/ui/progress'

// WRONG - raw HTML when shadcn provides a primitive
<div className="progress-bar"><div style={{width: '50%'}} /></div>  // Use <Progress />
<div className="custom-modal">...</div>                              // Use <Dialog />

// WRONG - direct Radix import in application code
import * as Dialog from '@radix-ui/react-dialog'   // Use @/components/ui/dialog

// WRONG - business logic in components/ui/
// components/ui/festival-autocomplete.tsx  <- server action call = NOT a primitive
```

**Before creating a custom component:** Check if shadcn/ui provides it: https://ui.shadcn.com/docs/components

## Directory Structure

```
apps/web/src/              # Next.js 16 app
  app/                     # App Router (locale, admin, api routes)
  app/actions/             # 167 server action files (by domain)
  app/[locale]/(auth)/     # Login, register
  app/[locale]/(member)/hey/  # 19 member route sections
  app/[locale]/(public)/   # 17 public pages
  app/admin/               # 32 admin route sections
  app/api/                 # 188 API route handlers
  app/api/admin/           # Admin API (rate-limited)
  app/api/cron/            # Cron jobs
  components/              # React components (20 subdirectories)
  lib/                     # Utilities (40+ files)
  hooks/                   # 12 custom React hooks (see Available Hooks)
  i18n/                    # Internationalization config
  types/                   # TypeScript types
packages/database/         # @heya/database - Drizzle schema (28 files) + migrations
packages/shared/           # @heya/shared - Types + utilities
packages/plugins/          # @heya/plugins - Plugin system (19 plugins)
tools/                     # CLIs (ig-scraper, ig-analyzer, ig-export)
docs/                      # Mintlify documentation
```

## Development Commands

```bash
bun dev                      # Start dev server (port 3006)
bun build                    # All packages + app (Turborepo)
bun build:web-next           # Build web app only
bun build:packages           # Build packages only
bun lint                     # ESLint
bun lint:fix                 # Auto-fix
bun typecheck                # TypeScript check
bun test:run                 # Unit tests (Vitest)
bun test:coverage            # Unit tests with coverage
bun test:e2e                 # E2E tests (Playwright)
bun db:generate              # Generate migration from schema
bun db:migrate               # Apply migrations
bun db:push                  # Push schema (dev only)
bun clean                    # Clean all artifacts
```

## Key Patterns

### Server Actions with Auth Guards

Use `withAuth` (or `withValidatedMember`) instead of calling `auth()` directly. These wrappers handle auth errors and return `ActionResult<T>`.

```typescript
'use server'
import { withAuth, withValidatedMember } from '@/lib/auth-guards'
import type { ActionResult } from '@/lib/auth-guards'

export async function updateProfile(data: ProfileInput): Promise<ActionResult> {
  return withAuth(async (userId) => {
    const validated = profileSchema.parse(data)
    await db.update(users).set(validated).where(eq(users.id, userId))
    return { success: true }
  })
}
```

### Auth Guards (server components / admin actions)

```typescript
import { requireAuth, requireAdmin, requireModerator } from '@/lib/auth-guards'
const session = await requireAuth()    // Throws 'Unauthorized'
const session = await requireAdmin()   // Throws 'Forbidden' if not admin/owner_ceo
const session = await requireModerator() // Throws 'Forbidden' if not moderator+
```

### shadcn Form Pattern (required for accessibility)

`defaultValues` is REQUIRED -- omitting it causes "uncontrolled input" React warnings.

```typescript
const form = useForm<FormValues>({
  resolver: zodResolver(schema),
  defaultValues: { name: '', email: '' },   // REQUIRED -- never omit
})

return (
  <Form {...form}>
    <form onSubmit={form.handleSubmit(onSubmit)}>
      <FormField control={form.control} name="fieldName" render={({ field }) => (
        <FormItem>
          <FormLabel>Label</FormLabel>
          <FormControl><Input {...field} /></FormControl>
          <FormMessage />
        </FormItem>
      )} />
    </form>
  </Form>
)
```

### Logger Pattern (Pino)

Context object first, message string second.

```typescript
logger.error({ error, userId }, 'Failed to update profile')  // CORRECT
logger.error('Failed to update profile', error)               // WRONG
```

### Result<T> / ActionResult<T>

```typescript
// ActionResult<T> -- from @/lib/auth-guards, used with withAuth wrappers
// Shape: { success: true; data?: T } | { success: false; error: string }

// Result<T> -- from @/types/errors, richer with typed error codes
import { createSuccessResult, createErrorResult, GENERIC_ERRORS } from '@/types/errors'
```

### Feature Toggles

```typescript
import { getEnabledFeatures, requireFeature } from '@/lib/feature-gate'
const features = await getEnabledFeatures()  // In layout (React cache())
await requireFeature('feature_messaging')     // In page (calls notFound() if disabled)
```

### Available Hooks

Check before creating a new hook -- these 12 already exist:

| Hook | File | Purpose |
|------|------|---------|
| `useAuth` | `hooks/use-auth.ts` | Current user + session |
| `useAutoSave` | `hooks/use-auto-save.ts` | Debounced auto-save |
| `useFilterParams` | `hooks/use-filter-params.ts` | URL search params state |
| `useMobile` | `hooks/use-mobile.ts` | Mobile breakpoint detection |
| `useInfiniteScroll` | `hooks/use-infinite-scroll.ts` | Infinite scroll |
| `useAdminShortcuts` | `hooks/use-admin-shortcuts.ts` | Admin keyboard shortcuts |
| `useCookieConsent` | `hooks/use-cookie-consent.ts` | Cookie consent state |
| `useProfileEditor` | `hooks/use-profile-editor.ts` | Profile editing state |
| `useAdminColorTheme` | `hooks/use-admin-color-theme.ts` | Admin theme switcher |
| `useHaptics` | `hooks/use-haptics.ts` | Haptic feedback (mobile) |
| `useMessageNotifications` | `hooks/use-message-notifications.ts` | Message notification toasts |
| `usePresence` | `hooks/use-presence.ts` | Online presence tracking |

## Design System

### Theme Classes

| Theme | Scope | Font | Radius |
|-------|-------|------|--------|
| `.landing-theme` | Public pages | Google Sans Flex | 15px |
| `.admin-theme` | Admin panel | Google Sans Flex | 10px |
| `.member-theme` | Member dashboard | Google Sans Flex | 10px |

### HEYA Brand Colors (globals.css)

These CSS variables map to the Figma palette defined in the "Color Palette" section above.

| CSS Variable | Figma Token | Hex | Tailwind class |
|-------------|-------------|-----|----------------|
| `--heya-green` | color4 (teal) | `#184F51` | `text-[var(--heya-green)]` |
| `--heya-peach` | color3 (corail) | `#FA8073` | `bg-[var(--heya-peach)]` |
| `--heya-beige` | color1 (beige) | `#FBF9E3` | `bg-[var(--heya-beige)]` |
| `--heya-beige-warm` | degrade2-start | `#FCD9BA` | Gradient, hover states |
| `--heya-black` | color5 (noir) | `#171717` | Foreground text |
| `--primary` | = `--heya-green` | `#184F51` | Semantic alias (landing) |
| `--secondary` | = `--heya-peach` | `#FA8073` | Semantic alias (landing) |
| `--background` | = `--heya-beige` | `#FBF9E3` | Semantic alias (landing) |

**RULE**: In `.landing-theme` and `.member-theme`, use semantic aliases (`--primary`, `--secondary`, `--background`). NEVER hardcode hex values in components.

### Radius Convention

| Context | Class | Value | Source |
|---------|-------|-------|--------|
| Cards, buttons, dialogs (landing) | `rounded-[15px]` | 15px | Figma: all HEYA components |
| Inputs, badges, inner items (member) | `rounded-[10px]` | 10px | Member dashboard specific |
| `HeyaTag` / HEYA buttons | `rounded-[15px]` | 15px | Figma: Item/Button components |
| Avatar profil | `rounded-[15px]` | 15px | Figma: avatar component |
| Tab items | `rounded-[5px]` | 5px | Figma: Item Tabs |
| Pill / gradient bg | `rounded-[100px]` | 100px | Figma: degrade shapes |

### CSS Utilities (globals.css)

`.flex-center` `.text-muted-sm` `.flex-row-2` `.flex-row-3` `.flex-row-4` `.touch-target` `.bg-heya-gradient-dark` `.bg-heya-gradient-warm` `.scrollbar-hide` `.landing-card-padding` `.landing-card-min-h` `.gap-landing` `.rounded-landing` `.rounded-member`

### Spacing & Responsive

| Context | Class |
|---------|-------|
| Page wrapper | `space-y-6` |
| Card/section | `space-y-4` |
| Form fields | `space-y-2` |
| Grid layouts | `gap-4` |

Mobile-first: Base (<768px) -> `md:` (>=768px) -> `lg:` (>=1024px)

## Database Schema Workflow

```bash
# 1. Edit schema in packages/database/src/schema/<file>.ts
# 2. bun db:generate
# 3. bun db:migrate
# 4. bun --filter @heya/database build
```

Schema in `packages/database/src/schema/` (28 files): core, auth, profile-experience, profile-portfolio, profile-sharing, profile-social, profile-taxonomies, profile-user-attributes, jobs, social, messaging, content, cms-extended, admin, system, mobile, organization, editorial, instagram, equipment, media, moderation, hey, community, cv-analysis, enums, relations, index.

**GDPR**: Soft delete + anonymization, hard delete after 90 days. Monthly cleanup cron.

## Middleware

`apps/web/src/middleware.ts` handles:
- **i18n**: next-intl locale detection (skips `/api/*`, `/_next/*`, `/admin/*`)
- **Rate limiting**: `/api/admin/*` - Upload: 3/min, Mutations: 5/min, Reads: 10/min (Upstash Redis prod, in-memory dev)

## Locale Architecture (Two-Layer)

URL locales (`fr_be`, `nl_be`, `en`) differ from DB locales (`fr`, `nl`, `en`).

```typescript
import { toDbLocale, toAppLocale } from '@/i18n/config'
toDbLocale('fr_be')  // -> 'fr'   (before DB queries)
toAppLocale('fr')    // -> 'fr_be' (DB locale -> URL)
```

- Default URL locale: `fr_be` (no prefix due to `localePrefix: 'as-needed'`)
- Message files: `src/messages/fr_be.json`, `nl_be.json`, `en.json`

## Middleware

`apps/web/src/middleware.ts` handles: i18n locale detection, rate limiting (`/api/admin/*`), legacy redirect (`/@slug` -> `/hey/profile/{slug}`), bot blocking (`/hey/*`), Highlight.io tracing.

## Monitoring

> Detail : `docs/08-guides/monitoring.md`

`@highlight-run/next` - Session replay + error tracking. Env: `NEXT_PUBLIC_HIGHLIGHT_PROJECT_ID`, `HIGHLIGHT_SOURCEMAP_UPLOAD_API_KEY`.

## Figma MCP Integration -- HEYA V2 UI Kit

Kit Figma : https://www.figma.com/design/WNshBxMl5hjQvNmkOsUdEs/Heya-App-V2--rework-?node-id=6156-16
TODO implementation : `docs/02-tasks/uikit.md`

### Required Flow (do not skip)

1. Run `get_design_context` with `fileKey=WNshBxMl5hjQvNmkOsUdEs` and the target `nodeId`
2. Run `get_screenshot` for visual reference of the node being implemented
3. Adapt the React+Tailwind output to HEYA conventions (see rules below)
4. Validate final UI against Figma screenshot before marking complete

### Component Mapping -- Figma -> Code

| Figma Component | Code Component | File |
|----------------|---------------|------|
| Button XL/L/M/S | `HeyaButton` + shadcn `Button` | `components/heya/heya-button.tsx` |
| Button Add / Change | `ProfileAddButton` / `ProfileEditButton` | `components/heya/heya-button.tsx` |
| Item (tag/badge) | `HeyaTag` | `components/heya/heya-tag.tsx` |
| Item Tabs | `ProfileTabsV2` | `components/member/profile-tabs-v2.tsx` |
| avatar (bloc upload) | `ProfileAvatarV2` | `components/member/profile-avatar-v2.tsx` |
| social media (barre) | `ProfileSocialIconsBar` | `components/member/profile-social-icons-bar.tsx` |
| social media (display) | `ProfileSocialLinksDisplay` | `components/member/profile-social-links-display.tsx` |
| Progress | shadcn `Progress` | `components/ui/progress.tsx` |
| Dialog S/L | `HeyaDialogContent size="sm"/"lg"` | `components/heya/heya-dialog.tsx` |
| star / Stars | `StarRating` | `components/heya/star-rating.tsx` |
| Input S/M/L | `HeyaInput` | `components/heya/heya-input.tsx` |
| Combobox inline | `HeyaCombobox` | `components/heya/heya-combobox.tsx` |
| Form field + label | `HeyaFormField` / `HeyaFormSectionHeader` | `components/heya/heya-form-field.tsx` |
| Page header (member) | `PageHeader` / `SectionHeader` | `components/heya/heya-page-header.tsx` |
| Logo | `HeyaLogo` | `components/heya/heya-logo.tsx` |
| Search input | `HeyaSearchInput` | `components/heya/heya-search-input.tsx` |
| Search dialog | `HeyaSearchDialog` | `components/heya/heya-search-dialog.tsx` |
| Discover bar | `HeyaDiscoverBar` | `components/heya/heya-discover-bar.tsx` |
| Outline button | `HeyaOutlineButton` | `components/heya/heya-outline-button.tsx` |
| Member card | `MemberCard` | `components/heya/member-card.tsx` |
| Card variants | various | `components/heya/card-variants.tsx` |
| Emoji picker | `EmojiPicker` | `components/heya/emoji-picker.tsx` |

### Motion Utilities (`components/heya/motion/`)

`AnimateOnView`, `MotionProvider`, `PressScale`, `StaggerContainer`

### Implementation Rules

- Treat Figma MCP output as a REFERENCE, not final code. Always adapt to HEYA conventions
- Replace hardcoded hex colors with HEYA CSS variables (`--primary`, `--secondary`, etc.)
- Reuse existing components from `components/heya/` and `components/member/`
- Icons: ONLY `~icons/fluent/*` (static) or `@iconify/react` (dynamic/brand)
- Button sizing: `rounded-[15px]` + `font-extrabold` for HEYA-themed buttons
- Strive for 1:1 visual parity with Figma screenshots

### Asset Handling

- If Figma MCP returns a localhost source for an image/SVG, use that source directly
- Static assets go in `apps/web/public/`
- User-uploaded images use Vercel Blob (via `/api/upload/*` routes)

## Webpack & Icon Generation

`next.config.ts` includes `FluentIconResolvePlugin` that auto-generates Fluent icon components:
- `~icons/fluent/*` imports resolve to `src/generated/icons/fluent/`
- Output mode: `standalone` (Docker/Vercel ready)

## Testing

- **Unit** (Vitest): `vitest.config.ts` - jsdom, coverage 15% statements / 14% functions
- **E2E** (Playwright): Chromium, Firefox, WebKit, Mobile Chrome, Mobile Safari

### Design Validation Workflow

Before merging any UI changes to `/hey` routes:

1. Run `node .claude/scripts/check-design-tokens.js apps/web/src/ --fix` -- zero errors required
2. Visual diff: compare component against Figma screenshot (use `get_design_context`)
3. Check: no `lucide-react` imports (`grep -rn 'lucide-react' apps/web/src/`)
4. Check: no arbitrary hex colors (`grep -rn '#[0-9a-fA-F]\{6\}' apps/web/src/components/heya/`)
5. Check: all border-radius use explicit px values (`rounded-[5px]`, `rounded-[15px]`, `rounded-[100px]`)

The `check-design-tokens.js` script validates: hex/RGB colors against palette, forbidden icon imports, font-family usage, spacing multiples of 4px, border-radius values, and font sizes.

## Troubleshooting

- **`ReferenceError: and is not defined`** - Import Drizzle operators from `drizzle-orm` directly
- **Hydration mismatch** - Avoid user-specific content server-side without suspense boundaries
- **Avatars not displaying** - Check URL sanitization in auth.ts for Vercel Blob URLs
- **"Uncontrolled input" warning** - Add `defaultValues` to `useForm()`

## Extended Documentation

| Topic | File |
|-------|------|
| Tailwind v3->v4 class migration | `docs/08-guides/tailwind-v4-migration.md` |
| globals.css structure reference | `docs/08-guides/globals-css-reference.md` |
| Monitoring (highlight.io) setup | `docs/08-guides/monitoring.md` |
| Directory structure | Explore the repo -- `apps/web/src/` |
| PostCSS config | `postcss.config.mjs` (read directly) |
| Package versions | `apps/web/package.json` (read directly) |
| ESLint config | `eslint.config.mjs` (read directly) |
| Environment variables | `.env.example` (read directly) |

## License

Proprietary - All rights reserved 2025-2026 HEYA
