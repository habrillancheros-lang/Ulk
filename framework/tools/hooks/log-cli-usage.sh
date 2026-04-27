#!/usr/bin/env bash
# log-cli-usage.sh — PostToolUse hook: track CLI invocations from Bash calls
# Installed to ~/.claude/hooks/log-cli-usage.sh by install.sh --with-cli-telemetry
# Log: ~/.claude/cli-usage.jsonl

LOG="$HOME/.claude/cli-usage.jsonl"

# Known CLIs to track (add more from tools/cli-registry.json as needed)
KNOWN_CLIS="gh vercel neonctl gws apfel rtk stripe fly wrangler supabase wp composer"

# Read hook input from stdin (JSON: {tool_name, tool_input:{command,...}, ...})
if ! command -v python3 >/dev/null 2>&1; then
  exit 0
fi

# Capture stdin (Claude Code hook payload) before python eats the heredoc.
# Without this, `python3 - <<'PY'` redirects the heredoc to python's stdin,
# leaving sys.stdin.read() empty and the hook silently no-ops.
HOOK_INPUT="$(cat)"
export HOOK_INPUT

python3 - "$LOG" "$KNOWN_CLIS" <<'PY'
import json, sys, os, datetime

log_file = sys.argv[1]
known = set(sys.argv[2].split())

try:
    data = json.loads(os.environ.get("HOOK_INPUT", ""))
except (json.JSONDecodeError, ValueError):
    sys.exit(0)

tool_name = data.get("tool_name", "")
if tool_name != "Bash":
    sys.exit(0)

cmd = data.get("tool_input", {}).get("command", "").strip()
if not cmd:
    sys.exit(0)

# Extract CLI name: first word, strip leading whitespace/pipes
first_word = cmd.lstrip("|& \t").split()[0] if cmd.split() else ""
cli = os.path.basename(first_word)  # handle paths like /usr/bin/gh

if cli not in known:
    sys.exit(0)

entry = {
    "ts": datetime.datetime.now().isoformat(),
    "cli": cli,
    "cmd": cmd[:120],
}

try:
    os.makedirs(os.path.dirname(log_file), exist_ok=True)
    with open(log_file, "a") as f:
        f.write(json.dumps(entry) + "\n")
except OSError:
    pass
PY
