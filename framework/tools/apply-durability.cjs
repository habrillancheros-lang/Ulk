#!/usr/bin/env node
/**
 * apply-durability.cjs — applique les classements de durabilité aux frontmatter agents.
 *
 * Lit .ulk-reports/durability-map.json (produit par l'audit durabilité, kata
 * 2026-06-05-kata-agent-durability-audit) et insère/met à jour les champs
 * `durability:` + `sunset_when:` dans le frontmatter YAML de chaque agent.
 *
 * Idempotent : retire les lignes durability/sunset_when existantes avant ré-insertion.
 * Insère juste après la ligne `model:` (ou, à défaut, avant le `---` de fermeture).
 *
 * Usage:
 *   node framework/tools/apply-durability.cjs            # applique
 *   node framework/tools/apply-durability.cjs --dry-run  # simule
 *
 * No external dependencies — pure Node.js.
 */

const fs = require("node:fs");
const path = require("node:path");

const REPO_ROOT = path.join(__dirname, "..", "..");
const FRAMEWORK_DIR = path.join(REPO_ROOT, "framework");
const MAP_PATH = path.join(REPO_ROOT, ".ulk-reports", "durability-map.json");

const dryRun = process.argv.includes("--dry-run");

function quoteIfNeeded(s) {
	// Quote YAML scalar if it contains characters that need it.
	if (/^[\w .À-ɏ-]+$/.test(s) && !/:/.test(s)) return s;
	return `"${s.replace(/"/g, '\\"')}"`;
}

function patchFrontmatter(content, durability, sunsetWhen) {
	const fmMatch = content.match(/^(---\r?\n)([\s\S]*?)(\r?\n---\r?\n?)/);
	if (!fmMatch) throw new Error("no frontmatter");

	const [, open, bodyRaw, close] = fmMatch;
	// Strip any existing durability/sunset_when lines.
	let lines = bodyRaw
		.split(/\r?\n/)
		.filter((l) => !/^\s*(durability|sunset_when)\s*:/.test(l));

	const inserts = [`durability: ${durability}`];
	if (sunsetWhen) inserts.push(`sunset_when: ${quoteIfNeeded(sunsetWhen)}`);

	// Insert after the `model:` line if present, else append at end of frontmatter.
	const modelIdx = lines.findIndex((l) => /^model\s*:/.test(l));
	if (modelIdx >= 0) {
		lines.splice(modelIdx + 1, 0, ...inserts);
	} else {
		lines = lines.concat(inserts);
	}

	const newFm = open + lines.join("\n") + close;
	return content.slice(0, fmMatch.index) + newFm + content.slice(fmMatch.index + fmMatch[0].length);
}

function main() {
	if (!fs.existsSync(MAP_PATH)) {
		console.error(`✗ map introuvable : ${MAP_PATH}`);
		process.exit(1);
	}
	const map = JSON.parse(fs.readFileSync(MAP_PATH, "utf8"));
	let patched = 0;
	let skipped = 0;

	for (const entry of map) {
		const { name, file, durability, sunset_when } = entry;
		if (!durability) {
			skipped++;
			continue;
		}
		const abs = path.join(FRAMEWORK_DIR, file);
		if (!fs.existsSync(abs)) {
			console.error(`  ⚠ ${name}: fichier absent ${file}`);
			skipped++;
			continue;
		}
		const content = fs.readFileSync(abs, "utf8");
		let next;
		try {
			next = patchFrontmatter(content, durability, sunset_when || null);
		} catch (e) {
			console.error(`  ⚠ ${name}: ${e.message}`);
			skipped++;
			continue;
		}
		if (next !== content) {
			if (!dryRun) fs.writeFileSync(abs, next);
			patched++;
		}
	}

	console.log(
		`${dryRun ? "[dry-run] " : ""}durability appliqué : ${patched} agents patchés, ${skipped} ignorés.`,
	);
}

main();
