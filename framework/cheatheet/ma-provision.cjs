#!/usr/bin/env node
/**
 * ma-provision.cjs — Provisionne les agents ulk via l'API Anthropic Managed Agents (beta).
 *
 * Lit les fichiers framework/managed-agents/**\/*.agent.yaml,
 * appelle POST /v1/agents pour chaque agent prioritaire,
 * et écrit les IDs dans .ulk/managed-agents/ids.json.
 *
 * Prérequis : ANTHROPIC_API_KEY avec accès beta Managed Agents.
 *
 * Usage:
 *   node framework/cheatheet/ma-provision.cjs [--dry-run] [--agent <name>] [--list]
 *
 * No external dependencies — pure Node.js.
 */

'use strict';

const https  = require('https');
const fs     = require('fs');
const path   = require('path');

// ── Config ────────────────────────────────────────────────────────────────────

const BETA_HEADER  = 'managed-agents-2026-04-01';
const MA_DIR       = path.join(__dirname, '..', 'managed-agents');
const IDS_FILE     = path.join(__dirname, '..', '..', '.ulk', 'managed-agents', 'ids.json');

const DRY_RUN      = process.argv.includes('--dry-run');
const LIST_MODE    = process.argv.includes('--list');
const AGENT_FILTER = (() => {
  const idx = process.argv.indexOf('--agent');
  return idx !== -1 ? process.argv[idx + 1] : null;
})();

// Agents MA portés (subset des 103 YAMLs — ne pas tout provisionner)
const PRIORITY_AGENTS = new Set(['ed209', 'sargeras', '2b3', 'ci-guard', 'lovecraft']);

// ── YAML parser minimal ───────────────────────────────────────────────────────

function parseAgentYaml(content) {
  const lines   = content.split('\n');
  const agent   = { name: '', description: '', model: '', environment: '', system: '', tools: [] };
  let inSystem  = false;
  let inTools   = false;
  let systemLines = [];

  for (const line of lines) {
    if (line.startsWith('#')) continue;

    if (!inSystem && !inTools) {
      // Only parse top-level keys (no leading whitespace)
      if (line.length > 0 && (line[0] === ' ' || line[0] === '\t')) continue;
      const m = line.match(/^(\w[\w-]*):\s*(.*)/);
      if (!m) continue;
      const [, key, val] = m;
      switch (key) {
        case 'name':        agent.name        = val.trim(); break;
        case 'description': agent.description = val.trim().replace(/^['"]|['"]$/g, ''); break;
        case 'model':       agent.model       = val.trim(); break;
        case 'environment': agent.environment = val.trim(); break;
        case 'system':      inSystem = true; systemLines = []; break;
        case 'tools':       inTools  = true; break;
      }
    } else if (inSystem) {
      // Collect multiline system block until next top-level key
      if (/^\w[\w-]*:/.test(line) && !line.startsWith(' ') && !line.startsWith('\t')) {
        agent.system = systemLines.join('\n').trim();
        inSystem = false; inTools = false;
        // re-process this line as a top-level key
        const m = line.match(/^(\w[\w-]*):\s*(.*)/);
        if (m && m[1] === 'tools') inTools = true;
      } else {
        // Strip leading 2-space indent from literal block scalar
        systemLines.push(line.startsWith('  ') ? line.slice(2) : line);
      }
    } else if (inTools) {
      if (/^\w[\w-]*:/.test(line) && !line.startsWith(' ')) {
        inTools = false;
      } else if (/^\s*-\s+(\S+)/.test(line)) {
        agent.tools.push(line.replace(/^\s*-\s+/, '').trim());
      }
    }
  }
  if (inSystem) agent.system = systemLines.join('\n').trim();

  return agent;
}

// ── Collect agent YAML files ──────────────────────────────────────────────────

function collectYamlFiles(dir, files = []) {
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name);
    if (entry.isDirectory() && !entry.name.startsWith('.')) {
      collectYamlFiles(full, files);
    } else if (entry.isFile() && entry.name.endsWith('.agent.yaml')) {
      files.push(full);
    }
  }
  return files;
}

// ── HTTP helper ───────────────────────────────────────────────────────────────

function apiRequest(method, endpoint, body = null) {
  const apiKey = process.env.ANTHROPIC_API_KEY;
  if (!apiKey) throw new Error('ANTHROPIC_API_KEY env var not set');

  return new Promise((resolve, reject) => {
    const data = body ? JSON.stringify(body) : null;
    const opts = {
      hostname: 'api.anthropic.com',
      path:     `/v1${endpoint}`,
      method,
      headers: {
        'x-api-key':          apiKey,
        'anthropic-version':  '2023-06-01',
        'anthropic-beta':     BETA_HEADER,
        'content-type':       'application/json',
        'accept':             'application/json',
        ...(data ? { 'content-length': Buffer.byteLength(data) } : {}),
      },
    };
    const req = https.request(opts, (res) => {
      const chunks = [];
      res.on('data', (c) => chunks.push(c));
      res.on('end', () => {
        const raw = Buffer.concat(chunks).toString();
        if (res.statusCode >= 400) {
          reject(new Error(`API ${res.statusCode}: ${raw}`));
        } else {
          try { resolve(JSON.parse(raw)); }
          catch { resolve(raw); }
        }
      });
    });
    req.on('error', reject);
    if (data) req.write(data);
    req.end();
  });
}

