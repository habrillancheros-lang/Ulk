/**
 * tests/check-doc-counts.test.mjs — Tests pour cheatheet/check-doc-counts.cjs
 *
 * Usage: node --test tests/check-doc-counts.test.mjs
 *
 * Couvre :
 *   - computeCounts (dérivation registry → counts, incl. edge cases next-id)
 *   - intégration boîte noire : les marqueurs du repo sont cohérents (exit 0),
 *     donc toute dérive future fera échouer la CI (le script exit 1).
 */

import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { createRequire } from "node:module";
import path from "node:path";
import { describe, test } from "node:test";
import { fileURLToPath } from "node:url";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const ROOT = path.resolve(__dirname, ".."); // framework/
const SCRIPT = path.join(ROOT, "cheatheet", "check-doc-counts.cjs");

const require = createRequire(import.meta.url);
const { computeCounts } = require("../cheatheet/check-doc-counts.cjs");

function runScript(args = []) {
	return spawnSync(process.execPath, [SCRIPT, ...args], {
		cwd: ROOT,
		encoding: "utf8",
		timeout: 30_000,
	});
}

describe("computeCounts — dérivation depuis le registry", () => {
	test("roster = nombre d'agents", () => {
		assert.equal(
			computeCounts({ agents: [{ id: 1 }, { id: 2 }, { id: 3 }] }).roster,
			"3",
		);
	});

	test("ventilation durability", () => {
		const r = computeCounts({
			agents: [
				{ id: 1, durability: "amplifier" },
				{ id: 2, durability: "amplifier" },
				{ id: 3, durability: "mixed" },
				{ id: 4, durability: "compensatory" },
			],
		});
		assert.equal(r["dur-amplifier"], "2");
		assert.equal(r["dur-mixed"], "1");
		assert.equal(r["dur-compensatory"], "1");
	});

	test("distribution modèles", () => {
		const r = computeCounts({
			agents: [
				{ id: 1, model: "opus" },
				{ id: 2, model: "sonnet" },
				{ id: 3, model: "sonnet" },
				{ id: 4, model: "haiku" },
			],
		});
		assert.equal(r["model-opus"], "1");
		assert.equal(r["model-sonnet"], "2");
		assert.equal(r["model-haiku"], "1");
	});

	test("next-id = premier libre dans [80,99] (buffer 77–79 sauté)", () => {
		assert.equal(computeCounts({ agents: [{ id: 76 }] })["next-id"], "80");
		assert.equal(computeCounts({ agents: [{ id: 80 }] })["next-id"], "81");
		assert.equal(
			computeCounts({ agents: [{ id: 80 }, { id: 81 }] })["next-id"],
			"82",
		);
	});

	test("registre vide → roster 0, next-id 80", () => {
		const r = computeCounts({ agents: [] });
		assert.equal(r.roster, "0");
		assert.equal(r["next-id"], "80");
	});

	test("durability/model absents ne cassent pas la dérivation", () => {
		const r = computeCounts({ agents: [{ id: 1 }, { id: 2 }] });
		assert.equal(r["dur-amplifier"], "0");
		assert.equal(r["model-opus"], "0");
	});
});

describe("check-doc-counts.cjs — intégration", () => {
	test("les marqueurs du repo sont cohérents avec le registry (exit 0)", () => {
		const res = runScript();
		assert.equal(res.status, 0, `stderr:\n${res.stderr}`);
		assert.match(res.stdout, /cohérent/);
	});
});
