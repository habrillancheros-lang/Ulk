#!/usr/bin/env bash
# rtk-compress.sh — PreToolUse hook: hint Claude to use `rtk proxy <cmd>` for verbose commands.
# Installed to ~/.claude/hooks/rtk-compress.sh by install.sh (de base) — registered via .claude/hooks-examples/rtk.json.
# Source: github.com/rtk-ai/rtk (MIT). Adopted as ulk base CLI on 2026-04-27.
#
# Behavior: matches Bash tool calls against a whitelist of known-verbose commands.
# When `rtk` is installed and the command isn't already wrapped, returns an
# `additionalContext` suggesting `rtk proxy <cmd>` (-60 to -90% tokens).
# Never blocks, never rewrites — Claude decides whether to adopt the suggestion next time.
#
# Note: heredoc-with-stdin would shadow Claude Code's hook payload, so we cache
# stdin first then feed it back to python via a pipe.

if ! command -v python3 >/dev/null 2>&1; then
  exit 0
fi

INPUT="$(cat)"
printf '%s' "$INPUT" | python3 -c '
import json
import shutil
import sys

WHITELIST = (
    "git status", "git log", "git diff", "git show",
    "gh pr list", "gh pr view", "gh issue list", "gh issue view", "gh run view",
    "npm test", "npm run test", "pnpm test", "yarn test",
    "pytest", "cargo test", "go test", "make test",
    "cargo build", "cargo clippy",
    "terraform plan", "terraform apply",
    "kubectl describe", "kubectl logs", "docker logs",
    "eslint", "tsc", "ruff",
)

if not shutil.which("rtk"):
    sys.exit(0)

try:
    data = json.loads(sys.stdin.read())
except (json.JSONDecodeError, ValueError):
    sys.exit(0)

if data.get("tool_name") != "Bash":
    sys.exit(0)

cmd = data.get("tool_input", {}).get("command", "").lstrip("|& \t")
if not cmd:
    sys.exit(0)

if cmd.startswith("rtk ") or " | rtk" in cmd or "| rtk" in cmd:
    sys.exit(0)

if not any(cmd.startswith(prefix) for prefix in WHITELIST):
    sys.exit(0)

response = {
    "hookSpecificOutput": {
        "hookEventName": "PreToolUse",
        "additionalContext": (
            "ulk hint: cette commande est verbose. Prefer `rtk proxy "
            + cmd
            + "` (-60 a -90% tokens via rtk-ai/rtk). "
            + "`rtk gain` pour voir le cumul des economies."
        ),
    }
}
print(json.dumps(response))
'
