/**
 * lovecraft-memory-capture.ts — Orchestrateur Managed Agents pour Lovecraft (47)
 *
 * Modes supportés :
 *   capture  — lit MEMORY.md, distribue dans docs/_memory/ via memory_sync_write
 *   curate   — liste + archive les entrées obsolètes (list_memory_dir + memory_sync_write)
 *   audit    — lecture seule des archives (memory_archive_read + list_memory_dir)
 *
 * Usage :
 *   ANTHROPIC_API_KEY=sk-... MEMORY_STORE_ID=ms_xxx MEMORY_MODE=capture \
 *     node -r ts-node/register lovecraft-memory-capture.ts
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

// ── Custom tool : memory_sync_write ──────────────────────────────────────────

function handleMemorySyncWrite(
  input: Record<string, unknown>
): { success: boolean; files_written: number } {
  const files = input.files as Array<{ path: string; content: string }> ?? [];
  const baseDir = path.join(process.cwd(), "docs", "_memory");
  let written = 0;

  for (const { path: relPath, content } of files) {
    const absPath = path.resolve(baseDir, relPath);
    if (!absPath.startsWith(baseDir)) continue; // block path traversal
    fs.mkdirSync(path.dirname(absPath), { recursive: true });
    fs.writeFileSync(absPath, content, "utf8");
    written++;
  }

  return { success: true, files_written: written };
}

// ── Custom tool : list_memory_dir ─────────────────────────────────────────────

function handleListMemoryDir(
  input: Record<string, unknown>
): { files: string[] } {
  const baseDir = path.join(process.cwd(), "docs", "_memory");
  const category = typeof input.category === "string" ? input.category : "";

  const targetDir = category
    ? path.join(baseDir, category)
    : baseDir;

  if (!fs.existsSync(targetDir)) return { files: [] };

  const files: string[] = [];
  const walk = (dir: string) => {
    for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
      const fullPath = path.join(dir, entry.name);
      if (entry.isDirectory()) {
        walk(fullPath);
      } else if (entry.name.endsWith(".md")) {
        files.push(path.relative(baseDir, fullPath));
      }
    }
  };
  walk(targetDir);

  return { files };
}

// ── Custom tool : memory_archive_read ────────────────────────────────────────

function handleMemoryArchiveRead(
  input: Record<string, unknown>
): { archives: Array<{ path: string; content: string }> } {
  const archiveDir = path.join(process.cwd(), ".claude", "memory-archive");
  const since = typeof input.since === "string" ? input.since : "";

  if (!fs.existsSync(archiveDir)) return { archives: [] };

  const archives: Array<{ path: string; content: string }> = [];
  for (const name of fs.readdirSync(archiveDir)) {
    if (!name.endsWith(".md")) continue;
    if (since && name < `MEMORY-${since}`) continue; // ISO date prefix sort
    const absPath = path.join(archiveDir, name);
    archives.push({ path: name, content: fs.readFileSync(absPath, "utf8") });
  }

  return { archives };
}

// ── Kickoff prompts per mode ──────────────────────────────────────────────────

function readMemoryMd(): string {
  const p = path.join(process.cwd(), "MEMORY.md");
  return fs.existsSync(p) ? fs.readFileSync(p, "utf8") : "(MEMORY.md absent)";
}

function buildCapturePrompt(storeId: string): string {
  return `Tu es Lovecraft en mode memory-capture.

MEMORY.md courant :
---
${readMemoryMd()}
---

Tâche : Analyse MEMORY.md et distribue les entrées dans /mnt/memory/${storeId}/ selon les catégories (user, feedback, project, reference).
Quand tu as terminé, appelle le custom tool memory_sync_write avec la liste des fichiers à écrire dans docs/_memory/ (chemin relatif + contenu Markdown).
Format de chaque fichier : frontmatter YAML (name, description, type) + contenu.`;
}

function buildCuratePrompt(): string {
  return `Tu es Lovecraft en mode curate.

Appelle list_memory_dir pour lister les fichiers dans docs/_memory/.
Identifie les entrées obsolètes (> 90 jours, non référencées, contradictions).
Pour chaque entrée à archiver : retire-la de docs/_memory/ (memory_sync_write avec contenu vide) et documente dans une entrée d'archive.
N'archive QUE ce qui est clairement obsolète — préfère la conservation en cas de doute.`;
}

function buildAuditPrompt(): string {
  return `Tu es Lovecraft en mode audit — lecture seule.

Appelle list_memory_dir pour lister les fichiers dans docs/_memory/.
Appelle memory_archive_read pour lister les archives .claude/memory-archive/.
Produis un rapport résumant : nombre d'entrées par catégorie, entrées potentiellement obsolètes, santé du vault.
N'écris aucun fichier.`;
}

// ── Main ──────────────────────────────────────────────────────────────────────

async function main(): Promise<void> {
  const storeId = process.env.MEMORY_STORE_ID;
  if (!storeId) throw new Error("MEMORY_STORE_ID manquant — variable d'environnement requise");

  const mode = (process.env.MEMORY_MODE ?? "capture") as "capture" | "curate" | "audit";
  const agentId = loadAgentId("lovecraft");

  console.error(`[lovecraft-memory] Agent: ${agentId} | Store: ${storeId} | Mode: ${mode}`);

  const kickoffPrompt =
    mode === "curate" ? buildCuratePrompt() :
    mode === "audit"  ? buildAuditPrompt() :
                        buildCapturePrompt(storeId);

  await runAgent({
    agentId,
    kickoffPrompt,
    onCustomTool: async (name, input) => {
      if (name === "memory_sync_write")  return handleMemorySyncWrite(input);
      if (name === "list_memory_dir")    return handleListMemoryDir(input);
      if (name === "memory_archive_read") return handleMemoryArchiveRead(input);
      throw new Error(`Unknown custom tool: ${name}`);
    },
  });

  console.error(`[lovecraft-memory] Terminé → docs/_memory/`);
}

main().catch((err) => {
  console.error("[lovecraft-memory] Fatal:", err);
  process.exit(1);
});
