// @ts-nocheck — template file, copy into a project with @types/node before use
/**
 * ci-guard-on-failure.ts — Trigger webhook GitHub pour CI Guard (54)
 *
 * Trigger    : webhook GitHub `check_suite.completed` avec `conclusion: failure`
 * Agent      : ci-guard — analyse les logs CI, propose un patch, ouvre un draft PR
 * Custom tool: gh_pr_create (host-side — GH_TOKEN jamais dans le sandbox)
 *
 * Déploiement Vercel :
 *   1. Copier dans api/routines/ci-guard-on-failure.ts
 *   2. Configurer les env vars (voir ci-dessous)
 *   3. `vercel deploy`
 *   4. Dans GitHub → Settings → Webhooks :
 *      - URL     : https://<domain>/api/routines/ci-guard-on-failure
 *      - Content-Type : application/json
 *      - Secret  : valeur de GITHUB_WEBHOOK_SECRET
 *      - Events  : "Check suites" (check_suite)
 *
 * Déploiement AWS Lambda + API Gateway :
 *   - Handler : lambdaHandler
 *   - Exposer via API Gateway HTTP endpoint
 *
 * Env vars requises :
 *   ANTHROPIC_API_KEY       — clé API Anthropic
 *   ULK_IDS_JSON            — contenu de .ulk/managed-agents/ids.json (JSON ou base64)
 *   GITHUB_WEBHOOK_SECRET   — secret HMAC pour valider la signature GitHub
 *   GH_TOKEN                — token GitHub pour la création de PR (jamais exposé au sandbox)
 *
 * Env vars optionnelles :
 *   CI_GUARD_BASE_BRANCH    — branche base des PR de fix (défaut: main)
 *   CI_GUARD_MAX_PRS_PER_DAY — garde-fou anti-spam (défaut: 3)
 */

import { createHmac, timingSafeEqual } from "node:crypto";

// ── Configuration ─────────────────────────────────────────────────────────────

// Adapter : nom de l'agent dans .ulk/managed-agents/ids.json
const AGENT_NAME = "ci-guard";

// Adapter : branche base pour les PR de fix
function getBaseBranch(): string {
  return process.env.CI_GUARD_BASE_BRANCH ?? "main";
}

// Adapter : max PR par jour (garde-fou anti-spam)
const MAX_PRS_PER_DAY = parseInt(process.env.CI_GUARD_MAX_PRS_PER_DAY ?? "3", 10);

// Compteur en mémoire (remplacer par Redis/KV pour un vrai déploiement multi-instance)
let prsOpenedToday = 0;
let lastResetDay   = new Date().toISOString().slice(0, 10);

function checkRateLimit(): boolean {
  const today = new Date().toISOString().slice(0, 10);
  if (today !== lastResetDay) { prsOpenedToday = 0; lastResetDay = today; }
  return prsOpenedToday < MAX_PRS_PER_DAY;
}

// ── Types ─────────────────────────────────────────────────────────────────────

interface GitHubPayload {
  action?: string;
  repository?: {
    full_name: string;
    default_branch: string;
    clone_url: string;
  };
  check_suite?: {
    id: number;
    head_branch: string;
    head_sha: string;
    conclusion: string | null;
    url: string;
    app?: { name: string };
  };
}

interface SSEEvent {
  type: string;
  text?: string;
  tool_use?: { id: string; name: string; input: Record<string, unknown> };
}

interface IdsFile {
  agents: Record<string, string>;
}

// ── Security ──────────────────────────────────────────────────────────────────

function verifyGitHubSignature(body: string, signatureHeader: string | null): boolean {
  const secret = process.env.GITHUB_WEBHOOK_SECRET;
  if (!secret) return false;
  if (!signatureHeader?.startsWith("sha256=")) return false;
  const expected = createHmac("sha256", secret).update(body).digest("hex");
  const received = signatureHeader.slice(7);
  if (expected.length !== received.length) return false;
  return timingSafeEqual(Buffer.from(expected, "hex"), Buffer.from(received, "hex"));
}

// ── Helpers ───────────────────────────────────────────────────────────────────

