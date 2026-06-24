---
name: nextjs-setup-better-auth
description: Add Better Auth with Email OTP authentication to a Next.js project. Creates auth instance, API route, sign-in page (two-step email+OTP), and account page. Requires Prisma and Resend.
license: MIT
metadata:
  maintainer: izo
---

<objective>
Add Better Auth to the current Next.js project with Email OTP authentication flow.

Creates a production-ready authentication system: Resend email delivery, sign-in page with shadcn/ui (two-step: email → OTP), and an account management page. Uses Prisma adapter for database integration.
</objective>

<context>
Project structure: !`ls -la`
Prisma schema: !`cat prisma/schema.prisma 2>/dev/null | head -40 || echo "No Prisma schema — run nextjs-add-prisma-db first"`
Existing auth: !`ls src/lib/auth* 2>/dev/null || ls lib/auth* 2>/dev/null || echo "No auth files"`
Path aliases: !`cat tsconfig.json | grep -A5 '"paths"'`
</context>

<process>
## Phase 1: Prerequisites Check

1. **Verify Prisma is configured**:
   - Check `prisma/schema.prisma` exists (if not: run `nextjs-add-prisma-db` first)
   - Identify Prisma client import path
   - Confirm `lib/prisma.ts` singleton exists

2. **Ask for Resend API key** — prompt user:
   > "I need your Resend API key for OTP emails. Get it from https://resend.com/api-keys"

## Phase 2: Installation

3. **Install dependencies**:
   ```bash
   pnpm add better-auth resend
   ```

4. **Install shadcn/ui components** needed for auth UI:
   ```bash
   pnpm dlx shadcn@latest add input label card button tabs input-otp
   ```

## Phase 3: Configuration

5. **Add environment variables** to `.env`:
   ```bash
   BETTER_AUTH_SECRET="$(openssl rand -base64 32)"
   BETTER_AUTH_URL="http://localhost:3000"
   RESEND_API_KEY="[user-provided]"
   RESEND_FROM_EMAIL="onboarding@resend.dev"
   ```

6. **Create auth instance** — `src/lib/auth.ts` (or `lib/auth.ts` without src/):
   ```typescript
   import { betterAuth } from "better-auth";
   import { prismaAdapter } from "better-auth/adapters/prisma";
   import { emailOTP } from "better-auth/plugins";
   import { prisma } from "./prisma";
   import { Resend } from "resend";

   const resend = new Resend(process.env.RESEND_API_KEY);

   export const auth = betterAuth({
     database: prismaAdapter(prisma, { provider: "postgresql" }),
     emailAndPassword: { enabled: false },
     plugins: [
       emailOTP({
         async sendVerificationOTP({ email, otp, type }) {
           await resend.emails.send({
             from: process.env.RESEND_FROM_EMAIL!,
             to: email,
             subject: type === "sign-in" ? "Your sign-in code" : "Verify your email",
             html: `<p>Your code: <strong>${otp}</strong></p><p>Expires in 5 minutes.</p>`,
           });
         },
         otpLength: 6,
         expiresIn: 300,
       }),
     ],
     secret: process.env.BETTER_AUTH_SECRET!,
     baseURL: process.env.BETTER_AUTH_URL!,
   });
   ```

7. **Generate Prisma schema** and migrate:
   ```bash
   npx @better-auth/cli generate --config src/lib/auth.ts
   npx prisma migrate dev --name add_better_auth
   npx prisma generate
   ```

8. **Create API route** — `app/api/auth/[...all]/route.ts`:
   ```typescript
   import { auth } from "@/lib/auth";
   import { toNextJsHandler } from "better-auth/next-js";

   export const { GET, POST } = toNextJsHandler(auth.handler);
   ```

9. **Create auth client** — `src/lib/auth-client.ts`:
   ```typescript
   import { createAuthClient } from "better-auth/react";
   import { emailOTPClient } from "better-auth/client/plugins";

   export const authClient = createAuthClient({
     baseURL: process.env.NEXT_PUBLIC_BETTER_AUTH_URL || "http://localhost:3000",
     plugins: [emailOTPClient()],
   });

   export const { signIn, signOut, useSession } = authClient;
   ```

## Phase 4: UI Implementation

10. **Create sign-in page** — `app/sign-in/page.tsx`:
    Two-step flow:
    - **Step 1**: Email input form → calls `authClient.emailOtp.sendVerificationOtp()`
    - **Step 2**: OTP input using `InputOTP` (6 slots) → auto-submits on complete via `onComplete`
    - Loading states with disabled button + spinner text
    - Error display with `text-destructive`
    - Redirect to `/account` on success

    Use only shadcn/ui components and theme colors (no hardcoded colors).

11. **Create account page** — `app/account/page.tsx`:
    - Server-side session check — redirect to `/sign-in` if no session
    - Display: user email, name
    - Sign-out button calling `authClient.signOut()`
    - Optional: name update form

## Phase 5: Integration & Testing

12. **Add sign-in link** to home page or navbar

13. **Test complete flow**:
    - Navigate to `/sign-in`
    - Enter email → receive OTP code
    - Enter OTP → verify → redirect to `/account`
    - Sign out → redirect to home
</process>

<constraints>
**UI RULES**:
- Only shadcn/ui components and theme colors
- Never hardcode colors (#000, blue-500, etc.) — use background, foreground, primary, muted, accent, destructive
- All styling via Tailwind with theme-aware classes

**FLEXIBILITY**:
- Check Prisma client location before importing (adapt path to project structure)
- `src/lib/auth.ts` if `src/` exists, `lib/auth.ts` otherwise
- Match existing path alias conventions
</constraints>

<success_criteria>
- Sign-in page renders with email input
- OTP email is sent via Resend on form submit
- OTP verification signs the user in
- Account page shows session data (email, name)
- Sign-out clears session and redirects
- No TypeScript or linting errors
</success_criteria>
