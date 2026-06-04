#!/usr/bin/env node
/**
 * auto-skill-detect.cjs — détecteur de patterns récurrents dans docs/_memory/
 *
 * Usage:
 *   node auto-skill-detect.cjs [--vault <path>] [--min-entries <N>] [--min-docs <M>]
 *                              [--min-score <F>] [--dry-run] [--json]
 *
 * Sortie: JSON array de candidats {slug, keywords, entries[], score, confidence}
 * Spec: framework/agents/_shared/auto-dream-protocol.md § Phase D4.5
 */

'use strict';

const fs = require('fs');
const path = require('path');
const readline = require('readline');

// ─── CLI args ────────────────────────────────────────────────────────────────

const args = process.argv.slice(2);
const getArg = (flag, def) => {
  const i = args.indexOf(flag);
  return i !== -1 && args[i + 1] ? args[i + 1] : def;
};
const hasFlag = (f) => args.includes(f);

const VAULT_DIR   = getArg('--vault', 'docs/_memory');
const MIN_ENTRIES = parseInt(getArg('--min-entries', '20'), 10);  // skip if vault < 20 entries
const MIN_DOCS    = parseInt(getArg('--min-docs', '2'), 10);      // keyword must appear in ≥ 2 docs
const MIN_SCORE   = parseFloat(getArg('--min-score', '0.75'));    // confidence threshold
const DRY_RUN     = hasFlag('--dry-run');
const JSON_OUTPUT = hasFlag('--json');

// ─── Frontmatter parser (lightweight, no external deps) ──────────────────────

function parseFrontmatter(content) {
  const match = content.match(/^---\n([\s\S]*?)\n---/);
  if (!match) return {};
  const fm = {};
  for (const line of match[1].split('\n')) {
    const m = line.match(/^(\w[\w-]*):\s*(.+)/);
    if (m) fm[m[1]] = m[2].trim();
  }
  return fm;
}

function stripFrontmatter(content) {
  return content.replace(/^---\n[\s\S]*?\n---\n?/, '');
}

// ─── Tokenizer + TF-IDF ──────────────────────────────────────────────────────

const STOP_WORDS = new Set([
  'le','la','les','un','une','des','de','du','et','en','à','au','aux',
  'il','elle','ils','elles','on','je','tu','nous','vous',
  'qui','que','quoi','dont','où','ce','cet','cette','ces',
  'est','sont','être','avoir','a','ai','as','avons','avez','ont',
  'si','ou','mais','car','donc','or','ni','comme',
  'the','a','an','of','to','in','is','it','for','on','with','this','that',
  'be','are','was','were','been','have','has','had','do','does','did',
  'can','will','would','should','may','might','must',
  'i','we','you','he','she','they','me','us','him','her','them',
  'and','or','but','if','when','then','not','no','yes',
  // tech stop-words
  'via','dans','par','pour','avec','sans','lors','après','avant',
  'chaque','tout','tous','toute','toutes','même','aussi','plus','moins',
  'depuis','jusqu','durant','pendant','entre','contre','sous','sur',
]);

