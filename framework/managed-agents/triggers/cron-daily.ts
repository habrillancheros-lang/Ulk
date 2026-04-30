/**
 * cron-daily.ts — Trigger handler pour routine Managed Agents à déclenchement cron
 *
 * Adapté pour : Vercel Cron Functions / AWS Lambda + EventBridge
 * Déploiement recommandé : Vercel (vercel.json crons) ou AWS Lambda + cron schedule
 *
 * Usage :
 *   1. Copier ce fichier dans votre projet (ex: api/routines/cron-daily.ts)
 *   2. Remplacer AGENT_NAME, PROMPT, et CRON_SCHEDULE
 *   3. Déployer sur Vercel : `vercel deploy`
 *   4. Configurer vercel.json (voir section Configuration)
 *
 * Env vars requises :
 *   ANTHROPIC_API_KEY  — clé API Anthropic
 *   ULK_IDS_JSON       — contenu de .ulk/managed-agents/ids.json (base64 ou JSON string)
 */

// ── Configuration à adapter ───────────────────────────────────────────────────

const AGENT_NAME = "sargeras"; // nom dans ids.json
const PROMPT = `
Tu es Sargeras, l'agent d'audit ulk. Effectue un audit hebdomadaire du repo.
Repo : https://github.com/izo/Ulk
Branche : main
Output : docs/audits/sargeras-$(date +%Y-%m-%d).md
`.trim();

// vercel.json crons configuration (copier dans votre vercel.json) :
// {
//   "crons": [{ "path": "/api/routines/cron-daily", "schedule": "0 6 * * 1" }]
// }

// ── Types ─────────────────────────────────────────────────────────────────────

interface SSEEvent {
  type: string;
  text?: string;
  agent?: { id: string; status: string; session_id?: string };
}

interface IdsFile {
  agents: Record<string, string>;
}

// ── Helpers ───────────────────────────────────────────────────────────────────

function loadAgentId(name: string): string {
  const raw = process.env.ULK_IDS_JSON;
  if (!raw) throw new Error("ULK_IDS_JSON env var not set");
  const ids: IdsFile = JSON.parse(
    Buffer.isBuffer(raw) ? raw.toString() : raw.startsWith("{") ? raw : Buffer.from(raw, "base64").toString()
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

// ── Core ──────────────────────────────────────────────────────────────────────

async function runManagedAgent(agentId: string, prompt: string): Promise<string> {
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

  const chunks: string[] = [];
  for await (const event of streamSSE(response)) {
    if (event.type === "text_delta" && event.text) chunks.push(event.text);
    if (event.type === "agent.stop") break;
  }
  return chunks.join("");
}

// ── Handler Vercel / AWS Lambda ───────────────────────────────────────────────

// Vercel Edge / Node handler
export async function GET(): Promise<Response> {
  return handler();
}
export async function POST(): Promise<Response> {
  return handler();
}

async function handler(): Promise<Response> {
  const started = Date.now();
  try {
    const agentId = loadAgentId(AGENT_NAME);
    const output = await runManagedAgent(agentId, PROMPT);
    const elapsed = Date.now() - started;
    return Response.json({
      ok: true,
      agent: AGENT_NAME,
      elapsed,
      outputLength: output.length,
    });
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err);
    console.error("[cron-daily] error:", message);
    return Response.json({ ok: false, error: message }, { status: 500 });
  }
}

// AWS Lambda handler (alternative)
export async function lambdaHandler(): Promise<{ statusCode: number; body: string }> {
  try {
    const agentId = loadAgentId(AGENT_NAME);
    const output = await runManagedAgent(agentId, PROMPT);
    return { statusCode: 200, body: JSON.stringify({ ok: true, outputLength: output.length }) };
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err);
    return { statusCode: 500, body: JSON.stringify({ ok: false, error: message }) };
  }
}
