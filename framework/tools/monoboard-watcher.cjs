#!/usr/bin/env node
/**
 * tools/monoboard-watcher.js — Monoboard Event-Driven System (ULK-046)
 *
 * Filesystem-only event bus for the Monoboard Kanban. Zero broker, zero dependencies.
 * Inspired by agenthub event-bus architecture.
 *
 * Usage:
 *   node tools/monoboard-watcher.js emit <event> [payload]
 *   node tools/monoboard-watcher.js status
 *   node tools/monoboard-watcher.js tail [N]
 *   node tools/monoboard-watcher.js replay [filter]
 *
 * Events are stored in .events.jsonl (append-only, one JSON per line).
 * See .claude/hooks-examples/monoboard-events.json for PostToolUse hook configuration.
 *
 * Event types:
 *   task.started    — A task moved from Backlog/Todo to In Progress
 *   task.completed  — A task was marked Done
 *   task.blocked    — A task was blocked
 *   commit.created  — A git commit was made
 *   ci.passed       — CI pipeline passed
 *   ci.failed       — CI pipeline failed
 *   vps.deployed    — VPS deployment triggered
 *   session.started — A Claude session started
 *   session.ended   — A Claude session ended
 */

'use strict';

const fs = require('fs');
const path = require('path');

const ROOT = path.resolve(__dirname, '..');
const EVENTS_FILE = path.join(ROOT, '.events.jsonl');

// ── Event Schema ──────────────────────────────────────────────────────────────

/**
 * Creates a well-formed event object.
 * @param {string} type - Event type (e.g. 'task.completed')
 * @param {object} payload - Event-specific data
 * @returns {object} Event object
 */
function createEvent(type, payload = {}) {
  return {
    id: `evt_${Date.now()}_${Math.random().toString(36).slice(2, 7)}`,
    type,
    ts: new Date().toISOString(),
    project: getProjectName(),
    payload,
  };
}

function getProjectName() {
  try {
    const pkg = JSON.parse(fs.readFileSync(path.join(ROOT, 'package.json'), 'utf8'));
    return pkg.name || path.basename(ROOT);
  } catch {
    return path.basename(ROOT);
  }
}

// ── Storage ───────────────────────────────────────────────────────────────────

/**
 * Appends an event to the .events.jsonl file.
 * @param {object} event
 */
function appendEvent(event) {
  const line = JSON.stringify(event) + '\n';
  fs.appendFileSync(EVENTS_FILE, line, 'utf8');
  return event;
}

/**
 * Reads all events from .events.jsonl.
 * @returns {object[]} Parsed events
 */
function readEvents() {
  if (!fs.existsSync(EVENTS_FILE)) return [];
  const raw = fs.readFileSync(EVENTS_FILE, 'utf8');
  return raw
    .split('\n')
    .filter(line => line.trim())
    .map(line => {
      try { return JSON.parse(line); }
      catch { return null; }
    })
    .filter(Boolean);
}

// ── Todo.md Parser ────────────────────────────────────────────────────────────

/**
 * Parses docs/todo.md and extracts tasks with their status.
 * @returns {{ backlog: Task[], todo: Task[], inProgress: Task[], blocked: Task[], done: Task[] }}
 */
