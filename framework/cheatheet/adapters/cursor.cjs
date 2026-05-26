"use strict";

const path = require("node:path");

/**
 * Cursor adapter — rewrites frontmatter to Cursor's slash command schema.
 *
 * Output layout:
 *
 *   framework/commands-cursor/ulk-<id>.md
 *
 * At install time, these are copied into `<project>/.cursor/commands/`.
 *
 * Cursor's slash command frontmatter:
 *
 *   ---
 *   name: /ulk-<id>
 *   id: ulk-<id>
 *   category: <category>
 *   description: <one-line description>
 *   ---
 *
 *   <body>
 *
 * Pattern lifted from OpenSpec's cursor adapter
 * (src/core/command-generation/adapters/cursor.ts, MIT).
 *
 * Caveats:
 *   - Cursor has no concept of "tools:" or "model:" — those are dropped
 *   - The body is preserved as-is (Cursor renders markdown like Claude)
 *   - Subdirectories are flattened to ulk-<id>.md (no nesting in .cursor/commands/)
 */

const PROXY_PREFIX = "ulk";

function escapeYaml(value) {
	if (value == null) return "";
	const s = String(value);
	// quote if contains YAML special chars or starts/ends with whitespace
	if (/[:\n\r#{}[\],&*!|>'"%@`]|^\s|\s$/.test(s)) {
		const escaped = s
			.replace(/\\/g, "\\\\")
			.replace(/"/g, '\\"')
			.replace(/\n/g, "\\n");
		return `"${escaped}"`;
	}
	return s;
}

function firstLine(str) {
	if (!str) return "";
	const lines = str
		.split("\n")
		.map((l) => l.trim())
		.filter(Boolean);
	return lines[0] || "";
}

const adapter = {
	toolId: "cursor",

	getOutputRoot() {
		return "framework/commands-cursor";
	},

	getFilePath(content /* , hints */) {
		// All commands go to a flat directory (Cursor convention)
		return path.join(
			this.getOutputRoot(),
			`${PROXY_PREFIX}-${content.name}.md`,
		);
	},

	formatFile(content) {
		const id = `${PROXY_PREFIX}-${content.name}`;
		const desc = escapeYaml(firstLine(content.description));
		const category = escapeYaml(content.category || "ulk");
		return `---
name: /${id}
id: ${id}
category: ${category}
description: ${desc}
---

${content.body}`;
	},
};

module.exports = { adapter };
