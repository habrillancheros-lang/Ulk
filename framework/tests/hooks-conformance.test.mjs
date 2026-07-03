// hooks-conformance.test.mjs — W3 (ANTI-ENTROPY) : conformité doc↔code des hooks.
//
// L'entropie interne de ulk = divergence silencieuse entre ce qu'un protocole
// _shared/ documente et ce que le hook implémente réellement. Cas concret (2026-07-01) :
// `sentinel-protocol.md` documentait un `mode: gate` que `sentinel.sh` n'implémentait pas.
//
// Ce test applique la philosophie de verify (65) à l'outillage de ulk lui-même
// (dogfooding) : chaque mode déclaré dans un bloc-contrat `<!-- ulk:hook-contract -->`
// doit avoir une branche de décision dans le hook, et réciproquement. Paramétrable par
// (protocole, hook) — il suffit d'ajouter un bloc-contrat à un autre protocole.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';

const HERE = dirname(fileURLToPath(import.meta.url));
const REPO = join(HERE, '..', '..');
const SHARED = join(HERE, '..', 'agents', '_shared');

// --- Parseurs purs (testés en isolation par les méta-tests plus bas) ---

// Extrait les blocs-contrat d'un protocole. Un bloc :
//   <!-- ulk:hook-contract
//   hook: framework/tools/hooks/sentinel.sh
//   modes: log, remind, gate, off
//   -->
export function parseContracts(protocolText) {
  const contracts = [];
  const re = /<!--\s*ulk:hook-contract\s*([\s\S]*?)-->/g;
  let m;
  while ((m = re.exec(protocolText)) !== null) {
    const body = m[1];
    const startLine = protocolText.slice(0, m.index).split('\n').length;
    const hook = (body.match(/hook:\s*(\S+)/) || [])[1] || null;
    const modes = (body.match(/modes:\s*([^\n]+)/) || [])[1] || '';
    contracts.push({
      hook,
      modes: modes.split(',').map((s) => s.trim()).filter(Boolean),
      line: startLine,
    });
  }
  return contracts;
}

// Modes réellement implémentés par un hook, commentaires de ligne exclus.
// Distinction sémantique (une affectation n'est PAS une branche de décision) :
//   - `branches` : modes avec une vraie branche `mode == "x"` (décision distincte)
//   - `dflt`     : le mode par défaut, 1ʳᵉ affectation littérale `mode = "x"` (fallthrough)
// Un mode compte comme implémenté s'il a une branche OU est le défaut. Une simple
// réaffectation `mode = "gate"` ailleurs ne suffit donc pas à simuler une branche.
export function implementedModes(hookText) {
  const branches = new Map(); // mode -> 1-indexed line, via `mode == "x"`
  let dflt = null; // { mode, line } via la 1ʳᵉ affectation `mode = "x"`
  hookText.split('\n').forEach((raw, i) => {
    if (raw.trim().startsWith('#')) return; // ligne de commentaire pure
    const cmp = /\bmode\s*==\s*"(\w+)"/g; // comparaison stricte (branche)
    let m;
    while ((m = cmp.exec(raw)) !== null) {
      if (!branches.has(m[1])) branches.set(m[1], i + 1);
    }
    if (dflt === null) {
      const asg = raw.match(/\bmode\s*=\s*"(\w+)"/); // affectation (un seul =)
      if (asg) dflt = { mode: asg[1], line: i + 1 };
    }
  });
  return { branches, dflt };
}

// Retourne les divergences dans les deux sens.
export function checkConformance({ modesDoc, hookText, hookPath, protocolPath, contractLine }) {
  const { branches, dflt } = implementedModes(hookText);
  const lineOf = (mo) => (branches.has(mo) ? branches.get(mo) : dflt && dflt.mode === mo ? dflt.line : 0);
  const implemented = new Set(branches.keys());
  if (dflt) implemented.add(dflt.mode);
  const documented = new Set(modesDoc);
  const missingImpl = modesDoc
    .filter((mo) => !implemented.has(mo))
    .map((mo) => `${protocolPath}:${contractLine} — mode "${mo}" documenté mais sans branche de décision ni défaut dans ${hookPath}`);
  const undocumented = [...implemented]
    .filter((mo) => !documented.has(mo))
    .map((mo) => `${hookPath}:${lineOf(mo)} — mode "${mo}" implémenté mais non documenté dans ${protocolPath}`);
  return { missingImpl, undocumented };
}

