#!/usr/bin/env node
/**
 * generate-managed-agents.cjs — TOOL-MA-002
 *
 * Reads framework/agents/<category>/<name>.md files,
 * extracts frontmatter (including optional `managed-agents:` block),
 * and produces framework/managed-agents/<category>/<name>.agent.yaml.
 *
 * Fields in output YAML:
 *   name, model, system (agent body), tools, mcp_servers, skills
 *   + any overrides from frontmatter `managed-agents:` block
 *
 * Usage: node framework/cheatheet/generate-managed-agents.cjs [--dry-run] [--agent <name>]
 * No external dependencies — pure Node.js.
 */

'use strict';

const fs   = require('fs');
const path = require('path');

const AGENTS_DIR  = path.join(__dirname, '..', 'agents');
const OUT_DIR     = path.join(__dirname, '..', 'managed-agents');
const SKIP_DIRS   = new Set(['_shared', 'blueprints', 'bundles']);
const SKILLS_JSON = path.join(__dirname, '..', '..', '.ulk', 'managed-agents', 'skills.json');

const DRY_RUN     = process.argv.includes('--dry-run');
const AGENT_FILTER = (() => {
  const idx = process.argv.indexOf('--agent');
  return idx !== -1 ? process.argv[idx + 1] : null;
})();

// ─── Frontmatter parser ───────────────────────────────────────────────────────

function parseFrontmatter(content) {
  const match = content.match(/^---\n([\s\S]*?)\n---/);
  if (!match) return { fm: {}, body: content };

  const raw   = match[1];
  const body  = content.slice(match[0].length).trim();
  const fm    = {};
  let currentKey = null;
  let multilines = [];
  let inMulti    = false;

  for (const line of raw.split('\n')) {
    const keyMatch = line.match(/^(\w[\w-]*):\s*(.*)/);
    if (keyMatch) {
      if (inMulti && currentKey) { fm[currentKey] = multilines.join('\n').trim(); multilines = []; inMulti = false; }
      const [, key, val] = keyMatch;
      currentKey = key;
      if (val.trim() === '|' || val.trim() === '') { inMulti = true; }
      else                                         { fm[key] = val.trim(); }
    } else if (inMulti && /^\s+\S/.test(line)) {
      multilines.push(line.trim());
    }
  }
  if (inMulti && currentKey) fm[currentKey] = multilines.join('\n').trim();

  return { fm, body };
}

// ─── Parse `tools:` list from frontmatter (inline or multiline) ───────────────

function parseToolsList(fm) {
  const raw = fm.tools ?? '';
  if (!raw) return [];
  // inline: "Read, Glob, Grep, Bash, Write"
  if (!raw.includes('\n')) return raw.split(',').map(s => s.trim()).filter(Boolean);
  // multiline: "- Read\n- Glob\n..."
  return raw.split('\n').map(s => s.replace(/^-\s*/, '').trim()).filter(Boolean);
}

// ─── Map agent tool names → Managed Agents tool types ────────────────────────

const TOOL_MAP = {
  Bash:    'bash',
  Read:    'computer',
  Write:   'computer',
  Edit:    'computer',
  Glob:    'computer',
  Grep:    'computer',
  WebFetch: 'web_fetch',
  WebSearch: 'web_search',
};

function mapTools(toolsList) {
  const types = new Set();
  for (const t of toolsList) {
    const mapped = TOOL_MAP[t];
    if (mapped) types.add(mapped);
    // MCP tools: pass through as-is
    if (t.startsWith('mcp__')) types.add(`mcp:${t.replace('mcp__', '')}`);
  }
  return [...types];
}

// ─── Parse optional `managed-agents:` frontmatter block ──────────────────────

function parseManagedAgentsOverrides(fm) {
  const raw = fm['managed-agents'] ?? '';
  if (!raw) return {};
  const overrides = {};
  for (const line of raw.split('\n')) {
    const m = line.match(/^\s*(\w[\w-]*):\s*(.*)/);
    if (m) overrides[m[1]] = m[2].trim();
  }
  return overrides;
}

// ─── YAML serializer (minimal — no external deps) ────────────────────────────

