---
name: oneshot
description: Ultra-fast feature implementation using Explore → Code → Test → Ship. Use when implementing a focused feature, fixing a single bug, or when speed is the priority over completeness. Argument: feature description.
license: MIT
metadata:
  maintainer: izo
---

# OneShot

Implement `$ARGUMENTS` at maximum speed.

**Before starting, ask once: what is the most elegant, minimal solution?** The best code is the code that doesn't exist. Strip every assumption — often the real task is smaller than the stated one.

## Workflow

### 1. EXPLORE (minimal)

Gather minimum viable context:
- `Glob` to find 2-3 key files by pattern
- `Grep` to locate the insertion point or existing pattern
- `WebSearch` only for library-specific API unknowns — never for general design
- NO full exploration tours — find examples and edit targets, then move immediately

### 2. CODE

Execute with precision:
- Follow existing codebase patterns exactly (mirror naming, error handling, style)
- Descriptive names over comments
- Stay strictly in scope — change only what's needed
- No refactoring beyond requirements
- No "while I'm here" additions
- No comments unless the WHY is genuinely non-obvious
- Run formatter if available: `npm run format` / `gofmt` / `cargo fmt`

### 3. TEST

```bash
npm run lint && npm run typecheck   # JS/TS
go test ./...                       # Go
cargo test                          # Rust
# or project equivalent
```

Fix only what you broke. Re-run. If failing after 2 attempts: report the blocker precisely and stop.

No full test suite unless explicitly requested.

### 4. SHIP (optional — enable with "and commit" or "and push")

Create a conventional commit:
```bash
git add -A
git commit -m "type(scope): brief description"
git push
```

Commit types: `feat` · `fix` · `update` · `refactor` · `docs` · `chore` · `test` · `perf`
Format: under 72 chars · imperative mood ("add" not "added") · lowercase after colon

Analyze `git diff --cached --stat` and `git log --oneline -5` before writing the message.
If nothing is staged, run `git add -A` first.

## Output

```
## Done

**Implemented:** {what was done, one line}
**Files:** {list}
**Validation:** ✓ lint  ✓ typecheck
```

If SHIP was requested, add: **Commit:** `type(scope): message`

## Constraints

- ONE task only — no tangential improvements
- NO documentation files unless requested
- NO refactoring outside immediate scope
- If stuck after 2 attempts: report blocker with exact error and stop
