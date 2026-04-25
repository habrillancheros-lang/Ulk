import { test } from 'node:test';
import assert from 'node:assert/strict';
import { parseFrontmatter, serializeFrontmatter } from '../src/lib/frontmatter.js';

test('parseFrontmatter — extracts key/value pairs', () => {
  const content = `---
name: my-agent
model: sonnet
type: custom-command
---
# Body
`;
  const { data, body } = parseFrontmatter(content);
  assert.equal(data.name, 'my-agent');
  assert.equal(data.model, 'sonnet');
  assert.equal(data.type, 'custom-command');
  assert.ok(body.includes('# Body'));
});

test('parseFrontmatter — returns empty data when no frontmatter', () => {
  const { data, body } = parseFrontmatter('# Just a body\n');
  assert.deepEqual(data, {});
  assert.ok(body.includes('# Just a body'));
});

test('serializeFrontmatter — produces valid YAML block', () => {
  const result = serializeFrontmatter({ name: 'test', model: 'opus' });
  assert.ok(result.startsWith('---\n'));
  assert.ok(result.includes('name: test'));
  assert.ok(result.includes('model: opus'));
  assert.ok(result.endsWith('---\n'));
});