function toYaml(obj, indent = 0) {
  const pad = ' '.repeat(indent);
  let out = '';
  for (const [k, v] of Object.entries(obj)) {
    if (Array.isArray(v)) {
      out += `${pad}${k}:\n`;
      for (const item of v) {
        if (item !== null && typeof item === 'object') {
          // First key gets the list marker, rest are indented under it
          const entries = Object.entries(item);
          if (entries.length === 0) continue;
          const [[fk, fv], ...rest] = entries;
          out += `${pad}  - ${fk}: ${fv}\n`;
          for (const [rk, rv] of rest) out += `${pad}    ${rk}: ${rv}\n`;
        } else {
          out += `${pad}  - ${item}\n`;
        }
      }
    } else if (v !== null && typeof v === 'object') {
      out += `${pad}${k}:\n${toYaml(v, indent + 2)}`;
    } else if (String(v).includes('\n')) {
      out += `${pad}${k}: |\n`;
      for (const line of String(v).split('\n')) out += `${pad}  ${line}\n`;
    } else {
      out += `${pad}${k}: ${v}\n`;
    }
  }
  return out;
}

// ─── Skills support ──────────────────────────────────────────────────────────

/**
 * Load .ulk/managed-agents/skills.json.
 * Returns {} (empty map) if the file does not exist — skills are optional.
 * Shape: { "skill-name": { "skill_id": "sk-...", "version": "1.0.0" }, ... }
 */
function loadSkillIds() {
  try {
    if (fs.existsSync(SKILLS_JSON)) {
      const raw = JSON.parse(fs.readFileSync(SKILLS_JSON, 'utf8'));
      return raw.skills ?? {};
    }
  } catch (_) { /* ignore — skills are optional */ }
  return {};
}

/**
 * Skill prefix → canonical skill name mapping.
 * Keys are the slash-command prefixes to detect in agent markdown.
 */
const SKILL_PREFIXES = [
  { prefix: '/figma-implement-design',       skill: 'figma-implement-design' },
  { prefix: '/figma-create-design-system',   skill: 'figma-create-design-system-rules' },
  { prefix: '/figma-code-connect',           skill: 'figma-code-connect' },
  { prefix: '/figma-generate-library',       skill: 'figma-generate-library' },
  { prefix: '/figma-generate-design',        skill: 'figma-generate-design' },
  { prefix: '/figma-create-new-file',        skill: 'figma-create-new-file' },
  { prefix: '/figma-use',                    skill: 'figma-use' },
  { prefix: '/figma-',                       skill: null },  // generic figma catch-all (no specific skill)
  { prefix: '/hue',                          skill: 'hue' },
  { prefix: '/swift-swiftui',                skill: 'swift-swiftui-pro' },
  { prefix: '/swift-swiftdata',              skill: 'swift-swiftdata-pro' },
  { prefix: '/swift-concurrency',            skill: 'swift-swift-concurrency-pro' },
  { prefix: '/swift-testing',                skill: 'swift-swift-testing-pro' },
  { prefix: '/swift-architecture',           skill: 'swift-swift-architecture' },
  { prefix: '/swift-security',               skill: 'swift-swift-security' },
  { prefix: '/swift-',                       skill: null },  // generic swift catch-all
  { prefix: '/symbols',                      skill: 'symbols' },
  { prefix: '/caveman',                      skill: 'caveman-output' },
  { prefix: '/context-audit',                skill: 'context-audit' },
  { prefix: '/architecture-diagram',         skill: 'architecture-diagram' },
  { prefix: '/kepano-defuddle',              skill: 'kepano-defuddle' },
  { prefix: '/kepano-obsidian-bases',        skill: 'kepano-obsidian-bases' },
  { prefix: '/kepano-obsidian-cli',          skill: 'kepano-obsidian-cli' },
  { prefix: '/kepano-obsidian-markdown',     skill: 'kepano-obsidian-markdown' },
  { prefix: '/kepano-json-canvas',           skill: 'kepano-json-canvas' },
  { prefix: '/kepano-',                      skill: null },  // generic kepano catch-all
  { prefix: '/defuddle',                     skill: 'kepano-defuddle' },
];

/**
 * Parse agent markdown content and return the list of skill names invoked.
 * Detects patterns like `/figma-implement-design`, `/hue`, `/symbols`, etc.
 * Returns an array of canonical skill names (deduplicated, no nulls).
 *
 * @param {string} content — full agent .md file content
 * @returns {string[]}
 */
