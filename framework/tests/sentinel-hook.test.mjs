// sentinel-hook.test.mjs — W1 (ANTI-ENTROPY) : sémantique `mode: gate` (proof-of-work)
//
// Le hook sentinel.sh lit .ulk/config.json + .ulk/sentinel-cleared dans le cwd,
// journalise dans .ulk-reports/sentinel-log.jsonl, et décide via un bloc python3.
// On l'exerce dans un répertoire temporaire isolé, en lui pipant l'entrée JSON
// d'un PreToolUse (tool_name=Bash), et on vérifie la décision sur stdout.
//
// Invariants couverts :
//   - gate : le flag .ulk/sentinel-cleared seul NE débloque plus (proof-of-work)
//   - gate : passage autorisé uniquement si preuve `pass` fraîche pour chaque agent
//   - gate : message de blocage nomme le(s) check(s) manquant(s)
//   - fail-safe : projet sans .ulk/config.json → exit 0, jamais de blocage
//   - non-régression : remind accepte le flag cleared ; log laisse toujours passer
//   - bypass toujours tracé dans le log

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { mkdtempSync, writeFileSync, mkdirSync, readFileSync, existsSync, utimesSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';

const HERE = dirname(fileURLToPath(import.meta.url));
const HOOK = join(HERE, '..', 'tools', 'hooks', 'sentinel.sh');

// python3 requis (le hook s'auto-neutralise sinon — inutile de tester dans ce cas)
const hasPython = spawnSync('python3', ['--version']).status === 0;

function freshTs(offsetSeconds = 0) {
  // Format attendu par le hook : "%Y-%m-%dT%H:%M:%SZ" (sans fraction de seconde)
  const d = new Date(Date.now() - offsetSeconds * 1000);
  return d.toISOString().replace(/\.\d+Z$/, 'Z');
}

function makeProject({ config, cleared, proofs = [] } = {}) {
  const dir = mkdtempSync(join(tmpdir(), 'ulk-sentinel-'));
  mkdirSync(join(dir, '.ulk'), { recursive: true });
  mkdirSync(join(dir, '.ulk-reports'), { recursive: true });
  if (config !== undefined) {
    writeFileSync(join(dir, '.ulk', 'config.json'), JSON.stringify(config));
  }
  if (cleared) {
    const flag = join(dir, '.ulk', 'sentinel-cleared');
    writeFileSync(flag, '');
    if (typeof cleared === 'number') {
      const t = (Date.now() - cleared * 1000) / 1000;
      utimesSync(flag, t, t);
    }
  }
  if (proofs.length) {
    const lines = proofs.map((p) => JSON.stringify(p)).join('\n') + '\n';
    writeFileSync(join(dir, '.ulk-reports', 'sentinel-log.jsonl'), lines);
  }
  return dir;
}

function runHook(dir, command, env = {}) {
  const input = JSON.stringify({ tool_name: 'Bash', tool_input: { command } });
  const res = spawnSync('bash', [HOOK], {
    cwd: dir,
    input,
    encoding: 'utf8',
    env: { ...process.env, ...env },
  });
  const blocked = res.stdout.includes('"decision": "block"');
  return { blocked, stdout: res.stdout, status: res.status };
}

function readLog(dir) {
  const p = join(dir, '.ulk-reports', 'sentinel-log.jsonl');
  if (!existsSync(p)) return [];
  return readFileSync(p, 'utf8').trim().split('\n').filter(Boolean).map((l) => JSON.parse(l));
}

const gateConfig = { sentinel: { mode: 'gate', cleared_ttl_seconds: 1800 } };

test('gate — flag cleared seul ne débloque plus (proof-of-work)', { skip: !hasPython }, () => {
  const dir = makeProject({ config: gateConfig, cleared: true });
  const { blocked } = runHook(dir, 'git push origin main');
  assert.equal(blocked, true, 'gate doit bloquer malgré le flag cleared sans preuve');
});

test('gate — passe si preuve pass fraîche pour chaque agent de la cascade', { skip: !hasPython }, () => {
  const dir = makeProject({
    config: gateConfig,
    proofs: [
      { ts: freshTs(60), agent: 'xavier', result: 'pass', trigger: 'pre-push' },
      { ts: freshTs(30), agent: 'ed209', result: 'pass', trigger: 'pre-push' },
    ],
  });
  const { blocked } = runHook(dir, 'git push origin main');
  assert.equal(blocked, false, 'gate doit laisser passer quand toutes les preuves sont fraîches');
});

test('gate — bloque si une seule preuve manque, et nomme le check', { skip: !hasPython }, () => {
  const dir = makeProject({
    config: gateConfig,
    proofs: [{ ts: freshTs(60), agent: 'xavier', result: 'pass', trigger: 'pre-push' }],
  });
  const { blocked, stdout } = runHook(dir, 'git push origin main');
  assert.equal(blocked, true, 'ed209 manquant → bloqué');
  assert.match(stdout, /ed209/, 'le message doit nommer le check manquant');
});

test('gate — preuve périmée (hors TTL) ne compte pas', { skip: !hasPython }, () => {
  const dir = makeProject({
    config: gateConfig,
    proofs: [
      { ts: freshTs(60), agent: 'xavier', result: 'pass', trigger: 'pre-push' },
      { ts: freshTs(3600), agent: 'ed209', result: 'pass', trigger: 'pre-push' }, // > 1800s
    ],
  });
  const { blocked } = runHook(dir, 'git push origin main');
  assert.equal(blocked, true, 'une preuve hors TTL est ignorée → bloqué');
});

test('gate — preuve fail ne débloque pas', { skip: !hasPython }, () => {
  const dir = makeProject({
    config: gateConfig,
    proofs: [
      { ts: freshTs(60), agent: 'xavier', result: 'pass', trigger: 'pre-push' },
      { ts: freshTs(30), agent: 'ed209', result: 'fail', trigger: 'pre-push' },
    ],
  });
  const { blocked } = runHook(dir, 'git push origin main');
  assert.equal(blocked, true, 'result=fail ≠ pass → bloqué');
});

test('gate — pre-deploy exige picsou + ed209', { skip: !hasPython }, () => {
  const dir = makeProject({
    config: gateConfig,
    proofs: [
      { ts: freshTs(60), agent: 'picsou', result: 'pass', trigger: 'pre-deploy' },
      { ts: freshTs(30), agent: 'ed209', result: 'pass', trigger: 'pre-deploy' },
    ],
  });
  const { blocked } = runHook(dir, 'vercel deploy --prod');
  assert.equal(blocked, false, 'cascade pre-deploy complète → passe');
});

test('fail-safe — projet sans .ulk/config.json ne bloque jamais', { skip: !hasPython }, () => {
  const dir = mkdtempSync(join(tmpdir(), 'ulk-sentinel-noconf-'));
  const { blocked, status } = runHook(dir, 'git push origin main');
  assert.equal(blocked, false);
  assert.equal(status, 0);
});

test('non-régression — remind accepte le flag cleared', { skip: !hasPython }, () => {
  const dir = makeProject({ config: { sentinel: { mode: 'remind' } }, cleared: true });
  const { blocked } = runHook(dir, 'git push origin main');
  assert.equal(blocked, false, 'remind inchangé : le flag suffit');
});

test('non-régression — remind sans flag bloque', { skip: !hasPython }, () => {
  const dir = makeProject({ config: { sentinel: { mode: 'remind' } } });
  const { blocked } = runHook(dir, 'git push origin main');
  assert.equal(blocked, true);
});

test('non-régression — mode log laisse toujours passer', { skip: !hasPython }, () => {
  const dir = makeProject({ config: { sentinel: { mode: 'log' } } });
  const { blocked } = runHook(dir, 'git push origin main');
  assert.equal(blocked, false);
});

test('bypass — [BYPASS: raison] passe et reste tracé', { skip: !hasPython }, () => {
  const dir = makeProject({ config: gateConfig });
  const { blocked } = runHook(dir, '[BYPASS: hotfix urgent] git push origin main');
  assert.equal(blocked, false, 'bypass one-shot passe même en gate');
  const log = readLog(dir);
  assert.ok(log.some((e) => e.action === 'bypassed'), 'le bypass doit être journalisé');
});

test('bypass — SENTINEL_BYPASS=1 (env) passe et reste tracé', { skip: !hasPython }, () => {
  const dir = makeProject({ config: gateConfig });
  const { blocked } = runHook(dir, 'git push origin main', { SENTINEL_BYPASS: '1' });
  assert.equal(blocked, false);
  const log = readLog(dir);
  assert.ok(log.some((e) => e.reason === 'env_bypass'), 'env_bypass journalisé');
});

// --- Durcissements suite à la revue (bugs #1 ts futur, #2 log corrompu, #3 cross-cascade, #4 casse) ---

test('gate — preuve avec ts futur ne compte pas (borne temporelle basse)', { skip: !hasPython }, () => {
  const dir = makeProject({
    config: gateConfig,
    proofs: [
      { ts: freshTs(60), agent: 'xavier', result: 'pass', trigger: 'pre-push' },
      { ts: freshTs(-120), agent: 'ed209', result: 'pass', trigger: 'pre-push' }, // 120s dans le futur
    ],
  });
  const { blocked } = runHook(dir, 'git push origin main');
  assert.equal(blocked, true, 'un ts futur forgé ne doit pas rester "frais" → bloqué');
});

test('gate — preuve d\'une autre cascade ne compte pas (isolation trigger)', { skip: !hasPython }, () => {
  const dir = makeProject({
    config: gateConfig,
    proofs: [
      { ts: freshTs(60), agent: 'xavier', result: 'pass', trigger: 'pre-push' },
      { ts: freshTs(30), agent: 'ed209', result: 'pass', trigger: 'pre-deploy' }, // mauvais trigger
    ],
  });
  const { blocked, stdout } = runHook(dir, 'git push origin main');
  assert.equal(blocked, true, 'preuve ed209 pre-deploy ne satisfait pas un pre-push');
  assert.match(stdout, /ed209/, 'ed209 nommé comme manquant');
});

test('gate — log corrompu (non-UTF-8) bloque (fail-closed, pas fail-open silencieux)', { skip: !hasPython }, () => {
  const dir = makeProject({ config: gateConfig });
  // écraser le log avec des octets non décodables en UTF-8
  writeFileSync(join(dir, '.ulk-reports', 'sentinel-log.jsonl'), Buffer.from([0xff, 0xfe, 0x00, 0x80]));
  const { blocked } = runHook(dir, 'git push origin main');
  assert.equal(blocked, true, 'un log illisible ne doit pas ouvrir le gate');
});

test('classification — casse ignorée (Git push matche en pre-push)', { skip: !hasPython }, () => {
  const dir = makeProject({ config: { sentinel: { mode: 'remind' } } });
  const { blocked } = runHook(dir, 'Git push origin main');
  assert.equal(blocked, true, 'Git (majuscule) doit être classé pre-push, pas ignoré');
});

// --- W2 : verify dans la cascade pre-push (faru + cartes poussées) ---

const hasGit = spawnSync('git', ['--version']).status === 0;

function makeGitProject({ config, cleared, proofs = [], stageCard = null, faru = true } = {}) {
  const dir = makeProject({ config, cleared, proofs });
  if (faru) mkdirSync(join(dir, 'docs', 'backlog'), { recursive: true });
  spawnSync('git', ['init', '-q'], { cwd: dir });
  if (stageCard) {
    const rel = join('docs', 'backlog', stageCard, 'CARD.md');
    mkdirSync(join(dir, 'docs', 'backlog', stageCard), { recursive: true });
    writeFileSync(join(dir, rel), '---\nstatus: wip\n---\n# card\n');
    spawnSync('git', ['add', rel], { cwd: dir });
  }
  return dir;
}

const skipW2 = !hasPython || !hasGit;

test('W2 — gate : carte poussée exige aussi une preuve verify', { skip: skipW2 }, () => {
  const dir = makeGitProject({
    config: gateConfig,
    stageCard: '2026-07-04-task-demo',
    proofs: [
      { ts: freshTs(60), agent: 'xavier', result: 'pass', trigger: 'pre-push' },
      { ts: freshTs(30), agent: 'ed209', result: 'pass', trigger: 'pre-push' },
      // pas de preuve verify
    ],
  });
  const { blocked, stdout } = runHook(dir, 'git push origin main');
  assert.equal(blocked, true, 'verify manquant → bloqué');
  assert.match(stdout, /verify/i, 'le message doit nommer verify');
});

test('W2 — gate : preuve verify pass débloque', { skip: skipW2 }, () => {
  const dir = makeGitProject({
    config: gateConfig,
    stageCard: '2026-07-04-task-demo',
    proofs: [
      { ts: freshTs(60), agent: 'xavier', result: 'pass', trigger: 'pre-push' },
      { ts: freshTs(30), agent: 'ed209', result: 'pass', trigger: 'pre-push' },
      { ts: freshTs(10), agent: 'verify', result: 'pass', trigger: 'pre-push' },
    ],
  });
  const { blocked } = runHook(dir, 'git push origin main');
  assert.equal(blocked, false, 'cascade complète (verify inclus) → passe');
});

test('W2 — gate : aucune carte poussée → verify non requis (skip)', { skip: skipW2 }, () => {
  const dir = makeGitProject({
    config: gateConfig,
    faru: true, // docs/backlog existe mais rien de staged
    proofs: [
      { ts: freshTs(60), agent: 'xavier', result: 'pass', trigger: 'pre-push' },
      { ts: freshTs(30), agent: 'ed209', result: 'pass', trigger: 'pre-push' },
    ],
  });
  const { blocked } = runHook(dir, 'git push origin main');
  assert.equal(blocked, false, 'pas de carte touchée → verify skip → xavier+ed209 suffisent');
});

test('W2 — projet non-faru : verify jamais ajouté', { skip: skipW2 }, () => {
  const dir = makeGitProject({
    config: gateConfig,
    faru: false, // pas de docs/backlog
    stageCard: null,
    proofs: [
      { ts: freshTs(60), agent: 'xavier', result: 'pass', trigger: 'pre-push' },
      { ts: freshTs(30), agent: 'ed209', result: 'pass', trigger: 'pre-push' },
    ],
  });
  const { blocked } = runHook(dir, 'git push origin main');
  assert.equal(blocked, false, 'non-faru → verify hors cascade');
});

test('W2 — remind : carte poussée ne bloque pas au-delà du flag', { skip: skipW2 }, () => {
  const dir = makeGitProject({
    config: { sentinel: { mode: 'remind' } },
    stageCard: '2026-07-04-task-demo',
    cleared: true,
  });
  const { blocked } = runHook(dir, 'git push origin main');
  assert.equal(blocked, false, 'remind : verify informe mais le flag débloque');
});

function git(dir, args) {
  return spawnSync('git', args, {
    cwd: dir,
    encoding: 'utf8',
    env: {
      ...process.env,
      GIT_AUTHOR_NAME: 'test', GIT_AUTHOR_EMAIL: 't@t',
      GIT_COMMITTER_NAME: 'test', GIT_COMMITTER_EMAIL: 't@t',
    },
  });
}

// Carte COMMITTÉE (pas staged) + upstream réel → exerce le chemin `@{u}..HEAD`
// (finding #2 du review W2 : les tests staged seuls ne couvraient pas le range).
function makeGitProjectWithUpstream({ config, proofs = [], cardSlug }) {
  const dir = makeProject({ config, proofs });
  mkdirSync(join(dir, 'docs', 'backlog'), { recursive: true });
  git(dir, ['init', '-q']);
  writeFileSync(join(dir, 'README.md'), '# seed\n');
  git(dir, ['add', 'README.md']);
  git(dir, ['commit', '-qm', 'seed']);
  const remote = mkdtempSync(join(tmpdir(), 'ulk-sentinel-remote-'));
  git(remote, ['init', '--bare', '-q']);
  git(dir, ['remote', 'add', 'origin', remote]);
  git(dir, ['push', '-q', '-u', 'origin', 'HEAD']); // configure l'upstream
  // Carte committée APRÈS le push → présente dans @{u}..HEAD, absente de --cached
  const rel = join('docs', 'backlog', cardSlug, 'CARD.md');
  mkdirSync(join(dir, 'docs', 'backlog', cardSlug), { recursive: true });
  writeFileSync(join(dir, rel), '---\nstatus: wip\n---\n# card\n');
  git(dir, ['add', rel]);
  git(dir, ['commit', '-qm', 'add card']);
  return dir;
}

test('W2 — gate : carte committée (range @{u}..HEAD) exige verify', { skip: skipW2 }, () => {
  const dir = makeGitProjectWithUpstream({
    config: gateConfig,
    cardSlug: '2026-07-04-task-committed',
    proofs: [
      { ts: freshTs(60), agent: 'xavier', result: 'pass', trigger: 'pre-push' },
      { ts: freshTs(30), agent: 'ed209', result: 'pass', trigger: 'pre-push' },
    ],
  });
  // sanity : la carte n'est PAS staged (elle est committée) → seul le range peut la voir
  assert.equal(git(dir, ['diff', '--cached', '--name-only']).stdout.trim(), '');
  const { blocked, stdout } = runHook(dir, 'git push origin HEAD');
  assert.equal(blocked, true, 'carte committée détectée via le range → verify requis → bloqué');
  assert.match(stdout, /verify/i);
});

// Branche neuve SANS upstream (premier push) → `@{u}` échoue → fallback
// origin/main|master. C'est le bug #1 du review W2 (cas d'usage le plus courant).
function makeGitProjectNewBranchNoUpstream({ config, proofs = [], cardSlug }) {
  const dir = makeProject({ config, proofs });
  mkdirSync(join(dir, 'docs', 'backlog'), { recursive: true });
  git(dir, ['init', '-q']);
  writeFileSync(join(dir, 'README.md'), '# seed\n');
  git(dir, ['add', 'README.md']);
  git(dir, ['commit', '-qm', 'seed']);
  const remote = mkdtempSync(join(tmpdir(), 'ulk-sentinel-remote-'));
  git(remote, ['init', '--bare', '-q']);
  git(dir, ['remote', 'add', 'origin', remote]);
  git(dir, ['push', '-q', 'origin', 'HEAD']); // sans -u → crée origin/<default>, pas d'upstream
  git(dir, ['checkout', '-q', '-b', 'feature']); // branche neuve, aucun upstream
  const rel = join('docs', 'backlog', cardSlug, 'CARD.md');
  mkdirSync(join(dir, 'docs', 'backlog', cardSlug), { recursive: true });
  writeFileSync(join(dir, rel), '---\nstatus: wip\n---\n# card\n');
  git(dir, ['add', rel]);
  git(dir, ['commit', '-qm', 'add card']);
  return dir;
}

test('W2 — gate : premier push branche neuve (fallback origin/HEAD) exige verify', { skip: skipW2 }, () => {
  const dir = makeGitProjectNewBranchNoUpstream({
    config: gateConfig,
    cardSlug: '2026-07-04-task-newbranch',
    proofs: [
      { ts: freshTs(60), agent: 'xavier', result: 'pass', trigger: 'pre-push' },
      { ts: freshTs(30), agent: 'ed209', result: 'pass', trigger: 'pre-push' },
    ],
  });
  // pas d'upstream configuré pour `feature`
  assert.notEqual(git(dir, ['rev-parse', '--abbrev-ref', '@{u}']).status, 0, 'feature ne doit pas avoir d\'upstream');
  const { blocked, stdout } = runHook(dir, 'git push origin HEAD');
  assert.equal(blocked, true, 'carte détectée via le fallback branche par défaut → verify requis');
  assert.match(stdout, /verify/i);
});

test('W2 — fail-open : détection git impossible n\'ajoute pas verify', { skip: skipW2 }, () => {
  // docs/backlog existe mais le répertoire n'est PAS un repo git → _git_lines renvoie []
  const dir = makeProject({
    config: gateConfig,
    proofs: [
      { ts: freshTs(60), agent: 'xavier', result: 'pass', trigger: 'pre-push' },
      { ts: freshTs(30), agent: 'ed209', result: 'pass', trigger: 'pre-push' },
    ],
  });
  mkdirSync(join(dir, 'docs', 'backlog'), { recursive: true });
  const { blocked } = runHook(dir, 'git push origin main');
  assert.equal(blocked, false, 'détection HS → verify non requis → gate de base tient');
});
