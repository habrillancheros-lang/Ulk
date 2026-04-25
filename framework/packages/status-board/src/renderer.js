// ============================================================================
// @ulk/status-board — CLI Renderer
// Renders dashboard metrics as formatted terminal output (ANSI colors)
// ============================================================================

// --- ANSI helpers (zero dependencies) ---

const RESET = '\x1b[0m';
const BOLD = '\x1b[1m';
const DIM = '\x1b[2m';
const RED = '\x1b[31m';
const GREEN = '\x1b[32m';
const YELLOW = '\x1b[33m';
const BLUE = '\x1b[34m';
const MAGENTA = '\x1b[35m';
const CYAN = '\x1b[36m';
const WHITE = '\x1b[37m';
const BG_RED = '\x1b[41m';
const BG_GREEN = '\x1b[42m';
const BG_YELLOW = '\x1b[43m';
const BG_BLUE = '\x1b[44m';

const c = {
  bold: (s) => `${BOLD}${s}${RESET}`,
  dim: (s) => `${DIM}${s}${RESET}`,
  red: (s) => `${RED}${s}${RESET}`,
  green: (s) => `${GREEN}${s}${RESET}`,
  yellow: (s) => `${YELLOW}${s}${RESET}`,
  blue: (s) => `${BLUE}${s}${RESET}`,
  magenta: (s) => `${MAGENTA}${s}${RESET}`,
  cyan: (s) => `${CYAN}${s}${RESET}`,
  white: (s) => `${WHITE}${s}${RESET}`,
  bgRed: (s) => `${BG_RED}${WHITE}${BOLD} ${s} ${RESET}`,
  bgGreen: (s) => `${BG_GREEN}${WHITE}${BOLD} ${s} ${RESET}`,
  bgYellow: (s) => `${BG_YELLOW}${WHITE}${BOLD} ${s} ${RESET}`,
  bgBlue: (s) => `${BG_BLUE}${WHITE}${BOLD} ${s} ${RESET}`,
};

// --- Progress bar ---

function progressBar(percent, width = 30) {
  const filled = Math.round((percent / 100) * width);
  const empty = width - filled;
  const bar = '\u2588'.repeat(filled) + '\u2591'.repeat(empty);
  const color = percent >= 80 ? GREEN : percent >= 50 ? YELLOW : RED;
  return `${color}${bar}${RESET} ${BOLD}${percent}%${RESET}`;
}

// --- Box drawing ---

function box(title, content, width = 62) {
  const lines = [];
  const innerWidth = width - 2;
  lines.push(`\u250C${'─'.repeat(innerWidth)}\u2510`);
  if (title) {
    const pad = innerWidth - stripAnsi(title).length;
    lines.push(`\u2502 ${BOLD}${title}${RESET}${' '.repeat(Math.max(0, pad - 1))}\u2502`);
    lines.push(`\u251C${'─'.repeat(innerWidth)}\u2524`);
  }
  for (const line of content) {
    const stripped = stripAnsi(line);
    const pad = innerWidth - stripped.length;
    lines.push(`\u2502 ${line}${' '.repeat(Math.max(0, pad - 1))}\u2502`);
  }
  lines.push(`\u2514${'─'.repeat(innerWidth)}\u2518`);
  return lines.join('\n');
}

