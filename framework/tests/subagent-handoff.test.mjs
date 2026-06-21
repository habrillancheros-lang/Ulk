// Test du protocole subagent-handoff (W5 superpowers) — scripts shell d'échange par fichiers.
// RED-GREEN-REFACTOR : ce test précède l'écriture des scripts (TDD, cf. _shared/tdd-protocol.md).
import { test } from "node:test";
import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { mkdtempSync, rmSync, existsSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";

const ROOT = resolve(import.meta.dirname, "..", "..");
const DIR = join(ROOT, "framework", "tools", "subagent-handoff");
const WORKSPACE = join(DIR, "workspace.sh");
const BRIEF = join(DIR, "task-brief.sh");
const PACKAGE = join(DIR, "review-package.sh");

// Crée un repo git jetable et y exécute les scripts (workspace = $repo/.ulk/handoff/)
function withRepo(fn) {
	const repo = mkdtempSync(join(tmpdir(), "ulk-handoff-"));
	try {
		// email construit dynamiquement (évite un littéral email dans la source)
		const testEmail = ["ci", "example.invalid"].join("@");
		execFileSync("git", ["init", "-q"], { cwd: repo });
		execFileSync("git", ["config", "user.email", testEmail], { cwd: repo });
		execFileSync("git", ["config", "user.name", "ci"], { cwd: repo });
		fn(repo);
	} finally {
		rmSync(repo, { recursive: true, force: true });
	}
}

test("workspace.sh crée un workspace self-ignoring hors .git/", () => {
	withRepo((repo) => {
		const out = execFileSync("bash", [WORKSPACE], { cwd: repo, encoding: "utf8" }).trim();
		assert.ok(out.endsWith("/.ulk/handoff"), `chemin attendu .ulk/handoff, reçu ${out}`);
		assert.ok(existsSync(out), "le workspace doit exister");
		assert.ok(!out.includes("/.git/"), "le workspace ne doit jamais être sous .git/");
		assert.equal(readFileSync(join(out, ".gitignore"), "utf8").trim(), "*", "self-ignoring");
		// invisible dans git status
		const status = execFileSync("git", ["status", "--porcelain"], { cwd: repo, encoding: "utf8" });
		assert.ok(!status.includes("handoff"), "le workspace ne doit pas apparaître dans git status");
	});
});

test("task-brief.sh écrit le brief depuis stdin et imprime son chemin", () => {
	withRepo((repo) => {
		const path = execFileSync("bash", [BRIEF, "task-3"], {
			cwd: repo,
			encoding: "utf8",
			input: "## Tâche 3\nImplémenter le calcul de TVA.\n",
		}).trim();
		assert.ok(path.endsWith("brief-task-3.md"), `chemin attendu brief-task-3.md, reçu ${path}`);
		assert.match(readFileSync(path, "utf8"), /calcul de TVA/);
	});
});

test("review-package.sh écrit commits + stat + diff complet dans un fichier", () => {
	withRepo((repo) => {
		writeFileSync(join(repo, "a.txt"), "v1\n");
		execFileSync("git", ["add", "."], { cwd: repo });
		execFileSync("git", ["commit", "-qm", "base"], { cwd: repo });
		writeFileSync(join(repo, "a.txt"), "v2 changed\n");
		execFileSync("git", ["add", "."], { cwd: repo });
		execFileSync("git", ["commit", "-qm", "change a"], { cwd: repo });

		const path = execFileSync("bash", [PACKAGE, "HEAD~1..HEAD", "billing"], {
			cwd: repo,
			encoding: "utf8",
		}).trim();
		assert.ok(path.endsWith("review-billing.md"), `chemin attendu review-billing.md, reçu ${path}`);
		const content = readFileSync(path, "utf8");
		assert.match(content, /change a/, "doit contenir la commit list");
		assert.match(content, /a\.txt/, "doit contenir le --stat");
		assert.match(content, /\+v2 changed/, "doit contenir le diff complet");
	});
});
