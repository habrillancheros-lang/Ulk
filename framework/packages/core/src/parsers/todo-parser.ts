// ============================================================================
// @ulk/core — Todo Parser
// Parses Monoboard Kanban / Obsidian Kanban format todo.md files
// ============================================================================

import type {
  TodoFile,
  TodoFileFrontmatter,
  TodoItem,
  KanbanColumn,
  KanbanColumnName,
  Priority,
  TodoStatus,
  Effort,
} from '../types/index.js';

// --- Frontmatter ---

function parseFrontmatter(content: string): {
  frontmatter: TodoFileFrontmatter;
  body: string;
} {
  const match = content.match(/^---\r?\n([\s\S]*?)\r?\n---\r?\n([\s\S]*)$/);
  if (!match) {
    return { frontmatter: {}, body: content };
  }

  const raw = match[1];
  const body = match[2];
  const frontmatter: TodoFileFrontmatter = {};

  for (const line of raw.split('\n')) {
    const colonIdx = line.indexOf(':');
    if (colonIdx === -1) continue;
    const key = line.slice(0, colonIdx).trim();
    const value = line.slice(colonIdx + 1).trim().replace(/^["']|["']$/g, '');
    if (key) {
      frontmatter[key] = value;
    }
  }

  return { frontmatter, body };
}

// --- Column name mapping ---

const COLUMN_NAME_MAP: Record<string, KanbanColumnName> = {
  backlog: 'Backlog',
  todo: 'Todo',
  'in progress': 'In Progress',
  blocked: 'Blocked',
  done: 'Done',
  archive: 'Archive',
};

function normalizeColumnName(heading: string): KanbanColumnName {
  const lower = heading.toLowerCase().trim();
  return COLUMN_NAME_MAP[lower] ?? (heading.trim() as KanbanColumnName);
}

// --- Item parsing ---

const ITEM_RE =
  /^- \[([ xX~])\]\s+(.+)$/;

const ID_RE = /#([A-Z][A-Z0-9]+-[A-Za-z0-9]+)/;
const PRIORITY_RE = /\[P([0-3])\]/;
const EFFORT_RE = /#effort-(XS|S|M|L|XL|XXL)/i;
const DONE_DATE_RE = /<!--done:(\d{4}-\d{2}-\d{2})-->/;
const BLOCKED_RE = /\(bloqué:\s*([^)]+)\)/;
const TAG_RE = /#([a-zA-Z][\w-]*)/g;

function parseItem(
  line: string,
  columnStatus: TodoStatus,
): TodoItem | null {
  const m = line.match(ITEM_RE);
  if (!m) return null;

  const checkChar = m[1];
  const checked = checkChar === 'x' || checkChar === 'X';
  const rest = m[2];

  // Extract ID
  const idMatch = rest.match(ID_RE);
  const id = idMatch ? idMatch[1] : '';

  // Extract priority
  const priMatch = rest.match(PRIORITY_RE);
  const priority: Priority = priMatch
    ? (`P${priMatch[1]}` as Priority)
    : 'P2';

  // Extract effort
  const effortMatch = rest.match(EFFORT_RE);
  const effort = effortMatch
    ? (effortMatch[1].toUpperCase() as Effort)
    : undefined;

  // Extract completion date
  const doneMatch = rest.match(DONE_DATE_RE);
  const completionDate = doneMatch ? doneMatch[1] : undefined;

  // Extract blocked-by IDs
  const blockedMatch = rest.match(BLOCKED_RE);
  const blockedBy = blockedMatch
    ? blockedMatch[1]
        .split(/[\s,]+/)
        .map((s) => s.trim())
        .filter(Boolean)
    : undefined;

  // Extract tags (exclude effort-* and the card ID tag)
  const tags: string[] = [];
  let tagMatch: RegExpExecArray | null;
  const tagRe = new RegExp(TAG_RE.source, 'g');
  while ((tagMatch = tagRe.exec(rest)) !== null) {
    const tag = tagMatch[1];
    // Skip effort tags, and the card ID if it appears as a tag
    if (tag.startsWith('effort-')) continue;
    if (id && tag === id) continue;
    tags.push(tag);
  }

  // Derive title: strip ID, priority, effort, done-date, blocked, tags metadata
  let title = rest
    .replace(ID_RE, '')
    .replace(PRIORITY_RE, '')
    .replace(EFFORT_RE, '')
    .replace(DONE_DATE_RE, '')
    .replace(BLOCKED_RE, '')
    .replace(/#[\w-]+/g, '')
    .replace(/\s{2,}/g, ' ')
    .trim();
  // Remove leading/trailing punctuation artifacts
  title = title.replace(/^[\s—–-]+|[\s—–-]+$/g, '').trim();

  // Determine status
  let status: TodoStatus;
  if (checked) {
    status = 'done';
  } else if (checkChar === '~') {
    status = 'in_progress';
  } else if (blockedBy && blockedBy.length > 0) {
    status = 'blocked';
  } else {
    status = columnStatus;
  }

  return {
    id,
    title,
    priority,
    status,
    checked,
    tags,
    effort,
    completionDate,
    blockedBy: blockedBy && blockedBy.length > 0 ? blockedBy : undefined,
    raw: line,
  };
}

// --- Kanban settings ---

function extractKanbanSettings(body: string): {
  cleaned: string;
  settings?: string;
} {
  const settingsRe = /%%\s*kanban:settings\s*\n([\s\S]*?)\n%%/;
  const match = body.match(settingsRe);
  if (!match) {
    return { cleaned: body };
  }
  return {
    cleaned: body.replace(settingsRe, '').trim(),
    settings: match[1].trim(),
  };
}

// --- Column status mapping ---

const COLUMN_STATUS_MAP: Record<KanbanColumnName, TodoStatus> = {
  Backlog: 'pending',
  Todo: 'pending',
  'In Progress': 'in_progress',
  Blocked: 'blocked',
  Done: 'done',
  Archive: 'done',
};

// --- Main parser ---

/**
 * Parse a Monoboard Kanban / Obsidian Kanban todo.md file.
 *
 * Handles:
 * - YAML frontmatter with `kanban-plugin: board`
 * - `## Column` headings
 * - `- [ ]` / `- [x]` / `- [~]` items with #ID, [PX], #tags, #effort-SIZE,
 *   (bloqué: ID) metadata, and <!--done:YYYY-MM-DD--> comments
 * - `%% kanban:settings ... %%` blocks
 */
export function parseTodoFile(
  content: string,
  filePath: string = 'docs/todo.md',
): TodoFile {
  const { frontmatter, body } = parseFrontmatter(content);
  const { cleaned, settings } = extractKanbanSettings(body);

  const columns: KanbanColumn[] = [];
  let currentColumn: KanbanColumn | null = null;

  for (const line of cleaned.split('\n')) {
    // Detect ## headings (columns)
    const headingMatch = line.match(/^## (.+)$/);
    if (headingMatch) {
      const name = normalizeColumnName(headingMatch[1]);
      currentColumn = { name, items: [] };
      columns.push(currentColumn);
      continue;
    }

    // Detect items
    if (currentColumn && line.match(/^- \[/)) {
      const columnStatus = COLUMN_STATUS_MAP[currentColumn.name] ?? 'pending';
      const item = parseItem(line, columnStatus);
      if (item) {
        currentColumn.items.push(item);
      }
    }
  }

  return {
    path: filePath,
    frontmatter,
    columns,
    kanbanSettings: settings,
  };
}

/**
 * Get all items from a parsed TodoFile, flattened across all columns.
 */
export function getAllItems(todoFile: TodoFile): TodoItem[] {
  return todoFile.columns.flatMap((col) => col.items);
}

/**
 * Get items filtered by status.
 */
export function getItemsByStatus(
  todoFile: TodoFile,
  status: TodoStatus,
): TodoItem[] {
  return getAllItems(todoFile).filter((item) => item.status === status);
}

/**
 * Get items filtered by priority.
 */
export function getItemsByPriority(
  todoFile: TodoFile,
  priority: Priority,
): TodoItem[] {
  return getAllItems(todoFile).filter((item) => item.priority === priority);
}
