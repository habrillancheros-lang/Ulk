// ============================================================================
// @ulk/core — Agent Parser
// Parses agent .md files with YAML frontmatter.
// When frontmatter contains `caveman: true`, CAVEMAN_PROMPT is prepended.
// ============================================================================

import type { AgentFile, AgentFrontmatter } from '../types/index.js';

// --- Caveman prompt (ulk v1, source: docs/research/spike-caveman.md) ---

export const CAVEMAN_PROMPT =
  'Output style: terse. No preambles, no transitions, no meta-commentary.\n' +
  'Phase reports: one-liner or table. Status: emoji only (✅ ⚠️ ❌ 🚨).\n' +
  'Final report: compact table. No section headers unless structurally needed.\n' +
  'Commit message: conventional format, ≤72 chars, no filler line.\n' +
  'No "Bonne continuation", no trailing summaries, no "I will now...".\n' +
  'On errors/blocks: preserve technical details (file, line, pattern). Do not compress.';

// --- Frontmatter parser ---

function parseAgentFrontmatter(content: string): {
  frontmatter: AgentFrontmatter;
  body: string;
} {
  const match = content.match(/^---\r?\n([\s\S]*?)\r?\n---\r?\n([\s\S]*)$/);
  if (!match) {
    return { frontmatter: {}, body: content };
  }

  const raw = match[1];
  const body = match[2];
  const frontmatter: AgentFrontmatter = {};

  let currentKey = '';
  let inMultiline = false;
  const multilineLines: string[] = [];

  for (const line of raw.split('\n')) {
    // Multiline value continuation (indented)
    if (inMultiline && line.match(/^\s+/)) {
      multilineLines.push(line.trim());
      continue;
    }

    // Flush multiline
    if (inMultiline && currentKey) {
      frontmatter[currentKey] = multilineLines.join(' ');
      inMultiline = false;
      multilineLines.length = 0;
    }

    const colonIdx = line.indexOf(':');
    if (colonIdx === -1) continue;

    const key = line.slice(0, colonIdx).trim();
    const rawValue = line.slice(colonIdx + 1).trim();

    if (!key) continue;
    currentKey = key;

    if (rawValue === '' || rawValue === '|') {
      inMultiline = true;
      multilineLines.length = 0;
      continue;
    }

    // Boolean coercion for known boolean fields
    if (key === 'caveman') {
      frontmatter[key] = rawValue === 'true';
      continue;
    }

    // Strip balanced surrounding quotes only ("foo" → foo, 'foo' → foo)
    const q = rawValue[0];
    frontmatter[key] =
      (q === '"' || q === "'") && rawValue.endsWith(q) && rawValue.length > 1
        ? rawValue.slice(1, -1)
        : rawValue;
  }

  // Flush trailing multiline
  if (inMultiline && currentKey) {
    frontmatter[currentKey] = multilineLines.join(' ');
  }

  return { frontmatter, body };
}

// --- Main parser ---

/**
 * Parse an agent .md file with YAML frontmatter.
 *
 * When `frontmatter.caveman === true`, the CAVEMAN_PROMPT is prepended
 * to the body in the returned `content` field.
 * The raw `body` (without injection) is always available separately.
 */
export function parseAgentFile(
  content: string,
  filePath: string = '',
): AgentFile {
  const { frontmatter, body } = parseAgentFrontmatter(content);
  const hasCaveman = frontmatter.caveman === true;
  const injected = hasCaveman ? `${CAVEMAN_PROMPT}\n\n${body}` : body;

  return {
    path: filePath,
    frontmatter,
    body,
    content: injected,
    hasCaveman,
  };
}
