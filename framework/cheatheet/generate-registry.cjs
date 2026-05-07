#!/usr/bin/env node
/**
 * generate-registry.cjs — ULK-044 Agent Registry Generator
 *
 * Parses YAML frontmatter from all agents/*.md files (recursively),
 * builds agents/registry.json (machine-readable) and agents/registry.md (human-readable).
 *
 * Usage: node cheatheet/generate-registry.cjs
 * No external dependencies — pure Node.js.
 */

const fs = require('fs');
const path = require('path');

const AGENTS_DIR = path.join(__dirname, '..', 'agents');
const REGISTRY_JSON = path.join(AGENTS_DIR, 'registry.json');
const REGISTRY_MD = path.join(AGENTS_DIR, 'registry.md');

// Directories to skip
const SKIP_DIRS = new Set(['_shared', 'blueprints', 'bundles']);

// ─── Frontmatter parser (no external deps) ───────────────────────────────────

function parseFrontmatter(content) {
  const match = content.match(/^---\n([\s\S]*?)\n---/);
  if (!match) return {};

  const raw = match[1];
  const result = {};
  let currentKey = null;
  let currentIndent = 0;
  let multilineValue = [];
  let inMultiline = false;

  for (const line of raw.split('\n')) {
    // Detect key: value or key: | (multiline)
    const keyMatch = line.match(/^(\w[\w-]*):\s*(.*)/);
    if (keyMatch) {
      // Flush previous multiline
      if (inMultiline && currentKey) {
        result[currentKey] = multilineValue.join('\n').trim();
        multilineValue = [];
        inMultiline = false;
      }

      const [, key, value] = keyMatch;
      currentKey = key;

      if (value.trim() === '|') {
        inMultiline = true;
        currentIndent = line.indexOf(key);
      } else if (value.trim() !== '') {
        result[key] = value.trim();
      }
    } else if (inMultiline && line.match(/^\s+\S/)) {
      multilineValue.push(line.trim());
    }
  }

  // Flush last multiline
  if (inMultiline && currentKey) {
    result[currentKey] = multilineValue.join('\n').trim();
  }

  return result;
}

// ─── File collector ───────────────────────────────────────────────────────────

function collectAgentFiles(dir, relBase = '') {
  const entries = fs.readdirSync(dir, { withFileTypes: true });
  const files = [];

  for (const entry of entries) {
    const fullPath = path.join(dir, entry.name);
    const relPath = relBase ? `${relBase}/${entry.name}` : entry.name;

    if (entry.isDirectory()) {
      if (!SKIP_DIRS.has(entry.name) && !entry.name.startsWith('.')) {
        files.push(...collectAgentFiles(fullPath, relPath));
      }
    } else if (entry.isFile() && entry.name.endsWith('.md') && entry.name !== 'CLAUDE.md') {
      files.push({ fullPath, relPath });
    }
  }

  return files;
}

// ─── Category detection ───────────────────────────────────────────────────────

function detectCategory(relPath) {
  const folder = relPath.split('/')[0];
  const known = ['orchestrators', 'docs', 'audit', 'session', 'mobile', 'sync', 'specials',
                 'analyze', 'deploy', 'test', 'frontend', 'vps', 'routines'];
  return known.includes(folder) ? folder : 'core';
}

// ─── Main ─────────────────────────────────────────────────────────────────────

function buildRegistry() {
  const files = collectAgentFiles(AGENTS_DIR);
  const agents = [];

  for (const { fullPath, relPath } of files) {
    const content = fs.readFileSync(fullPath, 'utf8');
    const fm = parseFrontmatter(content);

    if (!fm.name) continue; // Skip files without frontmatter name

    const csvList = (val) => val ? val.split(/\s*,\s*/).filter(Boolean) : [];
    const intOrNull = (val) => {
      if (val == null || val === '') return null;
      const n = parseInt(String(val), 10);
      return Number.isFinite(n) ? n : null;
    };

    agents.push({
      name: fm.name,
      file: `agents/${relPath}`,
      category: detectCategory(relPath),
      model: fm.model || 'sonnet',
      phase: fm.phase || null,
      description: fm.description
        ? fm.description.replace(/\n\s*/g, ' ').trim()
        : '',
      tools: fm.tools
        ? fm.tools.split(/[,\s]+/).filter(Boolean)
        : [],
      invocation: fm.invocation || null,
      // Extended fields (optional, added progressively)
      triggers: fm.triggers || null,
      inputs: fm.inputs || null,
      outputs: fm.outputs || null,
      stack: fm.stack || null,
      cost: fm.cost || null,
      // Context manifest (ULK-CM1, _shared/context-manifest-protocol.md)
      context_budget: intOrNull(fm.context_budget),
      loads_skills: csvList(fm.loads_skills),
      loads_mcps: csvList(fm.loads_mcps),
      loads_files: csvList(fm.loads_files),
      mcp_cap_strategy: fm.mcp_cap_strategy || null,
      mcp_cap_threshold: intOrNull(fm.mcp_cap_threshold),
      effort: fm.effort || null,
    });
  }

  // Sort: core first, then alphabetical within category
  const categoryOrder = {
    orchestrators: 0, docs: 1, audit: 2, session: 3, mobile: 4, sync: 5, specials: 6,
    analyze: 7, deploy: 8, test: 9, frontend: 10, vps: 11, core: 12
  };
  agents.sort((a, b) => {
    const catDiff = (categoryOrder[a.category] ?? 9) - (categoryOrder[b.category] ?? 9);
    if (catDiff !== 0) return catDiff;
    return a.name.localeCompare(b.name);
  });

  return agents;
}

