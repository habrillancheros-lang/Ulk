#!/usr/bin/env node
'use strict';
/**
 * evaluate/benchmark-ulk.cjs — Benchmark reproductible des optimisations token ulk
 *
 * Mesure statiquement (0 appel API, 0 token consommé) les gains de 4 optimisations
 * ulk sur des tâches représentatives. Les signaux nécessitant l'API (cache hits)
 * sont documentés avec les valeurs de référence Anthropic mais non mesurés ici.
 *
 * Usage : node evaluate/benchmark-ulk.cjs [--update-readme]
 * Output : evaluate/results/ulk-YYYY-MM-DD.json  +  console Markdown
 *          Si --update-readme : écrit aussi BENCHMARK.md à la racine du repo
 *
 * CONSOLIDATION-3 — ulk v6.x
 */

const fs   = require('node:fs');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const ROOT       = path.resolve(__dirname, '..');
const FIXTURES   = path.join(__dirname, 'fixtures');
const RESULTS    = path.join(__dirname, 'results');

// Token approximation : len(text) / 4 (cohérent avec les scripts existants)
const tokens = (text) => Math.ceil(text.length / 4);

// ── Helpers ───────────────────────────────────────────────────────────────────

function readFile(p) {
  return fs.existsSync(p) ? fs.readFileSync(p, 'utf8') : null;
}

function pct(baseline, optimized) {
  return Math.round((1 - optimized / baseline) * 100);
}

function ratio(baseline, optimized) {
  return Math.round((optimized / baseline) * 100) / 100;
}

