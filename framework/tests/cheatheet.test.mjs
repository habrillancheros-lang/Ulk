/**
 * tests/cheatheet.test.mjs — Tests node:test pour cheatheet/*.cjs
 *
 * Usage:  node --test tests/cheatheet.test.mjs
 * ou:     node --test tests/cheatheet.test.mjs --reporter spec
 *
 * Teste les deux générateurs :
 *   - cheatheet/generate-registry.cjs  (parseFrontmatter, collectAgentFiles, buildRegistry)
 *   - cheatheet/generate-commands.cjs  (listMd, alias generation, mirror/flatten logic)
 */

import { test, describe } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { spawnSync } from 'node:child_process';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const ROOT = path.resolve(__dirname, '..');
const REPO_ROOT = path.resolve(__dirname, '../..');
const CHEATHEET = path.join(ROOT, 'cheatheet');

// ── Helpers ───────────────────────────────────────────────────────────────────

/** Lance un script Node.js et retourne { stdout, stderr, status } */
function runScript(scriptPath, args = []) {
  const result = spawnSync(process.execPath, [scriptPath, ...args], {
    cwd: ROOT,
    encoding: 'utf8',
    timeout: 30_000,
  });
  return result;
}

// ── Tests generate-registry.cjs ───────────────────────────────────────────────

describe('generate-registry.cjs', () => {

  test('le script existe et est lisible', () => {
    const script = path.join(CHEATHEET, 'generate-registry.cjs');
    assert.ok(fs.existsSync(script), 'generate-registry.cjs doit exister');
    const content = fs.readFileSync(script, 'utf8');
    assert.ok(content.includes('parseFrontmatter'), 'doit contenir parseFrontmatter');
    assert.ok(content.includes('buildRegistry'), 'doit contenir buildRegistry');
  });

  test('agents/registry.json existe et est du JSON valide', () => {
    const registryPath = path.join(ROOT, 'agents', 'registry.json');
    assert.ok(fs.existsSync(registryPath), 'agents/registry.json doit exister');
    const raw = fs.readFileSync(registryPath, 'utf8');
    let registry;
    assert.doesNotThrow(() => { registry = JSON.parse(raw); }, 'registry.json doit être du JSON valide');
    assert.ok(Array.isArray(registry.agents), 'registry.agents doit être un tableau');
    assert.ok(registry.agents.length > 0, 'registry.agents doit avoir au moins un agent');
  });

  test('chaque agent du registre a les champs obligatoires', () => {
    const registryPath = path.join(ROOT, 'agents', 'registry.json');
    const registry = JSON.parse(fs.readFileSync(registryPath, 'utf8'));

    for (const agent of registry.agents) {
      assert.ok(agent.name, `agent.name manquant dans : ${JSON.stringify(agent)}`);
      assert.ok(agent.file, `agent.file manquant pour ${agent.name}`);
      assert.ok(agent.category, `agent.category manquant pour ${agent.name}`);
      assert.ok(agent.model, `agent.model manquant pour ${agent.name}`);
    }
  });

  test('les modèles sont uniquement opus ou sonnet', () => {
    const registryPath = path.join(ROOT, 'agents', 'registry.json');
    const registry = JSON.parse(fs.readFileSync(registryPath, 'utf8'));
    const validModels = new Set(['opus', 'sonnet']);

    for (const agent of registry.agents) {
      assert.ok(
        validModels.has(agent.model),
        `model invalide "${agent.model}" pour ${agent.name} (attendu: opus ou sonnet)`
      );
    }
  });

  test('les fichiers référencés dans le registre existent sur disque', () => {
    const registryPath = path.join(ROOT, 'agents', 'registry.json');
    const registry = JSON.parse(fs.readFileSync(registryPath, 'utf8'));
    const missing = [];

    for (const agent of registry.agents) {
      const fullPath = path.join(ROOT, agent.file);
      if (!fs.existsSync(fullPath)) {
        missing.push(agent.file);
      }
    }

    assert.deepEqual(missing, [], `Fichiers manquants dans agents/ : ${missing.join(', ')}`);
  });

  test('generate-registry.cjs s\'exécute sans erreur et produit un registre valide', () => {
    const script = path.join(CHEATHEET, 'generate-registry.cjs');
    const result = runScript(script);
    assert.equal(result.status, 0, `Le script doit sortir avec code 0\nstderr: ${result.stderr}`);

    // Vérifier que registry.json est toujours valide après exécution
    const registryPath = path.join(ROOT, 'agents', 'registry.json');
    const contentAfter = fs.readFileSync(registryPath, 'utf8');
    let after;
    assert.doesNotThrow(() => { after = JSON.parse(contentAfter); });
    assert.ok(after.agents.length > 0, 'le registre doit contenir des agents après régénération');
  });

});

// ── Tests generate-commands.cjs ───────────────────────────────────────────────

