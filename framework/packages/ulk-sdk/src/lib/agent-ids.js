import { readdirSync } from 'node:fs';
import { join } from 'node:path';

// Historical gaps — must not be reused
const RESERVED_IDS = new Set([2, 3, 13, 14, 19, 20, 22, 23, 28, 29, 30, 33, 37]);

/**
 * Scan agents/ directory and return all used numeric IDs.
 */
export function usedIds(agentsDir) {
  let entries;
  try {
    entries = readdirSync(agentsDir);
  } catch {
    return new Set();
  }

  const ids = new Set();
  for (const entry of entries) {
    const m = entry.match(/^(\d+)-/);
    if (m) ids.add(Number(m[1]));
  }
  return ids;
}

/**
 * Return the next available agent ID (skipping reserved gaps).
 */
export function nextId(agentsDir) {
  const used = usedIds(agentsDir);
  let n = 47; // known safe starting point per CLAUDE.md
  while (used.has(n) || RESERVED_IDS.has(n)) n++;
  return n;
}

/**
 * Zero-pad a number to at least 2 digits.
 */
export function padId(n) {
  return String(n).padStart(2, '0');
}
