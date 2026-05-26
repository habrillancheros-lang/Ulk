#!/usr/bin/env node
/**
 * generate-credits.cjs — Credits aggregator.
 *
 * Aggregates every third-party attribution in the repo into a single
 * deterministic CREDITS.md (repo root) + site/src/data/credits.json (consumed
 * by site/src/pages/credits.astro).
 *
 * Data sources (single source of truth — never hand-edit the outputs):
 *   - framework/tools/cli-registry.json          → CLI tooling dependencies
 *   - framework/skills-sources.json              → external (registry) skills
 *   - framework/community-skills/*\/SKILL.md      → vendored skills (frontmatter)
 *   - framework/credits/credits-manual.json      → inspirations + site + verbatim
 *   - CHANGELOG.md                               → "by version" appendix
 *
 * Determinism: the output embeds NO timestamp and sorts every collection, so
 * regenerating without source changes yields byte-identical files. This is what
 * makes the CI drift-check (`git diff --exit-code`) reliable.
 *
 * Usage:
 *   node framework/cheatheet/generate-credits.cjs           # write outputs
 *   node framework/cheatheet/generate-credits.cjs --check   # verify, exit 1 on drift (no write)
 *
 * No external dependencies — pure Node.js.
 */

const fs = require("node:fs");
const path = require("node:path");

const ROOT = path.join(__dirname, "..", "..");
const CLI_REGISTRY = path.join(ROOT, "framework", "tools", "cli-registry.json");
const SKILLS_SOURCES = path.join(ROOT, "framework", "skills-sources.json");
const COMMUNITY_SKILLS = path.join(ROOT, "framework", "community-skills");
const MANUAL = path.join(ROOT, "framework", "credits", "credits-manual.json");
const CHANGELOG = path.join(ROOT, "CHANGELOG.md");

const OUT_MD = path.join(ROOT, "CREDITS.md");
const OUT_JSON = path.join(ROOT, "site", "src", "data", "credits.json");

const REPO_URL = "https://github.com/izo/Ulk";

// ─── Helpers ─────────────────────────────────────────────────────────────────

