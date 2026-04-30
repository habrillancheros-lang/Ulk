// @ts-nocheck — template file, copy into a project with @types/node before use
/**
 * 2b3-daily.ts — Trigger cron quotidien pour 2b3 (08)
 *
 * Schedule : tous les jours à 18h UTC (0 18 * * *)
 * Agent    : 2b3 — checkpoint fin de session (git status, typecheck, scan, todo, commit, push)
 * Output   : docs/audits/2b3-<YYYY-MM-DD>.md + commit + push via custom tools host-side
 *
 * Déploiement Vercel :
 *   1. Copier dans api/routines/2b3-daily.ts
 *   2. Configurer les env vars (voir ci-dessous)
 *   3. Ajouter dans vercel.json (voir section Configuration)
 *   4. `vercel deploy`
 *
 * Déploiement AWS Lambda + EventBridge :
 *   - Handler : lambdaHandler
 *   - Schedule expression : cron(0 18 * * ? *)
 *
 * Env vars requises :
 *   ANTHROPIC_API_KEY  — clé API Anthropic
 *   ULK_IDS_JSON       — contenu de .ulk/managed-agents/ids.json (JSON ou base64)
 *   GH_TOKEN           — token GitHub (pour git push via custom tool, jamais exposé au sandbox)
 *
 * Env vars optionnelles :
 *   CHECKPOINT_BRANCH  — branche sur laquelle pusher (défaut: main)
 *   CHECKPOINT_REPO    — chemin local du repo cloné (défaut: /mnt/repo)
 *
 * Sécurité : GH_TOKEN n'est JAMAIS transmis à l'agent. Les opérations git sont
 *            exécutées côté host via les custom tools git_commit et git_push.
 */

// ── Configuration ─────────────────────────────────────────────────────────────

// Adapter : nom de l'agent dans .ulk/managed-agents/ids.json
const AGENT_NAME = "2b3";

// Adapter : branche cible pour le push
function getBranch(): string {
  return process.env.CHECKPOINT_BRANCH ?? "main";
}

// vercel.json crons configuration :
// {
//   "crons": [{ "path": "/api/routines/2b3-daily", "schedule": "0 18 * * *" }]
// }

// ── Types ─────────────────────────────────────────────────────────────────────

interface SSEEvent {
  type: string;
  text?: string;
  tool_use?: { id: string; name: string; input: Record<string, unknown> };
}

interface IdsFile {
  agents: Record<string, string>;
}

// ── Custom tools host-side ────────────────────────────────────────────────────
// git_commit et git_push s'exécutent sur la machine hôte — GH_TOKEN jamais dans le sandbox.

async function handleGitCommit(
  input: Record<string, unknown>
): Promise<{ success: boolean; hash: string }> {
  const { execFileSync } = await import("child_process");
  const message = String(input.message ?? "chore(2b3): checkpoint automatique");
  const files   = (input.files as string[]) ?? ["."];
  const repoDir = process.env.CHECKPOINT_REPO ?? process.cwd();

  try {
    execFileSync("git", ["add", ...files], { cwd: repoDir });
    execFileSync("git", ["commit", "-m", message], { cwd: repoDir });
    const hash = execFileSync("git", ["rev-parse", "--short", "HEAD"], {
      cwd: repoDir, encoding: "utf8"
    }).trim();
    return { success: true, hash };
  } catch (err: unknown) {
    return { success: false, hash: err instanceof Error ? err.message : String(err) };
  }
}

async function handleGitPush(
  input: Record<string, unknown>
): Promise<{ success: boolean; output: string }> {
  const { execFileSync } = await import("child_process");
  const branch  = String(input.branch ?? getBranch());
  const repoDir = process.env.CHECKPOINT_REPO ?? process.cwd();
  const ghToken = process.env.GH_TOKEN;

  // Injecter le token dans l'URL de remote si disponible
  const env = ghToken
    ? { ...process.env, GIT_ASKPASS: "echo", GIT_USERNAME: "x-access-token", GIT_PASSWORD: ghToken }
    : process.env;

  try {
    const output = execFileSync("git", ["push", "origin", branch], {
      cwd: repoDir, encoding: "utf8", env
    });
    return { success: true, output };
  } catch (err: unknown) {
    return { success: false, output: err instanceof Error ? err.message : String(err) };
  }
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
  const branch = getBranch();

  return `Tu es 2b3, la routine de checkpoint de fin de session. Date : ${date}.

Effectue le checkpoint quotidien :
1. git status + git diff HEAD — identifier les changements non committés
2. Typecheck / lint si package.json détecté (npm run typecheck || npm run lint)
3. Scan console.log, debugger, secrets hardcodés (grep -r)
4. Mise à jour docs/todo.md — cartes terminées → colonne Done (format Obsidian Kanban)
5. Commit via custom tool git_commit :
   - message : "chore(2b3): checkpoint ${date}"
   - files   : ["."] (tout les changements)
6. Push via custom tool git_push (branche : ${branch})

Rapport final dans docs/audits/2b3-${date}.md.

RÈGLES :
- Ne jamais utiliser git push directement — toujours passer par le custom tool git_push
- Ne jamais utiliser git commit directement — toujours passer par le custom tool git_commit
- Si rien à committer : écrire "Checkpoint ${date} — rien à committer" et terminer
- Ne pas modifier main directement sans passer par les custom tools`.trim();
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
  let pendingToolName: string | null          = null;
  let pendingToolInput: Record<string, unknown> = {};

  for await (const event of streamSSE(response)) {
    if (event.type === "text_delta" && (event as { text?: string }).text) {
      chunks.push((event as { text?: string }).text!);
    }

    if (event.type === "tool_use" && event.tool_use) {
      pendingToolName  = event.tool_use.name;
      pendingToolInput = event.tool_use.input;
    }

    if (event.type === "tool_use_complete") {
      if (pendingToolName === "git_commit") {
        const result = await handleGitCommit(pendingToolInput);
        console.log(`[2b3-daily] git_commit: ${result.success ? result.hash : "failed: " + result.hash}`);
      } else if (pendingToolName === "git_push") {
        const result = await handleGitPush(pendingToolInput);
        console.log(`[2b3-daily] git_push: ${result.success ? "ok" : "failed: " + result.output}`);
      }
      pendingToolName  = null;
      pendingToolInput = {};
    }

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
    console.log(`[2b3-daily] done in ${elapsed}ms — ${output.length} chars`);
    return Response.json({ ok: true, agent: AGENT_NAME, elapsed, outputLength: output.length });
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err);
    console.error("[2b3-daily] error:", message);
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
