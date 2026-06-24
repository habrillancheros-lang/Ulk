#!/usr/bin/env node
/**
 * generate-commands.cjs
 * Regenerates per-tool command directories from agents/ (source of truth).
 *
 * Usage:
 *   node cheatheet/generate-commands.cjs [--dry-run] [--target claude,cursor,...]
 *
 * Default target is "claude" only — preserves the historical ulk behavior:
 * verbatim copies into framework/commands/ with MIRROR/FLATTEN/ROOT_ALIASES.
 *
 * Architecture (pattern inspired by OpenSpec / Fission-AI, MIT —
 * src/core/command-generation/{generator,registry,adapters}.ts):
 *
 *   agents/<cat>/NN-name.md            → parseAgent() → CommandContent
 *   CommandContent + layout hints      → adapter.getFilePath(), formatFile()
 *                                      → write
 *
 * Adapters live in adapters/<tool>.cjs and implement:
 *   { toolId, getOutputRoot(), getFilePath(content, hints), formatFile(content) }
 *
 * Layout hints (Claude only — other adapters can ignore or honour):
 *   - MIRROR  categories → commands/<cat>/<alias>.md          (analyze, deploy, frontend, test, vps)
 *   - FLATTEN categories → commands/agents/<alias>.md         (orchestrators, session, docs, audit, …)
 *   - ROOT    aliases    → commands/<alias>.md                (bruce.md → orchestrators/25-bruce.md)
 *
 * Static metadata files (CLAUDE.md, Readme.md under agents/) are preserved
 * verbatim in commands/agents/.
 */

"use strict";

const fs = require("node:fs");
const path = require("node:path");

const { parseAgent } = require("./lib/parse-agent.cjs");

// Repo root is one above framework/. Adapter paths ("framework/commands/...")
// are interpreted relative to this root.
const ROOT = path.resolve(__dirname, "..", "..");
const AGENTS = path.join(ROOT, "framework", "agents");

const DRY_RUN = process.argv.includes("--dry-run");
const TARGET_ARG = process.argv.find((a) => a.startsWith("--target="));
const TARGETS = (TARGET_ARG ? TARGET_ARG.slice("--target=".length) : "claude")
	.split(",")
	.map((s) => s.trim())
	.filter(Boolean);

// Categories copied 1:1 into <output>/<cat>/
const MIRROR_CATS = ["analyze", "deploy", "frontend", "test", "vps"];

// Categories flattened into <output>/agents/
const FLATTEN_CATS = [
	"orchestrators",
	"session",
	"docs",
	"audit",
	"specials",
	"sync",
	"mobile",
	"routines",
];

// Root-level short aliases: { 'bruce.md': 'orchestrators/25-bruce.md' }
const ROOT_ALIASES = {
	"bruce.md": "orchestrators/25-bruce.md",
};

// Files inside agents/ that are NOT agents — handled as static metadata
const SKIP_FILES = new Set([
	"Readme.md",
	"CLAUDE.md",
	"registry.md",
	"README.md",
	// VPS internal docs
	"COHERENCE_REPORT.md",
	"CORRECTIONS_APPLIQUEES.md",
	"TEMPLATE_CORRECTIONS.md",
	"vps-agents.md",
	"vps-mcp.md",
	"vps-orchestration.md",
]);

function isSkipped(filename) {
	return SKIP_FILES.has(filename) || filename.startsWith(".");
}

// ── Adapter loading ─────────────────────────────────────────────────────────

function loadAdapter(toolId) {
	// CWE-22: toolId feeds a dynamic require() path — restrict to a safe charset
	// so a crafted --target cannot traverse outside ./adapters/.
	if (!/^[a-z0-9-]+$/.test(toolId)) {
		console.error(`  ✗ invalid target "${toolId}" (expected [a-z0-9-]+)`);
		process.exit(1);
	}
	try {
		const mod = require(`./adapters/${toolId}.cjs`);
		if (!mod.adapter || typeof mod.adapter.formatFile !== "function") {
			throw new Error(`Adapter ${toolId} is malformed`);
		}
		return mod.adapter;
	} catch (e) {
		console.error(
			`  ✗ adapter "${toolId}" not found or invalid (${e.message})`,
		);
		return null;
	}
}

// ── File ops ────────────────────────────────────────────────────────────────

let writes = 0;
let cleared = 0;

function writeFile(dest, contents) {
	if (DRY_RUN) {
		console.log(`  [dry] write ${path.relative(ROOT, dest)}`);
		return;
	}
	fs.mkdirSync(path.dirname(dest), { recursive: true });
	fs.writeFileSync(dest, contents);
	writes++;
}

function rmDir(dir) {
	if (!fs.existsSync(dir)) return;
	if (DRY_RUN) {
		console.log(`  [dry] rm -rf ${path.relative(ROOT, dir)}`);
		return;
	}
	fs.rmSync(dir, { recursive: true, force: true });
	cleared++;
}

const SKIP_DIRS = new Set(["_shared", "blueprints", "bundles", "_archived"]);