describe('generate-commands.cjs', () => {

  test('le script existe et est lisible', () => {
    const script = path.join(CHEATHEET, 'generate-commands.cjs');
    assert.ok(fs.existsSync(script), 'generate-commands.cjs doit exister');
    const content = fs.readFileSync(script, 'utf8');
    assert.ok(content.includes('MIRROR_CATS'), 'doit définir MIRROR_CATS');
    assert.ok(content.includes('FLATTEN_CATS'), 'doit définir FLATTEN_CATS');
  });

  test('commands/ existe après génération', () => {
    const cmdsDir = path.join(ROOT, 'commands');
    assert.ok(fs.existsSync(cmdsDir), 'commands/ doit exister');
    assert.ok(fs.statSync(cmdsDir).isDirectory(), 'commands/ doit être un dossier');
  });

  test('commands/bruce.md existe (root alias)', () => {
    const bruceCmd = path.join(ROOT, 'commands', 'bruce.md');
    assert.ok(fs.existsSync(bruceCmd), 'commands/bruce.md doit exister (root alias)');
  });

  test('generate-commands.cjs --dry-run ne crash pas', () => {
    const script = path.join(CHEATHEET, 'generate-commands.cjs');
    const result = runScript(script, ['--dry-run']);
    assert.equal(result.status, 0, `--dry-run doit sortir avec code 0\nstderr: ${result.stderr}`);
  });

  test('les catégories MIRROR existent dans commands/', () => {
    const mirrorCats = ['analyze', 'deploy', 'frontend', 'test'];
    for (const cat of mirrorCats) {
      const catDir = path.join(ROOT, 'commands', cat);
      // Non-bloquant si une catégorie n'a pas encore d'agents
      if (fs.existsSync(path.join(ROOT, 'agents', cat))) {
        assert.ok(
          fs.existsSync(catDir),
          `commands/${cat}/ doit exister (catégorie MIRROR)`
        );
      }
    }
  });

  test('commands/agents/ contient des fichiers .md', () => {
    const agentsDir = path.join(ROOT, 'commands', 'agents');
    assert.ok(fs.existsSync(agentsDir), 'commands/agents/ doit exister');
    const mdFiles = fs.readdirSync(agentsDir).filter(f => f.endsWith('.md'));
    assert.ok(mdFiles.length > 0, 'commands/agents/ doit contenir des fichiers .md');
  });

  test('l\'alias généré depuis name: dans le frontmatter est correct', () => {
    // Vérifier que bruce.md dans commands/agents/ provient du frontmatter name: bruce
    const bruceAgent = path.join(ROOT, 'agents', 'orchestrators', '25-bruce.md');
    if (fs.existsSync(bruceAgent)) {
      const content = fs.readFileSync(bruceAgent, 'utf8');
      const nameMatch = content.match(/^name:\s*(\S+)/m);
      if (nameMatch) {
        const agentName = nameMatch[1];
        const aliasPath = path.join(ROOT, 'commands', 'agents', `${agentName}.md`);
        assert.ok(
          fs.existsSync(aliasPath),
          `commands/agents/${agentName}.md doit exister (alias du frontmatter name:)`
        );
      }
    }
  });

});

// ── Tests transversaux ────────────────────────────────────────────────────────

describe('cohérence agents/ ↔ commands/ ↔ tools/', () => {

  test('package.json a un champ version valide (semver)', () => {
    const pkgPath = path.join(REPO_ROOT, 'package.json');
    assert.ok(fs.existsSync(pkgPath), 'package.json doit exister');
    const pkg = JSON.parse(fs.readFileSync(pkgPath, 'utf8'));
    assert.match(pkg.version, /^\d+\.\d+\.\d+/, 'version doit respecter semver X.Y.Z');
  });

  test('tools/cli-registry.json est du JSON valide avec un tableau tools', () => {
    const registryPath = path.join(ROOT, 'tools', 'cli-registry.json');
    assert.ok(fs.existsSync(registryPath), 'tools/cli-registry.json doit exister');
    const raw = fs.readFileSync(registryPath, 'utf8');
    let registry;
    assert.doesNotThrow(() => { registry = JSON.parse(raw); }, 'cli-registry.json doit être du JSON valide');
    assert.ok(Array.isArray(registry.tools), 'tools doit être un tableau');
    assert.ok(registry.tools.length > 0, 'cli-registry.json doit contenir au moins un outil');
  });

  test('tools/check-tools.py existe et s\'exécute sans crash', () => {
    const script = path.join(ROOT, 'tools', 'check-tools.py');
    assert.ok(fs.existsSync(script), 'tools/check-tools.py doit exister');

    const result = spawnSync('python3', [script, path.join(ROOT, 'tools', 'cli-registry.json'), '--no-color'], {
      cwd: ROOT,
      encoding: 'utf8',
      timeout: 30_000,
    });

    // Le script peut retourner 0 ou 1 selon les outils installés — jamais autre chose
    assert.ok(
      result.status === 0 || result.status === 1,
      `check-tools.py doit sortir avec 0 ou 1, obtenu: ${result.status}`
    );
    // Doit afficher un score X/Y
    assert.match(result.stdout, /\d+\/\d+/, 'doit afficher un score X/Y tools available');
  });

  test('agents/_shared/ contient les fichiers protocoles attendus', () => {
    const sharedDir = path.join(ROOT, 'agents', '_shared');
    const expectedFiles = [
      'base-rules.md',
      'update-protocol.md',
      'context-protocol.md',
      'cli-tools-protocol.md',
      'stack-detection.md',
      'auditor-base.md',
      'memory-protocol.md',
    ];
    for (const file of expectedFiles) {
      assert.ok(
        fs.existsSync(path.join(sharedDir, file)),
        `agents/_shared/${file} doit exister`
      );
    }
  });

});
