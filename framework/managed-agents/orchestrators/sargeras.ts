/**
 * sargeras.ts — Orchestrateur Managed Agents pour Sargeras (45)
 *
 * Audit omniscient 10 axes (architecture, qualité, sécurité, perf, design,
 * UX, cohérence, devops, docs, dette technique).
 * task_budget: 200 000 tokens (beta task-budgets-2026-03-13).
 *
 * Usage :
 *   ANTHROPIC_API_KEY=sk-... node -r ts-node/register sargeras.ts [repo-path]
 *
 * Prérequis : .ulk/managed-agents/ids.json contient { agents: { sargeras: "agt_xxx" } }
 */

import * as fs   from "fs";
import * as path from "path";
import { runAgent } from "../_shared/orchestrator-template.js";

// ── Config ────────────────────────────────────────────────────────────────────

const IDS_FILE = path.join(process.cwd(), ".ulk", "managed-agents", "ids.json");

function loadAgentId(name: string): string {
  if (!fs.existsSync(IDS_FILE)) {
    throw new Error(`ids.json introuvable — exécuter ./install.sh --with-managed-agents d'abord`);
  }
  const ids = JSON.parse(fs.readFileSync(IDS_FILE, "utf8"));
  const id  = ids.agents?.[name];
  if (!id) throw new Error(`Agent "${name}" absent de ids.json — vérifier le déploiement`);
  return id;
}

// ── Output ────────────────────────────────────────────────────────────────────

function buildOutputPath(): string {
  const ts  = new Date().toISOString().slice(0, 10);
  const dir = path.join(process.cwd(), "docs", "audits");
  fs.mkdirSync(dir, { recursive: true });
  return path.join(dir, `sargeras-${ts}.md`);
}

// ── Kickoff prompt ────────────────────────────────────────────────────────────

function buildKickoffPrompt(repoPath: string): string {
  const date = new Date().toISOString().slice(0, 10);
  return `Tu es Sargeras, un auditeur impitoyable.

REPO : ${repoPath}
OUTPUT : /mnt/session/outputs/sargeras-${date}.md
TASK_BUDGET : 200 000 tokens — priorise la profondeur sur la largeur.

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

Format : Markdown structuré, scores avec justification, verdict PRODUCTION-READY / NON-READY.
Écris le rapport final dans /mnt/session/outputs/sargeras-${date}.md.`;
}

// ── Main ──────────────────────────────────────────────────────────────────────

async function main(): Promise<void> {
  const repoPath   = process.argv[2] ?? process.cwd();
  const outputPath = buildOutputPath();
  const agentId    = loadAgentId("sargeras");

  console.error(`[sargeras] Agent: ${agentId}`);
  console.error(`[sargeras] Repo: ${repoPath}`);
  console.error(`[sargeras] Output: ${outputPath}`);
  console.error(`[sargeras] Task budget: 200 000 tokens`);

  const chunks: string[] = [];

  await runAgent({
    agentId,
    kickoffPrompt: buildKickoffPrompt(repoPath),
    onText: (text) => {
      process.stdout.write(text);
      chunks.push(text);
    },
  });

  const report = chunks.join("");
  if (report.trim()) {
    fs.writeFileSync(outputPath, report, "utf8");
    console.error(`\n[sargeras] Rapport écrit : ${outputPath}`);
  }
}

main().catch((err) => {
  console.error("[sargeras] Fatal:", err);
  process.exit(1);
});