function tokenize(text) {
  return text
    .toLowerCase()
    .replace(/```[\s\S]*?```/g, '')   // strip code blocks
    .replace(/`[^`]+`/g, '')          // strip inline code
    .replace(/[^a-zàâäéèêëîïôùûü0-9\-_]/g, ' ')
    .split(/\s+/)
    .filter(t => t.length >= 3 && !STOP_WORDS.has(t) && !/^\d+$/.test(t));
}

function termFreq(tokens) {
  const tf = {};
  for (const t of tokens) tf[t] = (tf[t] || 0) + 1;
  return tf;
}

// ─── Jaccard similarity ───────────────────────────────────────────────────────

function jaccard(setA, setB) {
  const inter = new Set([...setA].filter(x => setB.has(x)));
  const union  = new Set([...setA, ...setB]);
  return union.size === 0 ? 0 : inter.size / union.size;
}

// ─── Load vault ───────────────────────────────────────────────────────────────

function loadVault(dir) {
  const docs = [];
  if (!fs.existsSync(dir)) return docs;

  function walk(d) {
    for (const entry of fs.readdirSync(d, { withFileTypes: true })) {
      const p = path.join(d, entry.name);
      if (entry.isDirectory() && !entry.name.startsWith('archive')) {
        walk(p);
      } else if (entry.isFile() && entry.name.endsWith('.md') && entry.name !== '00-MOC.md') {
        const content = fs.readFileSync(p, 'utf8');
        const fm      = parseFrontmatter(content);
        const body    = stripFrontmatter(content);
        const tokens  = tokenize(body);
        docs.push({ path: p, fm, tokens, tokenSet: new Set(tokens), tf: termFreq(tokens) });
      }
    }
  }
  walk(dir);
  return docs;
}

// ─── TF-IDF scoring ──────────────────────────────────────────────────────────

function computeIDF(docs) {
  const df = {};
  for (const doc of docs) {
    for (const term of doc.tokenSet) {
      df[term] = (df[term] || 0) + 1;
    }
  }
  const N = docs.length;
  const idf = {};
  for (const [term, count] of Object.entries(df)) {
    idf[term] = Math.log((N + 1) / (count + 1)) + 1;  // smoothed IDF
  }
  return idf;
}

function topTerms(tf, idf, n = 10) {
  return Object.entries(tf)
    .map(([term, freq]) => [term, freq * (idf[term] || 1)])
    .sort((a, b) => b[1] - a[1])
    .slice(0, n)
    .map(([term]) => term);
}

// ─── Cluster detection ────────────────────────────────────────────────────────

function detectClusters(docs, minDocs, minScore) {
  if (docs.length < 2) return [];

  const idf = computeIDF(docs);

  // For each pair of docs, compute keyword overlap (Jaccard on top-15 terms)
  const docKeywords = docs.map(d => new Set(topTerms(d.tf, idf, 15)));

  // Build adjacency: groups of docs with jaccard ≥ 0.25
  const PAIR_THRESHOLD = 0.25;
  const adj = Array.from({ length: docs.length }, () => []);
  for (let i = 0; i < docs.length; i++) {
    for (let j = i + 1; j < docs.length; j++) {
      const sim = jaccard(docKeywords[i], docKeywords[j]);
      if (sim >= PAIR_THRESHOLD) {
        adj[i].push(j);
        adj[j].push(i);
      }
    }
  }

  // Connected components (Union-Find)
  const parent = docs.map((_, i) => i);
  function find(x) { return parent[x] === x ? x : (parent[x] = find(parent[x])); }
  function unite(x, y) { parent[find(x)] = find(y); }
  for (let i = 0; i < docs.length; i++) {
    for (const j of adj[i]) unite(i, j);
  }

  const groups = {};
  for (let i = 0; i < docs.length; i++) {
    const root = find(i);
    (groups[root] = groups[root] || []).push(i);
  }

  const candidates = [];
  for (const indices of Object.values(groups)) {
    if (indices.length < minDocs) continue;

    const groupDocs  = indices.map(i => docs[i]);
    const groupTerms = indices.map(i => docKeywords[i]);

    // Shared keywords = intersection of all sets in group
    let shared = new Set(groupTerms[0]);
    for (const s of groupTerms.slice(1)) {
      shared = new Set([...shared].filter(t => s.has(t)));
    }

    if (shared.size < 3) continue;

    // Confidence: avg pairwise jaccard of the group
    let pairSum = 0, pairCount = 0;
    for (let a = 0; a < indices.length; a++) {
      for (let b = a + 1; b < indices.length; b++) {
        pairSum += jaccard(groupTerms[a], groupTerms[b]);
        pairCount++;
      }
    }
    const confidence = pairCount > 0 ? pairSum / pairCount : 0;
    if (confidence < minScore) continue;

    // Slug: top 3 shared keywords joined
    const slug = 'auto-' + [...shared].slice(0, 3).sort().join('-').replace(/[^a-z0-9-]/g, '-');

    candidates.push({
      slug,
      keywords: [...shared].sort(),
      entries: groupDocs.map(d => d.path),
      entry_count: groupDocs.length,
      confidence: Math.round(confidence * 100) / 100,
      categories: [...new Set(groupDocs.map(d => d.fm.category || 'unknown'))],
    });
  }

  return candidates.sort((a, b) => b.confidence - a.confidence);
}

// ─── Main ─────────────────────────────────────────────────────────────────────

function main() {
  const docs = loadVault(VAULT_DIR);

  // Below minimum: disable auto-skill generation (spec: < 20 entries → skip)
  if (docs.length < MIN_ENTRIES) {
    const result = {
      status: 'skipped',
      reason: `vault too small (${docs.length} entries < ${MIN_ENTRIES} min)`,
      candidates: [],
    };
    if (JSON_OUTPUT) {
      process.stdout.write(JSON.stringify(result, null, 2) + '\n');
    } else {
      process.stderr.write(`ℹ️  auto-skill-detect: vault too small (${docs.length}/${MIN_ENTRIES}), skipping.\n`);
    }
    process.exit(0);
  }

  const candidates = detectClusters(docs, MIN_DOCS, MIN_SCORE);
  const result = {
    status: 'ok',
    vault: VAULT_DIR,
    scanned: docs.length,
    candidates_found: candidates.length,
    min_confidence: MIN_SCORE,
    dry_run: DRY_RUN,
    candidates,
  };

  if (JSON_OUTPUT) {
    process.stdout.write(JSON.stringify(result, null, 2) + '\n');
  } else {
    if (candidates.length === 0) {
      process.stderr.write(`ℹ️  auto-skill-detect: no patterns found (${docs.length} entries scanned, threshold ${MIN_SCORE}).\n`);
    } else {
      process.stderr.write(`✅ auto-skill-detect: ${candidates.length} pattern(s) found:\n`);
      for (const c of candidates) {
        process.stderr.write(`   • ${c.slug} (${c.entry_count} entries, confidence ${c.confidence})\n`);
      }
    }
    process.stdout.write(JSON.stringify(result, null, 2) + '\n');
  }
}

main();
