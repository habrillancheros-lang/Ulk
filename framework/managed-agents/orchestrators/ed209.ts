/**
 * ed209.ts — Orchestrateur Managed Agents pour ED-209 (52)
 *
 * Audit de sécurité applicative exhaustif (10 axes, OWASP/CWE).
 * Lance l'agent cloud, récupère le rapport, l'écrit localement.
 *
 * Usage :
 *   ANTHROPIC_API_KEY=sk-... node -r ts-node/register ed209.ts [repo-path]
 *
 * Prérequis : .ulk/managed-agents/ids.json contient { agents: { ed209: "agt_xxx" } }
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

// ── Output collector ──────────────────────────────────────────────────────────

function buildOutputPath(): string {
  const ts  = new Date().toISOString().slice(0, 10);
  const dir = path.join(process.cwd(), "docs", "audits");
  fs.mkdirSync(dir, { recursive: true });
  return path.join(dir, `ed209-${ts}.md`);
}

// ── Kickoff prompt ────────────────────────────────────────────────────────────

function buildKickoffPrompt(repoPath: string): string {
  return `Tu es ED-209, un auditeur de sécurité applicative senior.

REPO : ${repoPath}
OUTPUT : /mnt/session/outputs/ed209-${new Date().toISOString().slice(0, 10)}.md

Effectue l'audit de sécurité exhaustif (10 axes : secrets, injection, auth, autorisation, dépendances, config serveur, RGPD, upload, rate limiting, logging).
Écris le rapport final dans /mnt/session/outputs/ed209-<date>.md.
Format : Markdown structuré avec criticité (CRITIQUE/HAUTE/MOYENNE/FAIBLE), preuves (fichier:ligne), CWE/OWASP, remédiation.`;
}

// ── Main ──────────────────────────────────────────────────────────────────────

async function main(): Promise<void> {
  const repoPath   = process.argv[2] ?? process.cwd();
  const outputPath = buildOutputPath();
  const agentId    = loadAgentId("ed209");

  console.error(`[ed209] Agent: ${agentId}`);
  console.error(`[ed209] Repo: ${repoPath}`);
  console.error(`[ed209] Output: ${outputPath}`);

  const chunks: string[] = [];

  await runAgent({
    agentId,
    kickoffPrompt: buildKickoffPrompt(repoPath),
    onText: (text) => {
      process.stdout.write(text);
      chunks.push(text);
    },
  });

  // Persist report locally (mirror of /mnt/session/outputs/)
  const report = chunks.join("");
  if (report.trim()) {
    fs.writeFileSync(outputPath, report, "utf8");
    console.error(`\n[ed209] Rapport écrit : ${outputPath}`);
  }
}

main().catch((err) => {
  console.error("[ed209] Fatal:", err);
  process.exit(1);
});
