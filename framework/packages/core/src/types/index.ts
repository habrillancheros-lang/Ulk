// ============================================================================
// @ulk/core — Core Types
// ============================================================================

// --- Priority & Status ---

export type Priority = 'P0' | 'P1' | 'P2' | 'P3';

export type PriorityLabel = 'critical' | 'high' | 'medium' | 'low';

export const PRIORITY_MAP: Record<Priority, PriorityLabel> = {
  P0: 'critical',
  P1: 'high',
  P2: 'medium',
  P3: 'low',
};

export type TodoStatus = 'pending' | 'in_progress' | 'done' | 'blocked';

export type Effort = 'XS' | 'S' | 'M' | 'L' | 'XL' | 'XXL';

export type KanbanColumnName =
  | 'Backlog'
  | 'Todo'
  | 'In Progress'
  | 'Blocked'
  | 'Done'
  | 'Archive';

// --- Todo Item ---

export interface TodoItem {
  /** Structured card ID, e.g. "ULK-011" */
  id: string;
  /** Item title/description text */
  title: string;
  /** Priority level extracted from [P0]-[P3] tag */
  priority: Priority;
  /** Current status derived from checkbox and column */
  status: TodoStatus;
  /** Whether the checkbox is checked */
  checked: boolean;
  /** Tags extracted from #tag tokens (excludes effort-* tags) */
  tags: string[];
  /** Effort estimation tag if present */
  effort?: Effort;
  /** Completion date from <!--done:YYYY-MM-DD--> comment */
  completionDate?: string;
  /** IDs of blocking tasks from (bloqué: ULK-XXX) metadata */
  blockedBy?: string[];
  /** Raw markdown line */
  raw: string;
}

// --- Kanban Column ---

export interface KanbanColumn {
  /** Column heading text, e.g. "Backlog", "In Progress" */
  name: KanbanColumnName;
  /** Items in this column, in order */
  items: TodoItem[];
}

// --- Todo File (parsed) ---

export interface TodoFileFrontmatter {
  'kanban-plugin'?: string;
  project?: string;
  version?: string;
  updated?: string;
  'generated-by'?: string;
  spec?: string;
  enriched?: string;
  [key: string]: string | undefined;
}

export interface TodoFile {
  /** File path (relative or absolute) */
  path: string;
  /** YAML frontmatter key-value pairs */
  frontmatter: TodoFileFrontmatter;
  /** Kanban columns in document order */
  columns: KanbanColumn[];
  /** Kanban settings block (raw JSON string) if present */
  kanbanSettings?: string;
}

// --- Spec File (parsed) ---

export interface SpecSection {
  /** Auto-generated ID from heading, e.g. "1-contexte-et-objectifs" */
  id: string;
  /** Heading text */
  title: string;
  /** Heading level (1-6) */
  level: number;
  /** Markdown content below this heading (until next heading of same/higher level) */
  content: string;
  /** Nested sub-sections */
  children: SpecSection[];
}

export interface SpecFileFrontmatter {
  title?: string;
  type?: string;
  version?: string;
  date?: string;
  updated?: string;
  status?: string;
  author?: string;
  tags?: string[];
  [key: string]: string | string[] | undefined;
}

export interface SpecFile {
  /** File path */
  path: string;
  /** YAML frontmatter */
  frontmatter: SpecFileFrontmatter;
  /** Document title (first # heading) */
  title: string;
  /** Top-level sections */
  sections: SpecSection[];
}

// --- Agent ---

export interface Agent {
  /** Agent short name, e.g. "bruce" */
  name: string;
  /** Numeric prefix, e.g. 25 */
  number: number;
  /** Agent description from frontmatter */
  description: string;
  /** Model: opus or sonnet */
  model: 'opus' | 'sonnet';
  /** Available tools */
  tools: string[];
  /** Invocation path, e.g. "/ulk:bruce" */
  invocation?: string;
  /** File path to the agent definition */
  path: string;
  /** Whether the agent uses terse caveman output mode */
  caveman?: boolean;
}

export interface AgentFrontmatter {
  name?: string;
  type?: string;
  description?: string;
  tools?: string;
  model?: string;
  phase?: string;
  invocation?: string;
  isolation?: string;
  memory?: string;
  /** Activates terse output mode — injects CAVEMAN_PROMPT at top of body */
  caveman?: boolean;
  [key: string]: unknown;
}

export interface AgentFile {
  /** File path (relative or absolute) */
  path: string;
  /** YAML frontmatter key-value pairs */
  frontmatter: AgentFrontmatter;
  /** Raw body without frontmatter */
  body: string;
  /**
   * Final agent content ready for use.
   * When caveman: true, CAVEMAN_PROMPT is prepended before the body.
   */
  content: string;
  /** Convenience flag derived from frontmatter.caveman */
  hasCaveman: boolean;
}

// --- Godspeed Report ---

export interface GodspeedReport {
  /** Project name */
  project: string;
  /** Detected stack */
  stack: string[];
  /** Current branch */
  branch: string;
  /** Whether there are uncommitted changes */
  dirty: boolean;
  /** Number of source files */
  fileCount: number;
  /** Suggested next action */
  suggestedAction: string;
  /** Suggested agents to run */
  suggestedAgents: string[];
  /** Report generation timestamp */
  timestamp: string;
}

// --- GitHub types ---

export interface GitHubIssue {
  number: number;
  title: string;
  body: string;
  state: 'open' | 'closed';
  labels: string[];
  assignees: string[];
  url: string;
  createdAt: string;
  updatedAt: string;
}

export interface GitHubPR {
  number: number;
  title: string;
  body: string;
  state: 'open' | 'closed' | 'merged';
  head: string;
  base: string;
  url: string;
  draft: boolean;
  createdAt: string;
  updatedAt: string;
}
