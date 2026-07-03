import { beforeEach, describe, expect, it, vi } from "vitest";
import { GitHubClient } from "../src/github/client.js";

// ---------------------------------------------------------------------------
// Mock node:child_process so tests never call the real `gh` binary
// ---------------------------------------------------------------------------

vi.mock("node:child_process", () => ({
	execFile: vi.fn(),
}));

import { execFile } from "node:child_process";

const mockExecFile = execFile as unknown as ReturnType<typeof vi.fn>;

/**
 * Set up execFile to call back with the given JSON-serialisable payload.
 */
function mockSuccess(payload: unknown): void {
	mockExecFile.mockImplementationOnce(
		// vitest mock callback typing (Function matches execFile's callback shape)
		(_cmd: string, _args: string[], _opts: unknown, cb: Function) => {
			cb(null, JSON.stringify(payload), "");
		},
	);
}

/**
 * Set up execFile to call back with raw string output (for ghExecRaw paths).
 */
function mockSuccessRaw(output: string): void {
	mockExecFile.mockImplementationOnce(
		// vitest mock callback typing (Function matches execFile's callback shape)
		(_cmd: string, _args: string[], _opts: unknown, cb: Function) => {
			cb(null, `${output}\n`, "");
		},
	);
}

/**
 * Set up execFile to call back with an error.
 */
function mockFailure(message: string): void {
	mockExecFile.mockImplementationOnce(
		// vitest mock callback typing (Function matches execFile's callback shape)
		(_cmd: string, _args: string[], _opts: unknown, cb: Function) => {
			cb(new Error(message), "", message);
		},
	);
}

// --- Sample raw payloads (as gh CLI would return them) ---

const RAW_ISSUE = {
	number: 42,
	title: "Fix the bug",
	body: "Description of the bug",
	state: "OPEN",
	labels: [{ name: "bug" }, { name: "P1" }],
	assignees: [{ login: "octocat" }],
	url: "https://github.com/owner/repo/issues/42", // nocheck — test fixture
	createdAt: "2026-01-01T00:00:00Z",
	updatedAt: "2026-01-02T00:00:00Z",
};

const RAW_ISSUE_CLOSED = {
	...RAW_ISSUE,
	number: 43,
	state: "CLOSED",
	labels: [],
	assignees: [],
};

const RAW_PR_OPEN = {
	number: 7,
	title: "Add feature",
	body: "Feature description",
	state: "OPEN",
	headRefName: "feat/my-feature",
	baseRefName: "main",
	url: "https://github.com/owner/repo/pull/7", // nocheck — test fixture
	isDraft: false,
	createdAt: "2026-02-01T00:00:00Z",
	updatedAt: "2026-02-02T00:00:00Z",
};

const RAW_PR_MERGED = {
	...RAW_PR_OPEN,
	number: 8,
	state: "MERGED",
	isDraft: false,
};

const RAW_PR_CLOSED = {
	...RAW_PR_OPEN,
	number: 9,
	state: "CLOSED",
	isDraft: true,
};

// ---------------------------------------------------------------------------

beforeEach(() => {
	mockExecFile.mockReset();
});

describe("GitHubClient — constructor & repo arg", () => {
	it("creates a client without repo (uses current repo from gh)", () => {
		const client = new GitHubClient();
		expect(client).toBeInstanceOf(GitHubClient);
	});

	it("creates a client with explicit repo string", () => {
		const client = new GitHubClient("owner/repo");
		expect(client).toBeInstanceOf(GitHubClient);
	});
});

describe("GitHubClient.listIssues", () => {
	it("returns an array of GitHubIssue objects", async () => {
		mockSuccess([RAW_ISSUE]);
		const client = new GitHubClient();
		const issues = await client.listIssues();
		expect(issues).toHaveLength(1);
		const issue = issues[0];
		expect(issue.number).toBe(42);
		expect(issue.title).toBe("Fix the bug");
		expect(issue.body).toBe("Description of the bug");
		expect(issue.state).toBe("open");
		expect(issue.labels).toEqual(["bug", "P1"]);
		expect(issue.assignees).toEqual(["octocat"]);
		expect(issue.url).toBe("https://github.com/owner/repo/issues/42"); // nocheck — test fixture
		expect(issue.createdAt).toBe("2026-01-01T00:00:00Z");
		expect(issue.updatedAt).toBe("2026-01-02T00:00:00Z");
	});

	it("passes --repo flag when repo is specified", async () => {
		mockSuccess([]);
		const client = new GitHubClient("myorg/myrepo");
		await client.listIssues(5);
		const callArgs = mockExecFile.mock.calls[0][1] as string[];
		expect(callArgs).toContain("--repo");
		expect(callArgs).toContain("myorg/myrepo");
		expect(callArgs).toContain("--limit");
		expect(callArgs).toContain("5");
	});

	it("does not pass --repo flag when repo is omitted", async () => {
		mockSuccess([]);
		const client = new GitHubClient();
		await client.listIssues();
		const callArgs = mockExecFile.mock.calls[0][1] as string[];
		expect(callArgs).not.toContain("--repo");
	});

	it('maps CLOSED state to "closed"', async () => {
		mockSuccess([RAW_ISSUE_CLOSED]);
		const client = new GitHubClient();
		const issues = await client.listIssues();
		expect(issues[0].state).toBe("closed");
	});

	it("handles issue with no labels or assignees", async () => {
		mockSuccess([RAW_ISSUE_CLOSED]);
		const client = new GitHubClient();
		const issues = await client.listIssues();
		expect(issues[0].labels).toEqual([]);
		expect(issues[0].assignees).toEqual([]);
	});

	it("rejects on gh CLI error", async () => {
		mockFailure("authentication required");
		const client = new GitHubClient();
		await expect(client.listIssues()).rejects.toThrow(
			"authentication required",
		);
	});

	it("rejects on invalid JSON output", async () => {
		mockExecFile.mockImplementationOnce(
			// vitest mock callback typing (Function matches execFile's callback shape)
			(_cmd: string, _args: string[], _opts: unknown, cb: Function) => {
				cb(null, "not valid json", "");
			},
		);
		const client = new GitHubClient();
		await expect(client.listIssues()).rejects.toThrow(
			"Failed to parse gh output",
		);
	});
});

