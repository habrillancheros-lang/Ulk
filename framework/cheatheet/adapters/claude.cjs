"use strict";

const path = require("node:path");

/**
 * Claude Code adapter — verbatim passthrough.
 *
 * Output layout (current ulk behavior, preserved):
 *
 *   framework/commands/<cat>/<id>.md           for MIRROR categories
 *   framework/commands/agents/<id>.md          for FLATTEN categories
 *   framework/commands/<alias>.md              for ROOT_ALIASES
 *
 * The frontmatter is left untouched. Claude Code natively understands the
 * ulk frontmatter (name, description, tools, model, phase, etc.) so we keep
 * the file exactly as authored.
 *
 * @typedef {object} CommandContent (see lib/parse-agent.cjs)
 *
 * @typedef {object} LayoutHints
 * @property {"mirror"|"flatten"|"root-alias"} kind
 * @property {string} [destSubdir]   relative path under getOutputRoot()
 * @property {string} [aliasFile]    final filename for root aliases
 */

const adapter = {
	toolId: "claude",

	/** Output root for this adapter (relative to repo root). */
	getOutputRoot() {
		return "framework/commands";
	},

	/**
	 * Resolve the destination path for a given CommandContent + layout hint.
	 * Returns a path *relative to repo root* (caller joins with ROOT).
	 *
	 * @param {CommandContent} content
	 * @param {LayoutHints} hints
	 * @returns {string}
	 */
	getFilePath(content, hints) {
		const root = this.getOutputRoot();
		switch (hints.kind) {
			case "mirror": {
				const sub = hints.destSubdir || content.category;
				return path.join(root, sub, `${content.name}.md`);
			}
			case "flatten":
				return path.join(root, "agents", `${content.name}.md`);
			case "root-alias":
				return path.join(root, hints.aliasFile);
			default:
				throw new Error(`Unknown layout kind: ${hints.kind}`);
		}
	},

	/**
	 * Verbatim — Claude Code reads the ulk frontmatter natively.
	 *
	 * @param {CommandContent} content
	 * @returns {string}
	 */
	formatFile(content) {
		return content.raw;
	},
};

module.exports = { adapter };
