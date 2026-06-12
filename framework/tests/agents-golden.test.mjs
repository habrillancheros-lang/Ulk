/**
 * tests/agents-golden.test.mjs — Tests de régression structurelle pour les agents pivots.
 *
 * Lit les fichiers framework/tests/agents/<agent>.golden.md, parse le frontmatter,
 * et valide les assertions structurelles contre l'agent référencé.
 *
 * Usage : node --test framework/tests/agents-golden.test.mjs
 *
 * Pourquoi structural plutôt que live : déterministe, gratuit, rapide. Détecte
 * qu'une modif silencieuse a supprimé une section critique, un pattern
 * d'invocation, ou une entrée du frontmatter — sans appel API.
 *
 * ULK-181 — Spec : docs/spec.md § Phase 4.A
 */

import { test, describe } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const FRAMEWORK_ROOT = path.resolve(__dirname, '..');
const GOLDEN_DIR = path.join(__dirname, 'agents');

// ── Mini YAML parser : key/value + listes simples (- item) ────────────────────
//
// Volontairement minimal : pas de dépendance, gère le sous-ensemble utilisé
// dans nos golden files. Si on a besoin de plus (ancres, multi-line strings),
// on basculera sur js-yaml.

function parseFrontmatter(raw) {
  const match = raw.match(/^---\r?\n([\s\S]*?)\r?\n---\r?\n?/);
  if (!match) return { data: {}, body: raw };
  const yaml = match[1];
  const body = raw.slice(match[0].length);
  const data = parseYaml(yaml);
  return { data, body };
}

function parseYaml(yaml) {
  const out = {};
  const lines = yaml.split(/\r?\n/);
  let currentKey = null;
  let currentList = null;

  for (const line of lines) {
    if (!line.trim() || line.trim().startsWith('#')) continue;

    const listItem = line.match(/^\s+-\s+(.*)$/);
    if (listItem && currentList) {
      currentList.push(unquote(listItem[1].trim()));
      continue;
    }

    const kv = line.match(/^([A-Za-z_][\w-]*)\s*:\s*(.*)$/);
    if (kv) {
      const key = kv[1];
      const value = kv[2].trim();
      if (value === '' || value === '[]') {
        out[key] = [];
        currentKey = key;
        currentList = out[key];
      } else {
        out[key] = unquote(value);
        currentKey = key;
        currentList = null;
      }
    }
  }
  return out;
}

function unquote(s) {
  if ((s.startsWith('"') && s.endsWith('"')) || (s.startsWith("'") && s.endsWith("'"))) {
    return s.slice(1, -1);
  }
  return s;
}

// ── Discovery : chaque .golden.md devient un describe() ───────────────────────

function discoverGoldenFiles() {
  if (!fs.existsSync(GOLDEN_DIR)) return [];
  return fs.readdirSync(GOLDEN_DIR)
    .filter(f => f.endsWith('.golden.md'))
    .map(f => path.join(GOLDEN_DIR, f));
}

// ── Assertions ────────────────────────────────────────────────────────────────

function assertFrontmatter(agentData, expected, agentName) {
  for (const [key, want] of Object.entries(expected)) {
    const got = agentData[key];
    assert.equal(got, want, `[${agentName}] frontmatter.${key} attendu "${want}", obtenu "${got}"`);
  }
}

function assertRequiredSections(body, sections, agentName) {
  for (const section of sections) {
    const re = new RegExp('^##\\s+' + escapeRegex(section) + '\\s*$', 'm');
    assert.match(body, re, `[${agentName}] section manquante : "## ${section}"`);
  }
}

function assertPatterns(body, patterns, agentName, kind) {
  for (const pattern of patterns) {
    const present = body.includes(pattern);
    if (kind === 'required') {
      assert.ok(present, `[${agentName}] pattern requis manquant : "${pattern}"`);
    } else {
      assert.ok(!present, `[${agentName}] pattern interdit présent : "${pattern}"`);
    }
  }
}

function assertMinTableRows(body, min, agentName) {
  const rows = body.match(/^\|.*\|.*$/gm) || [];
  assert.ok(rows.length >= min, `[${agentName}] tableaux : ${rows.length} lignes trouvées, ${min} attendues minimum`);
}

