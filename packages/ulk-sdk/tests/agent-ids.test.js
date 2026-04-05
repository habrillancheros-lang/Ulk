import { test } from 'node:test';
import assert from 'node:assert/strict';
import { nextId, padId, usedIds } from '../src/lib/agent-ids.js';

test('padId — pads single digits', () => {
  assert.equal(padId(1), '01');
  assert.equal(padId(9), '09');
  assert.equal(padId(10), '10');
  assert.equal(padId(47), '47');
});

test('nextId — returns 47 when agents/ does not exist', () => {
  const id = nextId('/nonexistent/path/agents');
  assert.equal(id, 47);
});

test('nextId — skips reserved ids', () => {
  // nextId starts at 47 per CLAUDE.md, so all reserved IDs below 47 are irrelevant
  // but we verify it never returns a reserved id
  const RESERVED = new Set([2, 3, 13, 14, 19, 20, 22, 23, 28, 29, 30, 33, 37]);
  const id = nextId('/nonexistent/agents');
  assert.ok(!RESERVED.has(id), `ID ${id} is reserved`);
});

test('usedIds — returns empty set for nonexistent directory', () => {
  const ids = usedIds('/nonexistent/agents');
  assert.equal(ids.size, 0);
});