function loadAgentId(name: string): string {
  const raw = process.env.ULK_IDS_JSON;
  if (!raw) throw new Error("ULK_IDS_JSON env var not set");
  const ids: IdsFile = JSON.parse(
    raw.startsWith("{") ? raw : Buffer.from(raw, "base64").toString()
  );
  const id = ids.agents?.[name];
  if (!id) throw new Error(`Agent "${name}" not found in ids.json`);
  return id;
}

async function* streamSSE(response: Response): AsyncIterable<SSEEvent> {
  const reader = response.body?.getReader();
  if (!reader) return;
  const decoder = new TextDecoder();
  let buffer = "";
  while (true) {
    const { done, value } = await reader.read();
    if (done) break;
    buffer += decoder.decode(value, { stream: true });
    const lines = buffer.split("\n");
    buffer = lines.pop() ?? "";
    for (const line of lines) {
      if (!line.startsWith("data:")) continue;
      const payload = line.slice(5).trim();
      if (!payload || payload === "[DONE]") continue;
      try { yield JSON.parse(payload); } catch { /* skip malformed */ }
    }
  }
}

// ── Custom tool host-side : gh_pr_create ─────────────────────────────────────
// GH_TOKEN jamais transmis à l'agent — la création de PR se fait côté host.

async function handleGhPrCreate(
  input: Record<string, unknown>
): Promise<{ success: boolean; url: string }> {
  const { execFileSync } = await import("child_process");
  const title  = String(input.title ?? "fix(ci): auto-fix CI failure");
  const body   = String(input.body  ?? "");
  const base   = String(input.base  ?? getBaseBranch());

  // Vérifier le rate limit avant de créer la PR
  if (!checkRateLimit()) {
    return { success: false, url: `Rate limit atteint (${MAX_PRS_PER_DAY} PRs/jour)` };
  }

  try {
    const url = execFileSync(
      "gh",
      ["pr", "create", "--draft", "--title", title, "--body", body, "--base", base],
      { encoding: "utf8", env: { ...process.env } }
    ).trim();
    prsOpenedToday++;
    return { success: true, url };
  } catch (err: unknown) {
    return { success: false, url: err instanceof Error ? err.message : String(err) };
  }
}

// ── Prompt ────────────────────────────────────────────────────────────────────

function buildPrompt(payload: GitHubPayload): string {
  const repo       = payload.repository?.full_name ?? "unknown";
  const branch     = payload.check_suite?.head_branch ?? getBaseBranch();
  const sha        = payload.check_suite?.head_sha ?? "unknown";
  const suiteId    = payload.check_suite?.id ?? "unknown";
  const suiteUrl   = payload.check_suite?.url ?? "";
  const appName    = payload.check_suite?.app?.name ?? "GitHub Actions";
  const baseBranch = getBaseBranch();

  return `Tu es CI Guard. Un échec CI a été détecté.

Repo         : ${repo}
Branche      : ${branch}
SHA          : ${sha}
Suite ID     : ${suiteId}
Suite URL    : ${suiteUrl}
App CI       : ${appName}
Branche base : ${baseBranch}

Tâche :
1. Lire les fichiers de config CI (.github/workflows/, Dockerfile, package.json, tsconfig.json…)
2. Identifier la cause probable de l'échec (lint, typecheck, test, build, deploy)
3. Proposer un patch minimal — modifier uniquement les fichiers nécessaires
4. Appeler le custom tool gh_pr_create avec :
   - title : "fix(ci): <cause courte en moins de 60 chars>"
   - body  : diagnostic (## Diagnostic) + patch appliqué (## Changements) + logs pertinents (## Logs)
   - base  : "${baseBranch}"

RÈGLES ABSOLUES :
- Toujours ouvrir un DRAFT PR — ne jamais merger directement
- Une seule PR par événement
- Ne jamais force-push
- Branche de travail : claude/ci-fix-${sha.slice(0, 7)}
- Si l'échec n'est pas reproductible ou la cause inconnue : ouvrir la PR avec "[WIP] fix(ci): investigating failure on ${branch}"`.trim();
}

// ── Core ──────────────────────────────────────────────────────────────────────

