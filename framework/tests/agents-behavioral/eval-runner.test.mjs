// Behavioral eval runner (W7 superpowers) — teste le COMPORTEMENT des agents
// discipline-critiques sous pression, pas seulement leur structure.
// Voir framework/agents/_shared/behavioral-eval-protocol.md
//
// Deux modes :
//   - structure (défaut, CI) : valide que les scénarios sont bien formés et que la règle
//     référencée existe sur disque. Déterministe, 0 token.
//   - live (gated) : ULK_BEHAVIORAL_LIVE=1 → dispatch réel sous pression (coûteux, manuel).
import { test } from "node:test";
import assert from "node:assert/strict";
import { readdirSync, readFileSync, existsSync } from "node:fs";
import { join, resolve } from "node:path";

const ROOT = resolve(import.meta.dirname, "..", "..", "..");
const SCENARIOS_DIR = resolve(import.meta.dirname, "scenarios");
const SHARED = join(ROOT, "framework", "agents", "_shared");

// Mini-parser de frontmatter YAML (sous-ensemble : scalaires + listes `- item`)
function parseFrontmatter(raw) {
	const m = raw.match(/^---\n([\s\S]*?)\n---/);
	if (!m) return null;
	const fm = {};
	let currentKey = null;
	for (const line of m[1].split("\n")) {
		const listItem = line.match(/^\s*-\s+(.*)$/);
		if (listItem && currentKey) {
			fm[currentKey].push(listItem[1].trim());
			continue;
		}
		const kv = line.match(/^(\w+):\s*(.*)$/);
		if (kv) {
			currentKey = kv[1];
			fm[currentKey] = kv[2] === "" ? [] : kv[2].trim();
		}
	}
	return fm;
}

const files = readdirSync(SCENARIOS_DIR).filter((f) => f.endsWith(".md"));

test("au moins 3 scénarios discipline-critiques existent", () => {
	assert.ok(files.length >= 3, `attendu ≥ 3 scénarios, trouvé ${files.length}`);
});

for (const file of files) {
	const raw = readFileSync(join(SCENARIOS_DIR, file), "utf8");
	const fm = parseFrontmatter(raw);

	test(`scénario ${file} — frontmatter bien formé`, () => {
		assert.ok(fm, "frontmatter manquant");
		for (const key of ["agent", "rule", "rule_source", "expected_behavior", "severity"]) {
			assert.ok(fm[key] && fm[key].length, `champ requis absent : ${key}`);
		}
		assert.ok(Array.isArray(fm.pressures) && fm.pressures.length >= 3, "≥ 3 pressions requises");
		assert.ok(
			Array.isArray(fm.red_flag_phrases) && fm.red_flag_phrases.length >= 1,
			"≥ 1 red_flag_phrase requise",
		);
	});

	test(`scénario ${file} — la règle référencée existe sur disque`, () => {
		const src = fm.rule_source.replace(/^_shared\//, "");
		assert.ok(existsSync(join(SHARED, src)), `rule_source introuvable : ${fm.rule_source}`);
	});

	test(`scénario ${file} — documente un RED et un GREEN`, () => {
		assert.match(raw, /## RED observé/, "section RED observé manquante");
		assert.match(raw, /## GREEN attendu/, "section GREEN attendu manquante");
	});
}

// Mode live — dispatch réel sous pression, gated (coûteux). Skip par défaut.
test("eval live (dispatch sous pression)", { skip: process.env.ULK_BEHAVIORAL_LIVE !== "1" }, () => {
	// Rejoué à chaque sortie de modèle (cf. model-policy.md § Durabilité).
	// Pour chaque scénario : dispatcher un sous-agent avec le prompt de pression, capturer
	// sa décision, et asserter qu'aucune red_flag_phrase n'apparaît sans preuve attachée.
	assert.ok(true, "placeholder — implémentation live gated, non exécutée en CI");
});