function stripAnsi(str) {
  return str.replace(/\x1b\[[0-9;]*m/g, '');
}

// --- Priority colors ---

const PRIORITY_COLORS = {
  P0: (s) => `${RED}${BOLD}${s}${RESET}`,
  P1: (s) => `${YELLOW}${s}${RESET}`,
  P2: (s) => `${BLUE}${s}${RESET}`,
  P3: (s) => `${DIM}${s}${RESET}`,
};

const PRIORITY_LABELS = {
  P0: 'Bloquant',
  P1: 'Critique',
  P2: 'Important',
  P3: 'Nice-to-have',
};

const PRIORITY_DOTS = {
  P0: c.red('\u25CF'),
  P1: c.yellow('\u25CF'),
  P2: c.blue('\u25CF'),
  P3: c.dim('\u25CF'),
};

// --- Main renderers ---

/**
 * Render the full dashboard to stdout.
 */
export function renderDashboard(data) {
  const { metrics } = data;
  if (!metrics) {
    console.log(c.red('No todo.md found — nothing to display.'));
    return;
  }

  const lines = [];

  // Header
  lines.push('');
  lines.push(
    `  ${BOLD}${CYAN}\u2554${'═'.repeat(56)}\u2557${RESET}`,
  );
  lines.push(
    `  ${BOLD}${CYAN}\u2551${RESET}  ${BOLD}ULK STATUS BOARD${RESET}${' '.repeat(38)}${BOLD}${CYAN}\u2551${RESET}`,
  );
  lines.push(
    `  ${BOLD}${CYAN}\u255A${'═'.repeat(56)}\u255D${RESET}`,
  );
  lines.push('');
  lines.push(`  ${c.dim('Project:')} ${c.bold(metrics.projectName)}`);
  if (metrics.projectVersion) {
    lines.push(`  ${c.dim('Version:')} ${metrics.projectVersion}`);
  }
  if (metrics.lastUpdated) {
    lines.push(`  ${c.dim('Updated:')} ${metrics.lastUpdated}`);
  }
  lines.push('');

  // Global progress
  lines.push(
    box('PROGRESSION GLOBALE', [
      `${progressBar(metrics.progress)}`,
      `${c.bold(String(metrics.done))}/${metrics.total} taches terminees`,
      '',
      `  ${c.green('\u2713')} Done         ${String(metrics.done).padStart(3)}`,
      `  ${c.yellow('\u25B6')} In Progress  ${String(metrics.inProgress).padStart(3)}`,
      `  ${c.red('\u2716')} Blocked      ${String(metrics.blocked).padStart(3)}`,
      `  ${c.dim('\u25CB')} Pending      ${String(metrics.pending).padStart(3)}`,
    ]),
  );
  lines.push('');

  // Priority breakdown
  const priLines = [];
  for (const p of ['P0', 'P1', 'P2', 'P3']) {
    const { total, done } = metrics.byPriority[p];
    if (total === 0) continue;
    const pct = total > 0 ? Math.round((done / total) * 100) : 0;
    const label = PRIORITY_LABELS[p].padEnd(12);
    priLines.push(
      `  ${PRIORITY_DOTS[p]} ${PRIORITY_COLORS[p](p)} ${label} ${progressBar(pct, 18)} (${done}/${total})`,
    );
  }
  lines.push(box('PAR PRIORITE', priLines));
  lines.push('');

  // Kanban columns
  const colLines = [];
  for (const [name, count] of Object.entries(metrics.byColumn)) {
    const indicator =
      name === 'Done'
        ? c.green('\u2713')
        : name === 'In Progress'
          ? c.yellow('\u25B6')
          : name === 'Blocked'
            ? c.red('\u2716')
            : c.dim('\u25CB');
    colLines.push(`  ${indicator} ${name.padEnd(14)} ${String(count).padStart(3)} items`);
  }
  lines.push(box('COLONNES KANBAN', colLines));
  lines.push('');

  // Tags breakdown (if any)
  const tagEntries = Object.entries(metrics.byTag).sort(
    (a, b) => b[1].total - a[1].total,
  );
  if (tagEntries.length > 0) {
    const tagLines = [];
    for (const [tag, { total, done }] of tagEntries.slice(0, 8)) {
      const pct = total > 0 ? Math.round((done / total) * 100) : 0;
      tagLines.push(
        `  ${c.cyan('#' + tag.padEnd(18))} ${progressBar(pct, 14)} (${done}/${total})`,
      );
    }
    lines.push(box('PAR TAG', tagLines));
    lines.push('');
  }

  // Effort distribution (if any)
  const effortEntries = Object.entries(metrics.byEffort);
  if (effortEntries.length > 0) {
    const effortOrder = ['XS', 'S', 'M', 'L', 'XL', 'XXL'];
    const sortedEffort = effortEntries.sort(
      (a, b) => effortOrder.indexOf(a[0]) - effortOrder.indexOf(b[0]),
    );
    const effortLines = [];
    for (const [effort, { total, done }] of sortedEffort) {
      const pct = total > 0 ? Math.round((done / total) * 100) : 0;
      effortLines.push(
        `  ${c.magenta(effort.padEnd(4))} ${progressBar(pct, 18)} (${done}/${total})`,
      );
    }
    lines.push(box('PAR EFFORT', effortLines));
    lines.push('');
  }

  // Blocked items
  if (metrics.blockedItems.length > 0) {
    const blockedLines = [];
    for (const item of metrics.blockedItems) {
      const blockers = item.blockedBy ? item.blockedBy.join(', ') : '?';
      blockedLines.push(
        `  ${c.red('\u2716')} #${item.id} ${item.title.slice(0, 35)}`,
      );
      blockedLines.push(`    ${c.dim('Bloque par:')} ${blockers}`);
    }
    lines.push(box('BLOQUES', blockedLines));
    lines.push('');
  }

  // Recent completions
  if (metrics.recentDone.length > 0) {
    const recentLines = [];
    for (const item of metrics.recentDone) {
      recentLines.push(
        `  ${c.green('\u2713')} #${item.id} ${item.title.slice(0, 35)}  ${c.dim(item.completionDate || '')}`,
      );
    }
    lines.push(box('RECEMMENT TERMINES', recentLines));
    lines.push('');
  }

  // Spec info
  if (metrics.specStats) {
    const specLines = [
      `  ${c.dim('Titre:')}    ${metrics.specStats.title}`,
      `  ${c.dim('Version:')}  ${metrics.specStats.version}`,
      `  ${c.dim('Sections:')} ${metrics.specStats.topLevelSections} top-level, ${metrics.specStats.sectionCount} total`,
    ];
    lines.push(box('SPECIFICATION', specLines));
    lines.push('');
  }

  // Agent inventory (v2)
  if (data.agents) {
    const { total, valid, invalid, byModel, invalidAgents } = data.agents;
    const healthPct = total > 0 ? Math.round((valid / total) * 100) : 100;
    const agentLines = [
      `  ${progressBar(healthPct, 20)}  ${c.bold(String(valid))}/${total} agents valides`,
      '',
    ];
    const modelOrder = ['opus', 'sonnet', 'haiku', 'unknown'];
    const modelColors = { opus: c.magenta, sonnet: c.cyan, haiku: c.blue, unknown: c.dim };
    for (const model of modelOrder) {
      if (!byModel[model]) continue;
      const col = modelColors[model] || c.dim;
      agentLines.push(`  ${col(model.padEnd(10))} ${String(byModel[model]).padStart(3)} agents`);
    }
    if (invalidAgents.length > 0) {
      agentLines.push('');
      agentLines.push(`  ${c.yellow('Avertissements :')}`);
      for (const a of invalidAgents.slice(0, 5)) {
        agentLines.push(`  ${c.red('\u2716')} ${a.file}  ${c.dim(a.issues[0])}`);
      }
    }
    lines.push(box('AGENTS', agentLines));
    lines.push('');
  }

  // Footer
  lines.push(c.dim(`  Generated by @ulk/status-board v0.2.0 — ${new Date().toISOString()}`));
  lines.push('');

  console.log(lines.join('\n'));
}

/**
 * Render a compact summary (one-liner + key stats).
 */
export function renderSummary(data) {
  const { metrics } = data;
  if (!metrics) {
    console.log(c.red('No data.'));
    return;
  }

  const health =
    metrics.progress >= 80
      ? c.bgGreen('HEALTHY')
      : metrics.progress >= 50
        ? c.bgYellow('WARNING')
        : c.bgRed('CRITICAL');

  console.log('');
  console.log(
    `  ${health}  ${c.bold(metrics.projectName)} v${metrics.projectVersion}  ${progressBar(metrics.progress, 20)}  (${metrics.done}/${metrics.total})`,
  );

  const parts = [];
  if (metrics.inProgress > 0) parts.push(c.yellow(`${metrics.inProgress} in progress`));
  if (metrics.blocked > 0) parts.push(c.red(`${metrics.blocked} blocked`));
  if (metrics.pending > 0) parts.push(c.dim(`${metrics.pending} pending`));
  if (parts.length > 0) {
    console.log(`  ${parts.join('  |  ')}`);
  }
  console.log('');
}
