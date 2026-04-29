#!/usr/bin/env bash
# context-mode.sh — PostToolUse hook: intercept verbose tool outputs (INTG-001)
# Installed to ~/.claude/hooks/context-mode.sh by install.sh --with-context-mode
#
# Behavior:
#   - Reads Claude Code hook payload on stdin (JSON: {tool_name, tool_input, tool_response})
#   - If tool_response > THRESHOLD bytes (~2K tokens default), stores it in
#     ~/.claude/state/context-mode.sqlite and returns a compact pointer.
#   - Otherwise: lets the output pass through unchanged.
#
# Query stored entries:
#   sqlite3 ~/.claude/state/context-mode.sqlite "SELECT id, tool, byte_size FROM entries;"
#
# Fail-safe: any error → silent exit 0, never blocks the tool call.

set +e

# Bail-out without affecting the tool call if prerequisites are missing
command -v python3 >/dev/null 2>&1 || exit 0
command -v sqlite3 >/dev/null 2>&1 || exit 0

THRESHOLD="${CONTEXT_MODE_THRESHOLD:-8000}"   # bytes — ~2000 tokens
DB="${HOME}/.claude/state/context-mode.sqlite"
mkdir -p "$(dirname "$DB")" 2>/dev/null

HOOK_INPUT="$(cat)"
export HOOK_INPUT THRESHOLD DB

python3 - <<'PY'
import json, os, sqlite3, time, uuid, sys

raw = os.environ.get("HOOK_INPUT", "")
try:
    data = json.loads(raw)
except Exception:
    raise SystemExit(0)

tool = data.get("tool_name") or "unknown"
resp = data.get("tool_response", "")
if not isinstance(resp, str):
    try:
        resp = json.dumps(resp, ensure_ascii=False)
    except Exception:
        raise SystemExit(0)

threshold = int(os.environ.get("THRESHOLD", "8000"))
size = len(resp.encode("utf-8"))

if size <= threshold:
    raise SystemExit(0)  # below threshold → let output pass through

db_path = os.environ["DB"]
try:
    db = sqlite3.connect(db_path, timeout=2.0)
    db.execute("""
        CREATE TABLE IF NOT EXISTS entries (
            id          TEXT PRIMARY KEY,
            tool        TEXT NOT NULL,
            created_at  INTEGER NOT NULL,
            byte_size   INTEGER NOT NULL,
            content     TEXT NOT NULL
        )
    """)
    db.execute("CREATE INDEX IF NOT EXISTS idx_created ON entries(created_at)")
    eid = str(uuid.uuid4())[:8]
    db.execute(
        "INSERT OR REPLACE INTO entries VALUES (?,?,?,?,?)",
        (eid, tool, int(time.time()), size, resp),
    )
    db.commit()
    db.close()
except Exception:
    raise SystemExit(0)

# Return additionalContext via stdout — Claude Code merges it into the assistant view
print(json.dumps({
    "hookSpecificOutput": {
        "hookEventName": "PostToolUse",
        "additionalContext": (
            f"[context-mode#{eid}] {size} bytes (~{size//4} tokens) stored. "
            f"Tool: {tool}. Query: sqlite3 ~/.claude/state/context-mode.sqlite "
            f"\"SELECT content FROM entries WHERE id='{eid}';\""
        )
    }
}))
PY
