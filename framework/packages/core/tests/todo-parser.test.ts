import { describe, expect, it } from "vitest";
import {
	getAllItems,
	getItemsByPriority,
	getItemsByStatus,
	parseTodoFile,
} from "../src/parsers/todo-parser.js";

const SAMPLE_TODO = `---
kanban-plugin: board
project: ulk — AI Development Toolkit
version: "3.0.1"
updated: 2026-04-03
generated-by: shuri (mode=todo)
spec: docs/spec.md
---

## Backlog

- [x] #ULK-014 [P1] Traiter update-ulk.md — intégré dans docs/analysis/update-ulk-2026-04.md <!--done:2026-04-03-->
- [ ] #ULK-011 [P1] Finaliser packages/core — TypeScript parser, types, GitHub client #packages #effort-L
- [ ] #ULK-020 [P2] Compresser ulk.png (1.8MB → < 200KB) #assets #effort-XS
- [ ] #ULK-021 [P2] Finaliser packages/status-board — dashboard local de suivi projet (bloqué: ULK-011) #packages #effort-XL

## Todo


## In Progress


## Blocked

- [ ] #ULK-021b [P2] packages/status-board — bloqué sur packages/core (bloqué: ULK-011) #packages #effort-XL

## Done

- [x] #ULK-D01 [P0] Créer docs/spec.md v3.0.1 via Shuri #docs
- [x] #ULK-001 [P0] Merger fix/update-agent-invocation-paths → main — commit 97e0947 <!--done:2026-04-03-->

%% kanban:settings
{
  "kanban-plugin": "board",
  "monoboard-background-gradient": "retroFuture"
}
%%`;

describe("parseTodoFile", () => {
	const result = parseTodoFile(SAMPLE_TODO, "docs/todo.md");

	it("parses frontmatter correctly", () => {
		expect(result.frontmatter["kanban-plugin"]).toBe("board");
		expect(result.frontmatter.project).toBe("ulk — AI Development Toolkit");
		expect(result.frontmatter.version).toBe("3.0.1");
		expect(result.frontmatter.updated).toBe("2026-04-03");
		expect(result.frontmatter["generated-by"]).toBe("shuri (mode=todo)");
		expect(result.frontmatter.spec).toBe("docs/spec.md");
	});

	it("detects all columns", () => {
		const names = result.columns.map((c) => c.name);
		expect(names).toEqual([
			"Backlog",
			"Todo",
			"In Progress",
			"Blocked",
			"Done",
		]);
	});

	it("parses kanban settings block", () => {
		expect(result.kanbanSettings).toBeDefined();
		// biome-ignore lint/style/noNonNullAssertion: test context guarantees non-null
		const settings = JSON.parse(result.kanbanSettings!);
		expect(settings["kanban-plugin"]).toBe("board");
		expect(settings["monoboard-background-gradient"]).toBe("retroFuture");
	});

	it("parses Backlog items", () => {
		const backlog = result.columns[0];
		expect(backlog.name).toBe("Backlog");
		expect(backlog.items).toHaveLength(4);
	});

	it("extracts item IDs", () => {
		const backlog = result.columns[0];
		expect(backlog.items[0].id).toBe("ULK-014");
		expect(backlog.items[1].id).toBe("ULK-011");
		expect(backlog.items[2].id).toBe("ULK-020");
	});

	it("extracts priorities", () => {
		const backlog = result.columns[0];
		expect(backlog.items[0].priority).toBe("P1");
		expect(backlog.items[1].priority).toBe("P1");
		expect(backlog.items[2].priority).toBe("P2");
	});

	it("extracts effort tags", () => {
		const backlog = result.columns[0];
		expect(backlog.items[1].effort).toBe("L");
		expect(backlog.items[2].effort).toBe("XS");
		expect(backlog.items[3].effort).toBe("XL");
	});

	it("extracts completion dates from done comments", () => {
		const backlog = result.columns[0];
		expect(backlog.items[0].completionDate).toBe("2026-04-03");
		expect(backlog.items[1].completionDate).toBeUndefined();
	});

	it("extracts blocked-by references", () => {
		const backlog = result.columns[0];
		// ULK-021 has (bloqué: ULK-011)
		expect(backlog.items[3].blockedBy).toEqual(["ULK-011"]);
		expect(backlog.items[3].status).toBe("blocked");
	});

	it("extracts tags (excluding effort tags)", () => {
		const backlog = result.columns[0];
		// ULK-011: #packages #effort-L → only "packages" kept
		expect(backlog.items[1].tags).toContain("packages");
		expect(backlog.items[1].tags).not.toContain("effort-L");
		// ULK-020: #assets #effort-XS
		expect(backlog.items[2].tags).toContain("assets");
	});

	it("marks checked items as done", () => {
		const backlog = result.columns[0];
		expect(backlog.items[0].checked).toBe(true);
		expect(backlog.items[0].status).toBe("done");
		expect(backlog.items[1].checked).toBe(false);
	});

	it("extracts clean titles", () => {
		const backlog = result.columns[0];
		// Should strip ID, priority, tags, effort, done-date
		expect(backlog.items[1].title).toContain("Finaliser packages/core");
		// Should not contain raw tag text
		expect(backlog.items[1].title).not.toContain("#packages");
		expect(backlog.items[1].title).not.toContain("#effort-L");
	});

	it("handles Done column items", () => {
		const done = result.columns[4];
		expect(done.name).toBe("Done");
		expect(done.items).toHaveLength(2);
		expect(done.items[0].id).toBe("ULK-D01");
		expect(done.items[0].priority).toBe("P0");
		expect(done.items[0].status).toBe("done");
	});

	it("handles Blocked column items", () => {
		const blocked = result.columns[3];
		expect(blocked.name).toBe("Blocked");
		expect(blocked.items).toHaveLength(1);
		expect(blocked.items[0].id).toBe("ULK-021b");
		expect(blocked.items[0].status).toBe("blocked");
	});

	it("handles empty columns", () => {
		const todo = result.columns[1];
		expect(todo.name).toBe("Todo");
		expect(todo.items).toHaveLength(0);
	});

	it("stores the file path", () => {
		expect(result.path).toBe("docs/todo.md");
	});
});