function writeJSON(agents) {
  const registry = {
    generated: new Date().toISOString().split('T')[0],
    generator: 'cheatheet/generate-registry.cjs',
    spec: 'agents/_shared/discovery-protocol.md',
    count: agents.length,
    agents,
  };

  fs.writeFileSync(REGISTRY_JSON, JSON.stringify(registry, null, 2));
  console.log(`✓ agents/registry.json — ${agents.length} agents`);
}

function writeMarkdown(agents) {
  const byCategory = {};
  for (const agent of agents) {
    if (!byCategory[agent.category]) byCategory[agent.category] = [];
    byCategory[agent.category].push(agent);
  }

  const categoryTitles = {
    orchestrators: 'Orchestrators',
    docs: 'Documentation',
    audit: 'Audit & Quality',
    session: 'Session Workflow',
    mobile: 'Mobile (iOS / Android)',
    sync: 'Sync & Integrations',
    specials: 'Specials',
    analyze: 'Stack Analyzers (analyze/)',
    deploy: 'Deploy (deploy/)',
    test: 'Tests (test/)',
    frontend: 'Frontend (frontend/)',
    vps: 'VPS (vps/)',
    core: 'Core',
  };

  const phaseEmoji = {
    define: '💡',
    plan: '📋',
    build: '🔨',
    verify: '✅',
    review: '🔍',
    ship: '🚀',
    orchestrator: '🎭',
  };

  const lines = [
    '---',
    'generated-by: cheatheet/generate-registry.cjs',
    `date: ${new Date().toISOString().split('T')[0]}`,
    'spec: agents/_shared/discovery-protocol.md',
    '---',
    '',
    '# ULK Agent Registry',
    '',
    '> Auto-generated — do not edit manually. Run `node cheatheet/generate-registry.cjs` to update.',
    '',
    '## Invocation générique',
    '',
    '```',
    'Task tool → subagent_type: "general-purpose"',
    'Prompt: "Read [agent.file] then follow its instructions.',
    '        Mode: [mode si applicable]',
    '        CONTEXTE PROJET: [bloc contexte]"',
    '```',
    '',
    `**${agents.length} agents** — machine-readable: \`agents/registry.json\``,
    '',
  ];

  for (const [cat, catAgents] of Object.entries(byCategory)) {
    lines.push(`## ${categoryTitles[cat] || cat}`);
    lines.push('');
    lines.push('| Agent | Modèle | Phase | Mission |');
    lines.push('|-------|--------|-------|---------|');

    for (const a of catAgents) {
      const phase = a.phase
        ? a.phase.split(',').map(p => `${phaseEmoji[p.trim()] || ''}${p.trim()}`).join(', ')
        : '—';
      const modelLabel = a.model === 'opus' ? '**opus**' : (a.model === 'haiku' ? 'haiku' : 'sonnet');
      const model = a.effort ? `${modelLabel}·${a.effort}` : modelLabel;
      const desc = a.description.length > 80
        ? a.description.slice(0, 77) + '...'
        : a.description;
      // Use first token of invocation only if it looks like a command
      const rawInv = a.invocation ? a.invocation.split(' or ')[0].trim() : '';
      const inv = rawInv.startsWith('/ulk:') || rawInv.startsWith('"')
        ? `\`${rawInv}\``
        : `\`/ulk:${a.name}\``;
      lines.push(`| ${inv} | ${model} | ${phase} | ${desc} |`); // eslint-disable-line
    }

    lines.push('');
  }

  lines.push('---');
  lines.push('');
  lines.push('*Spec du frontmatter étendu : `agents/_shared/discovery-protocol.md`*');

  fs.writeFileSync(REGISTRY_MD, lines.join('\n'));
  console.log(`✓ agents/registry.md`);
}

// ─── Run ──────────────────────────────────────────────────────────────────────

const agents = buildRegistry();
writeJSON(agents);
writeMarkdown(agents);
console.log(`\nDone. ${agents.length} agents indexed.`);
