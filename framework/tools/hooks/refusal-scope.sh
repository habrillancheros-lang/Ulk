#!/usr/bin/env bash
# refusal-scope.sh — PreToolUse hook: enforce agent `refuses:` frontmatter (ULK-241)
# Installed to ~/.claude/hooks/refusal-scope.sh by install.sh --with-refusal-scope
#
# Behavior:
#   - Reads Claude Code hook payload on stdin (JSON: {tool_name, tool_input, session_id})
#   - Determines active agent via $TMPDIR/ulk-active-agent (set by Bruce/orchestrators,
#     or manually with: echo "vision" > $TMPDIR/ulk-active-agent)
#   - Loads agent frontmatter, extracts `refuses:` patterns (with per-session cache)
#   - Matches current tool call against patterns
#   - Enforces based on `refuses_mode:` (log | warn | strict) — default: from .ulk/config.json
#
# v1 Scope note: per-agent detection requires the orchestrator (Bruce) to write the active
# agent name to $TMPDIR/ulk-active-agent when launching sub-agents. Global refuses
# (configured in .ulk/config.json) are always enforced regardless of active agent.
#
# Override mechanisms (in priority order):
#   1. ULK_REFUSAL_BYPASS=1 env var → bypass all for this session (logged)
#   2. [BYPASS: reason] prefix in tool input → one-shot bypass (logged)
#   3. refuses_mode: off in agent frontmatter → disable for this agent
#
# Fail-safe: any error → silent exit 0 (never blocks the tool call on hook failure)

set +e

command -v python3 >/dev/null 2>&1 || exit 0

HOOK_INPUT="$(cat)"
export HOOK_INPUT

python3 - <<'PY'
import json, os, sys, re, fnmatch, time, hashlib
from pathlib import Path

