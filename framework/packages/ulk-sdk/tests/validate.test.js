import assert from "node:assert/strict";
import { mkdirSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";
import { validateFile } from "../src/validate.js";

function tempFile(name, content) {
	const dir = join(tmpdir(), `ulk-sdk-test-${Date.now()}`);
	mkdirSync(dir, { recursive: true });
	const path = join(dir, name);
	writeFileSync(path, content, "utf8");
	return path;
}

test("validateFile — valid agent passes with no issues", () => {
	const path = tempFile(
		"47-my-agent.md",
		`---
name: my-agent
type: custom-command
description: Does something useful
tools: Read, Glob
model: sonnet
invocation: /ulk:my-agent or "my-agent"
---
# Body
`,
	);
	const issues = validateFile(path);
	assert.deepEqual(issues, []);
});

test("validateFile — missing required fields", () => {
	const path = tempFile(
		"47-partial.md",
		`---
name: partial
---
`,
	);
	const issues = validateFile(path);
	assert.ok(issues.some((i) => i.includes("type")));
	assert.ok(issues.some((i) => i.includes("description")));
	assert.ok(issues.some((i) => i.includes("model")));
});

test("validateFile — invalid model", () => {
	const path = tempFile(
		"47-bad-model.md",
		`---
name: bad-model
type: custom-command
description: test
tools: Read
model: gpt-4
invocation: /ulk:bad-model
---
`,
	);
	const issues = validateFile(path);
	assert.ok(issues.some((i) => i.includes("model")));
});

test("validateFile — bad filename convention", () => {
	const path = tempFile(
		"my-agent.md",
		`---
name: my-agent
type: custom-command
description: test
tools: Read
model: sonnet
invocation: /ulk:my-agent
---
`,
	);
	const issues = validateFile(path);
	assert.ok(issues.some((i) => i.includes("convention")));
});

test("validateFile — nonexistent file returns error", () => {
	const issues = validateFile("/nonexistent/47-missing.md");
	assert.ok(issues.length > 0);
	assert.ok(issues[0].includes("Cannot read"));
});
