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

import { test, describe, before } from 'node:test';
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

  test('les modèles sont uniquement opus, sonnet ou haiku', () => {
    const registryPath = path.join(ROOT, 'agents', 'registry.json');
    const registry = JSON.parse(fs.readFileSync(registryPath, 'utf8'));
    const validModels = new Set(['opus', 'sonnet', 'haiku']);

    for (const agent of registry.agents) {
      assert.ok(
        validModels.has(agent.model),
        `model invalide "${agent.model}" pour ${agent.name} (attendu: opus, sonnet ou haiku)`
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

// ── Tests generate-managed-agents.cjs ────────────────────────────────────────

describe('generate-managed-agents.cjs', () => {

  const SCRIPT = path.join(CHEATHEET, 'generate-managed-agents.cjs');
  const MA_DIR = path.join(ROOT, 'managed-agents');

  /** Lance le générateur depuis framework/ (son cwd naturel) */
  function runMA(args = []) {
    return spawnSync(process.execPath, [SCRIPT, ...args], {
      cwd: ROOT,
      encoding: 'utf8',
      timeout: 30_000,
    });
  }

  // Les .agent.yaml sont gitignorés (output généré, non versionné) : sur un checkout
  // propre ils n'existent pas. On les matérialise pour de vrai avant les assertions
  // d'existence — sinon le test dépend d'un artefact non committé (faux négatif en CI).
  before(() => {
    const gen = runMA([]);
    assert.equal(gen.status, 0, `génération préalable des .agent.yaml échouée: ${gen.stderr}`);
  });

  test('le script existe et est lisible', () => {
    assert.ok(fs.existsSync(SCRIPT), 'generate-managed-agents.cjs doit exister');
    const content = fs.readFileSync(SCRIPT, 'utf8');
    assert.ok(content.includes('parseFrontmatter'), 'doit contenir parseFrontmatter');
    assert.ok(content.includes('generateAgentYaml'), 'doit contenir generateAgentYaml');
    assert.ok(content.includes('DRY_RUN'), 'doit gérer --dry-run');
  });

  test('--dry-run sort avec code 0 et produit une sortie non vide', () => {
    const result = runMA(['--dry-run']);
    assert.equal(result.status, 0, `--dry-run doit sortir avec code 0\nstderr: ${result.stderr}`);
    assert.ok(result.stdout.length > 0, 'doit produire une sortie stdout');
  });

  test('--dry-run affiche "[dry]" pour chaque agent planifié', () => {
    const result = runMA(['--dry-run']);
    assert.match(result.stdout, /\[dry\]/, 'doit afficher des lignes "[dry] <fichier>"');
  });

  test('--dry-run indique le nombre d\'agents générés dans la ligne de résumé', () => {
    const result = runMA(['--dry-run']);
    assert.match(
      result.stdout,
      /\[dry-run\] Generated: \d+/,
      'doit afficher "[dry-run] Generated: N"'
    );
  });

  test('--dry-run génère plus de 0 agents (tous les agents .md ont un frontmatter)', () => {
    const result = runMA(['--dry-run']);
    const m = result.stdout.match(/Generated: (\d+)/);
    assert.ok(m, 'ligne Generated introuvable');
    const count = parseInt(m[1], 10);
    assert.ok(count > 0, `doit générer au moins 1 agent, obtenu: ${count}`);
  });

  test('managed-agents/ contient des .agent.yaml générés', () => {
    assert.ok(fs.existsSync(MA_DIR), 'managed-agents/ doit exister');
    // Chercher récursivement des .agent.yaml
    function findYamls(dir) {
      let found = [];
      for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
        const full = path.join(dir, entry.name);
        if (entry.isDirectory() && !entry.name.startsWith('_') && !entry.name.startsWith('.')) {
          found = found.concat(findYamls(full));
        } else if (entry.isFile() && entry.name.endsWith('.agent.yaml')) {
          found.push(full);
        }
      }
      return found;
    }
    const yamls = findYamls(MA_DIR);
    assert.ok(yamls.length > 0, 'managed-agents/ doit contenir des fichiers .agent.yaml');
  });

  test('les .agent.yaml contiennent les clés YAML obligatoires', () => {
    // Tester ed209 (agent connu, toujours présent)
    const ed209 = path.join(MA_DIR, 'audit', 'ed209.agent.yaml');
    assert.ok(fs.existsSync(ed209), 'audit/ed209.agent.yaml doit exister');
    const content = fs.readFileSync(ed209, 'utf8');
    assert.match(content, /^name:/m,        'doit contenir "name:"');
    assert.match(content, /^description:/m, 'doit contenir "description:"');
    assert.match(content, /^model:/m,       'doit contenir "model:"');
    assert.match(content, /^system:/m,      'doit contenir "system:"');
    assert.match(content, /^tools:/m,       'doit contenir "tools:"');
  });

  test('--agent bruce --dry-run génère exactement 1 agent', () => {
    const result = runMA(['--agent', 'bruce', '--dry-run']);
    assert.equal(result.status, 0, `--agent bruce doit sortir avec code 0\nstderr: ${result.stderr}`);
    const m = result.stdout.match(/Generated: (\d+)/);
    assert.ok(m, 'ligne Generated introuvable');
    assert.equal(parseInt(m[1], 10), 1, '--agent bruce doit générer exactement 1 agent');
  });

  test('--agent bruce --dry-run mentionne "bruce" dans la sortie', () => {
    const result = runMA(['--agent', 'bruce', '--dry-run']);
    assert.match(result.stdout, /bruce/, 'la sortie doit mentionner "bruce"');
  });

  test('--agent ed209 --dry-run génère exactement 1 agent et mentionne ed209', () => {
    const result = runMA(['--agent', 'ed209', '--dry-run']);
    assert.equal(result.status, 0, `--agent ed209 doit sortir avec code 0\nstderr: ${result.stderr}`);
    assert.match(result.stdout, /ed209/, 'la sortie doit mentionner "ed209"');
    const m = result.stdout.match(/Generated: (\d+)/);
    assert.ok(m, 'ligne Generated introuvable');
    assert.equal(parseInt(m[1], 10), 1, '--agent ed209 doit générer exactement 1 agent');
  });

  test('--agent sargeras --dry-run génère exactement 1 agent et mentionne sargeras', () => {
    const result = runMA(['--agent', 'sargeras', '--dry-run']);
    assert.equal(result.status, 0, `--agent sargeras doit sortir avec code 0\nstderr: ${result.stderr}`);
    assert.match(result.stdout, /sargeras/, 'la sortie doit mentionner "sargeras"');
    const m = result.stdout.match(/Generated: (\d+)/);
    assert.ok(m, 'ligne Generated introuvable');
    assert.equal(parseInt(m[1], 10), 1, '--agent sargeras doit générer exactement 1 agent');
  });

  test('--agent inconnu --dry-run sort avec code 0 et génère 0 agents', () => {
    const result = runMA(['--agent', '__agent_inexistant__', '--dry-run']);
    assert.equal(result.status, 0, 'sortir avec code 0 même si agent introuvable');
    const m = result.stdout.match(/Generated: (\d+)/);
    assert.ok(m, 'ligne Generated introuvable');
    assert.equal(parseInt(m[1], 10), 0, 'doit générer 0 agents pour un nom inconnu');
  });

  test('le résumé --dry-run mentionne le répertoire de sortie', () => {
    const result = runMA(['--dry-run']);
    assert.match(result.stdout, /Output:/, 'doit afficher "Output: <dir>"');
    assert.match(result.stdout, /managed-agents/, 'le répertoire de sortie doit contenir "managed-agents"');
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

    // Timeout 90s : ~130 outils probés × ~150ms par fork shell sur CI cold-runner
    // (≈ 20s typique, jusqu'à 60s observé sur ubuntu-latest non-warm).
    const result = spawnSync('python3', [script, path.join(ROOT, 'tools', 'cli-registry.json'), '--no-color'], {
      cwd: ROOT,
      encoding: 'utf8',
      timeout: 90_000,
    });

    // Le script peut retourner 0 ou 1 selon les outils installés — jamais autre chose
    assert.ok(
      result.status === 0 || result.status === 1,
      `check-tools.py doit sortir avec 0 ou 1, obtenu: ${result.status} (signal=${result.signal})`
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