async function runManagedAgent(agentId: string, prompt: string): Promise<void> {
  const apiKey = process.env.ANTHROPIC_API_KEY;
  if (!apiKey) throw new Error("ANTHROPIC_API_KEY not set");

  const response = await fetch(`https://api.anthropic.com/v1/agents/${agentId}/sessions`, {
    method: "POST",
    headers: {
      "x-api-key": apiKey,
      "anthropic-version": "2023-06-01",
      "anthropic-beta": "managed-agents-2026-04-01",
      "content-type": "application/json",
      "accept": "text/event-stream",
    },
    body: JSON.stringify({ input: prompt }),
  });

  if (!response.ok) {
    const err = await response.text();
    throw new Error(`API error ${response.status}: ${err}`);
  }

  let pendingToolName: string | null          = null;
  let pendingToolInput: Record<string, unknown> = {};

  for await (const event of streamSSE(response)) {
    if (event.type === "tool_use" && event.tool_use) {
      pendingToolName  = event.tool_use.name;
      pendingToolInput = event.tool_use.input;
    }

    if (event.type === "tool_use_complete" && pendingToolName === "gh_pr_create") {
      const result = await handleGhPrCreate(pendingToolInput);
      console.log(`[ci-guard-on-failure] gh_pr_create: ${result.success ? result.url : "failed: " + result.url}`);
      pendingToolName  = null;
      pendingToolInput = {};
    }

    if (event.type === "agent.stop") break;
  }
}

// ── Handler Vercel ────────────────────────────────────────────────────────────

export async function POST(request: Request): Promise<Response> {
  const body = await request.text();

  // Valider la signature GitHub
  const signature = request.headers.get("x-hub-signature-256");
  if (!verifyGitHubSignature(body, signature)) {
    return Response.json({ error: "Invalid signature" }, { status: 401 });
  }

  const event = request.headers.get("x-github-event") ?? "";

  // Filtrer : uniquement check_suite
  if (event !== "check_suite") {
    return Response.json({ ok: true, skipped: true, reason: `event "${event}" ignored` });
  }

  let payload: GitHubPayload;
  try {
    payload = JSON.parse(body);
  } catch {
    return Response.json({ error: "Invalid JSON" }, { status: 400 });
  }

  const action     = payload.action ?? "";
  const conclusion = payload.check_suite?.conclusion ?? null;

  // Filtrer : uniquement completed + failure
  if (action !== "completed") {
    return Response.json({ ok: true, skipped: true, reason: `action "${action}" ignored` });
  }
  if (conclusion !== "failure") {
    return Response.json({ ok: true, skipped: true, reason: `conclusion "${conclusion}" is not failure` });
  }

  // Vérifier le rate limit avant de déclencher
  if (!checkRateLimit()) {
    return Response.json({ ok: true, skipped: true, reason: `rate limit (${MAX_PRS_PER_DAY} PRs/jour)` });
  }

  const prompt  = buildPrompt(payload);
  const agentId = loadAgentId(AGENT_NAME);

  // Déclencher en arrière-plan (ne pas attendre — Vercel timeout ~10s)
  runManagedAgent(agentId, prompt).catch((err) =>
    console.error("[ci-guard-on-failure] agent error:", err)
  );

  return Response.json({
    ok: true,
    agent: AGENT_NAME,
    event: `check_suite.completed`,
    repo: payload.repository?.full_name,
    branch: payload.check_suite?.head_branch,
  });
}

// AWS Lambda handler (alternative)
export async function lambdaHandler(event: {
  headers: Record<string, string>;
  body: string;
}): Promise<{ statusCode: number; body: string }> {
  const signature = event.headers["x-hub-signature-256"] ?? null;
  if (!verifyGitHubSignature(event.body, signature)) {
    return { statusCode: 401, body: JSON.stringify({ error: "Invalid signature" }) };
  }

  const ghEvent = event.headers["x-github-event"] ?? "";
  if (ghEvent !== "check_suite") {
    return { statusCode: 200, body: JSON.stringify({ ok: true, skipped: true }) };
  }

  const payload: GitHubPayload = JSON.parse(event.body);
  if (payload.action !== "completed" || payload.check_suite?.conclusion !== "failure") {
    return { statusCode: 200, body: JSON.stringify({ ok: true, skipped: true }) };
  }

  try {
    const agentId = loadAgentId(AGENT_NAME);
    await runManagedAgent(agentId, buildPrompt(payload));
    return { statusCode: 200, body: JSON.stringify({ ok: true }) };
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err);
    return { statusCode: 500, body: JSON.stringify({ ok: false, error: message }) };
  }
}
