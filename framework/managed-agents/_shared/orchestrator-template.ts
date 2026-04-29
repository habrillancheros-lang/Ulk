/**
 * orchestrator-template.ts — Template d'orchestrateur Managed Agents ulk
 *
 * Patterns implémentés :
 *   Pattern 1 — Reconnect avec dedup (last_event_id)
 *   Pattern 5 — Terminaison propre (agent.stop + drain)
 *   Pattern 9 — Custom tool host-side (gh, git push)
 *
 * Usage :
 *   ANTHROPIC_API_KEY=sk-... AGENT_ID=agt_xxx ts-node orchestrator-template.ts
 *
 * Dépendances : @anthropic-ai/sdk (beta header: managed-agents-2026-04-01)
 */

import { execFileSync } from "child_process";
import Anthropic from "@anthropic-ai/sdk";

// ── Types (beta — non exportés par le SDK principal) ─────────────────────────

interface AgentStreamEvent {
  type: string;
  event_id?: string;
  agent?: { id: string; status: string; session_id?: string };
  custom_tool_use?: {
    id: string;
    name: string;
    input: Record<string, unknown>;
  };
  text?: string;
}

interface OrchestratorConfig {
  agentId: string;
  kickoffPrompt: string;
  maxReconnectAttempts?: number;
  onText?: (text: string) => void;
  onCustomTool?: (
    name: string,
    input: Record<string, unknown>
  ) => Promise<unknown>;
}

// ── Client ────────────────────────────────────────────────────────────────────

const client = new Anthropic({
  apiKey: process.env.ANTHROPIC_API_KEY,
  defaultHeaders: {
    "anthropic-beta": "managed-agents-2026-04-01",
  },
});

// ── Custom tool handlers (Pattern 9 — host-side, no shell injection) ──────────

function handleGitPush(
  input: Record<string, unknown>
): { success: boolean; output: string } {
  const branch = String(input.branch ?? "main");
  const args = ["push", "origin", branch];
  if (input.force) args.push("--force-with-lease"); // safer than --force
  try {
    const output = execFileSync("git", args, { encoding: "utf8" });
    return { success: true, output };
  } catch (err: unknown) {
    return { success: false, output: err instanceof Error ? err.message : String(err) };
  }
}

function handleGhPrCreate(
  input: Record<string, unknown>
): { success: boolean; url: string } {
  const title = String(input.title ?? "");
  const body  = String(input.body ?? "");
  const base  = String(input.base ?? "main");
  try {
    const url = execFileSync(
      "gh",
      ["pr", "create", "--title", title, "--body", body, "--base", base],
      { encoding: "utf8" }
    ).trim();
    return { success: true, url };
  } catch (err: unknown) {
    return { success: false, url: err instanceof Error ? err.message : String(err) };
  }
}

const CUSTOM_TOOL_HANDLERS: Record<
  string,
  (input: Record<string, unknown>) => unknown
> = {
  git_push:      handleGitPush,
  gh_pr_create:  handleGhPrCreate,
};

// ── Core orchestrator ─────────────────────────────────────────────────────────

// eslint-disable-next-line @typescript-eslint/no-explicit-any
type BetaClient = any;

export async function runAgent(config: OrchestratorConfig): Promise<void> {
  const {
    agentId,
    kickoffPrompt,
    maxReconnectAttempts = 3,
    onText = (t) => process.stdout.write(t),
    onCustomTool = async (name, input) => {
      const handler = CUSTOM_TOOL_HANDLERS[name];
      if (!handler) throw new Error(`Unknown custom tool: ${name}`);
      return handler(input);
    },
  } = config;

  let lastEventId: string | undefined;
  let sessionId: string | undefined;
  let attempts = 0;

  const beta = (client as BetaClient).beta;

  while (attempts <= maxReconnectAttempts) {
    try {
      const stream = sessionId
        ? beta.agents.sessions.stream(agentId, sessionId, { last_event_id: lastEventId })
        : beta.agents.sessions.create(agentId, { input: kickoffPrompt });

      for await (const event of stream as AsyncIterable<AgentStreamEvent>) {
        if (event.event_id) lastEventId = event.event_id;

        switch (event.type) {
          case "session.created":
            sessionId = event.agent?.session_id;
            break;

          case "text_delta":
            onText(event.text ?? "");
            break;

          case "agent.custom_tool_use":
            if (event.custom_tool_use) {
              const { id, name, input } = event.custom_tool_use;
              try {
                const result = await onCustomTool(name, input);
                await beta.agents.sessions.submitToolResult(agentId, sessionId!, {
                  tool_use_id: id,
                  output: JSON.stringify(result),
                });
              } catch (err) {
                await beta.agents.sessions.submitToolResult(agentId, sessionId!, {
                  tool_use_id: id,
                  error: err instanceof Error ? err.message : String(err),
                });
              }
            }
            break;

          case "agent.stop":
            console.error(`\n[orchestrator] Agent stopped`);
            return;
        }
      }
      return;
    } catch (err: unknown) {
      attempts++;
      if (attempts > maxReconnectAttempts) throw err;
      const delay = Math.min(1000 * 2 ** attempts, 30_000);
      console.error(`[orchestrator] Reconnect in ${delay}ms… (attempt ${attempts})`);
      await new Promise((r) => setTimeout(r, delay));
    }
  }
}

// ── CLI entry point ───────────────────────────────────────────────────────────

if (require.main === module) {
  const agentId = process.env.AGENT_ID;
  const prompt  = process.argv[2] ?? "Run your task.";
  if (!agentId) { console.error("AGENT_ID env var required"); process.exit(1); }
  runAgent({ agentId, kickoffPrompt: prompt }).catch((err) => {
    console.error("[orchestrator] Fatal:", err);
    process.exit(1);
  });
}
