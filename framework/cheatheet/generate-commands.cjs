#!/usr/bin/env node
/**
 * generate-commands.cjs
 * Regenerates commands/ from agents/ source of truth.
 *
 * Usage: node cheatheet/generate-commands.cjs [--dry-run]
 *
 * Rules:
 *  - MIRROR categories  → commands/<cat>/ = agents/<cat>/ (1:1 copy)
 *  - FLATTEN categories → commands/agents/<NN-name>.md + commands/agents/<name>.md
 *  - STATIC files       → commands/README.md, commands/update.md (never touched)
 *  - ROOT alias         → commands/bruce.md (from orchestrators/25-bruce.md)
 *  - METADATA           → commands/agents/CLAUDE.md, commands/agents/Readme.md
 */

'use strict';

const fs   = require('fs');
const path = require('path');

const ROOT    = path.resolve(__dirname, '..');
const AGENTS  = path.join(ROOT, 'agents');
const CMDS    = path.join(ROOT, 'commands');
const DRY_RUN = process.argv.includes('--dry-run');

// Categories copied 1:1 into commands/<cat>/
const MIRROR_CATS = ['analyze', 'deploy', 'frontend', 'test', 'vps'];

// Categories flattened into commands/agents/ (numbered + de-numbered)
const FLATTEN_CATS = ['orchestrators', 'session', 'docs', 'audit', 'specials', 'sync', 'mobile', 'routines'];

// Root-level short aliases: { 'bruce.md': 'orchestrators/25-bruce.md' }
const ROOT_ALIASES = {
  'bruce.md': 'orchestrators/25-bruce.md',
};

// ── Helpers ──────────────────────────────────────────────────────────────────

let copied = 0, removed = 0;

function cp(src, dest) {
  if (DRY_RUN) { console.log(`  [dry] cp ${path.relative(ROOT, src)} → ${path.relative(ROOT, dest)}`); return; }
  fs.mkdirSync(path.dirname(dest), { recursive: true });
  fs.copyFileSync(src, dest);
  copied++;
}

function rmDir(dir) {
  if (!fs.existsSync(dir)) return;
  if (DRY_RUN) { console.log(`  [dry] rm -rf ${path.relative(ROOT, dir)}`); return; }
  fs.rmSync(dir, { recursive: true, force: true });
  removed++;
}

function listMd(dir, { recursive = false } = {}) {
  if (!fs.existsSync(dir)) return [];
  const entries = fs.readdirSync(dir, { withFileTypes: true });
  const files = [];
  for (const e of entries) {
    const full = path.join(dir, e.name);
    if (e.isDirectory() && recursive) {
      files.push(...listMd(full, { recursive: true }));
    } else if (e.isFile() && e.name.endsWith('.md')) {
      files.push(full);
    }
  }
  return files;
}

// Strip leading NN- from filename → 'name.md'
function stripNumber(filename) {
  return filename.replace(/^\d+-/, '');
}

// Read `name:` from YAML frontmatter — returns null if absent
function readFrontmatterName(filepath) {
  try {
    const content = fs.readFileSync(filepath, 'utf8');
    const match = content.match(/^---\n[\s\S]*?^name:\s*(\S+)/m);
    return match ? match[1].trim() : null;
  } catch {
    return null;
  }
}

// Derive alias filename: frontmatter name > stripped filename
function aliasFilename(srcFile, filename) {
  const name = readFrontmatterName(srcFile);
  return name ? `${name}.md` : stripNumber(filename);
}

// Skip non-agent MD files
const SKIP_FILES = new Set([
  'Readme.md', 'CLAUDE.md', 'registry.md', 'README.md',
  // VPS internal docs
  'COHERENCE_REPORT.md', 'CORRECTIONS_APPLIQUEES.md',
  'TEMPLATE_CORRECTIONS.md', 'vps-agents.md', 'vps-mcp.md', 'vps-orchestration.md',
]);

function isSkipped(filename) {
  return SKIP_FILES.has(filename) || filename.startsWith('.');
}

// ── Main ─────────────────────────────────────────────────────────────────────

console.log(`\ngenerate-commands${DRY_RUN ? ' (dry-run)' : ''}\n`);

// 1. Mirror categories (numbered + de-numbered aliases)
for (const cat of MIRROR_CATS) {
  const src  = path.join(AGENTS, cat);
  const dest = path.join(CMDS, cat);
  if (!fs.existsSync(src)) continue;
  console.log(`  mirror ${cat}/`);
  rmDir(dest);
  const files = listMd(src, { recursive: true });
  for (const file of files) {
    const rel      = path.relative(src, file);
    const filename = path.basename(file);
    if (isSkipped(filename)) continue;
    // Numbered copy (e.g. 00-orchestrateur.md)
    cp(file, path.join(dest, rel));
    // De-numbered alias: prefer frontmatter name:, fall back to stripped filename
    const alias = aliasFilename(file, filename);
    if (alias !== filename) {
      const relDir = path.dirname(rel);
      cp(file, path.join(dest, relDir === '.' ? alias : path.join(relDir, alias)));
    }
  }
}

// 2. Flatten categories into commands/agents/
const destAgents = path.join(CMDS, 'agents');
console.log(`  flatten → commands/agents/`);

// Clear only the auto-generated files (preserve CLAUDE.md and Readme.md metadata)
if (!DRY_RUN && fs.existsSync(destAgents)) {
  const existing = fs.readdirSync(destAgents);
  for (const f of existing) {
    if (!['CLAUDE.md', 'Readme.md'].includes(f)) {
      fs.rmSync(path.join(destAgents, f), { force: true });
    }
  }
} else if (DRY_RUN) {
  console.log(`  [dry] clear commands/agents/ (except CLAUDE.md, Readme.md)`);
}

for (const cat of FLATTEN_CATS) {
  const src = path.join(AGENTS, cat);
  if (!fs.existsSync(src)) continue;

  const files = fs.readdirSync(src).filter(f => f.endsWith('.md') && !isSkipped(f));
  for (const filename of files) {
    const srcFile   = path.join(src, filename);
    const numbered = path.join(destAgents, filename);
    const alias    = aliasFilename(srcFile, filename);

    cp(srcFile, numbered);
    // Only write alias if different from numbered name
    if (alias !== filename) {
      cp(srcFile, path.join(destAgents, alias));
    }
  }
}

// Copy metadata files
for (const meta of ['CLAUDE.md', 'Readme.md']) {
  const src = path.join(AGENTS, meta);
  if (fs.existsSync(src)) cp(src, path.join(destAgents, meta));
}

// 3. Root aliases
console.log(`  root aliases`);
for (const [alias, relSrc] of Object.entries(ROOT_ALIASES)) {
  const src = path.join(AGENTS, relSrc);
  if (fs.existsSync(src)) cp(src, path.join(CMDS, alias));
}

// ── Summary ──────────────────────────────────────────────────────────────────

if (DRY_RUN) {
  console.log('\n  dry-run complete — no files written\n');
} else {
  console.log(`\n  ✓ commands/ regenerated — ${copied} files copied\n`);
}
