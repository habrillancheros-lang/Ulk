#!/usr/bin/env node
/**
 * generate-golden-files.cjs — Génère des fichiers .golden.md de base pour tous les agents.
 *
 * Usage : node framework/tests/generate-golden-files.cjs [--dry-run] [--force]
 *
 * --dry-run  : affiche ce qui serait généré sans écrire
 * --force    : regénère même si le golden existe déjà (hors les 10 manuels)
 *
 * Extrait depuis chaque agent : name, type, model, H2 sections, count de lignes tableau.
 * Saute les agents déjà couverts manuellement (définis dans MANUAL_AGENTS).
 */

'use strict';

const fs = require('fs');
const path = require('path');

const FRAMEWORK_ROOT = path.resolve(__dirname, '..');
const AGENTS_DIR = path.join(FRAMEWORK_ROOT, 'agents');
const GOLDEN_DIR = path.join(FRAMEWORK_ROOT, 'tests', 'agents');

const DRY_RUN = process.argv.includes('--dry-run');
const FORCE = process.argv.includes('--force');

// Golden files écrits à la main — ne jamais écraser
const MANUAL_AGENTS = new Set([
  'bruce', 'shuri', 'godspeed', '2b3', 'task-runner',
  'vision', 'sargeras', 'robocop', 'ed209', 'picsou',
]);

// Sections de type "output template" à exclure des required_sections
const TEMPLATE_SECTION_RE = [
  /^Score Global/i,
  /^Stack detect/i,
  /^Metriques Cles/i,
  /^\d+\.\s/,
  /^Top \d+/i,
  /^\[timestamp\]/i,
  /^Economie/i,
  /^Economies/i,
  /^Actions executees/i,
  /^Actions echouees/i,
  /^Actions manuelles/i,
  /^Comment restaurer/i,
  /^Resume executif/i,
  /^Findings detailles/i,
  /^Synthese par axe/i,
  /^Annexes/i,
  /^Ce qui fonctionne/i,
  /^Verdict/i,
  /^\w+ detecte/i,
];

function isTemplateSection(title) {
  return TEMPLATE_SECTION_RE.some(re => re.test(title));
}

// ── Parser frontmatter minimal ────────────────────────────────────────────────

function parseFrontmatter(content) {
  const match = content.match(/^---\r?\n([\s\S]*?)\r?\n---\r?\n?/);
  if (!match) return null;
  const data = {};
  for (const line of match[1].split('\n')) {
    if (!line.trim() || line.trim().startsWith('#')) continue;
    const kv = line.match(/^([a-z_][\w-]*)\s*:\s*(.+)$/);
    if (kv) data[kv[1]] = kv[2].trim().replace(/^["']|["']$/g, '');
  }
  return Object.keys(data).length ? data : null;
}

function getBody(content) {
  return content.replace(/^---[\s\S]*?---\r?\n?/, '');
}

// ── Extraction depuis le corps ────────────────────────────────────────────────

function extractH2Sections(body) {
  return body.split('\n')
    .filter(l => /^## .+$/.test(l))
    .map(l => l.replace(/^## /, '').trim())
    .filter(t => !isTemplateSection(t));
}

function countTableRows(body) {
  return body.split('\n').filter(l => /^\|.+\|/.test(l.trim())).length;
}

// ── Traversal agents/ ─────────────────────────────────────────────────────────

const SKIP_DIRS = new Set(['_shared', 'blueprints', 'bundles', '_archived']);
const SKIP_FILES = new Set(['CLAUDE.md', 'registry.md']);

function findAgentFiles(dir) {
  const results = [];
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    if (entry.isDirectory()) {
      if (!SKIP_DIRS.has(entry.name)) results.push(...findAgentFiles(path.join(dir, entry.name)));
    } else if (entry.name.endsWith('.md') && !SKIP_FILES.has(entry.name)) {
      results.push(path.join(dir, entry.name));
    }
  }
  return results;
}

// ── Génération d'un golden file ───────────────────────────────────────────────

function generateGolden(agentName, relPath, fm, sections, tableRows) {
  const model = fm.model || 'sonnet';
  const type = fm.type || 'custom-command';

  // Prendre les 6 premières sections structurelles (pas les templates)
  const reqSections = sections.slice(0, Math.min(6, sections.length));

  // min_table_rows = 50% du compte réel, minimum 0
  const minTableRows = Math.floor(tableRows * 0.5);

  let out = `---
agent: ${agentName}
path: ${relPath}
description: Régression structurelle de ${agentName}

expect_name: ${agentName}
expect_type: ${type}
expect_model: ${model}

`;

  if (reqSections.length > 0) {
    out += 'required_sections:\n';
    for (const s of reqSections) {
      // Échapper les guillemets doubles
      out += `  - "${s.replace(/"/g, '\\"')}"\n`;
    }
    out += '\n';
  }

  // Pas de required_patterns sur le nom : assertFrontmatter vérifie déjà name:.
  // Ajouter manuellement des patterns contractuels si l'agent a des invariants critiques.
  out += `required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: ${minTableRows}
---

# Justification — ${agentName}

Auto-généré par \`framework/tests/generate-golden-files.cjs\`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
`;

  return out;
}

// ── Main ──────────────────────────────────────────────────────────────────────

let generated = 0;
let skipped = 0;
let errors = 0;

for (const agentFile of findAgentFiles(AGENTS_DIR)) {
  const content = fs.readFileSync(agentFile, 'utf-8');
  const fm = parseFrontmatter(content);

  if (!fm || !fm.name) {
    skipped++;
    continue;
  }

  const agentName = fm.name;
  const goldenPath = path.join(GOLDEN_DIR, `${agentName}.golden.md`);
  const relPath = path.relative(FRAMEWORK_ROOT, agentFile);

  if (MANUAL_AGENTS.has(agentName)) {
    console.log(`  MANUAL  ${agentName}`);
    skipped++;
    continue;
  }

  if (fs.existsSync(goldenPath) && !FORCE) {
    console.log(`  EXISTS  ${agentName}`);
    skipped++;
    continue;
  }

  const body = getBody(content);
  const sections = extractH2Sections(body);
  const tableRows = countTableRows(body);
  const golden = generateGolden(agentName, relPath, fm, sections, tableRows);

  if (DRY_RUN) {
    console.log(`  DRY-RUN ${agentName}  (${sections.length} sections, ${tableRows} table rows)`);
  } else {
    try {
      fs.writeFileSync(goldenPath, golden, 'utf-8');
      console.log(`  CREATED ${agentName}  (${sections.length} sections, ${tableRows} table rows)`);
      generated++;
    } catch (err) {
      console.error(`  ERROR   ${agentName}: ${err.message}`);
      errors++;
    }
  }
}

console.log(`\n${DRY_RUN ? 'DRY-RUN' : 'Done'}: ${generated} generated, ${skipped} skipped, ${errors} errors`);