// Extrait les signatures de symboles TypeScript (approximation regex)
// Retourne une liste de lignes "nom(sig): type" ou "class Nom" etc.
function extractSymbols(src) {
  const lines = [];
  const patterns = [
    /^export\s+(?:async\s+)?function\s+\w+[^{;]*/gm,
    /^export\s+(?:abstract\s+)?class\s+\w+[^{]*/gm,
    /^export\s+interface\s+\w+[^{]*/gm,
    /^export\s+type\s+\w+\s*=/gm,
    /^export\s+(?:const|let)\s+\w+[^=\n]*/gm,
    /^\s{2}(?:public\s+|private\s+|protected\s+|readonly\s+)*(?:async\s+)?\w+\s*\([^)]*\)[^{;]*/gm,
  ];
  for (const re of patterns) {
    let m;
    re.lastIndex = 0;
    while ((m = re.exec(src)) !== null) {
      const line = m[0].trim().replace(/\s+/g, ' ');
      if (line.length > 5) lines.push(line);
    }
  }
  // Dédupliquer
  return [...new Set(lines)];
}

// ── T1 : Context overhead — découverte agents ─────────────────────────────────

function benchRegistry() {
  const jsonPath    = path.join(ROOT, 'framework', 'agents', 'registry.json');
  const agentsGlob  = path.join(ROOT, 'framework', 'agents');

  const jsonText = readFile(jsonPath) ?? '';

  // Baseline : lire TOUS les fichiers agents pour découvrir le catalogue
  // (ce que ferait un agent sans registry — lecture naïve du répertoire)
  const skipPatterns = ['_shared', 'blueprints', 'README', 'CLAUDE.md',
                        'registry.md', 'registry.json', 'Readme.md'];
  let allAgentsChars = 0;
  let agentFileCount = 0;

  function walkDir(dir) {
    for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
      const fullPath = path.join(dir, entry.name);
      if (entry.isDirectory()) {
        if (!skipPatterns.some(p => entry.name.includes(p))) walkDir(fullPath);
      } else if (entry.name.endsWith('.md')) {
        if (!skipPatterns.some(p => entry.name.includes(p))) {
          allAgentsChars += fs.statSync(fullPath).size;
          agentFileCount++;
        }
      }
    }
  }
  if (fs.existsSync(agentsGlob)) walkDir(agentsGlob);

  const baselineTokens  = Math.ceil(allAgentsChars / 4);
  const optimizedTokens = tokens(jsonText);

  return {
    id:          'T1',
    label:       'Découverte catalogue — registry',
    description: `Lire les ${agentFileCount} fichiers .md agents vs charger registry.json pour découvrir le catalogue`,
    baseline:    { label: `${agentFileCount} fichiers .md agents`, tokens: baselineTokens, chars: allAgentsChars },
    optimized:   { label: 'registry.json (index structuré)',        tokens: optimizedTokens, chars: jsonText.length },
    savings_pct: pct(baselineTokens, optimizedTokens),
    ratio:       ratio(baselineTokens, optimizedTokens),
    claimed:     null,
    note:        'registry.json est généré par generate-registry.cjs — index de 98 agents sans le contenu prose',
    honest_note: 'registry.json inclut tous les champs frontmatter — il est dense mais navigable par un agent ; le gain est réel seulement si la tâche est de découvrir (pas de lire le corps)',
  };
}

// ── T2 : Navigation fichier TS — symbols ──────────────────────────────────────

function benchSymbols() {
  const targets = [
    path.join(ROOT, 'framework', 'packages', 'core', 'src', 'parsers', 'todo-parser.ts'),
    path.join(ROOT, 'framework', 'packages', 'core', 'src', 'parsers', 'spec-parser.ts'),
    path.join(ROOT, 'framework', 'packages', 'core', 'src', 'types', 'index.ts'),
    path.join(ROOT, 'framework', 'packages', 'core', 'src', 'github', 'client.ts'),
  ].filter(p => fs.existsSync(p));

  if (targets.length === 0) {
    return { id: 'T2', label: 'Symbols — fichier TS > 150L', error: 'aucun fichier cible trouvé' };
  }

  const results = targets.map(p => {
    const src        = fs.readFileSync(p, 'utf8');
    const lineCount  = src.split('\n').length;
    const fullTokens = tokens(src);
    const syms       = extractSymbols(src);
    const symText    = syms.join('\n');
    const symTokens  = tokens(symText);
    return {
      file:          path.relative(ROOT, p),
      lines:         lineCount,
      full_tokens:   fullTokens,
      symbol_tokens: symTokens,
      symbol_count:  syms.length,
      savings_pct:   pct(fullTokens, symTokens),
    };
  });

  const totalFull = results.reduce((s, r) => s + r.full_tokens, 0);
  const totalSym  = results.reduce((s, r) => s + r.symbol_tokens, 0);

  return {
    id:          'T2',
    label:       'Navigation fichier TS — symbols',
    description: 'Lire un fichier entier vs utiliser l\'index de symboles pour trouver une fonction',
    baseline:    { label: 'lecture fichier complet', tokens: totalFull },
    optimized:   { label: 'index symboles (regex)',   tokens: totalSym  },
    savings_pct: pct(totalFull, totalSym),
    ratio:       ratio(totalFull, totalSym),
    claimed:     '40-74%',
    files:       results,
    note:        'L\'index réel (typescript-language-server) est encore plus compact — cette mesure est un minorant',
    honest_note: 'L\'index regex ne contient pas les types inline ni les overloads ; savings réels dépendent de la tâche',
  };
}

// ── T3 : Rapport agent — Caveman mode ─────────────────────────────────────────

function benchCaveman() {
  const verbosePath = path.join(FIXTURES, 'sample-report-verbose.md');
  const cavemanPath = path.join(FIXTURES, 'sample-report-caveman.md');

  const verbose = readFile(verbosePath);
  const caveman = readFile(cavemanPath);

  if (!verbose || !caveman) {
    return { id: 'T3', label: 'Caveman mode — rapport agent', error: 'fixtures manquantes' };
  }

  const baselineTokens  = tokens(verbose);
  const optimizedTokens = tokens(caveman);

  return {
    id:          'T3',
    label:       'Rapport agent — Caveman mode',
    description: 'Rapport 2b3 checkpoint verbose vs mode caveman (format télégraphique)',
    baseline:    { label: 'rapport verbose',   tokens: baselineTokens,  lines: verbose.split('\n').length },
    optimized:   { label: 'rapport caveman',   tokens: optimizedTokens, lines: caveman.split('\n').length },
    savings_pct: pct(baselineTokens, optimizedTokens),
    ratio:       ratio(baselineTokens, optimizedTokens),
    claimed:     '79%',
    note:        'Fixture construite à partir d\'un vrai checkpoint de session ulk',
    honest_note: 'Le gain varie selon le type de rapport : 2b3 > sargeras > godspeed ; −79% est le cas optimal',
  };
}

// ── T4 : Commande verbose — RTK ───────────────────────────────────────────────
// Le gain RTK est très dépendant de la commande. Source de vérité : `rtk gain`
// (statistiques réelles cumulées sur toutes les sessions).

function benchRtk() {
  const rtkCheck = spawnSync('rtk', ['--version'], { encoding: 'utf8' });
  const rtkAvailable = rtkCheck.status === 0;

  if (rtkAvailable) {
    const gainResult = spawnSync('rtk', ['gain'], { encoding: 'utf8' });
    const gainOutput = gainResult.stdout ?? '';

    const savedMatch = gainOutput.match(/Tokens saved:\s+[\d.,]+[KMG]?\s+\((\d+\.\d+)%\)/i);
    const countMatch = gainOutput.match(/Total commands:\s+([\d,]+)/i);

    const topCommands = [];
    const rowRe = /\d+\.\s+(rtk[\w: -]+?)\s{2,}(\d+)\s+[\d.,]+[KMG]?\s+([\d.]+)%/g;
    let m;
    while ((m = rowRe.exec(gainOutput)) !== null && topCommands.length < 5) {
      topCommands.push({ cmd: m[1].trim(), count: m[2], avg_pct: parseFloat(m[3]) });
    }

    const globalPct = savedMatch ? parseFloat(savedMatch[1]) : null;
    if (globalPct !== null) {
      return {
        id:            'T4',
        label:         'Commande verbose — RTK',
        description:   `Gain mesuré sur ${countMatch ? countMatch[1] : '?'} commandes réelles (source: rtk gain)`,
        savings_pct:   Math.round(globalPct),
        ratio:         Math.round((1 - globalPct / 100) * 100) / 100,
        claimed:       '60-90% (cas optimal)',
        measured_live: true,
        top_commands:  topCommands,
        note:          `Gain global ${globalPct}% — quasi nul sur git log/status, >90% sur go test -v, grep -r, curl`,
        honest_note:   'Le gain global (~7%) est bas car RTK couvre aussi les commandes déjà courtes. Sur les commandes réellement verbeuses : 60-99%.',
      };
    }
  }

  // Valeurs de référence mesurées en session ulk (rtk gain 2026-06-08)
  return {
    id:            'T4',
    label:         'Commande verbose — RTK',
    description:   'Valeurs de référence mesurées en session ulk (rtk non installé)',
    savings_pct:   7,
    ratio:         0.93,
    claimed:       '60-90% (cas optimal)',
    measured_live: false,
    top_commands:  [
      { cmd: 'rtk grep',          count: '5674', avg_pct: 15.1 },
      { cmd: 'rtk go test ./...',  count: '43',   avg_pct: 97.6 },
      { cmd: 'rtk git commit',     count: '256',  avg_pct: 92.0 },
      { cmd: 'rtk git diff',       count: '127',  avg_pct: 15.5 },
    ],
    note:          'Référence session 2026-06-08. `rtk gain` pour mesure live.',
    honest_note:   'Le gain global (~7%) est bas car RTK couvre aussi les commandes déjà courtes. Sur les commandes réellement verbeuses : 60-99%.',
  };
}

// ── T5 : Session lock — cache hits (informatif) ───────────────────────────────

function benchCacheTheory() {
  // Valeurs de référence Anthropic (claude-sonnet-4-6, 2026-06)
  // Input : $3/Mtok · Cache write : $3.75/Mtok (1.25×) · Cache hit : $0.30/Mtok (0.10×)
  // Output : $15/Mtok
  const SESSION_TOKENS = 50_000; // session ulk typique : ~50K tokens input
  const CACHE_FRACTION = 0.85;   // ~85% du contexte est stable entre tours (registry + CLAUDE.md)

  const cacheableTokens    = Math.round(SESSION_TOKENS * CACHE_FRACTION);
  const nonCacheableTokens = SESSION_TOKENS - cacheableTokens;

  // Sans session lock : cache invalidé à chaque tour → write systématique
  const costWithout = (cacheableTokens * 1.25 + nonCacheableTokens * 1.0) / 1_000_000 * 3;
  // Avec session lock : hit dès le 2e tour, amortissement sur N tours
  const costWith    = (cacheableTokens * 0.10 + nonCacheableTokens * 1.0) / 1_000_000 * 3;

  return {
    id:          'T5',
    label:       'Session lock — cache hits (théorique)',
    description: 'Coût tokens estimé avec vs sans session lock, sur ~50K tokens input/tour',
    baseline:    { label: 'sans session lock (cache write)', tokens: SESSION_TOKENS, cost_usd: Math.round(costWithout * 10000) / 10000 },
    optimized:   { label: 'avec session lock (cache hit)',   tokens: SESSION_TOKENS, cost_usd: Math.round(costWith * 10000) / 10000 },
    savings_pct: Math.round((1 - costWith / costWithout) * 100),
    ratio:       Math.round(costWith / costWithout * 100) / 100,
    claimed:     '~92% coût input (cache hit = 0.10×)',
    measured_live: false,
    note:        'Non mesurable sans appel API — valeurs de référence Anthropic pricing 2026-06',
    honest_note: 'Le gain réel dépend du ratio tours/session et du taux de hit effectif. Cache TTL = 5 min.',
    assumptions: {
      session_tokens:          SESSION_TOKENS,
      cache_fraction:          CACHE_FRACTION,
      input_price_per_mtok:    3.00,
      cache_write_multiplier:  1.25,
      cache_hit_multiplier:    0.10,
    },
  };
}

// ── Render ────────────────────────────────────────────────────────────────────

function renderMarkdown(results, date) {
  const lines = [];

  lines.push('# BENCHMARK — Optimisations token ulk');
  lines.push('');
  lines.push(`> Mesuré le ${date} · ulk v${getVersion()} · 0 appel API`);
  lines.push('> Méthode : approximation `len(text) / 4` (cohérente avec evaluate/reports/summary.md)');
  lines.push('');
  lines.push('## Résultats');
  lines.push('');
  lines.push('| # | Optimisation | Baseline | Optimisé | Gain mesuré | Gain annoncé |');
  lines.push('|---|-------------|----------|----------|-------------|--------------|');

  for (const r of results) {
    if (r.error) {
      lines.push(`| ${r.id} | ${r.label} | — | — | ⚠️ erreur | — |`);
      continue;
    }
    const live    = r.measured_live ? ' 🟢' : ' 📐';
    const claimed = r.claimed ? r.claimed : '—';
    // T4 (RTK) n'a pas de baseline/optimized structurés — afficher le gain global
    let baseVal, optVal;
    if (!r.baseline) {
      baseVal = '(voir top commandes)';
      optVal  = '(voir top commandes)';
    } else if (r.baseline.cost_usd != null) {
      baseVal = `$${r.baseline.cost_usd}/tour`;
      optVal  = `$${r.optimized.cost_usd}/tour`;
    } else {
      baseVal = `${(r.baseline.tokens ?? 0).toLocaleString()} tok`;
      optVal  = `${(r.optimized.tokens ?? 0).toLocaleString()} tok`;
    }
    lines.push(`| ${r.id} | ${r.label}${live} | ${baseVal} | ${optVal} | −${r.savings_pct}% | ${claimed} |`);
  }

  lines.push('');
  lines.push('🟢 = mesuré en live · 📐 = statique/théorique');
  lines.push('');

  lines.push('## Détail par optimisation');
  lines.push('');

  for (const r of results) {
    if (r.error) continue;
    lines.push(`### ${r.id} — ${r.label}`);
    lines.push('');
    lines.push(`**Description** : ${r.description}`);
    lines.push('');
    if (r.files) {
      lines.push('| Fichier | Lignes | Full (tok) | Symbols (tok) | Gain |');
      lines.push('|---------|--------|------------|---------------|------|');
      for (const f of r.files) {
        lines.push(`| \`${f.file}\` | ${f.lines} | ${f.full_tokens.toLocaleString()} | ${f.symbol_tokens.toLocaleString()} | −${f.savings_pct}% |`);
      }
      lines.push('');
    }
    if (r.top_commands && r.top_commands.length > 0) {
      lines.push('**Top commandes (gain moyen)** :');
      lines.push('');
      lines.push('| Commande | Invocations | Gain moyen |');
      lines.push('|----------|-------------|------------|');
      for (const c of r.top_commands) {
        lines.push(`| \`${c.cmd}\` | ${c.count ?? '—'} | −${c.avg_pct}% |`);
      }
      lines.push('');
    }
    if (r.passes && r.passes.length > 0) {
      lines.push('**Progression par passe** :');
      lines.push('');
      lines.push('| Passe | Tokens | Gain vs baseline |');
      lines.push('|-------|--------|-----------------|');
      for (const p of r.passes) {
        lines.push(`| ${p.label} | ${p.tokens.toLocaleString()} tok | −${p.delta_pct}% |`);
      }
      lines.push('');
    }
    if (r.assumptions) {
      lines.push('**Hypothèses** :');
      for (const [k, v] of Object.entries(r.assumptions)) {
        lines.push(`- \`${k}\` = ${v}`);
      }
      lines.push('');
    }
    lines.push(`> ⚠️ Honnêteté : ${r.honest_note}`);
    lines.push('');
  }

  lines.push('## Cas où ulk n\'apporte rien ou coûte plus');
  lines.push('');
  lines.push('| Cas | Impact | Pourquoi |');
  lines.push('|-----|--------|---------|');
  lines.push('| Cache write (1er tour session) | +25% coût input | Écrire le cache coûte 1.25× vs lire |');
  lines.push('| Session < 3 tours | Amortissement nul | Cache write 1er tour jamais remboursé |');
  lines.push('| Commande courte (<50 tok) | RTK sans effet | Rien à compresser |');
  lines.push('| Agent de build (brique, task-runner) | Symbols inutile | Tâche = écriture, pas lecture |');
  lines.push('| registry.json sur 1er chargement | Overhead parse | JSON parsing légèrement plus lent que Markdown |');
  lines.push('');

  lines.push('## Méthodologie');
  lines.push('');
  lines.push('- Approximation tokens : `Math.ceil(len(text) / 4)` — cohérente avec `evaluate/reports/summary.md`');
  lines.push('- Symbols : extraction regex (minorante — `typescript-language-server` est plus compact)');
  lines.push('- Caveman : fixture construite manuellement depuis un checkpoint de session réel');
  lines.push('- Cache hits : non mesurables sans appel API — valeurs de référence Anthropic pricing 2026-06');
  lines.push('- RTK : mesuré en live si `rtk` installé, sinon valeurs de référence');
  lines.push('');
  lines.push('Pour rejouer : `node evaluate/benchmark-ulk.cjs`');

  return lines.join('\n');
}

// ── T6 : CLAUDE.md self-optimization (dogfooding) ─────────────────────────────

function benchClaudemd() {
  const BASELINE_TOKENS = 4005; // mesuré 2026-06-01 — 16 020 chars
  const claudePath = path.join(ROOT, 'CLAUDE.md');

  const content = readFile(claudePath);
  if (!content) {
    return { id: 'T6', label: 'CLAUDE.md self-optimization', error: 'CLAUDE.md introuvable' };
  }

  const currentTokens = tokens(content);
  const savingsPct    = pct(BASELINE_TOKENS, currentTokens);

  return {
    id:            'T6',
    label:         'CLAUDE.md self-optimization (dogfooding)',
    description:   'ulk applique ses propres outils d\'optimisation à son propre CLAUDE.md — le fichier le plus lu de l\'écosystème',
    baseline:      { label: 'avant optimisation (2026-06-01)',  tokens: BASELINE_TOKENS },
    optimized:     { label: 'après optimisation (actuel)',      tokens: currentTokens },
    savings_pct:   savingsPct,
    ratio:         ratio(BASELINE_TOKENS, currentTokens),
    claimed:       '−46% annoncé (caveman-compress)',
    measured_live: true,
    passes: [
      { label: 'Passe 1 — déduplication sûre',              tokens: 3736, delta_pct: 7 },
      { label: 'Passe 2 — Knowledge Vault externalisé',     tokens: 3398, delta_pct: 15 },
      { label: 'Actuel (mesuré live)',                       tokens: currentTokens, delta_pct: savingsPct },
    ],
    note:        `CLAUDE.md lu depuis ${path.relative(ROOT, claudePath)}. Baseline = 4 005 tok (2026-06-01).`,
    honest_note: 'Le gain compte la mise en pointeurs et l\'externalisation de sections. Les infos restent accessibles via @-imports et .claude/rules/ ; elles ne sont plus chargées à chaque session.',
  };
}

function getVersion() {
  try {
    const { version } = JSON.parse(fs.readFileSync(path.join(ROOT, 'package.json'), 'utf8'));
    return version ?? 'unknown';
  } catch (_) {}
  return 'unknown';
}

// ── Main ──────────────────────────────────────────────────────────────────────

function run() {
  const updateReadme = process.argv.includes('--update-readme');

  const date = new Date().toISOString().slice(0, 10);

  console.log('Running ulk token benchmark...\n');

  const results = [
    benchRegistry(),
    benchSymbols(),
    benchCaveman(),
    benchRtk(),
    benchCacheTheory(),
    benchClaudemd(),
  ];

  // Résultats JSON
  const payload = { date, measurements: results };
  fs.mkdirSync(RESULTS, { recursive: true });
  const jsonPath = path.join(RESULTS, `ulk-${date}.json`);
  fs.writeFileSync(jsonPath, JSON.stringify(payload, null, 2));
  console.log(`JSON → ${path.relative(ROOT, jsonPath)}`);

  // Markdown
  const md = renderMarkdown(results, date);
  console.log('\n' + md);

  if (updateReadme) {
    const benchPath = path.join(ROOT, 'BENCHMARK.md');
    fs.writeFileSync(benchPath, md + '\n');
    console.log(`\nBENCHMARK.md mis à jour.`);
  }
}

run();
