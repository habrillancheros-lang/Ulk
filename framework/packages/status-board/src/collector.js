// ============================================================================
// @ulk/status-board — Data Collector
// Reads todo.md + spec.md and produces structured metrics via @ulk/core parsers
// ============================================================================

import { existsSync, readFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { scanAgents } from "./agent-scanner.js";

// Import compiled @ulk/core (relative path — zero npm dependencies)
const __dirname = dirname(fileURLToPath(import.meta.url));
const corePath = resolve(__dirname, "../../core/dist/index.js");

// Fail with an actionable message instead of an opaque ERR_MODULE_NOT_FOUND
// when @ulk/core has not been built yet.
if (!existsSync(corePath)) {
	throw new Error(
		`@ulk/core not built at ${corePath} — run: npm run build -w @ulk/core`,
	);
}

const core = await import(corePath);

/**
 * Resolve project root from CWD or explicit path.
 * Walks up looking for CLAUDE.md or docs/todo.md.
 */
export function findProjectRoot(startDir = process.cwd()) {
	let dir = resolve(startDir);
	for (let i = 0; i < 10; i++) {
		if (
			existsSync(resolve(dir, "CLAUDE.md")) ||
			existsSync(resolve(dir, "docs/todo.md"))
		) {
			return dir;
		}
		const parent = dirname(dir);
		if (parent === dir) break;
		dir = parent;
	}
	return startDir;
}

/**
 * Collect all data from a project's docs/todo.md and docs/spec.md.
 * Returns a structured object with parsed files + computed metrics.
 */
export function collectProjectData(projectRoot) {
	const root = projectRoot || findProjectRoot();
	const todoPath = resolve(root, "docs/todo.md");

	// Spec can live at docs/spec.md (convention) or docs/NN-spec/spec.md (ulk layout)
	const specCandidates = [
		resolve(root, "docs/spec.md"),
		resolve(root, "docs/07-spec/spec.md"),
		resolve(root, "docs/spec/spec.md"),
	];
	const specPath =
		specCandidates.find(existsSync) ?? resolve(root, "docs/spec.md");

	const result = {
		root,
		hasTodo: false,
		hasSpec: false,
		todo: null,
		spec: null,
		metrics: null,
		agents: null,
	};

	// Parse todo.md
	if (existsSync(todoPath)) {
		const content = readFileSync(todoPath, "utf-8");
		result.todo = core.parseTodoFile(content, todoPath);
		result.hasTodo = true;
	}

	// Parse spec.md
	if (existsSync(specPath)) {
		const content = readFileSync(specPath, "utf-8");
		result.spec = core.parseSpecFile(content, specPath);
		result.hasSpec = true;
	}

	// Compute metrics
	if (result.todo) {
		result.metrics = computeMetrics(result.todo, result.spec);
	}

	// Scan agents (v2)
	result.agents = scanAgents(root);

	return result;
}

/**
 * Compute dashboard metrics from parsed todo and spec data.
 */
export function computeMetrics(todoFile, specFile) {
	const allItems = core.getAllItems(todoFile);
	const total = allItems.length;
	const done = allItems.filter((i) => i.status === "done").length;
	const inProgress = allItems.filter((i) => i.status === "in_progress").length;
	const blocked = allItems.filter((i) => i.status === "blocked").length;
	const pending = allItems.filter((i) => i.status === "pending").length;
	const progress = total > 0 ? Math.round((done / total) * 100) : 0;

	// By priority
	const byPriority = {
		P0: { total: 0, done: 0 },
		P1: { total: 0, done: 0 },
		P2: { total: 0, done: 0 },
		P3: { total: 0, done: 0 },
	};
	for (const item of allItems) {
		byPriority[item.priority].total++;
		if (item.status === "done") byPriority[item.priority].done++;
	}

	// By column
	const byColumn = {};
	for (const col of todoFile.columns) {
		byColumn[col.name] = col.items.length;
	}

	// By tag
	const byTag = {};
	for (const item of allItems) {
		for (const tag of item.tags) {
			if (!byTag[tag]) byTag[tag] = { total: 0, done: 0 };
			byTag[tag].total++;
			if (item.status === "done") byTag[tag].done++;
		}
	}

	// By effort
	const byEffort = {};
	for (const item of allItems) {
		if (item.effort) {
			if (!byEffort[item.effort]) byEffort[item.effort] = { total: 0, done: 0 };
			byEffort[item.effort].total++;
			if (item.status === "done") byEffort[item.effort].done++;
		}
	}

	// Recent completions (items with completionDate, sorted desc)
	const recentDone = allItems
		.filter((i) => i.completionDate)
		.sort((a, b) =>
			(b.completionDate || "").localeCompare(a.completionDate || ""),
		)
		.slice(0, 5);

	// Blocked items detail
	const blockedItems = allItems.filter(
		(i) => i.status === "blocked" || (i.blockedBy && i.blockedBy.length > 0),
	);

	// Spec stats
	const specStats = specFile
		? {
				title: specFile.title,
				version: specFile.frontmatter.version || "unknown",
				sectionCount: core.flattenSections(specFile.sections).length,
				topLevelSections: specFile.sections.length,
			}
		: null;

	return {
		total,
		done,
		inProgress,
		blocked,
		pending,
		progress,
		byPriority,
		byColumn,
		byTag,
		byEffort,
		recentDone,
		blockedItems,
		specStats,
		projectName: todoFile.frontmatter.project || "Unknown Project",
		projectVersion: todoFile.frontmatter.version || "",
		lastUpdated: todoFile.frontmatter.updated || "",
	};
}
