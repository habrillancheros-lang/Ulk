---
name: nextjs-setup-project
description: Set up a complete Next.js 15 project with TypeScript, Tailwind CSS, shadcn/ui, TanStack Query, and dark/light theme. Use when starting a new Next.js App Router project from scratch.
license: MIT
metadata:
  maintainer: izo
---

<objective>
Setup a production-ready Next.js project in the current directory with TypeScript, Tailwind CSS, shadcn/ui, TanStack Query, and theme support.

Creates a Next.js 15 App Router project ready for feature development — no placeholder TODOs.
</objective>

<context>
Current directory: !`pwd`
Directory contents: !`ls -la`
Existing package.json: !`cat package.json 2>/dev/null | head -10 || echo "No package.json"`
</context>

<process>
## Phase 1: Project Initialization

1. **Create Next.js project**:
   ```bash
   npx create-next-app@latest . --typescript --tailwind --eslint --app --no-src-dir --import-alias "@/*" --yes
   ```

2. **Create source directory structure**:
   ```bash
   mkdir -p src/components src/lib src/features/landing
   ```

3. **Update tsconfig.json** — configure path aliases:
   ```json
   {
     "compilerOptions": {
       "baseUrl": ".",
       "paths": { "@/*": ["./src/*"] }
     }
   }
   ```

4. **Clean default files** — replace `app/page.tsx` with a simple placeholder

## Phase 2: Core Libraries

5. **Install TanStack Query and next-themes**:
   ```bash
   pnpm add @tanstack/react-query next-themes
   ```

6. **Create providers** — `app/providers.tsx`:
   ```typescript
   "use client";

   import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
   import { ThemeProvider } from "next-themes";
   import { useState } from "react";

   export function Providers({ children }: { children: React.ReactNode }) {
     const [queryClient] = useState(
       () => new QueryClient({ defaultOptions: { queries: { staleTime: 60 * 1000 } } })
     );
     return (
       <QueryClientProvider client={queryClient}>
         <ThemeProvider attribute="class" defaultTheme="system" enableSystem>
           {children}
         </ThemeProvider>
       </QueryClientProvider>
     );
   }
   ```

7. **Wrap layout with providers** — update `app/layout.tsx`

## Phase 3: UI Components

8. **Initialize shadcn/ui**:
   ```bash
   pnpm dlx shadcn@latest init
   ```
   Configure paths: components `@/components`, utils `@/lib/utils`

9. **Install base components**:
   ```bash
   pnpm dlx shadcn@latest add button input card
   ```

10. **Create theme toggle** — `src/components/theme-toggle.tsx`:
    - Use `useTheme` from next-themes
    - Handle mounted state for hydration
    - Toggle between dark and light modes

## Phase 4: Landing Page

11. **Create a basic landing page** — `app/page.tsx` with:
    - Header with navigation links and theme toggle
    - Hero section with headline, description, and CTA buttons
    - Feature cards section
    - Footer

    Use only shadcn/ui components (`Button`, `Badge`, etc.) and Tailwind classes.

## Phase 5: Quality & Documentation

12. **Add quality scripts** to `package.json`:
    ```json
    {
      "scripts": {
        "lint": "eslint .",
        "ts": "tsc --noEmit"
      }
    }
    ```

13. **Run quality checks**:
    ```bash
    pnpm lint
    pnpm ts
    ```
    Fix any errors before completing.

14. **Create CLAUDE.md** with:
    - Stack overview (Next.js 15 App Router, TanStack Query, shadcn/ui, next-themes)
    - Directory structure explanation
    - Available scripts
</process>

<constraints>
- Use pnpm unless the project already uses a different package manager
- Never hardcode colors — use Tailwind theme variables (background, foreground, primary, muted, etc.)
- No custom CSS beyond Tailwind utilities
- All components must pass `pnpm ts` (no TypeScript errors)
</constraints>

<success_criteria>
- `pnpm dev` starts without errors
- `pnpm lint` passes
- `pnpm ts` passes (no TypeScript errors)
- Landing page renders with header, hero, feature cards, footer
- Theme toggle switches between dark/light mode
- TanStack Query provider is wired in `app/providers.tsx`
- CLAUDE.md contains complete stack documentation
</success_criteria>
