// @ts-nocheck — template file, copy into a project with @types/node before use
/**
 * lovecraft-daily.ts — Trigger cron quotidien pour Lovecraft (47) en mode memory-capture
 *
 * Schedule : tous les jours à 8h UTC (0 8 * * *)
 * Agent    : lovecraft — capture mémoire MEMORY.md → docs/_memory/
 * Output   : docs/_memory/ (via custom tool memory_sync_write côté host)
 *
 * Déploiement Vercel :
 *   1. Copier dans api/routines/lovecraft-daily.ts
 *   2. Configurer les env vars (voir ci-dessous)
 *   3. Ajouter dans vercel.json (voir section Configuration)
 *   4. `vercel deploy`
 *
 * Déploiement AWS Lambda + EventBridge :
 *   - Handler : lambdaHandler
 *   - Schedule expression : cron(0 8 * * ? *)
 *
 * Env vars requises :
 *   ANTHROPIC_API_KEY   — clé API Anthropic
 *   ULK_IDS_JSON        — contenu de .ulk/managed-agents/ids.json (JSON ou base64)
 *   MEMORY_STORE_ID     — identifiant du Memory Store Anthropic (ms_xxx)
 *
 * Env vars optionnelles :
 *   LOVECRAFT_MEMORY_MD — contenu de MEMORY.md injecté directement (si pas accès au repo)
 *
 * Note : ce trigger utilise un custom tool host-side (memory_sync_write) pour écrire
 *        dans docs/_memory/ sans exposer les credentials filesystem au sandbox agent.
 */

// ── Configuration ─────────────────────────────────────────────────────────────

// Adapter : nom de l'agent dans .ulk/managed-agents/ids.json
const AGENT_NAME = "lovecraft";

// vercel.json crons configuration :
// {
//   "crons": [{ "path": "/api/routines/lovecraft-daily", "schedule": "0 8 * * *" }]
// }

// ── Types ─────────────────────────────────────────────────────────────────────

interface SSEEvent {
  type: string;
  text?: string;
  tool_use?: { id: string; name: string; input: Record<string, unknown> };
  tool_result?: { tool_use_id: string; content: string };
  agent?: { id: string; status: string };
}

interface IdsFile {
  agents: Record<string, string>;
}

interface MemoryFile {
  path: string;
  content: string;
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

// ── Custom tool host-side : memory_sync_write ─────────────────────────────────
// Reçoit la liste de fichiers à écrire dans docs/_memory/ et les persiste.
// En contexte Vercel/Lambda, adapter pour écrire dans le storage approprié
// (S3, Neon, R2…) plutôt que le filesystem local.

function handleMemorySyncWrite(
  input: Record<string, unknown>
): { success: boolean; files_written: number } {
  const files = (input.files as MemoryFile[]) ?? [];
  // Adapter : ici on log les fichiers reçus — dans un vrai déploiement, écrire vers
  // S3/R2/Neon ou pousser via l'API GitHub sur docs/_memory/
  let written = 0;
  for (const { path: filePath, content } of files) {
    // Validation basique : ne pas sortir du périmètre docs/_memory/
    if (filePath.includes("..") || filePath.startsWith("/")) continue;
    console.log(`[lovecraft-daily] memory_sync_write: ${filePath} (${content.length} chars)`);
    // TODO: adapter pour votre storage (ex: putObject S3, gh api contents PUT…)
    written++;
  }
  return { success: true, files_written: written };
}

// ── Prompt ────────────────────────────────────────────────────────────────────

function buildPrompt(): string {
  // Contenu de MEMORY.md injecté via env var, ou message par défaut
  const memoryMd = process.env.LOVECRAFT_MEMORY_MD ??
    "(MEMORY.md non injecté — vérifier la configuration du trigger)";

  return `Tu es Lovecraft en mode memory-capture.

MEMORY.md courant :
---
${memoryMd}
---

Tâche :
1. Analyse MEMORY.md et identifie toutes les entrées de mémoire
2. Classe chaque entrée dans la catégorie appropriée :
   - user      → préférences, habitudes, profil
   - feedback  → retours sur des outputs passés
   - project   → décisions, contexte, architecture
   - reference → ressources, références externes
3. Pour chaque entrée, crée ou met à jour le fichier correspondant dans /mnt/memory/{store}/
4. Quand tu as terminé, appelle le custom tool memory_sync_write avec la liste des fichiers à écrire dans docs/_memory/

Format des fichiers mémoire :
---
name: <nom-entrée>
description: <résumé 1 ligne>
type: user|feedback|project|reference
date: <YYYY-MM-DD>
---
<contenu Markdown>

SI MEMORY.md est vide ou absent : écrire "Rien à capturer — MEMORY.md vide" dans le log et terminer sans appeler memory_sync_write.`.trim();
}

// ── Core ──────────────────────────────────────────────────────────────────────

async function runManagedAgent(agentId: string, prompt: string): Promise<void> {
  const apiKey  = process.env.ANTHROPIC_API_KEY;
  const storeId = process.env.MEMORY_STORE_ID;
  if (!apiKey)  throw new Error("ANTHROPIC_API_KEY not set");
  if (!storeId) throw new Error("MEMORY_STORE_ID not set");

  const body: Record<string, unknown> = { input: prompt };
  // Adapter : injecter le Memory Store dans la config si l'API le supporte
  // body.memory_store_id = storeId;

  const response = await fetch(`https://api.anthropic.com/v1/agents/${agentId}/sessions`, {
    method: "POST",
    headers: {
      "x-api-key": apiKey,
      "anthropic-version": "2023-06-01",
      "anthropic-beta": "managed-agents-2026-04-01",
      "content-type": "application/json",
      "accept": "text/event-stream",
    },
    body: JSON.stringify(body),
  });

  if (!response.ok) {
    const err = await response.text();
    throw new Error(`API error ${response.status}: ${err}`);
  }

  let pendingToolUseId: string | null = null;
  let pendingToolName: string | null  = null;
  let pendingToolInput: Record<string, unknown> = {};

  for await (const event of streamSSE(response)) {
    if (event.type === "tool_use" && event.tool_use) {
      pendingToolUseId  = event.tool_use.id;
      pendingToolName   = event.tool_use.name;
      pendingToolInput  = event.tool_use.input;
    }

    if (event.type === "tool_use_complete" && pendingToolName === "memory_sync_write") {
      const result = handleMemorySyncWrite(pendingToolInput);
      console.log(`[lovecraft-daily] memory_sync_write: ${result.files_written} files written`);
      pendingToolUseId  = null;
      pendingToolName   = null;
      pendingToolInput  = {};
    }

    if (event.type === "agent.stop") break;
  }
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
    await runManagedAgent(agentId, buildPrompt());
    const elapsed = Date.now() - started;
    console.log(`[lovecraft-daily] done in ${elapsed}ms`);
    return Response.json({ ok: true, agent: AGENT_NAME, elapsed });
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err);
    console.error("[lovecraft-daily] error:", message);
    return Response.json({ ok: false, error: message }, { status: 500 });
  }
}

// AWS Lambda handler (alternative)
export async function lambdaHandler(): Promise<{ statusCode: number; body: string }> {
  try {
    const agentId = loadAgentId(AGENT_NAME);
    await runManagedAgent(agentId, buildPrompt());
    return { statusCode: 200, body: JSON.stringify({ ok: true }) };
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err);
    return { statusCode: 500, body: JSON.stringify({ ok: false, error: message }) };
  }
}
