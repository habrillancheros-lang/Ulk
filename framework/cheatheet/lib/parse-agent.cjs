"use strict";

const fs = require("node:fs");
const path = require("node:path");

/**
 * parse-agent.cjs — extracts tool-agnostic CommandContent from an agent .md file.
 *
 * Pattern inspired by OpenSpec (Fission-AI, MIT)
 * src/core/command-generation/types.ts — interface CommandContent.
 *
 * The shape:
 *
 *   {
 *     id:           "verify",            // filename stem (no number prefix)
 *     name:         "verify",            // from frontmatter name:
 *     description:  "...",               // from frontmatter description:
 *     category:     "session",           // parent dir name
 *     phase:        "verify",            // from frontmatter phase:
 *     model:        "sonnet",            // from frontmatter model:
 *     tags:         ["session", "verify"],
 *     body:         "<everything after the frontmatter>",
 *     raw:          "<full file contents>",
 *     sourcePath:   "/abs/path/agents/session/65-verify.md",
 *     filename:     "65-verify.md",
 *     numberedId:   "65-verify",
 *   }
 *
 * Adapters consume this and decide where to write + how to format.
 * Claude Code adapter is a verbatim passthrough (current behavior).
 * Other adapters (Cursor, Codex, …) can rewrite the frontmatter.
 */

const FRONTMATTER_RE = /^---\n([\s\S]*?)\n---\n?([\s\S]*)$/;

function readField(yaml, key) {
	// matches "key: value", "key:" (block scalar follows on next non-indented line)
	const lineRe = new RegExp(`^${key}:[ \\t]*(.*)$`, "m");
	const m = yaml.match(lineRe);
	if (!m) return null;
	const inline = m[1].trim();
	if (
		inline &&
		inline !== "|" &&
		inline !== "|-" &&
		inline !== ">" &&
		inline !== ">-"
	) {
		// strip surrounding quotes if any
		return inline.replace(/^["'](.*)["']$/, "$1");
	}
	// block scalar — pick the indented lines that follow
	const startIdx = m.index + m[0].length;
	const tail = yaml.slice(startIdx).split("\n");
	const collected = [];
	for (const line of tail) {
		if (line === "") {
			collected.push("");
			continue;
		}
		if (/^[ \t]+/.test(line)) {
			collected.push(line.replace(/^[ \t]+/, ""));
		} else {
			break;
		}
	}
	return collected.join("\n").trim();
}

function readArrayField(yaml, key) {
	// minimalist: handles "key: [a, b]" inline arrays only (sufficient for tools, tags)
	const lineRe = new RegExp(`^${key}:[ \\t]*\\[([^\\]]*)\\]`, "m");
	const m = yaml.match(lineRe);
	if (!m) return [];
	return m[1]
		.split(",")
		.map((s) => s.trim().replace(/^["'](.*)["']$/, "$1"))
		.filter(Boolean);
}

function stripNumber(stem) {
	return stem.replace(/^\d+-/, "");
}

/**
 * @param {string} filepath - absolute path to the agent .md file
 * @returns {object|null} CommandContent or null if not parseable
 */
function parseAgent(filepath) {
	let raw;
	try {
		raw = fs.readFileSync(filepath, "utf8");
	} catch {
		return null;
	}
	const filename = path.basename(filepath);
	const stem = filename.replace(/\.md$/, "");
	const numberedId = stem;
	const id = stripNumber(stem);
	const category = path.basename(path.dirname(filepath));

	const m = raw.match(FRONTMATTER_RE);
	if (!m) {
		// File has no frontmatter — return a best-effort shell so adapters can still
		// fall back to verbatim copying (e.g., Readme.md, generated indices).
		return {
			id,
			name: id,
			description: "",
			category,
			phase: null,
			model: null,
			tags: [category].filter(Boolean),
			body: raw,
			raw,
			sourcePath: filepath,
			filename,
			numberedId,
			hasFrontmatter: false,
		};
	}
	const yaml = m[1];
	const body = m[2];
	const name = readField(yaml, "name") || id;
	const description = readField(yaml, "description") || "";
	const phase = readField(yaml, "phase");
	const model = readField(yaml, "model");
	const tools = readArrayField(yaml, "tools");
	const tagsFm = readArrayField(yaml, "tags");
	const tags = tagsFm.length > 0 ? tagsFm : [category, phase].filter(Boolean);

	return {
		id,
		name,
		description,
		category,
		phase,
		model,
		tools,
		tags,
		body,
		raw,
		sourcePath: filepath,
		filename,
		numberedId,
		hasFrontmatter: true,
	};
}

module.exports = { parseAgent, stripNumber };
