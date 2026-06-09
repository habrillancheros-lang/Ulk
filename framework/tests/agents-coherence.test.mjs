/**
 * tests/agents-coherence.test.mjs — Méta-cohérence statique du roster d'agents.
 *
 * Quatre checks complémentaires aux tests structurels (agents-golden.test.mjs) :
 *
 *   C1 — Fichiers registry présents sur disque
 *        Tout agent dans registry.json doit avoir son fichier.
 *
 *   C2 — Références _shared/ vivantes
 *        Tout fichier _shared/X.md mentionné dans un agent doit exister.
 *
 *   C3 — Références agents croisées vivantes (bruce + orchestrateurs)
 *        Tout chemin agents/XX-name.md cité dans bruce doit matcher un fichier
 *        connu (résolution par basename — les sous-dossiers sont ignorés).
 *
 *   C4 — Couverture golden tests
 *        Tout agent du registry doit avoir framework/tests/agents/<name>.golden.md.
 *
 * Usage : node --test framework/tests/agents-coherence.test.mjs
 *
 * Philosophie : analyse statique pure, zéro LLM, déterministe, ~ms.
 * Complémentaire à agents-golden (forme) — ici on vérifie les liaisons.
 *
 * SPEC : docs/backlog/2026-06-01-SPEC-agent-behavioral-verify/CARD.md
 */

import { test, describe } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const FRAMEWORK_ROOT = path.resolve(__dirname, '..');
const AGENTS_DIR = path.join(FRAMEWORK_ROOT, 'agents');
const SHARED_DIR = path.join(AGENTS_DIR, '_shared');
const GOLDEN_DIR = path.join(__dirname, 'agents');
const REGISTRY_PATH = path.join(AGENTS_DIR, 'registry.json');

// ── Chargement du registry ────────────────────────────────────────────────────

const registry = JSON.parse(fs.readFileSync(REGISTRY_PATH, 'utf8'));
const agents = registry.agents;

// Ensemble des basenames connus (ex: "25-bruce.md") pour la résolution C3
const knownBasenames = new Set(agents.map(a => path.basename(a.file)));

// Fichiers _shared/ disponibles
const sharedFiles = new Set(fs.readdirSync(SHARED_DIR));

// ── C1 : Fichiers registry présents sur disque ────────────────────────────────

describe('C1 — registry ↔ fichiers disque', () => {
  for (const agent of agents) {
    test(`${agent.name} — fichier présent`, () => {
      const fullPath = path.join(FRAMEWORK_ROOT, agent.file);
      assert.ok(
        fs.existsSync(fullPath),
        `Agent "${agent.name}" déclaré dans registry.json mais fichier introuvable : ${agent.file}`
      );
    });
  }
});

// ── C2 : Références _shared/ vivantes ────────────────────────────────────────

describe('C2 — références _shared/ vivantes', () => {
  for (const agent of agents) {
    const fullPath = path.join(FRAMEWORK_ROOT, agent.file);
    if (!fs.existsSync(fullPath)) continue; // déjà signalé par C1

    const content = fs.readFileSync(fullPath, 'utf8');
    // Capture: _shared/nom-du-fichier.md (dans frontmatter extends: ou dans le body)
    const refs = [...content.matchAll(/_shared\/([\w.-]+\.md)/g)].map(m => m[1]);
    const unique = [...new Set(refs)];

    if (unique.length === 0) continue;

    test(`${agent.name} — _shared/ refs (${unique.length})`, () => {
      const dead = unique.filter(ref => !sharedFiles.has(ref));
      assert.deepStrictEqual(
        dead,
        [],
        `Agent "${agent.name}" référence des fichiers _shared/ inexistants : ${dead.join(', ')}`
      );
    });
  }
});

// ── C3 : Références agents croisées dans bruce ────────────────────────────────
//
// bruce.md cite les autres agents via des chemins comme "agents/00-godspeed.md"
// (sans sous-dossier). On résout par basename : le fichier doit exister quelque
// part sous framework/agents/.
//
// Périmètre : bruce + tous les orchestrateurs (agents citant d'autres agents).
//
// Exclusions :
//   - Refs _shared/ (couvertes par C2)
//   - Self-références (agent qui cite son propre fichier dans des exemples)
//   - Fichiers doc connus non-agents : registry.md, CLAUDE.md, README.md
//   - blueprints/ et bundles/ (non-agents intentionnels)

const NON_AGENT_DOC_FILES = new Set(['registry.md', 'registry.json', 'CLAUDE.md', 'README.md']);

describe('C3 — références agents croisées (bruce + orchestrateurs)', () => {
  const orchestratorFiles = agents
    .filter(a => a.category === 'orchestrators')
    .map(a => ({ name: a.name, basename: path.basename(a.file), fullPath: path.join(FRAMEWORK_ROOT, a.file) }))
    .filter(a => fs.existsSync(a.fullPath));

  for (const { name, basename: selfBasename, fullPath } of orchestratorFiles) {
    const content = fs.readFileSync(fullPath, 'utf8');
    // Capture: agents/XX-name.md ou agents/category/XX-name.md
    const refs = [...content.matchAll(/agents\/([\w/.-]+\.md)/g)].map(m => m[1]);
    const unique = [...new Set(refs)];

    if (unique.length === 0) continue;

    // Self-basenames : "25-bruce.md" ET "bruce.md" (avec/sans préfixe numérique)
    const selfBasenames = new Set([
      selfBasename,
      `${name}.md`,
      selfBasename.replace(/^\d+-/, ''),
    ]);

    test(`${name} — refs agents croisées (${unique.length})`, () => {
      const dead = unique.filter(ref => {
        // _shared/ refs sont couvertes par C2
        if (ref.startsWith('_shared/') || ref.includes('/_shared/')) return false;
        // blueprints/ et bundles/ sont des non-agents intentionnels
        if (ref.includes('blueprints/') || ref.includes('bundles/')) return false;
        const basename = path.basename(ref);
        // Self-référence (avec ou sans préfixe numérique)
        if (selfBasenames.has(basename)) return false;
        // Fichiers doc connus non-agents
        if (NON_AGENT_DOC_FILES.has(basename)) return false;
        // Résolution par basename dans registry
        if (knownBasenames.has(basename)) return false;
        return true;
      });
      assert.deepStrictEqual(
        dead,
        [],
        `Orchestrateur "${name}" cite des fichiers agents introuvables (basename non dans registry) : ${dead.join(', ')}`
      );
    });
  }
});

// ── C4 : Couverture golden tests ──────────────────────────────────────────────

describe('C4 — couverture golden tests', () => {
  for (const agent of agents) {
    test(`${agent.name} — golden test présent`, () => {
      const goldenPath = path.join(GOLDEN_DIR, `${agent.name}.golden.md`);
      assert.ok(
        fs.existsSync(goldenPath),
        `Agent "${agent.name}" n'a pas de golden test : framework/tests/agents/${agent.name}.golden.md manquant`
      );
    });
  }
});
