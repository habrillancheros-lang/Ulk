#!/usr/bin/env node
// ============================================================================
// @ulk/status-board — CLI Entry Point
// Usage: node src/cli.js [command] [--project-root <path>] [--no-color]
//
// Commands:
//   dashboard  (default) Full dashboard with progress, priorities, tags
//   summary    Compact one-line summary
//   json       JSON output (conforming to schemas/dashboard.schema.json)
//   help       Show usage
// ============================================================================

import { collectProjectData } from './collector.js';
import { renderDashboard, renderSummary } from './renderer.js';
import { exportDashboardJSON } from './exporter.js';

function parseArgs(argv) {
  const args = argv.slice(2);
  let command = 'dashboard';
  let projectRoot = null;
  let noColor = false;

  for (let i = 0; i < args.length; i++) {
    const arg = args[i];
    if (arg === '--project-root' && i + 1 < args.length) {
      projectRoot = args[++i];
    } else if (arg === '--no-color') {
      noColor = true;
    } else if (!arg.startsWith('-')) {
      command = arg;
    }
  }

  return { command, projectRoot, noColor };
}

function showHelp() {
  console.log(`
  @ulk/status-board — Unified project tracking dashboard

  Usage:
    node src/cli.js [command] [options]

  Commands:
    dashboard    Full dashboard with progress, priorities, tags (default)
    summary      Compact one-line summary with health indicator
    json         JSON output conforming to schemas/dashboard.schema.json

  Options:
    --project-root <path>   Project root directory (default: auto-detect)
    --no-color              Disable ANSI colors

  Examples:
    node packages/status-board/src/cli.js
    node packages/status-board/src/cli.js summary
    node packages/status-board/src/cli.js json > dashboard.json
    node packages/status-board/src/cli.js --project-root /path/to/project
`);
}

// --- Main ---

const { command, projectRoot, noColor } = parseArgs(process.argv);

if (noColor) {
  process.env.NO_COLOR = '1';
}

if (command === 'help' || command === '--help' || command === '-h') {
  showHelp();
  process.exit(0);
}

try {
  const data = collectProjectData(projectRoot);

  switch (command) {
    case 'dashboard':
      renderDashboard(data);
      break;
    case 'summary':
      renderSummary(data);
      break;
    case 'json':
      console.log(JSON.stringify(exportDashboardJSON(data), null, 2));
      break;
    default:
      console.error(`Unknown command: ${command}`);
      showHelp();
      process.exit(1);
  }
} catch (err) {
  console.error(`Error: ${err.message}`);
  process.exit(1);
}
