#!/usr/bin/env node
/**
 * check-doc-counts.cjs — Anti-dérive des counts d'agents.
 *
 * Le count d'agents (et ses ventilations) est la source de vérité de
 * `framework/agents/registry.json`. Ce script dérive ces valeurs et vérifie —
 * ou corrige (`--fix`) — les marqueurs posés dans la prose :
 *
 *   <!-- ulk:count:KEY -->VALEUR<!-- /ulk:count -->
 *
 * Les marqueurs sont ATOMIQUES (un nombre = un marqueur) : la prose autour
 * (« agents », « amplificateurs », l'ordre, la langue) reste libre par fichier.
 * Seuls les fichiers listés dans TARGETS sont touchés — l'historique
 * (CHANGELOG, docs/audits, docs/research) est exclu par construction.
 *
 * Usage :
 *   node cheatheet/check-doc-counts.cjs           # vérif (exit 1 si dérive)
 *   node cheatheet/check-doc-counts.cjs --fix      # réécrit les marqueurs stale
 *
 * No external dependencies — pure Node.js.
 */

const fs = require("node:fs");
const path = require("node:path");

const REPO_ROOT = path.join(__dirname, "..", "..");
const REGISTRY_JSON = path.join(__dirname, "..", "agents", "registry.json");

// Plage d'attribution des nouveaux agents (voir .claude/rules/agents-authoring.md).
const NEW_ID_MIN = 80;
const NEW_ID_MAX = 99;

// Fichiers "vivants" porteurs de counts, relatifs à la racine du repo.
// NE PAS ajouter ici :
//   - l'historique daté (CHANGELOG, docs/audits/*, docs/research/*) ;
//   - les fichiers GÉNÉRÉS (registry.json/md, commands/* via generate-*.cjs ;
//     VERTEX.md via `ulk export`, déjà dérivé du registry) — leur count se
//     corrige dans le générateur, pas ici.
// NB : AGENTS.md / GEMINI.md sont MAINTENUS À LA MAIN (ulk export les skip pour
// l'idempotence, cf. export.go) → marqueurs, comme tout fichier de prose.
const TARGETS = [
	"scripts/releases-index.html",
	"CLAUDE.md",
	"framework/agents/CLAUDE.md",
	"framework/agents/_shared/model-policy.md",
	"framework/agents/_shared/behavioral-eval-protocol.md",
	"README.md",
	"AGENTS.md",
	"GEMINI.md",
	// Site Astro — corps Markdown uniquement (les .astro et le frontmatter YAML
	// ne supportent pas les HTML-comments : à dériver via l'alias @registry).
	"site/src/content/docs/concepts-spheres.md",
	"site/src/content/docs/workflow.md",
	"site/src/content/docs/demarrage.md",
];

// ─── Dérivation depuis le registry ───────────────────────────────────────────

/**
 * Calcule le dictionnaire KEY → valeur (string) attendu dans les marqueurs.
 * @param {{agents: Array<{id?: number, model?: string, durability?: string}>}} registry
 * @returns {Record<string, string>}
 */
function computeCounts(registry) {
	const agents = registry.agents || [];
	const byDurability = {};
	const byModel = {};
	const usedIds = new Set();

	for (const a of agents) {
		if (a.durability)
			byDurability[a.durability] = (byDurability[a.durability] || 0) + 1;
		if (a.model) byModel[a.model] = (byModel[a.model] || 0) + 1;
		if (typeof a.id === "number") usedIds.add(a.id);
	}

	// Prochain ID libre dans la plage d'attribution (le buffer 77–79 est sauté
	// car hors plage ; 80 pris par vinci → 81).
	let nextId = null;
	for (let i = NEW_ID_MIN; i <= NEW_ID_MAX; i++) {
		if (!usedIds.has(i)) {
			nextId = i;
			break;
		}
	}

	return {
		roster: String(agents.length),
		"dur-amplifier": String(byDurability.amplifier || 0),
		"dur-mixed": String(byDurability.mixed || 0),
		"dur-compensatory": String(byDurability.compensatory || 0),
		"model-opus": String(byModel.opus || 0),
		"model-sonnet": String(byModel.sonnet || 0),
		"model-haiku": String(byModel.haiku || 0),
		"next-id": nextId === null ? "?" : String(nextId),
	};
}

// ─── Scan des marqueurs ──────────────────────────────────────────────────────

const MARKER = /<!--\s*ulk:count:([\w-]+)\s*-->(.*?)<!--\s*\/ulk:count\s*-->/g;

function main() {
	const fix = process.argv.includes("--fix");
	const registry = JSON.parse(fs.readFileSync(REGISTRY_JSON, "utf8"));
	const counts = computeCounts(registry);

	let seen = 0;
	let diverged = 0;
	let fixedCount = 0;
	const unknownKeys = new Set();
	const problems = [];

	for (const rel of TARGETS) {
		const abs = path.join(REPO_ROOT, rel);
		if (!fs.existsSync(abs)) continue;

		let changed = false;
		const original = fs.readFileSync(abs, "utf8");
		const updated = original.replace(MARKER, (full, key, value) => {
			seen++;
			if (!(key in counts)) {
				unknownKeys.add(key);
				return full;
			}
			const expected = counts[key];
			if (value === expected) return full;

			if (fix) {
				fixedCount++;
				changed = true;
				return `<!-- ulk:count:${key} -->${expected}<!-- /ulk:count -->`;
			}
			diverged++;
			problems.push(
				`  ✗ ${rel} — ulk:count:${key} = "${value}", attendu "${expected}"`,
			);
			return full;
		});

		if (changed) fs.writeFileSync(abs, updated);
	}

	// ─── Rapport ───
	if (unknownKeys.size > 0) {
		console.error(
			`⚠️  Clés de marqueur inconnues (ignorées) : ${[...unknownKeys].join(", ")}`,
		);
	}

	if (fix) {
		console.log(
			`✓ check-doc-counts --fix : ${fixedCount} marqueur(s) resynchronisé(s) sur ${seen} vu(s).`,
		);
		return;
	}

	if (diverged > 0) {
		console.error(
			`✗ check-doc-counts : ${diverged} marqueur(s) stale sur ${seen} vu(s).`,
		);
		console.error(problems.join("\n"));
		console.error(
			"\nLancer : node framework/cheatheet/check-doc-counts.cjs --fix",
		);
		process.exit(1);
	}

	console.log(
		`✓ check-doc-counts : ${seen} marqueur(s) cohérent(s) avec le registry (${counts.roster} agents).`,
	);
}

if (require.main === module) {
	main();
}

module.exports = { computeCounts };
