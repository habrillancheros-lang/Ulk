---
name: create-vitejs-app
description: Create a Vite.js app with Tailwind CSS v4 and shadcn/ui in the current directory. Default template: react-ts. Use when starting a frontend project without Next.js (SPA, tools, dashboards).
license: MIT
metadata:
  maintainer: izo
---

<objective>
Create a Vite.js project with Tailwind CSS v4 and shadcn/ui in the current directory, handling all edge cases intelligently.

Default template: `react-ts`. shadcn/ui only works with React templates (react, react-ts, react-swc, react-swc-ts).
</objective>

<context>
Directory contents: !`ls -la 2>/dev/null || echo "EMPTY"`
package.json exists: !`test -f package.json && cat package.json | head -5 || echo "NO"`
Vite config: !`ls vite.config.* 2>/dev/null || echo "NONE"`
</context>

<process>
1. **Determine template** — use `$ARGUMENTS` if provided, otherwise `react-ts`

2. **Analyze current directory**:
   - Has `package.json` with vite? → add Tailwind + shadcn only
   - Has `package.json` without vite? → add Vite + Tailwind + shadcn
   - Empty directory? → create fresh Vite project

3. **Create Vite project** (if needed):
   ```bash
   npm create vite@latest . -- --template <template>
   ```

4. **Install dependencies**:
   ```bash
   npm install
   ```

5. **Install Tailwind CSS v4**:
   ```bash
   npm install tailwindcss@latest @tailwindcss/vite@latest
   ```

6. **Install @types/node** (required for path aliases):
   ```bash
   npm install -D @types/node
   ```

7. **Configure TypeScript paths** — update `tsconfig.json` (and `tsconfig.app.json` if present):
   ```json
   {
     "compilerOptions": {
       "baseUrl": ".",
       "paths": { "@/*": ["./src/*"] }
     }
   }
   ```

8. **Configure Vite** — update `vite.config.ts`:
   ```typescript
   import path from "path";
   import tailwindcss from "@tailwindcss/vite";
   import react from "@vitejs/plugin-react";
   import { defineConfig } from "vite";

   export default defineConfig({
     plugins: [react(), tailwindcss()],
     resolve: { alias: { "@": path.resolve(__dirname, "./src") } },
   });
   ```

9. **Setup CSS** — replace `src/index.css`:
   ```css
   @import "tailwindcss";
   ```

10. **Initialize shadcn/ui** (React templates only):
    ```bash
    npx shadcn@latest init -y -b neutral
    ```

11. **Add base components**:
    ```bash
    npx shadcn@latest add button badge
    ```

12. **Replace `src/App.tsx`** with a clean landing page using only shadcn/ui `Button` and `Badge`, and Tailwind theme-aware classes:
    - Hero section with gradient background
    - Heading + subtitle + CTA buttons
    - Feature cards
    - Footer showing the tech stack

13. **Clean up** — delete unused default files (`src/App.css`, `src/assets/react.svg`)

14. **Verify**:
    ```bash
    npm run dev
    ```
    App should start without errors showing a clean landing page.
</process>

<edge_cases>
- **Non-React template**: skip shadcn/ui steps (Tailwind only)
- **Non-empty directory**: Vite supports this since Dec 2023 (no --force needed)
- **Existing vite.config**: MERGE plugins and alias, do not replace the whole file
- **JavaScript (not TypeScript)**: use `jsconfig.json` instead of `tsconfig.json`
- **Tailwind v4 + shadcn**: supported since Feb 2025 (uses OKLCH colors, `@theme inline`)
</edge_cases>

<success_criteria>
- `tailwindcss` and `@tailwindcss/vite` in package.json
- `tailwindcss()` plugin in vite.config
- Path alias `@` configured in tsconfig and vite.config
- `src/index.css` imports tailwindcss
- `components.json` present (shadcn config)
- `src/components/ui/button.tsx` and `badge.tsx` exist
- `npm run dev` runs without errors
- Landing page renders with gradient, heading, CTA buttons, and feature cards
</success_criteria>