// ── Load / save ids.json ──────────────────────────────────────────────────────

function loadIds() {
  try {
    if (fs.existsSync(IDS_FILE)) return JSON.parse(fs.readFileSync(IDS_FILE, 'utf8'));
  } catch (_) {}
  return { agents: {} };
}

function saveIds(ids) {
  fs.mkdirSync(path.dirname(IDS_FILE), { recursive: true });
  fs.writeFileSync(IDS_FILE, JSON.stringify(ids, null, 2) + '\n');
}

// ── Build API payload from parsed YAML ───────────────────────────────────────

function buildPayload(agent) {
  // Map YAML tool strings → MA API tool objects
  const toolsMap = {
    bash:       { type: 'bash' },
    computer:   { type: 'computer' },
    web_fetch:  { type: 'web_fetch' },
    web_search: { type: 'web_search' },
  };
  const tools = agent.tools
    .map(t => toolsMap[t])
    .filter(Boolean);

  return {
    name:          agent.name,
    description:   agent.description,
    model:         agent.model || 'claude-sonnet-4-6',
    system_prompt: agent.system,
    tools,
    environment:   agent.environment || 'ulk-audit',
  };
}

// ── List remote agents ────────────────────────────────────────────────────────

async function listRemoteAgents() {
  console.log('Fetching remote agents from Anthropic MA API...\n');
  try {
    const resp = await apiRequest('GET', '/agents');
    const agents = resp.data ?? resp.agents ?? resp ?? [];
    if (!Array.isArray(agents) || agents.length === 0) {
      console.log('  (aucun agent provisionné)');
      return;
    }
    for (const a of agents) {
      console.log(`  ${a.id}  ${a.name}  ${a.model ?? ''}`);
    }
  } catch (e) {
    console.error(`  ✗ Erreur liste: ${e.message}`);
  }
}

// ── Provision one agent ───────────────────────────────────────────────────────

async function provisionAgent(yamlFile, idsData) {
  const content = fs.readFileSync(yamlFile, 'utf8');
  const agent   = parseAgentYaml(content);

  if (!agent.name) { console.log(`  skip ${path.basename(yamlFile)} — pas de name`); return; }
  if (!PRIORITY_AGENTS.has(agent.name) && !AGENT_FILTER) {
    return; // skip non-priority agents unless explicitly requested
  }
  if (AGENT_FILTER && agent.name !== AGENT_FILTER) return;

  const existing = idsData.agents[agent.name];
  if (existing) {
    console.log(`  ✓ ${agent.name} — déjà provisionné (${existing})`);
    return;
  }

  const payload = buildPayload(agent);

  if (DRY_RUN) {
    console.log(`  [dry] ${agent.name} → POST /v1/agents`);
    console.log(`        model=${payload.model} env=${payload.environment} tools=[${agent.tools.join(',')}]`);
    return;
  }

  try {
    const resp = await apiRequest('POST', '/agents', payload);
    const id   = resp.id ?? resp.agent_id;
    if (!id) throw new Error(`Pas d'ID dans la réponse: ${JSON.stringify(resp)}`);
    idsData.agents[agent.name] = id;
    console.log(`  ✓ ${agent.name} → ${id}`);
  } catch (e) {
    console.error(`  ✗ ${agent.name}: ${e.message}`);
  }
}

// ── Main ──────────────────────────────────────────────────────────────────────

async function main() {
  if (!process.env.ANTHROPIC_API_KEY) {
    console.error('❌ ANTHROPIC_API_KEY manquante.\n');
    console.error('   Définir : export ANTHROPIC_API_KEY=sk-ant-...');
    console.error('   Depuis Claude Code : ! export ANTHROPIC_API_KEY=sk-ant-...');
    process.exit(1);
  }

  if (LIST_MODE) {
    await listRemoteAgents();
    return;
  }

  const files   = collectYamlFiles(MA_DIR);
  const idsData = loadIds();
  let provisioned = 0;

  console.log(`\nManaged Agents Provisioning${DRY_RUN ? ' [dry-run]' : ''}`);
  console.log(`Priority agents: ${[...PRIORITY_AGENTS].join(', ')}`);
  if (AGENT_FILTER) console.log(`Filter: ${AGENT_FILTER}`);
  console.log(`IDs file: ${IDS_FILE}\n`);

  for (const f of files) {
    const before = Object.keys(idsData.agents).length;
    await provisionAgent(f, idsData);
    if (Object.keys(idsData.agents).length > before) provisioned++;
  }

  if (!DRY_RUN && provisioned > 0) {
    saveIds(idsData);
    console.log(`\n✅ ${provisioned} agent(s) provisionnés → ${IDS_FILE}`);
  } else if (!DRY_RUN) {
    console.log('\nℹ️ Aucun nouvel agent à provisionner.');
  }

  console.log(`\nAgents en ids.json :`);
  for (const [name, id] of Object.entries(idsData.agents)) {
    console.log(`  ${name}: ${id}`);
  }
}

main().catch((e) => { console.error('Fatal:', e.message); process.exit(1); });
