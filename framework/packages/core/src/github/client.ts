// ============================================================================
// @ulk/core — GitHub Client
// Thin wrapper around the `gh` CLI (zero runtime dependencies)
// ============================================================================

import { execFile } from 'node:child_process';
import type { GitHubIssue, GitHubPR } from '../types/index.js';

/**
 * Execute a `gh` CLI command and return parsed JSON output.
 */
function ghExec<T>(args: string[]): Promise<T> {
  return new Promise((resolve, reject) => {
    execFile('gh', args, { maxBuffer: 10 * 1024 * 1024 }, (error, stdout, stderr) => {
      if (error) {
        reject(
          new Error(
            `gh ${args.join(' ')} failed: ${stderr || error.message}`,
          ),
        );
        return;
      }
      try {
        resolve(JSON.parse(stdout) as T);
      } catch {
        reject(new Error(`Failed to parse gh output: ${stdout.slice(0, 200)}`));
      }
    });
  });
}

/**
 * Execute a `gh` CLI command and return raw string output.
 */
function ghExecRaw(args: string[]): Promise<string> {
  return new Promise((resolve, reject) => {
    execFile('gh', args, { maxBuffer: 10 * 1024 * 1024 }, (error, stdout, stderr) => {
      if (error) {
        reject(
          new Error(
            `gh ${args.join(' ')} failed: ${stderr || error.message}`,
          ),
        );
        return;
      }
      resolve(stdout.trim());
    });
  });
}

// --- Raw response types from gh CLI ---

interface GhIssueRaw {
  number: number;
  title: string;
  body: string;
  state: string;
  labels: Array<{ name: string }>;
  assignees: Array<{ login: string }>;
  url: string;
  createdAt: string;
  updatedAt: string;
}

interface GhPRRaw {
  number: number;
  title: string;
  body: string;
  state: string;
  headRefName: string;
  baseRefName: string;
  url: string;
  isDraft: boolean;
  createdAt: string;
  updatedAt: string;
}

// --- Transformation helpers ---

function toIssue(raw: GhIssueRaw): GitHubIssue {
  return {
    number: raw.number,
    title: raw.title,
    body: raw.body ?? '',
    state: raw.state === 'OPEN' ? 'open' : 'closed',
    labels: raw.labels?.map((l) => l.name) ?? [],
    assignees: raw.assignees?.map((a) => a.login) ?? [],
    url: raw.url,
    createdAt: raw.createdAt,
    updatedAt: raw.updatedAt,
  };
}

function toPR(raw: GhPRRaw): GitHubPR {
  return {
    number: raw.number,
    title: raw.title,
    body: raw.body ?? '',
    state:
      raw.state === 'MERGED'
        ? 'merged'
        : raw.state === 'OPEN'
          ? 'open'
          : 'closed',
    head: raw.headRefName,
    base: raw.baseRefName,
    url: raw.url,
    draft: raw.isDraft ?? false,
    createdAt: raw.createdAt,
    updatedAt: raw.updatedAt,
  };
}

// --- Client ---

export class GitHubClient {
  private repo: string | undefined;

  /**
   * Create a GitHubClient.
   * @param repo - Optional "owner/repo" string. If omitted, gh uses the current repo.
   */
  constructor(repo?: string) {
    this.repo = repo;
  }

  private repoArgs(): string[] {
    return this.repo ? ['--repo', this.repo] : [];
  }

  /** List open issues. */
  async listIssues(limit = 30): Promise<GitHubIssue[]> {
    const raw = await ghExec<GhIssueRaw[]>([
      'issue',
      'list',
      '--json',
      'number,title,body,state,labels,assignees,url,createdAt,updatedAt',
      '--limit',
      String(limit),
      ...this.repoArgs(),
    ]);
    return raw.map(toIssue);
  }

  /** Get a single issue by number. */
  async getIssue(number: number): Promise<GitHubIssue> {
    const raw = await ghExec<GhIssueRaw>([
      'issue',
      'view',
      String(number),
      '--json',
      'number,title,body,state,labels,assignees,url,createdAt,updatedAt',
      ...this.repoArgs(),
    ]);
    return toIssue(raw);
  }

  /** List open pull requests. */
  async listPRs(limit = 30): Promise<GitHubPR[]> {
    const raw = await ghExec<GhPRRaw[]>([
      'pr',
      'list',
      '--json',
      'number,title,body,state,headRefName,baseRefName,url,isDraft,createdAt,updatedAt',
      '--limit',
      String(limit),
      ...this.repoArgs(),
    ]);
    return raw.map(toPR);
  }

  /** Get a single PR by number. */
  async getPR(number: number): Promise<GitHubPR> {
    const raw = await ghExec<GhPRRaw>([
      'pr',
      'view',
      String(number),
      '--json',
      'number,title,body,state,headRefName,baseRefName,url,isDraft,createdAt,updatedAt',
      ...this.repoArgs(),
    ]);
    return toPR(raw);
  }

  /** Get the current repo's name (owner/repo). */
  async currentRepo(): Promise<string> {
    return ghExecRaw([
      'repo',
      'view',
      '--json',
      'nameWithOwner',
      '--jq',
      '.nameWithOwner',
    ]);
  }
}
