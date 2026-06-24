---
name: merge
description: Intelligently merge branches with context-aware conflict resolution, or fetch and implement all unresolved PR review comments. Default mode: merge. Use "fix pr comments" or "fix review" to address PR feedback before merging.
allowed-tools: Bash(git *) Bash(gh *)  Read Edit
license: MIT
metadata:
  maintainer: izo
---

# Merge

Two modes: **MERGE** (default) — intelligently merge a branch; **FIX** — fetch and implement all unresolved PR review comments.

## Context

- Current branch: !`git branch --show-current`
- Working tree: !`git status --short`
- Recent commits: !`git log --oneline -5`

---

## Mode MERGE (default)

Merge `$ARGUMENTS` (branch name) intelligently by understanding feature context and resolving conflicts with intent-awareness.

### Workflow

1. **Abort if dirty** — `git status --porcelain`. Never merge with uncommitted changes.

2. **Feature context**:
   ```bash
   gh pr list --head <branch-name>       # find associated PR
   gh pr view <number> --json title,body,files  # get intent
   ```

3. **Merge attempt**:
   ```bash
   git fetch origin <branch-name>
   git merge origin/<branch-name> --no-commit
   ```

4. **Conflict detection** — `git status --porcelain`
   - No conflicts → `git commit` with descriptive message and done
   - Conflicts → proceed to Step 5

5. **Smart resolution** — for each conflicted file:
   - Read the file to understand conflict markers
   - Apply resolution based on PR/issue context:
     - **Feature additions**: keep both if non-overlapping
     - **Bug fixes**: prefer incoming if fixing a known issue
     - **Refactors**: analyze intent, merge carefully
   - Use MultiEdit to resolve all conflicts in the file
   - **STOP** if >10 files conflict — ask the user

6. **Verification**:
   ```bash
   grep -r "<<<<<<< HEAD" .   # must return nothing
   git diff --cached          # review staged result
   git commit
   ```

### Conflict resolution by file type

| File type | Strategy |
|-----------|----------|
| `package.json` | Merge deps, prefer higher semver |
| Config files | Combine settings unless mutually exclusive |
| Source code | Use PR description to infer intent |
| Tests | Keep all tests, deduplicate if identical |
| Import lists | Merge all, deduplicate |

### Rules

- NEVER blindly accept `theirs` or `ours` without analyzing intent
- ABORT (`git merge --abort`) if conflicts exceed 10 files — report blockers
- Max 3 resolution attempts per file

---

## Mode FIX (fix pr comments / fix review)

Trigger: "fix pr comments", "address review", "fix review feedback"

Systematically address ALL unresolved review comments until the PR is clean.

### Workflow

1. **Fetch comments**:
   ```bash
   gh pr status --json number,headRefName
   gh pr review list --state CHANGES_REQUESTED
   gh api repos/{owner}/{repo}/pulls/{number}/comments
   ```
   - Capture BOTH review-level comments AND inline code comments
   - STOP if no PR found — ask for PR number

2. **Plan**:
   - Extract exact `file:line` references
   - Group by file for batched edits
   - Create a checklist — one item per comment
   - STAY IN SCOPE: never fix unrelated issues

3. **Implement**:
   - BEFORE any edit: `Read` the target file first
   - Batch changes with MultiEdit for same-file modifications
   - Make EXACTLY what the reviewer requested — no interpretation drift
   - Check off each resolved comment

4. **Commit and push**:
   ```bash
   git add -A
   git commit -m "fix: address PR review comments"
   git push
   ```

### Rules

- Every unresolved comment MUST be addressed
- FORBIDDEN: style changes beyond reviewer requests
- On failure: return to Step 2, never skip comments

---

## Combined flow: FIX → MERGE

When user asks to "fix and merge":
1. Run Mode FIX (address all review comments + push)
2. Wait for CI to pass: `gh pr checks --watch`
3. Run Mode MERGE (merge the now-approved branch)