describe("getAllItems", () => {
	const result = parseTodoFile(SAMPLE_TODO);

	it("returns all items across all columns", () => {
		const all = getAllItems(result);
		// 4 backlog + 0 todo + 0 in-progress + 1 blocked + 2 done = 7
		expect(all).toHaveLength(7);
	});
});

describe("getItemsByStatus", () => {
	const result = parseTodoFile(SAMPLE_TODO);

	it("filters done items", () => {
		const done = getItemsByStatus(result, "done");
		// 1 checked in backlog + 2 in Done column = 3
		expect(done.length).toBeGreaterThanOrEqual(3);
		// biome-ignore lint/suspicious/useIterableCallbackReturn: test assertion style
		done.forEach((item) => expect(item.status).toBe("done"));
	});

	it("filters pending items", () => {
		const pending = getItemsByStatus(result, "pending");
		// biome-ignore lint/suspicious/useIterableCallbackReturn: test assertion style
		pending.forEach((item) => expect(item.status).toBe("pending"));
	});
});

describe("getItemsByPriority", () => {
	const result = parseTodoFile(SAMPLE_TODO);

	it("filters P0 items", () => {
		const p0 = getItemsByPriority(result, "P0");
		expect(p0.length).toBeGreaterThanOrEqual(2);
		// biome-ignore lint/suspicious/useIterableCallbackReturn: test assertion style
		p0.forEach((item) => expect(item.priority).toBe("P0"));
	});

	it("filters P2 items", () => {
		const p2 = getItemsByPriority(result, "P2");
		expect(p2.length).toBeGreaterThanOrEqual(2);
		// biome-ignore lint/suspicious/useIterableCallbackReturn: test assertion style
		p2.forEach((item) => expect(item.priority).toBe("P2"));
	});
});

describe("edge cases", () => {
	it("handles content without frontmatter", () => {
		const content = `## Backlog

- [ ] #TST-001 [P1] A task #dev`;
		const result = parseTodoFile(content);
		expect(result.frontmatter).toEqual({});
		expect(result.columns).toHaveLength(1);
		expect(result.columns[0].items[0].id).toBe("TST-001");
	});

	it("handles content without kanban settings", () => {
		const content = `---
kanban-plugin: board
---

## Todo

- [ ] #TST-002 [P2] Another task`;
		const result = parseTodoFile(content);
		expect(result.kanbanSettings).toBeUndefined();
		expect(result.columns[0].items[0].id).toBe("TST-002");
	});

	it("handles multiple blocked-by IDs", () => {
		const content = `## Backlog

- [ ] #TST-003 [P2] Complex task (bloqué: ULK-001 ULK-002)`;
		const result = parseTodoFile(content);
		expect(result.columns[0].items[0].blockedBy).toEqual([
			"ULK-001",
			"ULK-002",
		]);
	});

	it("defaults priority to P2 when no [PX] tag is present", () => {
		const content = `## Backlog

- [ ] #TST-004 Task without priority`;
		const result = parseTodoFile(content);
		expect(result.columns[0].items[0].priority).toBe("P2");
	});

	it("parses [~] checkbox as in_progress status", () => {
		const content = `## In Progress

- [~] #TST-005 [P1] Task in progress`;
		const result = parseTodoFile(content);
		const item = result.columns[0].items[0];
		expect(item.checked).toBe(false);
		expect(item.status).toBe("in_progress");
	});

	it("parses [X] uppercase checkbox as done", () => {
		const content = `## Backlog

- [X] #TST-006 [P1] Uppercase checked`;
		const result = parseTodoFile(content);
		const item = result.columns[0].items[0];
		expect(item.checked).toBe(true);
		expect(item.status).toBe("done");
	});

	it("uses column status for unchecked items in In Progress column", () => {
		const content = `## In Progress

- [ ] #TST-007 [P1] Unchecked in in-progress column`;
		const result = parseTodoFile(content);
		expect(result.columns[0].items[0].status).toBe("in_progress");
	});

	it("uses Archive column status as done", () => {
		const content = `## Archive

- [x] #TST-008 [P3] Archived task`;
		const result = parseTodoFile(content);
		expect(result.columns[0].items[0].status).toBe("done");
	});

	it("handles custom column names not in the map", () => {
		const content = `## Custom Column

- [ ] #TST-009 [P2] Item in custom column`;
		const result = parseTodoFile(content);
		expect(result.columns[0].name).toBe("Custom Column");
		expect(result.columns[0].items[0].status).toBe("pending");
	});

	it("ignores lines that do not match item pattern", () => {
		const content = `## Backlog

Some heading text
- [ ] #TST-010 [P1] Valid item
> A blockquote`;
		const result = parseTodoFile(content);
		expect(result.columns[0].items).toHaveLength(1);
	});

	it("handles file path argument", () => {
		const content = "## Backlog";
		const result = parseTodoFile(content, "custom/path/todo.md");
		expect(result.path).toBe("custom/path/todo.md");
	});
});
