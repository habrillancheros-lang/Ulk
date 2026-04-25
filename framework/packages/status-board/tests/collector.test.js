// ============================================================================
// @ulk/status-board — Collector Tests
// ============================================================================

import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import { resolve, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const srcPath = resolve(__dirname, '../src/collector.js');

const { collectProjectData, computeMetrics, findProjectRoot } = await import(srcPath);

// Project root = ulk monorepo root (4 levels up from tests/)
const PROJECT_ROOT = resolve(__dirname, '../../../..');

describe('findProjectRoot', () => {
  it('finds root from framework/packages/status-board/', () => {
    const root = findProjectRoot(resolve(__dirname, '..'));
    assert.equal(root, PROJECT_ROOT);
  });

  it('finds root from project root itself', () => {
    const root = findProjectRoot(PROJECT_ROOT);
    assert.equal(root, PROJECT_ROOT);
  });
});

describe('collectProjectData', () => {
  it('collects data from project root', () => {
    const data = collectProjectData(PROJECT_ROOT);
    assert.equal(data.hasTodo, true);
    assert.equal(data.hasSpec, true);
    assert.ok(data.todo);
    assert.ok(data.spec);
    assert.ok(data.metrics);
  });

  it('returns parsed todo with columns', () => {
    const data = collectProjectData(PROJECT_ROOT);
    assert.ok(Array.isArray(data.todo.columns));
    assert.ok(data.todo.columns.length >= 3, 'Should have at least 3 Kanban columns');
  });

  it('returns parsed spec with sections', () => {
    const data = collectProjectData(PROJECT_ROOT);
    assert.ok(Array.isArray(data.spec.sections));
    assert.ok(data.spec.sections.length > 0, 'Spec should have sections');
    assert.ok(data.spec.title.length > 0, 'Spec should have a title');
  });
});

describe('computeMetrics', () => {
  const data = collectProjectData(PROJECT_ROOT);

  it('computes total items', () => {
    const { metrics } = data;
    assert.ok(metrics.total > 0);
    assert.equal(
      metrics.done + metrics.inProgress + metrics.blocked + metrics.pending,
      metrics.total,
      'Statuses should sum to total',
    );
  });

  it('computes progress percentage', () => {
    const { metrics } = data;
    assert.ok(metrics.progress >= 0 && metrics.progress <= 100);
    assert.equal(metrics.progress, Math.round((metrics.done / metrics.total) * 100));
  });

  it('computes priority breakdown', () => {
    const { metrics } = data;
    for (const p of ['P0', 'P1', 'P2', 'P3']) {
      assert.ok(metrics.byPriority[p], `Missing priority ${p}`);
      assert.ok(metrics.byPriority[p].total >= 0);
      assert.ok(metrics.byPriority[p].done >= 0);
      assert.ok(metrics.byPriority[p].done <= metrics.byPriority[p].total);
    }
    // Sum of all priority totals = overall total
    const priTotal = Object.values(metrics.byPriority).reduce((s, p) => s + p.total, 0);
    assert.equal(priTotal, metrics.total, 'Priority totals should sum to overall total');
  });

  it('computes column breakdown', () => {
    const { metrics } = data;
    assert.ok(Object.keys(metrics.byColumn).length >= 3);
    const colTotal = Object.values(metrics.byColumn).reduce((s, n) => s + n, 0);
    assert.equal(colTotal, metrics.total, 'Column counts should sum to total');
  });

  it('includes recent completions', () => {
    const { metrics } = data;
    assert.ok(Array.isArray(metrics.recentDone));
    for (const item of metrics.recentDone) {
      assert.ok(item.completionDate, 'Recent done items should have completionDate');
    }
  });

  it('includes spec stats when spec exists', () => {
    const { metrics } = data;
    assert.ok(metrics.specStats);
    assert.ok(metrics.specStats.title);
    assert.ok(metrics.specStats.sectionCount > 0);
  });

  it('includes project metadata', () => {
    const { metrics } = data;
    assert.ok(metrics.projectName);
    assert.ok(metrics.projectName.includes('ulk'));
  });
});
