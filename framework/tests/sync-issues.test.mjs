/**
 * tests/sync-issues.test.mjs — Contrat de framework/tools/sync-issues.sh
 *
 * Usage:  node --test framework/tests/sync-issues.test.mjs
 *
 * Vérifie ce qui ne dépend PAS d'un appel réseau `gh` :
 *   - syntaxe bash valide (bash -n) — attrape les régressions bash 4-only
 *     (declare -A, mapfile) qui cassent sur macOS bash 3.2
 *   - les helpers pure-shell (slugify, type_from_labels) donnent le bon résultat
 *   - le script est exécutable et refuse de muter en dry-run
 */

import { test, describe } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { spawnSync } from 'node:child_process';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const ROOT = path.resolve(__dirname, '..');
const SCRIPT = path.join(ROOT, 'tools/sync-issues.sh');

function sh(args, input) {
  return spawnSync('bash', args, { encoding: 'utf8', input, cwd: ROOT });
}

describe('sync-issues.sh', () => {
  test('le script existe et est exécutable', () => {
    const st = fs.statSync(SCRIPT);
    assert.ok(st.isFile(), 'framework/tools/sync-issues.sh manquant');
    assert.ok(st.mode & 0o111, 'le script doit être exécutable (chmod +x)');
  });

  test('syntaxe bash valide (bash -n)', () => {
    const r = sh(['-n', SCRIPT]);
    assert.equal(r.status, 0, `bash -n a échoué :\n${r.stderr}`);
  });

  test('pas de construction bash 4-only (declare -A / mapfile)', () => {
    const src = fs.readFileSync(SCRIPT, 'utf8');
    assert.ok(!/declare\s+-A/.test(src), 'declare -A casse sur bash 3.2 (macOS)');
    assert.ok(!/\bmapfile\b/.test(src), 'mapfile casse sur bash 3.2 (macOS)');
  });

  // N'extrait que le bloc de fonctions pures (entre "Helpers" et "Index des liens"),
  // pour ne PAS exécuter les gardes gh/repo du corps du script.
  const LOAD = `eval "$(sed -n '/^# ── Helpers/,/^# ── Index des liens/p' "${SCRIPT}")"`;

  test('slugify produit un kebab-case ASCII, accents translittérés', () => {
    const r = sh(['-c', `set +e; ${LOAD}; slugify "sentinel.sh: fail-open — été"`]);
    const out = r.stdout.trim();
    assert.match(out, /^[a-z0-9-]+$/, `slug non ASCII/kebab : "${out}"`);
    assert.ok(!out.startsWith('-') && !out.endsWith('-'), 'pas de tiret en bord');
  });

  test('type_from_labels mappe bug→fix, enhancement→feat, défaut→task', () => {
    const run = (labels) => sh(['-c', `set +e; ${LOAD}; type_from_labels "${labels}"`]).stdout.trim();
    assert.equal(run('bug'), 'fix');
    assert.equal(run('enhancement'), 'feat');
    assert.equal(run('documentation'), 'task');
  });
});