function parseTodo() {
  const todoPath = path.join(ROOT, 'docs', 'todo.md');
  if (!fs.existsSync(todoPath)) return {};

  const content = fs.readFileSync(todoPath, 'utf8');
  const sections = {};
  let currentSection = null;

  for (const line of content.split('\n')) {
    const sectionMatch = line.match(/^## (.+)/);
    if (sectionMatch) {
      currentSection = sectionMatch[1].trim().toLowerCase().replace(/\s+/g, '_');
      sections[currentSection] = [];
      continue;
    }

    if (currentSection && line.match(/^- \[.\]/)) {
      const statusMatch = line.match(/^- \[(.)\]/);
      const idMatch = line.match(/#(ULK-\d+[a-z]?)/);
      const titleMatch = line.match(/#ULK-\d+[a-z]?\s+\[P\d\]\s+(.+?)(?:\s+#|\s+<!--|$)/);

      if (statusMatch) {
        sections[currentSection].push({
          raw: line,
          status: statusMatch[1] === 'x' ? 'done' : statusMatch[1] === '~' ? 'in_progress' : 'open',
          id: idMatch ? idMatch[1] : null,
          title: titleMatch ? titleMatch[1].trim() : line.replace(/^- \[.\]\s+/, ''),
        });
      }
    }
  }

  return sections;
}

// ── CLI Commands ──────────────────────────────────────────────────────────────

function cmdEmit(args) {
  const type = args[0];
  if (!type) {
    console.error('Usage: monoboard-watcher.js emit <event-type> [key=value ...]');
    process.exit(1);
  }

  // Parse key=value payload from remaining args
  const payload = {};
  for (const arg of args.slice(1)) {
    const [key, ...val] = arg.split('=');
    payload[key] = val.join('=');
  }

  // Auto-detect task info from todo.md if task_id given
  if (payload.task_id) {
    const sections = parseTodo();
    for (const tasks of Object.values(sections)) {
      const task = (tasks || []).find(t => t.id === payload.task_id);
      if (task) {
        payload.task_title = payload.task_title || task.title;
        payload.task_status = task.status;
        break;
      }
    }
  }

  // Auto-detect git context
  try {
    const { spawnSync } = require('child_process');
    const commit = spawnSync('git', ['rev-parse', '--short', 'HEAD'], { encoding: 'utf8', cwd: ROOT });
    const branch = spawnSync('git', ['branch', '--show-current'], { encoding: 'utf8', cwd: ROOT });
    if (commit.status === 0) payload.git_commit = commit.stdout.trim();
    if (branch.status === 0) payload.git_branch = branch.stdout.trim();
  } catch { /* git not available */ }

  const event = createEvent(type, payload);
  appendEvent(event);

  console.log(`[monoboard] Event emitted: ${event.type} (${event.id})`);
  return event;
}

function cmdStatus() {
  const events = readEvents();
  const sections = parseTodo();

  console.log('\n=== Monoboard Status ===\n');

  // Task counts
  const backlog = (sections.backlog || []).filter(t => t.status === 'open').length;
  const inProgress = (sections.in_progress || []).filter(t => t.status === 'in_progress').length;
  const done = (sections.done || []).length;
  const blocked = (sections.blocked || []).filter(t => t.status === 'open').length;

  console.log(`Tasks: ${backlog} backlog · ${inProgress} in progress · ${blocked} blocked · ${done} done`);
  console.log(`Events: ${events.length} total in .events.jsonl`);

  // Last 5 events
  if (events.length > 0) {
    console.log('\nRecent events:');
    events.slice(-5).forEach(e => {
      console.log(`  ${e.ts.slice(0, 16)} · ${e.type} · ${JSON.stringify(e.payload).slice(0, 60)}`);
    });
  }

  console.log('');
}

function cmdTail(args) {
  const n = parseInt(args[0]) || 10;
  const events = readEvents();
  events.slice(-n).forEach(e => {
    console.log(JSON.stringify(e));
  });
}

function cmdReplay(args) {
  const filter = args[0] || '';
  const events = readEvents();
  const filtered = filter ? events.filter(e => e.type.includes(filter)) : events;
  filtered.forEach(e => {
    console.log(`${e.ts.slice(0, 16)} [${e.type}] ${JSON.stringify(e.payload)}`);
  });
}

function cmdHelp() {
  console.log(`
monoboard-watcher.js — Monoboard Event-Driven System (ULK-046)

Usage:
  node tools/monoboard-watcher.js <command> [args]

Commands:
  emit <event> [key=value ...]   Emit an event to .events.jsonl
  status                         Show Monoboard status + recent events
  tail [N]                       Show last N events (default: 10)
  replay [filter]                Replay events (optional type filter)
  help                           Show this help

Event types:
  task.started      task_id=ULK-001 task_title="My Task"
  task.completed    task_id=ULK-001
  task.blocked      task_id=ULK-001 reason="waiting for API"
  commit.created    hash=abc1234 message="feat: ..."
  ci.passed         pipeline=test branch=main
  ci.failed         pipeline=test error="timeout"
  vps.deployed      host=vps1 service=api
  session.started   agent=bruce
  session.ended     agent=bruce tasks_done=3

Events are stored in: .events.jsonl (append-only, one JSON per line)
Configure PostToolUse hooks: .claude/hooks-examples/monoboard-events.json
`);
}

// ── Main ──────────────────────────────────────────────────────────────────────

const [, , cmd, ...args] = process.argv;

switch (cmd) {
  case 'emit':   cmdEmit(args); break;
  case 'status': cmdStatus(); break;
  case 'tail':   cmdTail(args); break;
  case 'replay': cmdReplay(args); break;
  case 'help':
  case '--help':
  case '-h':     cmdHelp(); break;
  default:
    if (!cmd) {
      cmdStatus();
    } else {
      console.error(`Unknown command: ${cmd}`);
      cmdHelp();
      process.exit(1);
    }
}