const readJSON = (p) => JSON.parse(fs.readFileSync(p, "utf8"));
const stripQuotes = (s) =>
	s.replace(/^['"]/, "").replace(/['"]$/, "").trim();

function byKey(key) {
	return (a, b) => String(a[key] ?? "").localeCompare(String(b[key] ?? ""));
}

function firstUrl(...strings) {
	for (const s of strings) {
		if (!s) continue;
		const m = String(s).match(/https?:\/\/[^\s'"`)]+/);
		if (!m) continue;
		const url = m[0].replace(/[.,;]+$/, "");
		if (url.includes("$(") || url.includes("`")) continue; // shell substitution, not a real link
		return url;
	}
	return null;
}

// ─── Frontmatter parser (root + one-level `metadata:` block, no deps) ─────────

function parseFrontmatter(content) {
	const m = content.match(/^---\r?\n([\s\S]*?)\r?\n---/);
	if (!m) return { root: {}, meta: {} };
	const root = {};
	const meta = {};
	let inMeta = false;
	let inBlock = false; // inside a `key: >` / `key: |` block scalar
	for (const line of m[1].split(/\r?\n/)) {
		if (inBlock) {
			if (line.trim() === "" || /^\s/.test(line)) continue;
			inBlock = false; // dedented → block ended, parse this line normally
		}
		if (/^metadata:\s*$/.test(line)) {
			inMeta = true;
			continue;
		}
		const indented = line.match(/^(\s+)([\w-]+):\s*(.*)$/);
		if (inMeta && indented) {
			const val = indented[3].trim();
			if (val === ">" || val === "|") {
				inBlock = true;
				continue;
			}
			meta[indented[2]] = stripQuotes(val);
			continue;
		}
		const rootMatch = line.match(/^([\w-]+):\s*(.*)$/);
		if (rootMatch) {
			inMeta = false;
			const val = rootMatch[2].trim();
			if (val === ">" || val === "|") {
				inBlock = true;
				root[rootMatch[1]] = "";
				continue;
			}
			root[rootMatch[1]] = stripQuotes(val);
		}
	}
	return { root, meta };
}

// ─── Collect: vendored skills (community-skills/*/SKILL.md) ───────────────────

function collectSkillFiles(dir, acc = []) {
	for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
		const full = path.join(dir, entry.name);
		if (entry.isDirectory()) collectSkillFiles(full, acc);
		else if (entry.name === "SKILL.md") acc.push(full);
	}
	return acc;
}

function buildVendoredSkills(overrides = {}) {
	const files = collectSkillFiles(COMMUNITY_SKILLS);
	const records = files.map((file) => {
		const rel = path.relative(COMMUNITY_SKILLS, file);
		const family = rel.split(path.sep)[0];
		const { root, meta } = parseFrontmatter(fs.readFileSync(file, "utf8"));
		const ov = overrides[family] || {};
		// Frontmatter wins; override only fills fields the frontmatter leaves empty.
		const author = meta.author || meta.credits || ov.author || null;
		const source = meta.source || root["source-url"] || ov.source || null;
		const license = root.license || meta.license || ov.license || null;
		const version =
			meta["source-version"] || root["source-version"] || meta.version || null;
		return {
			family,
			name: root.name || path.basename(path.dirname(file)),
			author,
			source,
			license,
			version,
		};
	});

	// Group by family → distinct (author|source|license) signatures.
	const families = new Map();
	for (const r of records) {
		if (!families.has(r.family)) families.set(r.family, []);
		families.get(r.family).push(r);
	}

	const thirdParty = [];
	const firstParty = [];
	for (const [family, items] of [...families.entries()].sort()) {
		const groups = new Map();
		for (const it of items) {
			const sig = `${it.author || ""}|${it.source || ""}|${it.license || ""}`;
			if (!groups.has(sig)) {
				groups.set(sig, {
					family,
					author: it.author,
					source: it.source,
					license: it.license,
					version: it.version,
					skills: [],
				});
			}
			groups.get(sig).skills.push(it.name);
		}
		for (const g of groups.values()) {
			g.skills.sort();
			// First-party only when explicitly authored by ulk — never inferred
			// from a missing source (that would mislabel un-attributed upstream
			// skills as ours).
			const isFirstParty = /^ulk$/i.test(g.author || "");
			(isFirstParty ? firstParty : thirdParty).push(g);
		}
	}
	thirdParty.sort(byKey("family"));
	firstParty.sort(byKey("family"));
	return { thirdParty, firstParty };
}

// ─── Collect: external (registry) skills (skills-sources.json) ────────────────

function buildExternalSkills() {
	const raw = readJSON(SKILLS_SOURCES);
	const byRepo = new Map();
	for (const s of raw) {
		const repo = s.repo || s.source_url || s.slug;
		if (!byRepo.has(repo)) {
			byRepo.set(repo, {
				repo: s.repo || null,
				url: s.repo ? `https://github.com/${s.repo}` : s.source_url || null,
				license: s.license || null,
				type: s.type || null,
				skills: [],
			});
		}
		byRepo.get(repo).skills.push(s.skill || s.slug);
	}
	const out = [...byRepo.values()];
	for (const e of out) e.skills.sort();
	return out.sort((a, b) =>
		String(a.repo || a.url).localeCompare(String(b.repo || b.url)),
	);
}

// ─── Collect: CLI tooling dependencies (cli-registry.json) ────────────────────

function buildCliTools() {
	const reg = readJSON(CLI_REGISTRY);
	const tools = (reg.tools || []).map((t) => {
		const install = t.install || {};
		const url =
			firstUrl(
				install.macos,
				install.linux,
				install.windows,
				install.note,
				install.source,
				...Object.values(install).filter((v) => typeof v === "string"),
			) || null;
		return {
			id: t.id,
			name: t.name || t.id,
			command: t.command || null,
			category: t.category || "other",
			priority: t.priority || null,
			url,
		};
	});
	const byCat = new Map();
	for (const t of tools) {
		if (!byCat.has(t.category)) byCat.set(t.category, []);
		byCat.get(t.category).push(t);
	}
	return [...byCat.entries()]
		.sort()
		.map(([category, items]) => ({
			category,
			tools: items.sort(byKey("name")),
		}));
}

// ─── Collect: "by version" appendix (CHANGELOG.md) ────────────────────────────

const ATTR_SIGNAL =
	/\((?:[^)]*,\s*)?(MIT|Apache[- ]?2\.0|BSD(?:-[23])?|GPL[\w.+-]*|PSF|OFL|proprietary|Figma)[^)]*\)|github\.com\/|\b(skill|skills|CLI|vendored|imported|vendor|attribution|credits?)\b/i;

function buildTimeline() {
	const text = fs.readFileSync(CHANGELOG, "utf8");
	const lines = text.split(/\r?\n/);
	const versions = [];
	let current = null;
	for (const line of lines) {
		const header = line.match(
			/^##\s*\[?([0-9]+\.[0-9]+\.[0-9]+(?:-[\w.]+)?)\]?\s*[—–-]\s*(\d{4}-\d{2}-\d{2})/,
		);
		if (header) {
			current = { version: header[1], date: header[2], items: [] };
			versions.push(current);
			continue;
		}
		if (/^##\s/.test(line)) {
			current = null; // e.g. ## [Unreleased]
			continue;
		}
		if (!current) continue;
		const bullet = line.match(/^\s*[-*]\s+(.*)$/);
		if (bullet && ATTR_SIGNAL.test(bullet[1])) {
			const clean = bullet[1]
				.replace(/\*\*/g, "")
				.replace(/`/g, "")
				.replace(/\s+/g, " ")
				.trim();
			if (clean) current.items.push(clean);
		}
	}
	return versions.filter((v) => v.items.length > 0);
}

// ─── Render: CREDITS.md ───────────────────────────────────────────────────────

function mdLink(name, url) {
	return url ? `[${name}](${url})` : name;
}

function renderMarkdown(data) {
	const L = [];
	L.push(
		"<!-- GENERATED FILE — DO NOT EDIT BY HAND.",
		"     Source generator: framework/cheatheet/generate-credits.cjs",
		"     Regenerate:        node framework/cheatheet/generate-credits.cjs",
		"     Add prose credits: framework/credits/credits-manual.json -->",
		"",
		"# Credits",
		"",
		"ulk stands on the shoulders of the open-source community. This file is",
		"**generated** by aggregating every attribution declared across the repo —",
		"CLI registry, skills sources, vendored skill frontmatter, and a small",
		"curated file for inspirations and site design. To update it, change the",
		"underlying source and run `node framework/cheatheet/generate-credits.cjs`.",
		"",
	);

	// Vendored third-party skills
	L.push(
		`## Vendored skills — third-party (${data.vendoredSkills.thirdParty.length})`,
		"",
		"Skills whose content is bundled in `framework/community-skills/`, credited",
		"to their upstream authors.",
		"",
	);
	for (const g of data.vendoredSkills.thirdParty) {
		const meta = [
			g.author,
			g.license,
			g.source ? mdLink(g.source.replace(/^https?:\/\//, ""), g.source) : null,
			g.version,
		]
			.filter(Boolean)
			.join(" · ");
		L.push(`- **${g.family}** — ${meta || "(attribution pending)"}`);
		L.push(`  - ${g.skills.join(", ")}`);
	}
	L.push("");

	// First-party skills
	L.push(
		`## Bundled first-party skills (${data.vendoredSkills.firstParty.length})`,
		"",
		"Authored by ulk and shipped in the toolkit (listed for completeness).",
		"",
	);
	for (const g of data.vendoredSkills.firstParty) {
		L.push(`- **${g.family}** — ${g.skills.join(", ")}`);
	}
	L.push("");

	// External (registry) skills
	L.push(
		`## External skills — registry (${data.externalSkills.length})`,
		"",
		"Fetched on demand via `ulk skills update`, declared in",
		"`framework/skills-sources.json`.",
		"",
	);
	for (const e of data.externalSkills) {
		const meta = [e.license, e.type].filter(Boolean).join(" · ");
		L.push(
			`- ${mdLink(e.repo || e.url, e.url)}${meta ? ` — ${meta}` : ""}`,
			`  - ${e.skills.join(", ")}`,
		);
	}
	L.push("");

	// Verbatim imports
	if (data.verbatimImports.length) {
		L.push(`## Verbatim imports (${data.verbatimImports.length})`, "");
		for (const v of data.verbatimImports) {
			const meta = [v.author, v.license, v.importedAt, v.ticket]
				.filter(Boolean)
				.join(" · ");
			L.push(`- **${mdLink(v.name, v.url)}** — ${meta}`);
			if (v.context) L.push(`  - ${v.context}`);
			for (const f of v.files || []) L.push(`  - \`${f}\``);
		}
		L.push("");
	}

	// Inspirations
	if (data.inspirations.length) {
		L.push(`## Inspirations & patterns (${data.inspirations.length})`, "");
		for (const i of data.inspirations) {
			const meta = [i.author, i.license].filter(Boolean).join(" · ");
			L.push(`- **${mdLink(i.name, i.url)}** — ${meta}`);
			if (i.context) L.push(`  - ${i.context}`);
		}
		L.push("");
	}

	// Site & design
	if (data.site.length) {
		L.push(`## Site & design (${data.site.length})`, "");
		for (const s of data.site) {
			const meta = [s.author, s.license].filter(Boolean).join(" · ");
			L.push(`- **${mdLink(s.name, s.url)}** — ${meta}`);
			if (s.context) L.push(`  - ${s.context}`);
		}
		L.push("");
	}

	// CLI tools
	const cliCount = data.cliTools.reduce((n, c) => n + c.tools.length, 0);
	L.push(
		`## CLI tools invoked (${cliCount})`,
		"",
		"Tooling dependencies ulk shells out to (not borrowed code). Sourced from",
		"`framework/tools/cli-registry.json`; links are extracted from install",
		"instructions where available.",
		"",
	);
	for (const cat of data.cliTools) {
		L.push(`### ${cat.category}`);
		for (const t of cat.tools) {
			const label = t.command ? `${t.name} (\`${t.command}\`)` : t.name;
			L.push(`- ${t.url ? mdLink(label, t.url) : label}`);
		}
		L.push("");
	}

	// Principles
	L.push(
		"## Principles",
		"",
		"1. **No vendoring by default.** Prefer referencing upstream via install-path flags over copying source. Exception: small, slow-moving tactical files (checklists, patterns) inlined for zero-latency agent reference.",
		"2. **Preserve attribution.** Every imported file carries a header pointing to upstream source, license, author, import date, and ticket.",
		"3. **Credit upstream authors.** This file is the central, generated registry; upstream contributions remain with their original authors.",
		"4. **Permissive licenses only.** ulk imports from MIT, Apache-2.0, BSD, or similar.",
		"",
		"## Reporting attribution issues",
		"",
		`If you are an upstream author and believe this file under-credits your work, or you would prefer an import to be removed, please open an issue at ${REPO_URL}/issues.`,
		"",
	);

	// Appendix — by version
	L.push("---", "", "## Appendix — credits by version", "");
	if (!data.timeline.length) {
		L.push("_No attribution-bearing changelog entries detected._", "");
	}
	for (const v of data.timeline) {
		L.push(`### v${v.version} — ${v.date}`);
		for (const item of v.items) L.push(`- ${item}`);
		L.push("");
	}

	return `${L.join("\n").replace(/\n+$/, "")}\n`;
}

// ─── Build + write ─────────────────────────────────────────────────────────────

function build() {
	const manual = readJSON(MANUAL);
	return {
		vendoredSkills: buildVendoredSkills(manual.familyOverrides || {}),
		externalSkills: buildExternalSkills(),
		cliTools: buildCliTools(),
		verbatimImports: (manual.verbatimImports || []).slice().sort(byKey("name")),
		inspirations: (manual.inspirations || []).slice().sort(byKey("name")),
		site: (manual.site || []).slice().sort(byKey("name")),
		timeline: buildTimeline(),
	};
}

function main() {
	const check = process.argv.includes("--check");
	const data = build();
	const md = renderMarkdown(data);
	const json = `${JSON.stringify(data, null, 2)}\n`;

	if (check) {
		const drift = [];
		const cmp = (file, content) => {
			const cur = fs.existsSync(file) ? fs.readFileSync(file, "utf8") : null;
			if (cur !== content) drift.push(path.relative(ROOT, file));
		};
		cmp(OUT_MD, md);
		cmp(OUT_JSON, json);
		if (drift.length) {
			console.error(
				`✗ credits out of date: ${drift.join(", ")}\n  Run: node framework/cheatheet/generate-credits.cjs`,
			);
			process.exit(1);
		}
		console.log("✓ credits up to date");
		return;
	}

	fs.mkdirSync(path.dirname(OUT_JSON), { recursive: true });
	fs.writeFileSync(OUT_MD, md);
	fs.writeFileSync(OUT_JSON, json);

	const counts = {
		vendoredThirdParty: data.vendoredSkills.thirdParty.length,
		vendoredFirstParty: data.vendoredSkills.firstParty.length,
		externalSkills: data.externalSkills.length,
		cliTools: data.cliTools.reduce((n, c) => n + c.tools.length, 0),
		inspirations: data.inspirations.length,
		site: data.site.length,
		verbatimImports: data.verbatimImports.length,
		timelineVersions: data.timeline.length,
	};
	console.log("✓ wrote CREDITS.md + site/src/data/credits.json");
	console.log(`  ${JSON.stringify(counts)}`);
}

main();
