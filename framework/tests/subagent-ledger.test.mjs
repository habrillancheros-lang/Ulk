// Test du ledger d'audit des sous-agents (fluado-style auditability).
// ledger.sh écrit une ligne JSONL par dispatch ; ledger-report.sh l'agrège.
// Voir framework/agents/_shared/subagent-ledger-protocol.md
import { test } from "node:test";
import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { mkdtempSync, rmSync, existsSync, readFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";

const ROOT = resolve(import.meta.dirname, "..", "..");
const DIR = join(ROOT, "framework", "tools", "subagent-handoff");
const LEDGER = join(DIR, "ledger.sh");
const REPORT = join(DIR, "ledger-report.sh");

function withRepo(fn) {
	const repo = mkdtempSync(join(tmpdir(), "ulk-ledger-"));
	try {
		const testEmail = ["ci", "example.invalid"].join("@");
		execFileSync("git", ["init", "-q"], { cwd: repo });
		execFileSync("git", ["config", "user.email", testEmail], { cwd: repo });
		execFileSync("git", ["config", "user.name", "ci"], { cwd: repo });
		fn(repo);
	} finally {
		rmSync(repo, { recursive: true, force: true });
	}
}

const sh = (bin, args, cwd, env = {}) =>
	execFileSync("bash", [bin, ...args], { cwd, encoding: "utf8", env: { ...process.env, ...env } });

test("ledger.sh append une ligne JSONL valide dans .ulk-reports/", () => {
	withRepo((repo) => {
		const log = sh(LEDGER, [
			"--agent", "task-runner", "--model", "sonnet", "--slug", "task-3",
			"--status", "done", "--tests", "12 passed / 0 failed",
			"--report", ".ulk/handoff/report-task-3.md", "--tokens", "4200",
			"--commits", "abc123 def456", "--dispatcher", "bruce",
		], repo).trim();

		assert.ok(log.endsWith("/.ulk-reports/subagents.jsonl"), `chemin attendu, reçu ${log}`);
		assert.ok(existsSync(log));
		const lines = readFileSync(log, "utf8").trim().split("\n");
		assert.equal(lines.length, 1);
		const rec = JSON.parse(lines[0]);
		assert.equal(rec.kind, "subagent");
		assert.equal(rec.agent, "task-runner");
		assert.equal(rec.model, "sonnet");
		assert.equal(rec.status, "done");
		assert.equal(rec.dispatcher, "bruce");
		assert.equal(rec.token_estimate, 4200);
		assert.deepEqual(rec.commits, ["abc123", "def456"]);
		assert.ok(rec.ts, "timestamp présent");
	});
});

test("ledger.sh rejette un status invalide et exige --agent/--status", () => {
	withRepo((repo) => {
		assert.throws(() => sh(LEDGER, ["--agent", "x", "--status", "bogus"], repo));
		assert.throws(() => sh(LEDGER, ["--status", "done"], repo)); // --agent manquant
	});
});

test("ledger.sh utilise ULK_CURRENT_AGENT comme dispatcher par défaut", () => {
	withRepo((repo) => {
		const log = sh(LEDGER, ["--agent", "ed209", "--status", "done"], repo, {
			ULK_CURRENT_AGENT: "blackemperor",
		}).trim();
		const rec = JSON.parse(readFileSync(log, "utf8").trim());
		assert.equal(rec.dispatcher, "blackemperor");
	});
});

test("ledger-report.sh agrège plusieurs dispatches (texte + JSON)", () => {
	withRepo((repo) => {
		sh(LEDGER, ["--agent", "task-runner", "--model", "sonnet", "--status", "done", "--tokens", "100"], repo);
		sh(LEDGER, ["--agent", "task-runner", "--model", "sonnet", "--status", "blocked", "--tokens", "50"], repo);
		sh(LEDGER, ["--agent", "godspeed", "--model", "haiku", "--status", "done", "--tokens", "10"], repo);

		const txt = sh(REPORT, [], repo);
		assert.match(txt, /Total dispatches : 3/);
		assert.match(txt, /task-runner/);
		assert.match(txt, /godspeed/);

		const json = JSON.parse(sh(REPORT, ["--json"], repo));
		assert.equal(json.total, 3);
		assert.equal(json.total_token_estimate, 160);
		assert.equal(json.by_status.done, 2);
		assert.equal(json.by_status.blocked, 1);
		assert.equal(json.by_model.sonnet, 2);
		assert.equal(json.by_model.haiku, 1);
		const tr = json.by_agent.find((a) => a.agent === "task-runner");
		assert.equal(tr.runs, 2);
		assert.equal(tr.done, 1);
		assert.equal(tr.blocked, 1);
	});
});

test("ledger-report.sh filtre par agent et status", () => {
	withRepo((repo) => {
		sh(LEDGER, ["--agent", "a", "--status", "done"], repo);
		sh(LEDGER, ["--agent", "b", "--status", "blocked"], repo);
		const json = JSON.parse(sh(REPORT, ["--agent", "a", "--json"], repo));
		assert.equal(json.total, 1);
		assert.equal(json.by_agent[0].agent, "a");
	});
});

test("ledger-report.sh sur journal absent reste gracieux", () => {
	withRepo((repo) => {
		const json = JSON.parse(sh(REPORT, ["--json"], repo));
		assert.equal(json.status, "empty");
	});
});
