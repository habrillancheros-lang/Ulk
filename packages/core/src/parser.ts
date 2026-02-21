/**
 * Parser for todo.md and spec.md files
 * Extracts structured data from Ulk-generated markdown files
 * Supports both legacy (P0/P1/P2/P3 sections) and Monoboard Kanban formats
 */

import type {
  Todo,
  TodoFile,
  TodoPriority,
  TodoStatus,
  KanbanColumn,
  EffortSize,
  Subtask,
  SpecFile,
  SpecSection,
} from './types.js';

// =============================================================================
// Frontmatter Parser
// =============================================================================

interface ParsedFrontmatter {
  kanbanPlugin?: 'basic' | 'board';
  project?: string;
  version?: string;
  updated?: string;
  priorities?: Record<string, string>;
  efforts?: Record<string, string>;
  prefixes?: Record<string, string>;
  [key: string]: unknown;
}

/**
 * Extract and parse YAML frontmatter block (---...---) from markdown content.
 * Returns null if no frontmatter found.
 */
function parseFrontmatter(content: string): ParsedFrontmatter | null {
  if (!content.startsWith('---')) return null;

  const end = content.indexOf('\n---', 3);
  if (end === -1) return null;

  const yaml = content.slice(3, end).trim();
  const result: ParsedFrontmatter = {};

  let currentKey = '';
  let currentObj: Record<string, string> | null = null;

  for (const line of yaml.split('\n')) {
    // Nested object value (indented key: value)
    const nestedMatch = line.match(/^  ([^:]+):\s*(.*)/);
    if (nestedMatch && currentObj !== null) {
      const val = nestedMatch[2].replace(/^["']|["']$/g, '').trim();
      currentObj[nestedMatch[1].trim()] = val;
      continue;
    }

    // Top-level key: value
    const topMatch = line.match(/^([^:]+):\s*(.*)/);
    if (topMatch) {
      currentKey = topMatch[1].trim();
      const rawVal = topMatch[2].trim();

      if (rawVal === '' || rawVal === '{}') {
        // Start of nested object
        currentObj = {};
        (result as Record<string, unknown>)[currentKey] = currentObj;
      } else {
        currentObj = null;
        const val = rawVal.replace(/^["']|["']$/g, '');
        (result as Record<string, unknown>)[currentKey] = val;
      }
    }
  }

  // Map kanban-plugin field
  const rawPlugin = (result as Record<string, unknown>)['kanban-plugin'];
  if (rawPlugin === 'board' || rawPlugin === 'basic') {
    result.kanbanPlugin = rawPlugin;
  }

  return result;
}

/**
 * Strip YAML frontmatter from content and return remaining lines with offset.
 */
function stripFrontmatter(content: string): { lines: string[]; offset: number } {
  if (!content.startsWith('---')) {
    return { lines: content.split('\n'), offset: 0 };
  }
  const end = content.indexOf('\n---', 3);
  if (end === -1) {
    return { lines: content.split('\n'), offset: 0 };
  }
  const remaining = content.slice(end + 4); // skip closing ---\n
  const offset = (content.slice(0, end + 4).match(/\n/g) || []).length + 1;
  return { lines: remaining.split('\n'), offset };
}

// =============================================================================
// Monoboard Kanban Parser
// =============================================================================

const KANBAN_COLUMNS: Record<string, KanbanColumn> = {
  'backlog': 'backlog',
  'todo': 'todo',
  'in progress': 'in_progress',
  'en cours': 'in_progress',
  'blocked': 'blocked',
  'bloqué': 'blocked',
  'review': 'review',
  'en revue': 'review',
  'done': 'done',
  'terminé': 'done',
  'archive': 'archive',
  'archivé': 'archive',
};

const PRIORITY_MAP: Record<string, TodoPriority> = {
  'P0': 'critical',
  'P1': 'high',
  'P2': 'medium',
  'P3': 'low',
};

const EFFORT_MAP: Record<string, EffortSize> = {
  'xs': 'xs', 's': 's', 'm': 'm', 'l': 'l', 'xl': 'xl', 'xxl': 'xxl',
};

/** Detect if a heading text represents a Kanban column */
function isKanbanColumn(heading: string): KanbanColumn | null {
  const normalized = heading.toLowerCase().trim();
  // Remove emoji and extra spaces
  const clean = normalized.replace(/[^\w\s]/g, '').trim();
  return KANBAN_COLUMNS[clean] ?? KANBAN_COLUMNS[normalized] ?? null;
}

/** Extract card ID (#PREFIX-NNN) from a line */
function parseCardId(line: string): string | undefined {
  const match = line.match(/#([A-Z][A-Z0-9]+-\d+)/);
  return match ? match[1] : undefined;
}

/** Extract zone tag (#zone-xxx) from a line */
function parseZone(line: string): string | undefined {
  const match = line.match(/#zone-([\w-]+)/);
  return match ? match[1] : undefined;
}

/** Extract effort tag (#effort-xs|s|m|l|xl|xxl) from a line */
function parseEffort(line: string): EffortSize | undefined {
  const match = line.match(/#effort-(xs|s|m|l|xl|xxl)/i);
  return match ? (EFFORT_MAP[match[1].toLowerCase()] ?? undefined) : undefined;
}

/** Extract completion date from done items (e.g., "— Done 21 fev 2026") */
function parseCompletionDate(line: string): string | undefined {
  const match = line.match(/[—\-]{1,2}\s*Done\s+(.+)/i);
  return match ? match[1].trim() : undefined;
}

/** Extract priority [PX] from a line */
function parseCardPriority(line: string): TodoPriority {
  const match = line.match(/\[(P[0-3])\]/);
  if (match) return PRIORITY_MAP[match[1]] ?? 'medium';
  return 'medium';
}

/** Extract card status from checkbox */
function parseCardStatus(line: string): TodoStatus {
  if (/- \[x\]/i.test(line)) return 'done';
  if (/- \[~\]/.test(line)) return 'in_progress';
  if (/- \[!\]/.test(line)) return 'blocked';
  return 'pending';
}

/**
 * Parse card body lines (indented by 2+ spaces) starting after the card header.
 * Returns subtasks, raw body text, and the index of the next non-body line.
 */
function parseCardBody(
  lines: string[],
  startIndex: number,
): { subtasks: Subtask[]; body: string; endIndex: number } {
  const subtasks: Subtask[] = [];
  const bodyLines: string[] = [];
  let i = startIndex;

  while (i < lines.length) {
    const line = lines[i];
    // Stop at next card or column heading
    if (/^- \[.\]/.test(line) || /^## /.test(line) || /^%% kanban/.test(line)) break;
    // Only process indented lines (body content)
    if (line.startsWith('  ') || line === '') {
      const stripped = line.trimStart();
      // Detect subtask lines
      const subtaskMatch = stripped.match(/^- \[([ x])\]\s+(.+)/);
      if (subtaskMatch) {
        subtasks.push({
          title: subtaskMatch[2].trim(),
          isCompleted: subtaskMatch[1] === 'x',
        });
      }
      bodyLines.push(line);
    } else {
      // Non-indented, non-card line: stop body parsing
      break;
    }
    i++;
  }

  return { subtasks, body: bodyLines.join('\n').trim(), endIndex: i };
}

/**
 * Clean card title: remove checkbox, card ID, priority tag, zone/effort tags
 */
function cleanCardTitle(line: string): string {
  return line
    .replace(/^- \[.\]\s*/, '')
    .replace(/#[A-Z][A-Z0-9]+-\d+\s*/g, '')
    .replace(/\[P[0-3]\]\s*/g, '')
    .replace(/#zone-[\w-]+\s*/g, '')
    .replace(/#effort-(?:xs|s|m|l|xl|xxl)\s*/gi, '')
    .replace(/—\s*Done\s+.+$/i, '')
    .replace(/—\s*⏳.+$/, '')
    .replace(/#[\w-]+\s*/g, '')
    .replace(/\s+/g, ' ')
    .trim();
}

/**
 * Extract ordinary tags (excluding zone-xxx, effort-xxx, and PREFIX-NNN card IDs)
 */
function parseOrdinaryTags(line: string): string[] {
  const allTags = line.match(/#[\w-]+/g) || [];
  return allTags
    .filter(tag => {
      const t = tag.slice(1);
      if (/^[A-Z][A-Z0-9]+-\d+$/.test(t)) return false; // card ID
      if (/^zone-/.test(t)) return false;
      if (/^effort-(xs|s|m|l|xl|xxl)$/i.test(t)) return false;
      return true;
    })
    .map(tag => tag.slice(1));
}

/**
 * Map KanbanColumn to TodoStatus
 */
function columnToStatus(col: KanbanColumn): TodoStatus {
  switch (col) {
    case 'done':
    case 'archive': return 'done';
    case 'in_progress':
    case 'review': return 'in_progress';
    case 'blocked': return 'blocked';
    default: return 'pending';
  }
}

/**
 * Parse a Monoboard Kanban todo.md file
 */
function parseMonoboardTodoFile(
  content: string,
  filePath: string,
  projectName: string,
  frontmatter: ParsedFrontmatter,
): TodoFile {
  const { lines, offset } = stripFrontmatter(content);
  const todos: Todo[] = [];
  let currentColumn: KanbanColumn = 'todo';
  let idCounter = 0;

  for (let i = 0; i < lines.length; i++) {
    const line = lines[i];
    const lineNumber = i + 1 + offset;

    // Detect Kanban column heading
    if (line.startsWith('## ')) {
      const heading = line.slice(3).trim();
      const col = isKanbanColumn(heading);
      if (col) {
        currentColumn = col;
      }
      continue;
    }

    // Skip kanban:settings block
    if (line.startsWith('%% kanban')) {
      while (i < lines.length && !lines[i].endsWith('%%')) i++;
      continue;
    }

    // Parse card line
    if (/^- \[.\]/.test(line)) {
      idCounter++;
      const cardId = parseCardId(line);
      const priority = parseCardPriority(line);
      const rawStatus = parseCardStatus(line);
      const status = rawStatus !== 'pending' ? rawStatus : columnToStatus(currentColumn);
      const zone = parseZone(line);
      const effort = parseEffort(line);
      const completionDate = parseCompletionDate(line);
      const title = cleanCardTitle(line);
      const tags = parseOrdinaryTags(line);

      if (!title) continue;

      // Parse card body for subtasks and metadata
      const { subtasks, endIndex } = parseCardBody(lines, i + 1);
      i = endIndex - 1; // will be incremented by for loop

      const todo: Todo = {
        id: cardId ?? `todo-${lineNumber}`,
        title,
        priority,
        status,
        kanbanColumn: currentColumn,
        source: { file: filePath, line: lineNumber },
      };

      if (cardId) todo.cardId = cardId;
      if (zone) todo.zone = zone;
      if (effort) todo.effort = effort;
      if (completionDate) todo.completionDate = completionDate;
      if (tags.length > 0) todo.tags = tags;
      if (subtasks.length > 0) todo.subtasks = subtasks;

      todos.push(todo);
    }
  }

  return {
    path: filePath,
    project: projectName,
    todos,
    metadata: {
      title: frontmatter.project ?? projectName,
      lastUpdated: new Date().toISOString(),
      kanbanPlugin: frontmatter.kanbanPlugin,
      project: frontmatter.project,
      version: frontmatter.version,
      priorities: frontmatter.priorities,
      efforts: frontmatter.efforts,
      prefixes: frontmatter.prefixes,
    },
  };
}

// =============================================================================
// Legacy Todo Parser
// =============================================================================

/**
 * Parse priority from markdown indicators
 * Supports: [P0], [P1], [P2], [P3] or :critical:, :high:, :medium:, :low:
 */
function parseLegacyPriority(line: string): TodoPriority {
  if (/\[P0\]|:critical:/i.test(line)) return 'critical';
  if (/\[P1\]|:high:/i.test(line)) return 'high';
  if (/\[P2\]|:medium:/i.test(line)) return 'medium';
  if (/\[P3\]|:low:/i.test(line)) return 'low';
  return 'medium'; // default
}

/**
 * Parse status from checkbox state
 * - [ ] = pending
 * - [x] = done
 * - [~] = in_progress
 * - [!] = blocked
 */
function parseLegacyStatus(line: string): TodoStatus {
  if (/- \[x\]/i.test(line)) return 'done';
  if (/- \[~\]/.test(line)) return 'in_progress';
  if (/- \[!\]/.test(line)) return 'blocked';
  return 'pending';
}

/**
 * Extract all tags from line (e.g., #frontend, #api, @john)
 */
function parseLegacyTags(line: string): string[] {
  const tagMatches = line.match(/#[\w-]+/g) || [];
  return tagMatches.map(tag => tag.slice(1));
}

/**
 * Extract assignee from line (e.g., @john)
 */
function parseAssignee(line: string): string | undefined {
  const match = line.match(/@([\w-]+)/);
  return match ? match[1] : undefined;
}

/**
 * Clean todo title from markers and metadata
 */
function cleanLegacyTitle(line: string): string {
  return line
    .replace(/^- \[.\]\s*/, '')
    .replace(/\[P[0-3]\]\s*/g, '')
    .replace(/:(?:critical|high|medium|low):\s*/g, '')
    .replace(/#[\w-]+\s*/g, '')
    .replace(/@[\w-]+\s*/g, '')
    .replace(/\s+/g, ' ')
    .trim();
}

/**
 * Generate a unique ID for a todo based on its content
 */
function generateTodoId(title: string, lineNumber: number): string {
  const slug = title
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .slice(0, 40);
  return `${slug}-${lineNumber}`;
}

/**
 * Parse a legacy todo.md file (P0/P1/P2/P3 section format)
 */
function parseLegacyTodoFile(content: string, filePath: string, projectName: string): TodoFile {
  const lines = content.split('\n');
  const todos: Todo[] = [];

  let currentSection = '';
  const metadata: TodoFile['metadata'] = {};

  for (let i = 0; i < lines.length; i++) {
    const line = lines[i];
    const lineNumber = i + 1;

    // Extract title from first H1
    if (line.startsWith('# ') && !metadata.title) {
      metadata.title = line.slice(2).trim();
      continue;
    }

    // Track current section (H2, H3)
    if (line.startsWith('## ') || line.startsWith('### ')) {
      currentSection = line.replace(/^#+\s*/, '').trim();
      continue;
    }

    // Parse todo items (lines starting with - [ ])
    if (/^- \[.\]/.test(line)) {
      const title = cleanLegacyTitle(line);
      if (!title) continue;

      const todo: Todo = {
        id: generateTodoId(title, lineNumber),
        title,
        priority: parseLegacyPriority(line),
        status: parseLegacyStatus(line),
        tags: parseLegacyTags(line),
        assignee: parseAssignee(line),
        source: {
          file: filePath,
          line: lineNumber,
        },
      };

      // Add section as a tag if present
      if (currentSection && !todo.tags?.includes(currentSection.toLowerCase())) {
        todo.tags = [...(todo.tags || []), currentSection.toLowerCase()];
      }

      todos.push(todo);
    }
  }

  return {
    path: filePath,
    project: projectName,
    todos,
    metadata,
  };
}

// =============================================================================
// Public Todo Parser (dual-format entry point)
// =============================================================================

/**
 * Parse a todo.md file content into structured data.
 * Automatically detects Monoboard Kanban format (kanban-plugin: board)
 * and falls back to legacy P0/P1/P2/P3 section format.
 */
export function parseTodoFile(content: string, filePath: string, projectName: string): TodoFile {
  const frontmatter = parseFrontmatter(content);

  if (frontmatter?.kanbanPlugin === 'board') {
    return parseMonoboardTodoFile(content, filePath, projectName, frontmatter);
  }

  return parseLegacyTodoFile(content, filePath, projectName);
}

// =============================================================================
// Spec Parser
// =============================================================================

/**
 * Parse a spec.md file content into structured data
 */
export function parseSpecFile(content: string, filePath: string, projectName: string): SpecFile {
  const lines = content.split('\n');
  const sections: SpecSection[] = [];

  let title = '';
  let description = '';
  let currentSection: SpecSection | null = null;
  let contentBuffer: string[] = [];
  let sectionCounter = 0;

  const flushSection = () => {
    if (currentSection) {
      currentSection.content = contentBuffer.join('\n').trim();
      sections.push(currentSection);
      contentBuffer = [];
    }
  };

  for (const line of lines) {
    // Extract title from first H1
    if (line.startsWith('# ') && !title) {
      title = line.slice(2).trim();
      continue;
    }

    // Parse section headers (H2, H3, H4)
    const headerMatch = line.match(/^(#{2,4})\s+(.+)$/);
    if (headerMatch) {
      flushSection();

      const level = headerMatch[1].length;
      const sectionTitle = headerMatch[2].trim();
      sectionCounter++;

      currentSection = {
        id: `section-${sectionCounter}`,
        title: sectionTitle,
        level,
        content: '',
      };
      continue;
    }

    // Accumulate content for current section
    if (currentSection) {
      contentBuffer.push(line);
    } else if (!title) {
      // Before first header, accumulate as description
      if (line.trim()) {
        description += (description ? '\n' : '') + line;
      }
    }
  }

  // Flush last section
  flushSection();

  return {
    path: filePath,
    project: projectName,
    title: title || 'Untitled Spec',
    description: description || undefined,
    sections,
    metadata: {
      lastUpdated: new Date().toISOString(),
    },
  };
}

// =============================================================================
// Utilities
// =============================================================================

/**
 * Calculate statistics from a list of todos
 */
export function calculateTodoStats(todos: Todo[]) {
  const total = todos.length;
  const completed = todos.filter(t => t.status === 'done').length;
  const blocked = todos.filter(t => t.status === 'blocked').length;
  const critical = todos.filter(t => t.priority === 'critical').length;

  return {
    totalTodos: total,
    completedTodos: completed,
    blockedTodos: blocked,
    criticalTodos: critical,
    progress: total > 0 ? Math.round((completed / total) * 100) : 0,
  };
}

/**
 * Determine project health based on todos
 */
export function calculateHealth(todos: Todo[]): 'healthy' | 'warning' | 'critical' | 'unknown' {
  if (todos.length === 0) return 'unknown';

  const critical = todos.filter(t => t.priority === 'critical' && t.status !== 'done');
  const blocked = todos.filter(t => t.status === 'blocked');

  if (critical.length > 2 || blocked.length > 3) return 'critical';
  if (critical.length > 0 || blocked.length > 0) return 'warning';
  return 'healthy';
}
