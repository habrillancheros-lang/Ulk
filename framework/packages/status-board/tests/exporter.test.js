// ============================================================================
// @ulk/status-board — Exporter Tests
// ============================================================================

import assert from "node:assert/strict";
import { dirname, resolve } from "node:path";
import { describe, it } from "node:test";
import { fileURLToPath } from "node:url";

const __dirname = dirname(fileURLToPath(import.meta.url));

const { collectProjectData } = await import(
	resolve(__dirname, "../src/collector.js")
);
const { exportDashboardJSON } = await import(
	resolve(__dirname, "../src/exporter.js")
);

// Deterministic fixture root (docs/todo.md + docs/spec.md) — découplé du repo live,
// dont le doc-mode faru n'a pas de docs/todo.md → collectProjectData renverrait 0 projet.
const PROJECT_ROOT = resolve(__dirname, "fixtures");

describe("exportDashboardJSON", () => {
	const data = collectProjectData(PROJECT_ROOT);
	const json = exportDashboardJSON(data);

	it("conforms to dashboard.schema.json required fields", () => {
		assert.ok(json.version);
		assert.ok(json.generatedAt);
		assert.ok(Array.isArray(json.projects));
		assert.ok(json.summary);
	});

	it("has valid summary fields", () => {
		const s = json.summary;
		assert.equal(typeof s.totalProjects, "number");
		assert.equal(typeof s.healthyProjects, "number");
		assert.equal(typeof s.warningProjects, "number");
		assert.equal(typeof s.criticalProjects, "number");
		assert.equal(typeof s.totalTodos, "number");
		assert.equal(typeof s.completedTodos, "number");
		assert.equal(typeof s.overallProgress, "number");
		assert.ok(s.overallProgress >= 0 && s.overallProgress <= 100);
	});

	it("has one project with valid structure", () => {
		assert.equal(json.projects.length, 1);
		const p = json.projects[0];
		assert.ok(p.id);
		assert.ok(p.name);
		assert.ok(p.repository);
		assert.ok(p.repository.owner);
		assert.ok(p.repository.name);
		assert.ok(p.repository.url);
		assert.ok(p.repository.defaultBranch);
		assert.ok(["healthy", "warning", "critical", "unknown"].includes(p.health));
		assert.ok(p.lastSync);
		assert.ok(p.stats);
		assert.equal(typeof p.stats.totalTodos, "number");
		assert.equal(typeof p.stats.completedTodos, "number");
		assert.equal(typeof p.stats.blockedTodos, "number");
		assert.equal(typeof p.stats.criticalTodos, "number");
		assert.equal(typeof p.stats.progress, "number");
	});

	it("summary matches project stats", () => {
		const p = json.projects[0];
		assert.equal(json.summary.totalTodos, p.stats.totalTodos);
		assert.equal(json.summary.completedTodos, p.stats.completedTodos);
		assert.equal(json.summary.overallProgress, p.stats.progress);
	});

	it("handles empty data gracefully", () => {
		const emptyJson = exportDashboardJSON({ metrics: null });
		assert.equal(emptyJson.projects.length, 0);
		assert.equal(emptyJson.summary.totalProjects, 0);
		assert.equal(emptyJson.summary.overallProgress, 0);
	});
});
