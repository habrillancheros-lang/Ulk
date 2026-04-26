#!/bin/bash
# ─────────────────────────────────────────────────────────────────────────────
# estimate-tokens.sh — PreToolUse hook: estimates token cost for Task calls
# ─────────────────────────────────────────────────────────────────────────────
#
# Triggered before every Task tool call by Claude Code.
# Estimates tokens consumed: prompt_len/4 + MEDIAN_OUTPUT_TOKENS
# Logs one JSON line to ~/.claude/agent-memory-local/killbill/api-usage.jsonl
#
# Install: ./install.sh --with-killbill-hook  (or merge token-estimator.json manually)
# Report:  /killbill api-budget  (or "killbill budget" in Bruce)
# ─────────────────────────────────────────────────────────────────────────────

set -euo pipefail

# Median output tokens per agent call (conservative estimate)
readonly MEDIAN_OUTPUT=2000
readonly LOG_DIR="$HOME/.claude/agent-memory-local/killbill"
readonly LOG_FILE="$LOG_DIR/api-usage.jsonl"

# Read hook input from stdin (Claude Code sends JSON)
input="$(cat)"

# Extract prompt text — tool_input.prompt field
prompt_text="$(printf '%s' "$input" | python3 -c "
import json, sys
try:
    d = json.load(sys.stdin)
    # Hook input shape: {tool_name, tool_input: {prompt: ...}}
    print(d.get('tool_input', {}).get('prompt', ''))
except Exception:
    print('')
" 2>/dev/null || true)"

if [ -z "$prompt_text" ]; then
    exit 0
fi

# Estimate input tokens (len / 4, minimum 100)
prompt_len=${#prompt_text}
tokens_input=$(( prompt_len / 4 ))
[ "$tokens_input" -lt 100 ] && tokens_input=100
tokens_total=$(( tokens_input + MEDIAN_OUTPUT ))

# Try to extract agent name from prompt (looks for "agents/NN-name.md" or "Read agents/name.md")
agent_name="$(printf '%s' "$prompt_text" | python3 -c "
import re, sys
text = sys.stdin.read()
m = re.search(r'agents/(?:\d+-)?([a-z0-9_-]+)\.md', text, re.I)
if m:
    print(m.group(1))
else:
    # Fallback: first capitalized word after 'Read' or 'agent'
    m2 = re.search(r'(?:Read|agent)[s]?\s+[^\s]*?([a-z0-9_-]{3,})', text, re.I)
    print(m2.group(1) if m2 else 'unknown')
" 2>/dev/null || echo "unknown")"

timestamp="$(date -u +%Y-%m-%dT%H:%M:%SZ)"

# Ensure log directory exists
mkdir -p "$LOG_DIR"

# Append JSON line
printf '{"agent":"%s","tokens_est":%d,"tokens_input_est":%d,"tokens_output_est":%d,"timestamp":"%s"}\n' \
    "$agent_name" "$tokens_total" "$tokens_input" "$MEDIAN_OUTPUT" "$timestamp" \
    >> "$LOG_FILE"

exit 0
