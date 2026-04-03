#!/usr/bin/env node
// Minimal YAML frontmatter parser — no external dependencies

/**
 * Parse the YAML frontmatter from a markdown string.
 * Returns { data, body } where data is a plain object.
 */
export function parseFrontmatter(content) {
  const match = content.match(/^---\n([\s\S]*?)\n---\n?([\s\S]*)$/);
  if (!match) return { data: {}, body: content };

  const data = {};
  const raw = match[1];
  const body = match[2] ?? '';

  for (const line of raw.split('\n')) {
    const colon = line.indexOf(':');
    if (colon === -1) continue;
    const key = line.slice(0, colon).trim();
    const value = line.slice(colon + 1).trim();
    if (key && value) data[key] = value;
  }

  return { data, body };
}

/**
 * Serialize a frontmatter object to a YAML block.
 */
export function serializeFrontmatter(data) {
  const lines = Object.entries(data).map(([k, v]) => `${k}: ${v}`);
  return `---\n${lines.join('\n')}\n---\n`;
}
