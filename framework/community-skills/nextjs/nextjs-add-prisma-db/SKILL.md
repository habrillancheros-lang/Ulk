---
name: nextjs-add-prisma-db
description: Add Prisma ORM with PostgreSQL to an existing Next.js project. Creates schema, migrations, singleton client, seed script, and API route. Use when adding a database to a Next.js project.
license: MIT
metadata:
  maintainer: izo
---

<objective>
Add Prisma to the current Next.js project with a production-ready database configuration.

Creates a complete database layer: schema, migrations, singleton client helper, seed script, and a verification API route. Designed for PostgreSQL (Neon or local).
</objective>

<context>
Project structure: !`ls -la`
Package manager: !`cat package.json | grep -A2 '"packageManager"' || cat package.json | grep '"pnpm"'`
Existing prisma: !`ls prisma/ 2>/dev/null || echo "No prisma folder yet"`
TypeScript config: !`cat tsconfig.json | head -30`
</context>

<process>
## Phase 1: Information Gathering

1. **Ask for table structure** — prompt user to describe ONE simple table to verify Prisma works:
   - Table name and purpose
   - Fields with types (String, Int, DateTime, Boolean)
   - Example: "Post table with id, title, content, published, createdAt"

2. **Inspect existing structure**:
   - Check if `src/` folder exists
   - Read `tsconfig.json` for path aliases
   - Identify where `lib/` folder should live

## Phase 2: Installation

3. **Install dependencies**:
   ```bash
   pnpm add prisma @prisma/client
   pnpm add -D tsx
   npx prisma init
   ```

4. **Update `prisma/schema.prisma`** — provider: `"postgresql"`

## Phase 3: Schema & Configuration

5. **Create schema** — add the user-defined table with:
   - `id String @id @default(cuid())`
   - User-specified fields
   - `createdAt DateTime @default(now())`
   - `updatedAt DateTime @updatedAt`

6. **Configure exclusions**:
   - Add generated folder to `.eslintignore`
   - Add generated folder to `tsconfig.json` exclude array

7. **Create Prisma singleton** — adapt path based on `src/` presence:
   ```typescript
   // lib/prisma.ts (or src/lib/prisma.ts)
   import { PrismaClient } from "@prisma/client";

   const globalForPrisma = globalThis as unknown as { prisma: PrismaClient | undefined };

   export const prisma = globalForPrisma.prisma ?? new PrismaClient();

   if (process.env.NODE_ENV !== "production") globalForPrisma.prisma = prisma;
   ```

8. **Create `prisma.config.ts`** at project root:
   ```typescript
   import path from "node:path";
   import { defineConfig } from "prisma/config";

   export default defineConfig({
     schema: path.join("prisma", "schema.prisma"),
     migrations: { seed: "tsx prisma/seed.ts" },
   });
   ```

## Phase 4: Data & Verification

9. **Create seed script** — `prisma/seed.ts` with 5-10 realistic records

10. **Run migrations**:
    ```bash
    npx prisma generate
    npx prisma migrate dev --name init
    npx prisma db seed
    ```

11. **Create verification API route** — `app/api/example/route.ts`:
    - GET endpoint fetching all records
    - POST endpoint creating a new record
    - Proper error handling (try/catch, typed responses)

12. **Add scripts** to `package.json`:
    ```json
    {
      "db:generate": "prisma generate",
      "db:push": "prisma db push",
      "db:migrate": "prisma migrate dev",
      "db:studio": "prisma studio",
      "db:seed": "prisma db seed"
    }
    ```

13. **Update CLAUDE.md** with database info and available `db:*` scripts
</process>

<constraints>
**FORBIDDEN — do not create**:
- User, Account, Session, VerificationToken tables (these belong to auth setup)
- More than ONE verification table (keep it minimal)
- uuid or auto-increment IDs — use `cuid()` only

**REQUIRED**:
- Adapt all paths to the existing project structure (check `src/` presence first)
- Configure generator output path correctly based on tsconfig aliases
- Seed data must use realistic values (not "test1", "test2")
</constraints>

<success_criteria>
- `pnpm db:generate` completes without errors
- `pnpm db:migrate` creates migration successfully
- `pnpm db:seed` populates database with realistic records
- API route returns data when called
- No TypeScript or ESLint errors in generated files
</success_criteria>
