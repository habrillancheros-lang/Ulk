---
name: handoff
description: Generate or read a HANDOFF.md session snapshot (branch, active card, hot files, open decisions, next steps). Invoke before /clear or end of session. Use '/ulk:handoff --read' to view. Use '/ulk:handoff --quick' for a 5-line summary.
license: MIT
allowed-tools: Read Glob Grep Bash Write
metadata:
  author: ulk
  version: "1.0.0"
  maintainer: izo
---

# Handoff — Session Continuity Snapshot

Generate a concise `docs/_handoff/HANDOFF.md` that lets the next session resume instantly without re-onboarding. Completes 2b3 (commit-level) and lovecraft (long-term memory) on the missing dimension: immediate session-to-session continuity.

---

## Mode Detection

```bash
# Parse args passed to the skill
MODE="default"
for arg in "$@"; do
  case "$arg" in
    --quick) MODE="quick" ;;
    --read)  MODE="read"  ;;
  esac
done
```

---

## Mode: --read (display only)

If `docs/_handoff/HANDOFF.md` exists, display it. Otherwise print "No handoff found — run /ulk:handoff to generate one."

```bash
HANDOFF="docs/_handoff/HANDOFF.md"
if [ -f "$HANDOFF" ]; then
  cat "$HANDOFF"
else
  echo "No handoff found — run /ulk:handoff to generate one."
fi
```

Stop here. Do not generate anything.

---

## Mode: --quick (5-line snapshot)

Gather minimal git state and print a compact summary. Do NOT write a file.

```bash
BRANCH=$(git branch --show-current 2>/dev/null || echo "unknown")
LAST=$(git log -1 --format="%h %s" 2>/dev/null || echo "no commits")
STATUS=$(git status --porcelain 2>/dev/null | wc -l | tr -d ' ')
CARD=$(find docs/backlog -name "CARD.md" -exec grep -l "status: in-progress\|status: todo" {} \; 2>/dev/null | head -1)
```

Output format:
```
Handoff (quick) — <date>
  Branch : <branch>
  Commit : <hash> <subject>
  Dirty  : <N> files
  Card   : <path or "none">
  Next   : <ask user for next step, or "?">
```

Stop here. Do not write a file.

---

## Mode: default (full HANDOFF.md generation)

### Step 1 — Gather facts (bash, no inference)

```bash
BRANCH=$(git branch --show-current 2>/dev/null || echo "unknown")
LAST_COMMIT=$(git log -1 --format="%h %s" 2>/dev/null || echo "none")
DIRTY=$(git status --porcelain 2>/dev/null | wc -l | tr -d ' ')
SESSION_ID=$(git log -1 --format="%h" 2>/dev/null || date +%s | tail -c 6)
TIMESTAMP=$(date -Iseconds 2>/dev/null || date "+%Y-%m-%dT%H:%M:%S")
DOC_DATE=$(date "+%Y-%m-%d %H:%M")

# Active Faru card (in-progress first, then todo)
ACTIVE_CARD=$(find docs/backlog -name "CARD.md" -exec grep -l "status: in-progress" {} \; 2>/dev/null | head -1)
[ -z "$ACTIVE_CARD" ] && ACTIVE_CARD=$(find docs/backlog -name "CARD.md" -exec grep -l "status: todo" {} \; 2>/dev/null | head -1)

# Hot files — recently modified (last 2h, exclude docs/_handoff)
HOT=$(git diff --name-only HEAD 2>/dev/null | grep -v "docs/_handoff" | head -8)
[ -z "$HOT" ] && HOT=$(find . -newer .git/index -name "*.go" -o -name "*.ts" -o -name "*.md" 2>/dev/null | grep -v "_handoff\|node_modules\|dist" | head -8)

# Doc mode
DOC_MODE=$(grep -m1 "^doc-mode:" CLAUDE.md 2>/dev/null | sed "s/doc-mode:[[:space:]]*//" | tr -d '[:space:]"'"'"')
[ -z "$DOC_MODE" ] && DOC_MODE="faru"

# Tests status
TEST_STATUS="unknown"
if command -v go >/dev/null 2>&1 && [ -f go.mod ]; then
  cd framework/cli 2>/dev/null && go test ./... -count=1 -timeout 30s >/dev/null 2>&1 && TEST_STATUS="✅ Go" || TEST_STATUS="❌ Go failing"
  cd - >/dev/null 2>&1
fi
```

### Step 2 — Infer subjective sections

Read the active card (if any) to extract title and description. Scan `git diff HEAD` for what's in progress. Use your judgment to fill in:

- **En cours** : what is actively being worked on (from diff + card + conversation context)
- **Décisions ouvertes** : unresolved choices noted in this session
- **À éviter** : approaches already tried and abandoned (from session context)
- **Prochain pas** : the concrete next action, numbered

Be honest. If you don't know, write "?" rather than inventing.

### Step 3 — Write HANDOFF.md

Create `docs/_handoff/` if needed, then write the file:

```
docs/_handoff/HANDOFF.md
```

File format:

```markdown
---
date: <TIMESTAMP>
session_id: <SESSION_ID>
agent: handoff
branch: <BRANCH>
mode: <DOC_MODE>
---

# Handoff — <DOC_DATE>

## État courant
- **Branche** : <BRANCH>
- **Carte active** : <ACTIVE_CARD or "none">
- **Dernier commit** : <LAST_COMMIT>
- **Fichiers dirty** : <DIRTY>
- **Tests** : <TEST_STATUS>

## En cours
<inferred — what was being worked on>

## Décisions ouvertes
<inferred — unresolved choices>

## Fichiers chauds
<HOT files, one per line with file:line context if known>

## Prochain pas
1. <first concrete action>
2. <second action if known>

## À éviter / pistes abandonnées
<inferred — what was tried and dropped>
```

### Step 4 — Confirm

Print: `✓ HANDOFF.md written → docs/_handoff/HANDOFF.md`

---

## Routing table

| Invocation | Output | Writes file |
|-----------|--------|-------------|
| `/ulk:handoff` | Full HANDOFF.md | ✅ |
| `/ulk:handoff --quick` | 5-line summary | ❌ |
| `/ulk:handoff --read` | Display existing | ❌ |

---

## Scope boundary

HANDOFF.md covers **immediate continuity** (next 7 days max). It is NOT:
- A long-term memory entry → that's `lovecraft memory capture` → `docs/_memory/`
- A commit message → that's `2b3`
- A project rule → that's `CLAUDE.md`

Rule: *"Is this useful in 6 months?"* → MEMORY.md. *"Useful to resume tomorrow?"* → HANDOFF.md.
