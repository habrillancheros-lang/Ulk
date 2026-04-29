/**
 * ci-guard.ts — Orchestrateur Managed Agents pour CI Guard (54)
 *
 * Trigger : webhook check_suite.completed (GitHub Actions / Vercel function).
 * Analyse les logs CI, propose un patch, ouvre un draft PR via gh_pr_create (host-side).
 *
 * Usage (webhook handler) :
 *   POST /api/trigger-ci-guard
 *   Body: { suite_id, repo, branch, run_url, failed_jobs: [...] }
 *
 * Standalone :
 *   ANTHROPIC_API_KEY=sk-... RUN_URL=https://... node -r ts-node/register ci-guard.ts
 */

import * as fs          from "fs";
import * as path        from "path";
import { execFileSync } from "child_process";
import { runAgent }     from "../_shared/orchestrator-template.js";

const IDS_FILE = path.join(process.cwd(), ".ulk", "managed-agents", "ids.json");

function loadAgentId(name: string): string {
  if (!fs.existsSync(IDS_FILE)) throw new Error("ids.json introuvable");
  const ids = JSON.parse(fs.readFileSync(IDS_FILE, "utf8"));
  const id  = ids.agents?.[name];
  if (!id) throw new Error(`Agent "${name}" absent de ids.json`);
  return id;
}

// ── Webhook payload ───────────────────────────────────────────────────────────

export interface CIGuardPayload {
  suite_id?:    string;
  repo?:        string;
  branch?:      string;
  run_url?:     string;
  failed_jobs?: string[];
}

// ── Custom tool : gh_pr_create (host-side, token never in sandbox) ────────────

function handleGhPrCreate(
  input: Record<string, unknown>
): { success: boolean; url: string } {
  const title = String(input.title ?? "fix(ci): auto-fix CI failure");
  const body  = String(input.body ?? "");
  const base  = String(input.base ?? "main");

  try {
    const url = execFileSync(
      "gh",
      ["pr", "create", "--draft", "--title", title, "--body", body, "--base", base],
      { encoding: "utf8" }
    ).trim();
    return { success: true, url };
  } catch (err: unknown) {
    return { success: false, url: err instanceof Error ? err.message : String(err) };
  }
}

// ── Kickoff prompt ────────────────────────────────────────────────────────────

function buildKickoffPrompt(payload: CIGuardPayload): string {
  const { repo = "unknown", branch = "main", run_url = "", failed_jobs = [] } = payload;
  return `Tu es CI Guard. Un échec CI a été détecté.

Repo     : ${repo}
Branche  : ${branch}
Run URL  : ${run_url}
Jobs KO  : ${failed_jobs.join(", ") || "inconnus"}

Tâche :
1. Lire les fichiers de config CI (.github/workflows/, Dockerfile, package.json…)
2. Identifier la cause probable de l'échec (lint, test, build, deploy)
3. Proposer un patch minimal (Edit ou Write sur les fichiers concernés dans /mnt/repo/)
4. Appeler le custom tool gh_pr_create avec :
   - title: "fix(ci): <cause courte>"
   - body: description du diagnostic + patch appliqué + logs pertinents
   - base: "${branch}"

Ouvre toujours un draft PR — ne jamais merger directement.`;
}

// ── Main (standalone) ─────────────────────────────────────────────────────────

async function main(): Promise<void> {
  const agentId = loadAgentId("ci-guard");
  const payload: CIGuardPayload = {
    run_url:     process.env.RUN_URL,
    repo:        process.env.GITHUB_REPOSITORY,
    branch:      process.env.GITHUB_REF_NAME ?? "main",
    failed_jobs: process.env.FAILED_JOBS?.split(",") ?? [],
  };

  console.error(`[ci-guard] Agent: ${agentId} | Repo: ${payload.repo}`);

  const chunks: string[] = [];

  await runAgent({
    agentId,
    kickoffPrompt: buildKickoffPrompt(payload),
    onText: (t) => { process.stdout.write(t); chunks.push(t); },
    onCustomTool: async (name, input) => {
      if (name === "gh_pr_create") return handleGhPrCreate(input);
      throw new Error(`Unknown custom tool: ${name}`);
    },
  });

  const report = chunks.join("");
  if (report.trim()) {
    const outPath = path.join(
      process.cwd(), "docs", "audits",
      `ci-guard-${new Date().toISOString().slice(0, 10)}.md`
    );
    fs.mkdirSync(path.dirname(outPath), { recursive: true });
    fs.writeFileSync(outPath, report, "utf8");
    console.error(`[ci-guard] Rapport → ${outPath}`);
  }
}

// Export for use as webhook handler
export { buildKickoffPrompt, handleGhPrCreate };

main().catch((err) => { console.error("[ci-guard] Fatal:", err); process.exit(1); });
