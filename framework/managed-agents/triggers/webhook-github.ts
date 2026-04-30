/**
 * webhook-github.ts — Trigger handler pour routine Managed Agents sur événement GitHub
 *
 * Adapté pour : Vercel Functions / AWS Lambda + API Gateway
 * Déploiement recommandé : Vercel (api/routines/webhook-github.ts)
 *
 * Usage :
 *   1. Copier ce fichier dans votre projet (ex: api/routines/webhook-github.ts)
 *   2. Configurer AGENT_NAME, ALLOWED_EVENTS, buildPrompt()
 *   3. Déployer : `vercel deploy`
 *   4. Dans GitHub → Settings → Webhooks : URL = https://<domain>/api/routines/webhook-github
 *      Content-Type: application/json · Secret: valeur de GITHUB_WEBHOOK_SECRET
 *
 * Env vars requises :
 *   ANTHROPIC_API_KEY      — clé API Anthropic
 *   ULK_IDS_JSON           — contenu de .ulk/managed-agents/ids.json
 *   GITHUB_WEBHOOK_SECRET  — secret HMAC pour valider la signature GitHub
 */

import { createHmac, timingSafeEqual } from "node:crypto";

// ── Configuration à adapter ───────────────────────────────────────────────────

const AGENT_NAME = "ci-guard"; // nom dans ids.json

// Seuls ces événements déclenchent l'agent
const ALLOWED_EVENTS: Record<string, string[]> = {
  check_suite: ["completed"],
  check_run: ["completed"],
};

// Construire le prompt en fonction du payload GitHub
function buildPrompt(event: string, action: string, payload: GitHubPayload): string {
  const repo = payload.repository?.full_name ?? "unknown";
  const branch = payload.check_suite?.head_branch ?? payload.check_run?.check_suite?.head_branch ?? "unknown";
  const conclusion = payload.check_suite?.conclusion ?? payload.check_run?.conclusion ?? "unknown";

  if (conclusion !== "failure") return ""; // ne pas déclencher si succès

  return `
Tu es CI Guard, l'agent de correction automatique de CI ulk.
Un check a échoué sur ${repo} (branche: ${branch}).

Événement : ${event}.${action}
Conclusion : ${conclusion}
Check : ${payload.check_run?.name ?? "check_suite"}
URL : ${payload.check_run?.html_url ?? payload.check_suite?.url ?? ""}

Analyse les logs CI, identifie la cause, corrige et ouvre une PR de fix.
Branche de travail : claude/ci-fix-$(date +%Y-%m-%d-%H%M)
`.trim();
}

// ── Types ─────────────────────────────────────────────────────────────────────

interface GitHubPayload {
  action?: string;
  repository?: { full_name: string; default_branch: string };
  check_suite?: { head_branch: string; conclusion: string; url: string };
  check_run?: { name: string; conclusion: string; html_url: string; check_suite: { head_branch: string } };
}

interface SSEEvent {
  type: string;
  text?: string;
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

  for await (const event of streamSSE(response)) {
    if (event.type === "agent.stop") break;
  }
}

// ── Handler ───────────────────────────────────────────────────────────────────

export async function POST(request: Request): Promise<Response> {
  const body = await request.text();

  // Vérifier la signature GitHub
  const signature = request.headers.get("x-hub-signature-256");
  if (!verifyGitHubSignature(body, signature)) {
    return Response.json({ error: "Invalid signature" }, { status: 401 });
  }

  const event = request.headers.get("x-github-event") ?? "";
  let payload: GitHubPayload;
  try {
    payload = JSON.parse(body);
  } catch {
    return Response.json({ error: "Invalid JSON" }, { status: 400 });
  }

  const action = payload.action ?? "";

  // Filtrer les événements non pertinents
  const allowedActions = ALLOWED_EVENTS[event];
  if (!allowedActions || !allowedActions.includes(action)) {
    return Response.json({ ok: true, skipped: true, reason: `event ${event}.${action} not in allowlist` });
  }

  const prompt = buildPrompt(event, action, payload);
  if (!prompt) {
    return Response.json({ ok: true, skipped: true, reason: "prompt empty (non-failure conclusion)" });
  }

  // Déclencher l'agent en arrière-plan (ne pas attendre — Vercel timeout ~10s)
  const agentId = loadAgentId(AGENT_NAME);
  runManagedAgent(agentId, prompt).catch((err) =>
    console.error("[webhook-github] agent error:", err)
  );

  return Response.json({ ok: true, agent: AGENT_NAME, event: `${event}.${action}` });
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
  const payload: GitHubPayload = JSON.parse(event.body);
  const action = payload.action ?? "";

  const allowedActions = ALLOWED_EVENTS[ghEvent];
  if (!allowedActions?.includes(action)) {
    return { statusCode: 200, body: JSON.stringify({ ok: true, skipped: true }) };
  }

  const prompt = buildPrompt(ghEvent, action, payload);
  if (!prompt) {
    return { statusCode: 200, body: JSON.stringify({ ok: true, skipped: true }) };
  }

  try {
    const agentId = loadAgentId(AGENT_NAME);
    await runManagedAgent(agentId, prompt);
    return { statusCode: 200, body: JSON.stringify({ ok: true }) };
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err);
    return { statusCode: 500, body: JSON.stringify({ ok: false, error: message }) };
  }
}
