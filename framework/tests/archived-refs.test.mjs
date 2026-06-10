// archived-refs.test.mjs — garde-fou anti-références-mortes (lot G, remédiation audit 4 axes 2026-06-10)
//
// Vérifie qu'aucun agent archivé (framework/agents/_archived/) n'est référencé
// de façon opérationnelle dans les corps actifs, les blueprints, les rules et
// les CLAUDE.md. Les mentions historiques (changelogs datés, « (archivé) »,
// absorptions « ex-… ») sont allowlistées.
//
// À rejouer à chaque archivage (kata durabilité, étape 6).

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readdirSync, readFileSync, statSync } from 'node:fs';
import { join, relative } from 'node:path';
import { fileURLToPath } from 'node:url';

const ROOT = join(fileURLToPath(import.meta.url), '..', '..', '..');
const ARCHIVED_DIR = join(ROOT, 'framework', 'agents', '_archived');

// Slugs exclus du scan par nom :
// - orchestrateur : mot français générique (faux positifs massifs)
// - picsou        : nom réutilisé par l'agent actif 56 (ex-killbill)
// - context-audit : homonyme de la skill /context-audit toujours bundlée
// - code-graph    : homonyme du module --with-code-graph (MCP) toujours installable
const EXCLUDED = new Set(['orchestrateur', 'picsou', 'context-audit', 'code-graph']);

// Pour les homonymes exclus ci-dessus, on traque quand même la forme
// « agent numéroté » qui, elle, est sans ambiguïté morte.
const EXACT_PATTERNS = ['context-audit (55)', 'code-graph (63)'];

// Une ligne est allowlistée si elle est manifestement historique.
const ALLOW = [
  /\d{4}-\d{2}-\d{2}\s*·/, // ligne de changelog datée
  /archiv/i,               // « (archivé) », « archived », « archivage »
  /\bex-[a-z]/,            // « ex-killbill », « ex-cutkiller »
  /absorb/i,               // « absorbe », « absorbé par »
  /repris\s+de/i,          // « terrain repris de marketing-maestro »
  /_archived\//,           // chemin vers l'archive
];

function archivedSlugs() {
  return readdirSync(ARCHIVED_DIR)
    .filter((f) => f.endsWith('.md'))
    .map((f) => f.replace(/^\d+-/, '').replace(/\.md$/, ''))
    .filter((s) => !EXCLUDED.has(s));
}

function* mdFiles(dir, skip = []) {
  for (const entry of readdirSync(dir)) {
    const p = join(dir, entry);
    if (skip.some((s) => p.includes(s))) continue;
    const st = statSync(p);
    if (st.isDirectory()) yield* mdFiles(p, skip);
    else if (entry.endsWith('.md')) yield p;
  }
}

function scanScope() {
  const files = [
    ...mdFiles(join(ROOT, 'framework', 'agents'), ['_archived']),
    ...mdFiles(join(ROOT, '.claude', 'rules')),
    join(ROOT, 'CLAUDE.md'),
  ];
  return files;
}

test('aucune référence opérationnelle vers un agent archivé', () => {
  const slugs = archivedSlugs();
  const needles = [...slugs, ...EXACT_PATTERNS];
  const violations = [];

  for (const file of scanScope()) {
    const lines = readFileSync(file, 'utf8').split('\n');
    lines.forEach((line, i) => {
      if (ALLOW.some((re) => re.test(line))) return;
      for (const needle of needles) {
        if (line.toLowerCase().includes(needle.toLowerCase())) {
          violations.push(`${relative(ROOT, file)}:${i + 1} → « ${needle} » : ${line.trim().slice(0, 120)}`);
          break;
        }
      }
    });
  }

  assert.deepEqual(
    violations,
    [],
    `Références mortes vers des agents archivés (réparer ou allowlister si historique) :\n${violations.join('\n')}`,
  );
});
