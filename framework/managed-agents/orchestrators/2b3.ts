/**
 * 2b3.ts — Orchestrateur Managed Agents pour 2b3 (08)
 *
 * Checkpoint quotidien automatisé (cron 18h).
 * Custom tools host-side : git_commit + git_push (token GitHub jamais en sandbox).
 *
 * Usage :
 *   ANTHROPIC_API_KEY=sk-... GH_TOKEN=ghp_xxx node -r ts-node/register 2b3.ts
 *
 * Trigger recommandé : cron GitHub Actions ou Vercel cron → POST /api/trigger-2b3
 */

import * as fs            from "fs";
import * as path          from "path";
import { execFileSync }   from "child_process";
import { runAgent }       from "../_shared/orchestrator-template.js";

const IDS_FILE = path.join(process.cwd(), ".ulk", "managed-agents", "ids.json");

function loadAgentId(name: string): string {
  if (!fs.existsSync(IDS_FILE)) throw new Error("ids.json introuvable");
  const ids = JSON.parse(fs.readFileSync(IDS_FILE, "utf8"));
  const id  = ids.agents?.[name];
  if (!id) throw new Error(`Agent "${name}" absent de ids.json`);
  return id;
}

// ── Custom tools host-side ────────────────────────────────────────────────────

function handleGitCommit(
  input: Record<string, unknown>
): { success: boolean; hash: string } {
  const message = String(input.message ?? "chore(2b3): checkpoint automatique");
  const files   = (input.files as string[]) ?? ["."];

  try {
    execFileSync("git", ["add", ...files]);
    execFileSync("git", ["commit", "-m", message]);
    const hash = execFileSync("git", ["rev-parse", "--short", "HEAD"], { encoding: "utf8" }).trim();
    return { success: true, hash };
  } catch (err: unknown) {
    return { success: false, hash: err instanceof Error ? err.message : String(err) };
  }
}

function handleGitPush(
  input: Record<string, unknown>
): { success: boolean; output: string } {
  const branch = String(input.branch ?? "main");
  try {
    const output = execFileSync("git", ["push", "origin", branch], { encoding: "utf8" });
    return { success: true, output };
  } catch (err: unknown) {
    return { success: false, output: err instanceof Error ? err.message : String(err) };
  }
}

// ── Kickoff prompt ────────────────────────────────────────────────────────────

function buildKickoffPrompt(): string {
  const date = new Date().toISOString().slice(0, 10);
  return `Tu es 2b3, la routine de fin de session. Date : ${date}.

Effectue le checkpoint quotidien sur le repo monté :
1. git status + git diff HEAD (scope)
2. Typecheck / lint si package.json détecté
3. Scan console.log, debugger, secrets hardcodés
4. Mise à jour docs/todo.md (tâches complétées → Done)
5. Commit via custom tool git_commit (message conventionnel)
6. Push via custom tool git_push (branche main)

Rapport final dans /mnt/session/outputs/2b3-${date}.md.
Ne jamais utiliser git push directement — toujours passer par le custom tool.`;
}

// ── Main ──────────────────────────────────────────────────────────────────────

async function main(): Promise<void> {
  const agentId    = loadAgentId("2b3");
  const outputPath = path.join(
    process.cwd(), "docs", "audits",
    `2b3-${new Date().toISOString().slice(0, 10)}.md`
  );

  console.error(`[2b3] Agent: ${agentId}`);

  const chunks: string[] = [];

  await runAgent({
    agentId,
    kickoffPrompt: buildKickoffPrompt(),
    onText: (t) => { process.stdout.write(t); chunks.push(t); },
    onCustomTool: async (name, input) => {
      if (name === "git_commit") return handleGitCommit(input);
      if (name === "git_push")   return handleGitPush(input);
      throw new Error(`Unknown custom tool: ${name}`);
    },
  });

  const report = chunks.join("");
  if (report.trim()) {
    fs.mkdirSync(path.dirname(outputPath), { recursive: true });
    fs.writeFileSync(outputPath, report, "utf8");
    console.error(`[2b3] Rapport → ${outputPath}`);
  }
}

main().catch((err) => { console.error("[2b3] Fatal:", err); process.exit(1); });