function detectSkills(content) {
  const found = new Set();

  for (const { prefix, skill } of SKILL_PREFIXES) {
    // Match the prefix at word boundary: slash + prefix word chars, not part of a longer URL
    // Use a simple includes check — the prefix starts with '/' which is distinctive enough
    const re = new RegExp(prefix.replace(/[-/\\^$*+?.()|[\]{}]/g, '\\$&') + '[\\s\\`\\(\\[\\n]', 'g');
    if (re.test(content) && skill !== null) {
      found.add(skill);
    }
  }

  return [...found];
}

// ─── File collector ───────────────────────────────────────────────────────────

function collectAgentFiles(dir, category = '') {
  const files = [];
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name);
    const cat  = category || entry.name;
    if (entry.isDirectory() && !SKIP_DIRS.has(entry.name) && !entry.name.startsWith('.')) {
      files.push(...collectAgentFiles(full, cat));
    } else if (entry.isFile() && entry.name.endsWith('.md')) {
      files.push({ full, category: category || '.', name: entry.name.replace('.md', '') });
    }
  }
  return files;
}

// ─── Generate .agent.yaml for one agent ──────────────────────────────────────

function generateAgentYaml(file, skillIds) {
  const content    = fs.readFileSync(file.full, 'utf8');
  const { fm, body } = parseFrontmatter(content);

  const name = fm.name ?? file.name;
  if (AGENT_FILTER && name !== AGENT_FILTER) return null;

  // Only process agents with explicit `managed-agents:` block or in target list
  const overrides  = parseManagedAgentsOverrides(fm);
  const toolsList  = parseToolsList(fm);
  const mappedTools = mapTools(toolsList);

  // Derive environment from agent characteristics
  let environment = 'ulk-audit';
  if (toolsList.includes('Write') || toolsList.includes('Edit') || toolsList.includes('Bash')) {
    environment = 'ulk-dev';
  }
  if (overrides.environment) environment = overrides.environment;

  const yaml = {
    // Managed Agents agent definition
    name,
    description: fm.description ? fm.description.split('\n')[0].trim() : `ulk agent: ${name}`,
    model: overrides.model ?? (fm.model === 'opus' ? 'claude-opus-4-7' : 'claude-sonnet-4-6'),
    environment: overrides.environment ?? environment,
    system: body,
    tools: mappedTools.length ? mappedTools : ['computer'],
    ...(fm.phase     ? { metadata_phase:  fm.phase }   : {}),
    ...(fm.invocation ? { metadata_invocation: fm.invocation } : {}),
  };

  if (overrides['task_budget']) {
    yaml.task_budget = { type: 'tokens', total: parseInt(overrides['task_budget'], 10) };
  }

  // Auto-attach skills detected in agent content
  const detectedSkills = detectSkills(content);
  if (detectedSkills.length > 0) {
    yaml.skills = detectedSkills.map(skillName => {
      const entry = skillIds[skillName];
      const sid   = entry ? entry.skill_id : `<skill_id:${skillName}>`;
      return { skill_id: sid, name: skillName };
    });
  }

  return { name, category: file.category, yaml };
}

// ─── Main ─────────────────────────────────────────────────────────────────────

function main() {
  const files    = collectAgentFiles(AGENTS_DIR);
  const skillIds = loadSkillIds();
  let generated = 0;
  let skipped   = 0;

  if (Object.keys(skillIds).length > 0) {
    console.log(`  skills: ${Object.keys(skillIds).length} skill_id(s) loaded from ${SKILLS_JSON}`);
  }

  for (const file of files) {
    let result;
    try { result = generateAgentYaml(file, skillIds); }
    catch (e) { console.error(`  ✗ ${file.name}: ${e.message}`); continue; }

    if (!result) { skipped++; continue; }

    const { name, category, yaml } = result;
    const outDir  = path.join(OUT_DIR, category === '.' ? '' : category);
    const outFile = path.join(outDir, `${name}.agent.yaml`);
    const content = `# Generated by generate-managed-agents.cjs — do not edit manually\n# Source: framework/agents/${category}/${name}.md\n\n${toYaml(yaml)}`;

    if (DRY_RUN) {
      console.log(`  [dry] ${outFile.replace(OUT_DIR + '/', '')}`);
    } else {
      fs.mkdirSync(outDir, { recursive: true });
      fs.writeFileSync(outFile, content);
      console.log(`  ✓ ${outFile.replace(OUT_DIR + '/', '')}`);
    }
    generated++;
  }

  console.log(`\n${DRY_RUN ? '[dry-run] ' : ''}Generated: ${generated} · Skipped (no frontmatter): ${skipped}`);
  console.log(`Output: ${OUT_DIR}/`);
}

main();
