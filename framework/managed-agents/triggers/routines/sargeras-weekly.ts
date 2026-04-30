// @ts-nocheck — template file, copy into a project with @types/node before use
/**
 * sargeras-weekly.ts — Trigger cron hebdomadaire pour Sargeras (45)
 *
 * Schedule : lundi 9h UTC (0 9 * * 1)
 * Agent    : sargeras — audit omniscient 10 axes
 * Output   : docs/audits/sargeras-<YYYY-MM-DD>.md (via /mnt/session/outputs/)
 *
 * Déploiement Vercel :
 *   1. Copier dans api/routines/sargeras-weekly.ts
 *   2. Configurer les env vars (voir ci-dessous)
 *   3. Ajouter dans vercel.json (voir section Configuration)
 *   4. `vercel deploy`
 *
 * Déploiement AWS Lambda + EventBridge :
 *   - Handler : lambdaHandler
 *   - Schedule expression : cron(0 9 ? * MON *)
 *
 * Env vars requises :
 *   ANTHROPIC_API_KEY  — clé API Anthropic
 *   ULK_IDS_JSON       — contenu de .ulk/managed-agents/ids.json (JSON ou base64)
 *
 * Env vars optionnelles :
 *   SARGERAS_REPO      — URL ou chemin du repo à auditer (défaut: variable GITHUB_REPOSITORY)
 *   SARGERAS_BRANCH    — branche cible (défaut: main)
 */

// ── Configuration ─────────────────────────────────────────────────────────────

// Adapter : nom de l'agent dans .ulk/managed-agents/ids.json
const AGENT_NAME = "sargeras";

// Adapter : repo à auditer (remplace $SARGERAS_REPO ou GITHUB_REPOSITORY)
function getRepo(): string {
  return (
    process.env.SARGERAS_REPO ??
    process.env.GITHUB_REPOSITORY ??
    "https://github.com/izo/Ulk" // ← adapter si nécessaire
  );
}

// Adapter : branche cible
function getBranch(): string {
  return process.env.SARGERAS_BRANCH ?? "main";
}

// vercel.json crons configuration :
// {
//   "crons": [{ "path": "/api/routines/sargeras-weekly", "schedule": "0 9 * * 1" }]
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

// ── Prompt ────────────────────────────────────────────────────────────────────

function buildPrompt(): string {
  const date   = new Date().toISOString().slice(0, 10);
  const repo   = getRepo();
  const branch = getBranch();

  return `Tu es Sargeras, l'auditeur omniscient ulk.

REPO   : ${repo}
BRANCH : ${branch}
DATE   : ${date}
OUTPUT : docs/audits/sargeras-${date}.md

Effectue l'audit omniscient complet (10 axes) :
1. Architecture & Structure (score /10)
2. Qualité du Code (score /10)
3. Sécurité (score /10)
4. Performance (score /10)
5. Design System & UI (score /10, si applicable)
6. UX & Flows (score /10, si applicable)
7. Cohérence Fonctionnelle (score /10)
8. Infrastructure & DevOps (score /10)
9. Documentation (score /10)
10. Dette Technique (score /10)

TASK_BUDGET : 200 000 tokens — priorise la profondeur sur la largeur.
Format : Markdown structuré, scores avec justification, verdict PRODUCTION-READY / NON-READY.
Écris le rapport dans docs/audits/sargeras-${date}.md.

SI RIEN À SIGNALER : écrire "Audit ${date} — aucune régression détectée" dans le fichier et terminer.
LIMITES : ne pas modifier main directement, ne pas supprimer de fichiers.`.trim();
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
    const output  = await runManagedAgent(agentId, buildPrompt());
    const elapsed = Date.now() - started;
    console.log(`[sargeras-weekly] done in ${elapsed}ms — ${output.length} chars`);
    return Response.json({ ok: true, agent: AGENT_NAME, elapsed, outputLength: output.length });
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err);
    console.error("[sargeras-weekly] error:", message);
    return Response.json({ ok: false, error: message }, { status: 500 });
  }
}

// AWS Lambda handler (alternative)
export async function lambdaHandler(): Promise<{ statusCode: number; body: string }> {
  try {
    const agentId = loadAgentId(AGENT_NAME);
    const output  = await runManagedAgent(agentId, buildPrompt());
    return { statusCode: 200, body: JSON.stringify({ ok: true, outputLength: output.length }) };
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err);
    return { statusCode: 500, body: JSON.stringify({ ok: false, error: message }) };
  }
}