# --- Fail-safe wrapper ---
try:
    raw = os.environ.get("HOOK_INPUT", "")
    try:
        data = json.loads(raw)
    except Exception:
        sys.exit(0)

    tool_name = data.get("tool_name", "")
    tool_input = data.get("tool_input", {})

    # Map CC tool names to our pattern prefixes
    TOOL_MAP = {
        "Bash": "bash",
        "Edit": "edit",
        "Write": "write",
        "MultiEdit": "multiedit",
    }
    tool_prefix = TOOL_MAP.get(tool_name)
    if not tool_prefix:
        sys.exit(0)

    # Extract target string (command or file path)
    if tool_prefix == "bash":
        target = tool_input.get("command", "").strip()
    else:
        target = tool_input.get("file_path", "").strip()

    if not target:
        sys.exit(0)

    # --- Override: session bypass via env var ---
    if os.environ.get("ULK_REFUSAL_BYPASS") == "1":
        # Log bypass and exit
        _log_entry = {
            "ts": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
            "agent": "any", "tool": tool_name, "target": target[:200],
            "mode": "bypass", "action": "allowed", "reason": "env_bypass"
        }
        log_path = Path(".ulk-reports/refusal-log.jsonl")
        log_path.parent.mkdir(parents=True, exist_ok=True)
        with open(log_path, "a") as f:
            f.write(json.dumps(_log_entry) + "\n")
        sys.exit(0)

    # --- Override: one-shot bypass via [BYPASS: ...] annotation ---
    bypass_match = re.match(r'^\[BYPASS:\s*([^\]]+)\]', target)
    bypass_reason = None
    if bypass_match:
        bypass_reason = bypass_match.group(1).strip()

    # --- Load config ---
    config_path = Path(".ulk/config.json")
    global_mode = "log"  # safe default during rollout
    global_refuses = []
    if config_path.exists():
        try:
            cfg = json.loads(config_path.read_text())
            rs = cfg.get("refusal_scope", {})
            global_mode = rs.get("mode", "log")
            global_refuses = rs.get("global_refuses", [])
        except Exception:
            pass

    # --- Determine active agent ---
    agent_name = None
    agent_refuses = []
    agent_mode = global_mode

    active_agent_file = Path(os.environ.get("TMPDIR", "/tmp")) / "ulk-active-agent"
    if active_agent_file.exists():
        try:
            agent_name = active_agent_file.read_text().strip()
        except Exception:
            pass

    # --- Load agent frontmatter (with cache) ---
    if agent_name:
        cache_key = f"ulk-refusal-{agent_name}"
        cache_file = Path(os.environ.get("TMPDIR", "/tmp")) / f"{cache_key}.json"

        # Find agent file
        agent_file = None
        for pattern in [
            f"framework/agents/**/{agent_name}.md",
            f"framework/agents/{agent_name}.md",
            f"framework/agents/**/*{agent_name}*.md",
        ]:
            matches = list(Path(".").glob(pattern))
            if matches:
                agent_file = matches[0]
                break

        if agent_file and agent_file.exists():
            mtime = agent_file.stat().st_mtime
            # Check cache validity
            use_cache = False
            if cache_file.exists():
                try:
                    cached = json.loads(cache_file.read_text())
                    if cached.get("mtime") == mtime:
                        agent_refuses = cached.get("refuses", [])
                        agent_mode = cached.get("refuses_mode", global_mode)
                        use_cache = True
                except Exception:
                    pass

            if not use_cache:
                # Parse frontmatter
                content = agent_file.read_text(encoding="utf-8", errors="ignore")
                fm_match = re.match(r'^---\n(.*?)\n---', content, re.DOTALL)
                if fm_match:
                    fm_text = fm_match.group(1)
                    # Parse refuses: list (simple YAML list)
                    refuses_match = re.search(r'^refuses:\s*\n((?:\s+-[^\n]+\n?)+)', fm_text, re.MULTILINE)
                    if refuses_match:
                        for line in refuses_match.group(1).splitlines():
                            line = line.strip().lstrip("- \"'").rstrip("\"'")
                            if line:
                                agent_refuses.append(line)
                    # Parse refuses_mode:
                    mode_match = re.search(r'^refuses_mode:\s*(\w+)', fm_text, re.MULTILINE)
                    if mode_match:
                        agent_mode = mode_match.group(1)
                    # Parse refuses_mode: off
                    if agent_mode == "off":
                        agent_refuses = []

                # Write cache
                try:
                    cache_file.write_text(json.dumps({
                        "mtime": mtime,
                        "refuses": agent_refuses,
                        "refuses_mode": agent_mode,
                    }))
                except Exception:
                    pass

    # --- Combine: global + agent refuses ---
    all_refuses = list(set(global_refuses + agent_refuses))
    if not all_refuses:
        sys.exit(0)

    # --- Match patterns ---
    def matches_pattern(pattern, tool_pfx, tgt):
        if ":" not in pattern:
            return False
        pat_tool, pat_glob = pattern.split(":", 1)
        if pat_tool != tool_pfx:
            return False
        # For bash: match against full command string
        # For edit/write: match against file path (relative or basename)
        return fnmatch.fnmatch(tgt, pat_glob) or fnmatch.fnmatch(Path(tgt).name, pat_glob)

    matched_pattern = None
    for pattern in all_refuses:
        if matches_pattern(pattern, tool_prefix, target):
            matched_pattern = pattern
            break

    if not matched_pattern:
        sys.exit(0)

    # --- Determine effective mode ---
    effective_mode = agent_mode if agent_name else global_mode

    # --- One-shot bypass takes precedence over strict/warn ---
    if bypass_reason:
        effective_mode = "log"  # log but allow

    # --- Log entry ---
    log_entry = {
        "ts": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
        "agent": agent_name or "unknown",
        "tool": tool_name,
        "target": target[:200],
        "pattern": matched_pattern,
        "mode": effective_mode,
        "action": "allowed" if effective_mode == "log" else "blocked",
    }
    if bypass_reason:
        log_entry["action"] = "bypassed"
        log_entry["reason"] = bypass_reason

    log_path = Path(".ulk-reports/refusal-log.jsonl")
    log_path.parent.mkdir(parents=True, exist_ok=True)
    try:
        with open(log_path, "a") as f:
            f.write(json.dumps(log_entry) + "\n")
    except Exception:
        pass

    # --- Enforce ---
    if effective_mode == "log" or bypass_reason:
        sys.exit(0)  # allow

    if effective_mode == "warn":
        result = {
            "decision": "block",
            "reason": (
                f"⚠️  ulk refusal-scope [{agent_name or 'global'}]: "
                f"pattern `{matched_pattern}` refuse cette action.\n"
                f"Pour forcer : préfixez votre message de [BYPASS: raison] "
                f"ou setez ULK_REFUSAL_BYPASS=1."
            )
        }
        print(json.dumps(result))
        sys.exit(0)

    if effective_mode == "strict":
        result = {
            "decision": "block",
            "reason": (
                f"🚫 ulk refusal-scope [{agent_name or 'global'}]: "
                f"pattern `{matched_pattern}` interdit cette action (mode strict).\n"
                f"Pour débloquer : ULK_REFUSAL_BYPASS=1 (session) "
                f"ou modifier refuses_mode: dans le frontmatter de l'agent."
            )
        }
        print(json.dumps(result))
        sys.exit(0)

except Exception:
    # Fail-safe: never block on hook error
    sys.exit(0)
PY
