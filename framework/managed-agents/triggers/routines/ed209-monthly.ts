// @ts-nocheck — template file, copy into a project with @types/node before use
/**
 * ed209-monthly.ts — Trigger cron mensuel pour ED-209 (52)
 *
 * Schedule : 1er du mois à 3h UTC (0 3 1 * *)
 * Agent    : ed209 — audit sécurité applicative exhaustif (10 axes, OWASP/CWE)
 * Output   : docs/audits/ed209-<YYYY-MM-DD>.md
 *
 * Déploiement Vercel :
 *   1. Copier dans api/routines/ed209-monthly.ts
 *   2. Configurer les env vars (voir ci-dessous)
 *   3. Ajouter dans vercel.json (voir section Configuration)
 *   4. `vercel deploy`
 *
 * Déploiement AWS Lambda + EventBridge :
 *   - Handler : lambdaHandler
 *   - Schedule expression : cron(0 3 1 * ? *)
 *
 * Env vars requises :
 *   ANTHROPIC_API_KEY  — clé API Anthropic
 *   ULK_IDS_JSON       — contenu de .ulk/managed-agents/ids.json (JSON ou base64)
 *
 * Env vars optionnelles :
 *   ED209_REPO         — URL ou chemin du repo à auditer (défaut: GITHUB_REPOSITORY)
 *   ED209_BRANCH       — branche cible (défaut: main)
 *   ED209_SCOPE        — axes prioritaires à auditer, ex: "secrets,injection,auth" (défaut: all)
 */

// ── Configuration ─────────────────────────────────────────────────────────────

// Adapter : nom de l'agent dans .ulk/managed-agents/ids.json
const AGENT_NAME = "ed209";

// Adapter : repo à auditer
function getRepo(): string {
  return (
    process.env.ED209_REPO ??
    process.env.GITHUB_REPOSITORY ??
    "https://github.com/izo/Ulk" // ← adapter si nécessaire
  );
}

// Adapter : branche cible
function getBranch(): string {
  return process.env.ED209_BRANCH ?? "main";
}

// Adapter : axes de l'audit (all = les 10 axes complets)
function getScope(): string {
  return process.env.ED209_SCOPE ?? "all";
}

// vercel.json crons configuration :
// {
//   "crons": [{ "path": "/api/routines/ed209-monthly", "schedule": "0 3 1 * *" }]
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
  const scope  = getScope();

  const scopeNote = scope === "all"
    ? "Effectue l'audit de sécurité exhaustif — tous les 10 axes."
    : `Effectue l'audit de sécurité ciblé — axes prioritaires : ${scope}.`;

  return `Tu es ED-209, l'auditeur de sécurité applicative senior ulk.

REPO   : ${repo}
BRANCH : ${branch}
DATE   : ${date}
OUTPUT : docs/audits/ed209-${date}.md
SCOPE  : ${scope}

${scopeNote}

Axes à couvrir (selon le scope) :
1. Secrets & credentials exposés
2. Injection (SQL, commandes, templates)
3. Authentification & sessions
4. Contrôle d'accès & autorisations
5. Dépendances vulnérables (npm audit, pip check…)
6. Configuration serveur & headers HTTP
7. RGPD & données personnelles
8. Upload & traitement de fichiers
9. Rate limiting & DoS
10. Logging & gestion des erreurs (information leakage)

Format : Markdown structuré avec criticité (CRITIQUE/HAUTE/MOYENNE/FAIBLE),
preuves (fichier:ligne), référence CWE/OWASP, remédiation actionnable.

Écris le rapport dans docs/audits/ed209-${date}.md.

SI AUCUNE VULNÉRABILITÉ : écrire "Audit ${date} — aucune vulnérabilité détectée" et terminer.
LIMITES : ne pas modifier de code, ne pas ouvrir de PR — rapport uniquement.`.trim();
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
    console.log(`[ed209-monthly] done in ${elapsed}ms — ${output.length} chars`);
    return Response.json({ ok: true, agent: AGENT_NAME, elapsed, outputLength: output.length });
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err);
    console.error("[ed209-monthly] error:", message);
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
