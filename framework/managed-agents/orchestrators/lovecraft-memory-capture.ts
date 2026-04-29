/**
 * lovecraft-memory-capture.ts — Orchestrateur Managed Agents pour Lovecraft (47)
 *
 * Mode : memory-capture — lit MEMORY.md du repo, écrit dans /mnt/memory/<store>/,
 * puis sync inverse vers docs/_memory/ via le custom tool memory_sync_write.
 *
 * Usage :
 *   ANTHROPIC_API_KEY=sk-... MEMORY_STORE_ID=ms_xxx node -r ts-node/register lovecraft-memory-capture.ts
 *
 * Prérequis : .ulk/managed-agents/ids.json contient { agents: { lovecraft: "agt_xxx" } }
 */

import * as fs   from "fs";
import * as path from "path";
import { runAgent } from "../_shared/orchestrator-template.js";

const IDS_FILE = path.join(process.cwd(), ".ulk", "managed-agents", "ids.json");

function loadAgentId(name: string): string {
  if (!fs.existsSync(IDS_FILE)) {
    throw new Error(`ids.json introuvable — ./install.sh --with-managed-agents requis`);
  }
  const ids = JSON.parse(fs.readFileSync(IDS_FILE, "utf8"));
  const id  = ids.agents?.[name];
  if (!id) throw new Error(`Agent "${name}" absent de ids.json`);
  return id;
}

// ── Custom tool : écrit les fichiers memory vers docs/_memory/ (host-side) ───

function handleMemorySyncWrite(
  input: Record<string, unknown>
): { success: boolean; files_written: number } {
  const files = input.files as Array<{ path: string; content: string }> ?? [];
  const baseDir = path.join(process.cwd(), "docs", "_memory");
  let written = 0;

  for (const { path: relPath, content } of files) {
    // Validate path stays within docs/_memory/
    const absPath = path.resolve(baseDir, relPath);
    if (!absPath.startsWith(baseDir)) continue; // block path traversal

    fs.mkdirSync(path.dirname(absPath), { recursive: true });
    fs.writeFileSync(absPath, content, "utf8");
    written++;
  }

  return { success: true, files_written: written };
}

// ── Read MEMORY.md to inject as context ──────────────────────────────────────

function readMemoryMd(): string {
  const p = path.join(process.cwd(), "MEMORY.md");
  return fs.existsSync(p) ? fs.readFileSync(p, "utf8") : "(MEMORY.md absent — créer le fichier d'abord)";
}

// ── Kickoff prompt ────────────────────────────────────────────────────────────

function buildKickoffPrompt(): string {
  const memory = readMemoryMd();
  return `Tu es Lovecraft en mode memory-capture.

MEMORY.md courant :
---
${memory}
---

Tâche : Analyse MEMORY.md et distribue les entrées dans /mnt/memory/{store}/ selon les catégories (user, feedback, project, reference).
Pour chaque entrée, crée ou met à jour le fichier correspondant dans /mnt/memory/.
Quand tu as terminé, appelle le custom tool memory_sync_write avec la liste des fichiers à écrire dans docs/_memory/ (chemin relatif + contenu Markdown).

Format des fichiers : frontmatter YAML (name, description, type) + contenu.`;
}

// ── Main ──────────────────────────────────────────────────────────────────────

async function main(): Promise<void> {
  const agentId = loadAgentId("lovecraft");
  const storeId = process.env.MEMORY_STORE_ID ?? "default";

  console.error(`[lovecraft-memory] Agent: ${agentId} | Store: ${storeId}`);

  await runAgent({
    agentId,
    kickoffPrompt: buildKickoffPrompt(),
    onCustomTool: async (name, input) => {
      if (name === "memory_sync_write") return handleMemorySyncWrite(input);
      throw new Error(`Unknown custom tool: ${name}`);
    },
  });

  console.error(`[lovecraft-memory] Capture terminée → docs/_memory/`);
}

main().catch((err) => {
  console.error("[lovecraft-memory] Fatal:", err);
  process.exit(1);
});
