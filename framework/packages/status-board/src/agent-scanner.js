// ============================================================================
// @ulk/status-board v2 — Agent Scanner
// Uses @ulk/sdk validate logic to collect agent health metrics
// ============================================================================

import { readdirSync, existsSync } from 'node:fs';
import { resolve, join } from 'node:path';
import { validateFile } from '../../ulk-sdk/src/validate.js';
import { parseFrontmatter } from '../../ulk-sdk/src/lib/frontmatter.js';
import { readFileSync } from 'node:fs';

const AGENT_FILE_RE = /^\d{2,}-\S+\.md$/;

/**
 * Scan agents/ directory and return structured health data.
 */
export function scanAgents(projectRoot) {
  const agentsDir = join(projectRoot, 'agents');
  if (!existsSync(agentsDir)) {
    return null;
  }

  let entries;
  try {
    entries = readdirSync(agentsDir).filter((e) => AGENT_FILE_RE.test(e));
  } catch {
    return null;
  }

  const agents = [];
  for (const entry of entries) {
    const filePath = resolve(agentsDir, entry);
    const issues = validateFile(filePath);

    let model = 'unknown';
    try {
      const content = readFileSync(filePath, 'utf8');
      const { data } = parseFrontmatter(content);
      model = data.model || 'unknown';
    } catch {
      // ignore
    }

    agents.push({
      file: entry,
      valid: issues.length === 0,
      issues,
      model,
    });
  }

  const total = agents.length;
  const valid = agents.filter((a) => a.valid).length;
  const invalid = total - valid;

  const byModel = {};
  for (const a of agents) {
    byModel[a.model] = (byModel[a.model] || 0) + 1;
  }

  const invalidAgents = agents.filter((a) => !a.valid);

  return { total, valid, invalid, byModel, invalidAgents };
}