// --- Test réel : chaque bloc-contrat des protocoles _shared/ ---

const contractFiles = readdirSync(SHARED)
  .filter((f) => f.endsWith('.md'))
  .map((f) => ({ path: join(SHARED, f), rel: `framework/agents/_shared/${f}` }))
  .filter((f) => readFileSync(f.path, 'utf8').includes('ulk:hook-contract'));

test('au moins un hook déclare un bloc-contrat (sentinel)', () => {
  assert.ok(contractFiles.length >= 1, 'aucun bloc ulk:hook-contract trouvé dans _shared/');
  assert.ok(
    contractFiles.some((f) => f.rel.includes('sentinel')),
    'le protocole sentinel doit déclarer un bloc-contrat',
  );
});

for (const f of contractFiles) {
  const protocolText = readFileSync(f.path, 'utf8');
  for (const c of parseContracts(protocolText)) {
    test(`conformité doc↔code — ${f.rel} → ${c.hook}`, () => {
      assert.ok(c.hook, `bloc-contrat sans champ hook dans ${f.rel}`);
      assert.ok(c.modes.length, `bloc-contrat sans modes dans ${f.rel}`);
      const hookText = readFileSync(join(REPO, c.hook), 'utf8');
      const { missingImpl, undocumented } = checkConformance({
        modesDoc: c.modes,
        hookText,
        hookPath: c.hook,
        protocolPath: f.rel,
        contractLine: c.line,
      });
      const problems = [...missingImpl, ...undocumented];
      assert.equal(problems.length, 0, `divergence doc↔code :\n${problems.join('\n')}`);
    });
  }
}

// --- Méta-tests : prouver que le détecteur attrape les deux sens de dérive ---
// (sinon un test qui passe toujours donnerait une fausse assurance)

test('méta — détecte un mode documenté mais non implémenté (rejoue mode:gate pré-W1)', () => {
  const fakeHook = [
    'mode = "remind"',
    'if mode == "off": sys.exit(0)',
    'if mode == "log": allow()',
    '# mode gate: pas encore implémenté (juste ce commentaire)',
  ].join('\n');
  const { missingImpl } = checkConformance({
    modesDoc: ['log', 'remind', 'gate', 'off'],
    hookText: fakeHook,
    hookPath: 'fake.sh',
    protocolPath: 'fake.md',
    contractLine: 1,
  });
  assert.equal(missingImpl.length, 1);
  assert.match(missingImpl[0], /"gate" documenté mais sans branche/);
});

test('méta — détecte un mode implémenté mais non documenté (dérive inverse)', () => {
  const fakeHook = [
    'mode = "remind"',
    'if mode == "log": allow()',
    'if mode == "paranoid": block_everything()',
  ].join('\n');
  const { undocumented } = checkConformance({
    modesDoc: ['log', 'remind'],
    hookText: fakeHook,
    hookPath: 'fake.sh',
    protocolPath: 'fake.md',
    contractLine: 1,
  });
  assert.equal(undocumented.length, 1);
  assert.match(undocumented[0], /"paranoid" implémenté mais non documenté/);
});

test('méta — une mention en commentaire seule ne compte pas comme implémentée', () => {
  const { branches } = implementedModes('# this mode == "ghost" is only a comment\ncode_line = 1');
  assert.equal(branches.has('ghost'), false, 'un mode cité uniquement en commentaire ne doit pas compter');
});

test('méta — une réaffectation (hors défaut) ne vaut pas une branche de décision', () => {
  // gate n'apparaît QUE comme réaffectation, jamais comme `mode == "gate"` → non implémenté.
  const fakeHook = [
    'mode = "remind"', // défaut légitime
    'if mode == "log": allow()',
    'mode = "gate"', // simple affectation, PAS une branche de décision
  ].join('\n');
  const { missingImpl } = checkConformance({
    modesDoc: ['log', 'remind', 'gate'],
    hookText: fakeHook,
    hookPath: 'fake.sh',
    protocolPath: 'fake.md',
    contractLine: 1,
  });
  assert.equal(missingImpl.length, 1);
  assert.match(missingImpl[0], /"gate" documenté mais sans branche/);
});