function listMd(dir, { recursive = false } = {}) {
	if (!fs.existsSync(dir)) return [];
	const entries = fs.readdirSync(dir, { withFileTypes: true });
	const files = [];
	for (const e of entries) {
		if (SKIP_DIRS.has(e.name)) continue;
		const full = path.join(dir, e.name);
		if (e.isDirectory() && recursive) {
			files.push(...listMd(full, { recursive: true }));
		} else if (e.isFile() && e.name.endsWith(".md")) {
			files.push(full);
		}
	}
	return files;
}

// ── Per-target pipeline ────────────────────────────────────────────────────

function runTarget(adapter) {
	console.log(`\n  target: ${adapter.toolId} (→ ${adapter.getOutputRoot()}/)`);
	const outputRoot = path.join(ROOT, adapter.getOutputRoot());

	// 1. Mirror categories
	for (const cat of MIRROR_CATS) {
		const src = path.join(AGENTS, cat);
		const dest = path.join(outputRoot, cat);
		if (!fs.existsSync(src)) continue;
		console.log(`    mirror ${cat}/`);
		// Claude adapter mirrors with subdirs; other adapters may flatten — we
		// clear what we'd write into. For Claude the subdir == cat.
		rmDir(dest);
		const files = listMd(src, { recursive: true });
		for (const file of files) {
			const filename = path.basename(file);
			if (isSkipped(filename)) continue;
			const content = parseAgent(file);
			if (!content) continue;
			// Preserve subdirectory structure (e.g., frontend/checklists/)
			const rel = path.relative(src, file);
			const subdir =
				path.dirname(rel) === "." ? cat : path.join(cat, path.dirname(rel));
			const destPath = path.join(
				ROOT,
				adapter.getFilePath(content, { kind: "mirror", destSubdir: subdir }),
			);
			writeFile(destPath, adapter.formatFile(content));
		}
	}

	// 2. Flatten categories
	console.log(`    flatten → ${path.relative(ROOT, outputRoot)}/agents/`);
	const destAgents = path.join(outputRoot, "agents");
	// Clear only auto-generated files (preserve CLAUDE.md, Readme.md)
	if (!DRY_RUN && fs.existsSync(destAgents)) {
		const existing = fs.readdirSync(destAgents);
		for (const f of existing) {
			if (!["CLAUDE.md", "Readme.md"].includes(f)) {
				fs.rmSync(path.join(destAgents, f), { force: true });
			}
		}
	} else if (DRY_RUN) {
		console.log("    [dry] clear destAgents (except CLAUDE.md, Readme.md)");
	}

	for (const cat of FLATTEN_CATS) {
		const src = path.join(AGENTS, cat);
		if (!fs.existsSync(src)) continue;
		const files = fs
			.readdirSync(src)
			.filter((f) => f.endsWith(".md") && !isSkipped(f));
		for (const filename of files) {
			const srcFile = path.join(src, filename);
			const content = parseAgent(srcFile);
			if (!content) continue;
			const destPath = path.join(
				ROOT,
				adapter.getFilePath(content, { kind: "flatten" }),
			);
			writeFile(destPath, adapter.formatFile(content));
		}
	}

	// Static metadata files — copy verbatim only for Claude (other tools have no
	// concept of CLAUDE.md / Readme.md inside their commands dir)
	if (adapter.toolId === "claude") {
		for (const meta of ["CLAUDE.md", "Readme.md"]) {
			const src = path.join(AGENTS, meta);
			if (fs.existsSync(src)) {
				const dest = path.join(destAgents, meta);
				if (DRY_RUN) {
					console.log(`    [dry] cp ${meta} (static)`);
				} else {
					fs.mkdirSync(path.dirname(dest), { recursive: true });
					fs.copyFileSync(src, dest);
					writes++;
				}
			}
		}
	}

	// 3. Root aliases
	console.log("    root aliases");
	for (const [alias, relSrc] of Object.entries(ROOT_ALIASES)) {
		const srcFile = path.join(AGENTS, relSrc);
		if (!fs.existsSync(srcFile)) continue;
		const content = parseAgent(srcFile);
		if (!content) continue;
		const destPath = path.join(
			ROOT,
			adapter.getFilePath(content, { kind: "root-alias", aliasFile: alias }),
		);
		writeFile(destPath, adapter.formatFile(content));
	}
}

// ── Main ────────────────────────────────────────────────────────────────────

console.log(
	`\ngenerate-commands${DRY_RUN ? " (dry-run)" : ""} — targets: ${TARGETS.join(", ")}\n`,
);

const adapters = TARGETS.map(loadAdapter).filter(Boolean);
if (adapters.length === 0) {
	console.error("\n  ✗ no valid adapters loaded — aborting\n");
	process.exit(1);
}

for (const adapter of adapters) {
	runTarget(adapter);
}

if (DRY_RUN) {
	console.log("\n  dry-run complete — no files written\n");
} else {
	console.log(
		`\n  ✓ regenerated — ${writes} files written (${cleared} dirs cleared)\n`,
	);
}