describe("GitHubClient.getIssue", () => {
	it("returns a single GitHubIssue by number", async () => {
		mockSuccess(RAW_ISSUE);
		const client = new GitHubClient();
		const issue = await client.getIssue(42);
		expect(issue.number).toBe(42);
		expect(issue.state).toBe("open");
	});

	it("passes the issue number as a string arg", async () => {
		mockSuccess(RAW_ISSUE);
		const client = new GitHubClient("owner/repo");
		await client.getIssue(42);
		const callArgs = mockExecFile.mock.calls[0][1] as string[];
		expect(callArgs).toContain("42");
		expect(callArgs).toContain("view");
	});

	it("rejects when gh returns an error", async () => {
		mockFailure("issue not found");
		const client = new GitHubClient();
		await expect(client.getIssue(999)).rejects.toThrow("issue not found");
	});
});

describe("GitHubClient.listPRs", () => {
	it("returns an array of GitHubPR objects", async () => {
		mockSuccess([RAW_PR_OPEN]);
		const client = new GitHubClient();
		const prs = await client.listPRs();
		expect(prs).toHaveLength(1);
		const pr = prs[0];
		expect(pr.number).toBe(7);
		expect(pr.title).toBe("Add feature");
		expect(pr.state).toBe("open");
		expect(pr.head).toBe("feat/my-feature");
		expect(pr.base).toBe("main");
		expect(pr.draft).toBe(false);
	});

	it('maps MERGED state to "merged"', async () => {
		mockSuccess([RAW_PR_MERGED]);
		const client = new GitHubClient();
		const prs = await client.listPRs();
		expect(prs[0].state).toBe("merged");
	});

	it('maps CLOSED state to "closed"', async () => {
		mockSuccess([RAW_PR_CLOSED]);
		const client = new GitHubClient();
		const prs = await client.listPRs();
		expect(prs[0].state).toBe("closed");
	});

	it("maps isDraft flag correctly", async () => {
		mockSuccess([RAW_PR_CLOSED]);
		const client = new GitHubClient();
		const prs = await client.listPRs();
		expect(prs[0].draft).toBe(true);
	});

	it("passes custom limit and repo args", async () => {
		mockSuccess([]);
		const client = new GitHubClient("org/repo");
		await client.listPRs(10);
		const callArgs = mockExecFile.mock.calls[0][1] as string[];
		expect(callArgs).toContain("10");
		expect(callArgs).toContain("--repo");
		expect(callArgs).toContain("org/repo");
	});

	it("rejects on error", async () => {
		mockFailure("no PRs");
		const client = new GitHubClient();
		await expect(client.listPRs()).rejects.toThrow("no PRs");
	});
});

describe("GitHubClient.getPR", () => {
	it("returns a single GitHubPR by number", async () => {
		mockSuccess(RAW_PR_OPEN);
		const client = new GitHubClient();
		const pr = await client.getPR(7);
		expect(pr.number).toBe(7);
		expect(pr.state).toBe("open");
		expect(pr.body).toBe("Feature description");
		expect(pr.url).toBe("https://github.com/owner/repo/pull/7"); // nocheck — test fixture
		expect(pr.createdAt).toBe("2026-02-01T00:00:00Z");
		expect(pr.updatedAt).toBe("2026-02-02T00:00:00Z");
	});

	it("rejects when gh returns an error", async () => {
		mockFailure("PR not found");
		const client = new GitHubClient();
		await expect(client.getPR(999)).rejects.toThrow("PR not found");
	});
});

describe("GitHubClient.currentRepo", () => {
	it("returns the repo name string", async () => {
		mockSuccessRaw("owner/my-repo");
		const client = new GitHubClient();
		const repo = await client.currentRepo();
		expect(repo).toBe("owner/my-repo");
	});

	it("trims trailing whitespace from output", async () => {
		mockSuccessRaw("owner/repo   ");
		const client = new GitHubClient();
		const repo = await client.currentRepo();
		expect(repo).toBe("owner/repo");
	});

	it("rejects when gh returns an error", async () => {
		mockFailure("not a git repository");
		const client = new GitHubClient();
		await expect(client.currentRepo()).rejects.toThrow("not a git repository");
	});
});
