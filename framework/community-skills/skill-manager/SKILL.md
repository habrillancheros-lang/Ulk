---
name: skill-manager
description: Create and maintain AI agent skills/rules across platforms. Use for SKILL.md files (Claude Code, Codex, Cursor), AGENTS.md project rules, or .agents/rules/ modular rule files. Subcommands: init, add <name>, optimize.
license: MIT
metadata:
  maintainer: izo
---

# Skill Manager

Authoring guide for skills and rules across agent platforms. **Two distinct artifacts, same goal: give agents the right instruction at the right time.**

| Artifact | When to use | Loaded |
|----------|-------------|--------|
| `SKILL.md` | A reusable capability the agent invokes on demand | On trigger |
| `AGENTS.md` + `.agents/rules/*.md` | Project conventions that every agent should follow | Always |

Pick what you're building, then read the matching section below.

---

## Part 1 — SKILL.md (Claude Code · Codex · Cursor)

### Platform quick reference

| Platform | Location | Key fields |
|----------|----------|------------|
| Claude Code | `<scope>/skills/<name>/SKILL.md` | `name`, `description` |
| Codex | `<scope>/.agents/skills/<name>/SKILL.md` | `name`, `description` |
| Cursor | `.cursor/rules/<name>.mdc` | `description`, `globs`, `alwaysApply` |

Default: Claude Code under `~/.claude/` or `.claude/`; Codex under `~/.agents/` or `.agents/`; Cursor under `.cursor/`.

### Core principles

**The description field is everything.** It's how the agent decides to load the skill. Front-load trigger words.

Bad: `"Helper for skills."`
Good: `"Create and edit skills/rules across Claude Code, Codex, and Cursor. Use when asked to 'create a skill'..."`

**Conciseness beats completeness.** The skill body shares context window with everything else. Challenge every line: does it justify its tokens?

**Progressive disclosure:**
1. Metadata (`name` + `description`) — always in context; keep tight
2. `SKILL.md` body — loaded on trigger; aim under 500 lines
3. `references/` files — loaded on demand; put long examples here

### Skill anatomy

```
skill-name/
├── SKILL.md            # required: frontmatter + instructions
├── references/         # optional: detailed docs loaded on demand
├── scripts/            # optional: deterministic scripts
└── assets/             # optional: templates used in output
```

### Authoring workflow

1. **Pin the use case** — get 2-3 concrete example prompts that should trigger this skill
2. **Draft SKILL.md** — frontmatter first; body in imperative form
3. **Test the description** — paste it alone: does it read like a trigger phrase?
4. **Iterate from real use** — note failures; refine the relevant section only

### Description rules (hard constraints)

- 50–300 characters
- Front-load trigger words ("Use when...", "create a skill", "run tests")
- State scope explicitly
- Mention concrete file names or commands the user might type

---

## Part 2 — AGENTS.md + .agents/rules/ (Codex project rules)

Manages project-wide conventions that every agent should know.

### Two-tier system

- **AGENTS.md** — Always loaded. Acts as index + universal rules. Keep under 80 lines.
- **.agents/rules/*.md** — Modular rule files for focused topics. 20-60 lines each.

**CRITICAL invariant:** Every `.agents/rules/*.md` file MUST be referenced in `AGENTS.md`. An orphaned rule file is invisible to agents.

### File layout

```
project-root/
├── AGENTS.md                  # Index + universal rules
└── .agents/
    └── rules/
        ├── changelog.md
        ├── testing.md
        └── deployment.md
```

### AGENTS.md template

```markdown
# Project Name

Short description (1-2 lines).

## Commands

- `[dev]` - Dev server
- `[test]` - Run tests

## Rules

Detailed rules in `.agents/rules/`. Read the relevant file before acting:

- **Changelog** - [.agents/rules/changelog.md](.agents/rules/changelog.md) - When/how to update CHANGELOG.md
- **Testing** - [.agents/rules/testing.md](.agents/rules/testing.md) - Test conventions

## Universal Rules

- [2-3 critical rules that apply everywhere]
```

### Rule file template

```markdown
# [Rule Title]

Short purpose statement (1 line).

## When this applies

- [Specific triggers]

## Rules

- [Specific, actionable rule]

## Example

[3-5 line concrete example, only if needed]
```

### Writing rules — what works

**Be specific:**
```
NO: "Update changelog properly"
YES: "Append entry to CHANGELOG.md under ## Unreleased. Format: - [type] description (#PR)"
```

**Prohibitions beat guidance:**
```
NO: "Try to write tests"
YES: "NEVER merge without a passing test for the changed behavior"
```

**Do NOT include:** generic best practices, linter-enforced rules, things derivable from code.

---

## Subcommands

### `init` — Bootstrap AGENTS.md + .agents/rules/

1. Detect project context (read `package.json` or equivalent)
2. Check for existing files — ask before overwriting
3. Write minimal AGENTS.md with empty `## Rules` index
4. Create `.agents/rules/` directory (empty)

Target AGENTS.md at init: under 40 lines.

### `add <name>` — Add a new rule

1. Slugify the name (`changelog management` → `changelog`)
2. Confirm AGENTS.md exists — if not, run `init` first
3. Ask the user: what does the rule enforce? When does it apply?
4. Write `.agents/rules/<name>.md` using the template (20-60 lines)
5. **Add bullet to AGENTS.md `## Rules` section** — this step is non-negotiable:
   ```
   - **<Title>** - [.agents/rules/<name>.md](.agents/rules/<name>.md) - <one-line purpose>
   ```
6. Verify the path matches the created file

### `optimize` — Audit and clean up

1. Inventory: list AGENTS.md + every file in `.agents/rules/`
2. Check index: each rule file must have a matching AGENTS.md bullet; flag missing entries
3. Check orphans: each AGENTS.md bullet must have a file; flag broken links
4. Bloat removal: remove linter-enforced rules, generic best practices, verbose explanations
5. Show diff and ask before applying

Size targets: AGENTS.md under 80 lines · each rule file under 60 lines.

### Default — Free-form description

Treat as `add` with auto-derived name. Ask 1-2 clarifying questions if scope is unclear.