function escapeRegex(s) {
  return s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

// ── Test suite ────────────────────────────────────────────────────────────────

const goldenFiles = discoverGoldenFiles();

describe('agents-golden : régression structurelle des agents pivots', () => {

  test('au moins 1 golden file découvert', () => {
    assert.ok(goldenFiles.length > 0, `aucun .golden.md trouvé dans ${GOLDEN_DIR}`);
  });

  for (const goldenPath of goldenFiles) {
    const goldenName = path.basename(goldenPath, '.golden.md');

    describe(goldenName, () => {
      const goldenRaw = fs.readFileSync(goldenPath, 'utf8');
      const { data: spec } = parseFrontmatter(goldenRaw);

      test('frontmatter golden valide (path + agent)', () => {
        assert.ok(spec.path, `golden file ${goldenName}.golden.md manque "path:"`);
        assert.ok(spec.agent, `golden file ${goldenName}.golden.md manque "agent:"`);
      });

      const agentPath = path.join(FRAMEWORK_ROOT, spec.path);

      test('agent référencé existe sur disque', () => {
        assert.ok(fs.existsSync(agentPath), `agent introuvable : ${spec.path}`);
      });

      const agentRaw = fs.existsSync(agentPath) ? fs.readFileSync(agentPath, 'utf8') : '';
      const { data: agentFm, body: agentBody } = parseFrontmatter(agentRaw);

      test('frontmatter agent : champs attendus', () => {
        const expected = {
          name: spec.expect_name,
          type: spec.expect_type,
          model: spec.expect_model,
        };
        // Filtrer les attentes non spécifiées
        const filtered = Object.fromEntries(
          Object.entries(expected).filter(([, v]) => v !== undefined && v !== '')
        );
        assertFrontmatter(agentFm, filtered, goldenName);
      });

      test('sections H2 requises présentes', () => {
        assertRequiredSections(agentBody, spec.required_sections || [], goldenName);
      });

      test('patterns requis présents dans le corps', () => {
        assertPatterns(agentBody, spec.required_patterns || [], goldenName, 'required');
      });

      test('patterns interdits absents du corps', () => {
        assertPatterns(agentBody, spec.forbidden_patterns || [], goldenName, 'forbidden');
      });

      test('volume tableaux minimum (proxy pour table d\'intentions / commandes)', () => {
        if (spec.min_table_rows) {
          const min = parseInt(spec.min_table_rows, 10);
          assertMinTableRows(agentBody, min, goldenName);
        }
      });
    });
  }
});

// ── Registry invariants ───────────────────────────────────────────────────────
// CONSOLIDATION-2 — agent-id-automation : garantit l'unicité des IDs globaux.
// Les catégories frontend et vps ont une numérotation locale intentionnelle.

const REGISTRY_PATH = path.join(FRAMEWORK_ROOT, 'agents', 'registry.json');
const LOCAL_ID_CATEGORIES = new Set(['frontend', 'vps']);

describe('registry : invariants structurels', () => {
  test('registry.json existe et est lisible', () => {
    assert.ok(fs.existsSync(REGISTRY_PATH), `registry.json introuvable : ${REGISTRY_PATH}`);
  });

  const registry = fs.existsSync(REGISTRY_PATH)
    ? JSON.parse(fs.readFileSync(REGISTRY_PATH, 'utf8'))
    : { agents: [] };

  test('registry.json contient au moins 50 agents', () => {
    assert.ok(registry.agents.length >= 50, `seulement ${registry.agents.length} agents indexés`);
  });

  test('aucune collision d\'ID dans l\'espace global (hors frontend/ et vps/)', () => {
    const globalAgents = registry.agents.filter(
      a => a.id !== null && a.id !== undefined && !LOCAL_ID_CATEGORIES.has(a.category)
    );
    const seen = new Map();
    const collisions = [];
    for (const agent of globalAgents) {
      if (seen.has(agent.id)) {
        collisions.push(`#${agent.id}: ${seen.get(agent.id)} vs ${agent.name} (${agent.file})`);
      } else {
        seen.set(agent.id, agent.name);
      }
    }
    assert.deepEqual(
      collisions,
      [],
      `Collisions d'ID détectées :\n${collisions.join('\n')}\nRenommer l'agent ajouté en dernier.`
    );
  });

  test('tous les agents ont un champ name non vide', () => {
    const unnamed = registry.agents.filter(a => !a.name);
    assert.deepEqual(unnamed.map(a => a.file), [], 'agents sans name détectés');
  });

  test('uid est globalement unique (frontend/ et vps/ namespacés)', () => {
    const withUid = registry.agents.filter(a => a.uid);
    const seen = new Map();
    const dups = [];
    for (const agent of withUid) {
      if (seen.has(agent.uid)) {
        dups.push(`${agent.uid}: ${seen.get(agent.uid)} vs ${agent.name} (${agent.file})`);
      } else {
        seen.set(agent.uid, agent.name);
      }
    }
    assert.deepEqual(dups, [], `uid dupliqués :\n${dups.join('\n')}`);
    // Les agents VPS doivent porter le préfixe vps- (sinon ils collisionnent
    // avec l'espace global numérique une fois le registry aplati).
    const vpsUnqualified = registry.agents.filter(
      a => a.category === 'vps' && a.uid && !a.uid.startsWith('vps-')
    );
    assert.deepEqual(vpsUnqualified.map(a => a.file), [], 'agents VPS sans préfixe vps- dans uid');
  });
});
