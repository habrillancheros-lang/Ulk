#!/usr/bin/env bash
# log-accountability.sh — PostToolUse hook: append mutation events to project accountability journal
# Installed to ~/.claude/hooks/log-accountability.sh by install.sh --with-accountability
# Spec: framework/accountability/protocol.md
# Log: <cwd>/.ulk-reports/accountability.jsonl

if ! command -v python3 >/dev/null 2>&1; then
  exit 0
fi

# Capture stdin (Claude Code hook payload) before python eats the heredoc.
HOOK_INPUT="$(cat)"
export HOOK_INPUT

python3 - <<'PY'
import json, os, datetime

raw = os.environ.get("HOOK_INPUT", "")
try:
    data = json.loads(raw)
except (json.JSONDecodeError, ValueError):
    raise SystemExit(0)

tool_name = data.get("tool_name", "")
TRACKED = {"Edit", "Write", "MultiEdit", "NotebookEdit", "Bash"}
if tool_name not in TRACKED:
    raise SystemExit(0)

tool_input = data.get("tool_input", {}) or {}
cwd = data.get("cwd") or os.getcwd()
transcript = data.get("transcript_path", "") or ""
session = os.path.splitext(os.path.basename(transcript))[0] if transcript else None

target = None
details = {"bytes_changed": None, "command_head": None}

if tool_name == "Edit":
    target = tool_input.get("file_path")
    new_s = tool_input.get("new_string", "") or ""
    old_s = tool_input.get("old_string", "") or ""
    details["bytes_changed"] = abs(len(new_s) - len(old_s)) or len(new_s)
elif tool_name == "MultiEdit":
    target = tool_input.get("file_path")
    total = 0
    for e in tool_input.get("edits", []) or []:
        ns = e.get("new_string") or ""
        os_ = e.get("old_string") or ""
        total += abs(len(ns) - len(os_)) or len(ns)
    details["bytes_changed"] = total
elif tool_name == "Write":
    target = tool_input.get("file_path")
    details["bytes_changed"] = len(tool_input.get("content", "") or "")
elif tool_name == "NotebookEdit":
    target = tool_input.get("notebook_path")
    details["bytes_changed"] = len(tool_input.get("new_source", "") or "")
elif tool_name == "Bash":
    cmd = (tool_input.get("command", "") or "").strip()
    if not cmd:
        raise SystemExit(0)
    first = cmd.lstrip("|& \t").split()[0] if cmd.split() else ""
    target = os.path.basename(first) if first else None
    details["command_head"] = cmd[:80]

entry = {
    "ts": datetime.datetime.now().isoformat(),
    "tool": tool_name,
    "target": target,
    "cwd": cwd,
    "session": session,
    "details": details,
}

log_dir = os.path.join(cwd, ".ulk-reports")
log_file = os.path.join(log_dir, "accountability.jsonl")

try:
    os.makedirs(log_dir, exist_ok=True)
    with open(log_file, "a") as f:
        f.write(json.dumps(entry) + "\n")
except OSError:
    pass
PY
