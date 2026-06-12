#!/usr/bin/env bash
# refusal-scope.sh — PreToolUse hook: enforce refuses: + permissions: frontmatter (ULK-241/242)
# Installed to ~/.claude/hooks/refusal-scope.sh by install.sh --with-refusal-scope
#
# Pipeline (in order):
#   1. refuses:    blocklist — specific tool:glob patterns that are always forbidden
#   2. permissions: allowlist — edit/write access restricted to permissions_scope: paths
#
# Active agent detection: write agent name to $TMPDIR/ulk-active-agent at session start,
# or let Bruce/orchestrators write it when launching sub-agents.
# Example: echo "vision" > $TMPDIR/ulk-active-agent
#
# Override mechanisms (apply to both refuses: and permissions:):
#   ULK_REFUSAL_BYPASS=1 env var → bypass all for this session (logged)
#   [BYPASS: reason] prefix in tool input → one-shot bypass (logged)
#   refuses_mode: off | permissions: full → disable per-agent
#
# Fail-safe: any error → silent exit 0 (never blocks on hook failure)

set +e
command -v python3 >/dev/null 2>&1 || exit 0

HOOK_INPUT="$(cat)"
export HOOK_INPUT

python3 - <<'PY'
import json, os, sys, re, fnmatch, time
from pathlib import Path

try:
    raw = os.environ.get("HOOK_INPUT", "")
    try:
        data = json.loads(raw)
    except Exception:
        sys.exit(0)

    tool_name = data.get("tool_name", "")
    tool_input = data.get("tool_input", {})

    TOOL_MAP = {"Bash": "bash", "Edit": "edit", "Write": "write", "MultiEdit": "multiedit"}
    tool_prefix = TOOL_MAP.get(tool_name)
    if not tool_prefix:
        sys.exit(0)

    if tool_prefix == "bash":
        target = tool_input.get("command", "").strip()
    else:
        target = tool_input.get("file_path", "").strip()

    if not target:
        sys.exit(0)

    # --- Session bypass ---
    if os.environ.get("ULK_REFUSAL_BYPASS") == "1":
        _log(".ulk-reports/refusal-log.jsonl", {
            "ts": _ts(), "agent": "any", "tool": tool_name, "target": target[:200],
            "check": "bypass", "mode": "bypass", "action": "allowed", "reason": "env_bypass"
        })
        sys.exit(0)

    # --- One-shot bypass detection ---
    bypass_match = re.match(r'^\[BYPASS:\s*([^\]]+)\]', target)
    bypass_reason = bypass_match.group(1).strip() if bypass_match else None

    def _ts():
        return time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())

    def _log(path_str, entry):
        p = Path(path_str)
        p.parent.mkdir(parents=True, exist_ok=True)
        try:
            with open(p, "a") as f:
                f.write(json.dumps(entry) + "\n")
        except Exception:
            pass

    def _enforce(check_type, pattern_or_reason, effective_mode, agent_name, bypass_reason):
        """Log + optionally block. Returns True if blocked."""
        action = "allowed" if effective_mode == "log" else "blocked"
        if bypass_reason:
            action = "bypassed"
            effective_mode = "log"

        entry = {
            "ts": _ts(), "agent": agent_name or "unknown", "tool": tool_name,
            "target": target[:200], "check": check_type,
            "pattern": pattern_or_reason, "mode": effective_mode, "action": action,
        }
        if bypass_reason:
            entry["reason"] = bypass_reason
        _log(".ulk-reports/refusal-log.jsonl", entry)

        if action == "blocked":
            if effective_mode == "warn":
                msg = (f"⚠️  ulk {check_type} [{agent_name or 'global'}]: "
                       f"`{pattern_or_reason}` bloque cette action.\n"
                       f"Pour forcer : [BYPASS: raison] ou ULK_REFUSAL_BYPASS=1")
            else:
                msg = (f"🚫 ulk {check_type} [{agent_name or 'global'}]: "
                       f"`{pattern_or_reason}` interdit (mode strict).\n"
                       f"Override : ULK_REFUSAL_BYPASS=1 ou refuses_mode:/permissions: full dans le frontmatter.")
            print(json.dumps({"decision": "block", "reason": msg}))
            return True
        return False

    # --- Load config ---
    global_mode = "log"
    global_refuses = []
    config_path = Path(".ulk/config.json")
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
    active_agent_file = Path(os.environ.get("TMPDIR", "/tmp")) / "ulk-active-agent"
    if active_agent_file.exists():
        try:
            agent_name = active_agent_file.read_text().strip() or None
        except Exception:
            pass

    # Sanitize: agent_name is interpolated into cache-file paths and globs below.
    # Strip anything outside [A-Za-z0-9_-] (drops "/", "..", etc.) and cap length
    # so a tampered ulk-active-agent cannot escape TMPDIR via path traversal.
    if agent_name:
        agent_name = re.sub(r"[^A-Za-z0-9_-]", "", agent_name)[:64] or None

    # --- Load agent frontmatter (cached) ---
    agent_refuses = []
    agent_mode = global_mode
    agent_permissions = None   # None | "read-only" | "scoped-write" | "full" | "off"
    agent_scope = []           # list of globs for scoped-write

    if agent_name:
        cache_file = Path(os.environ.get("TMPDIR", "/tmp")) / f"ulk-refusal-{agent_name}.json"
        agent_file = None
        for pattern in [
            f"framework/agents/**/{agent_name}.md",
            f"framework/agents/{agent_name}.md",
            f"framework/agents/**/*{agent_name}*.md",
        ]:
            matches_found = list(Path(".").glob(pattern))
            if matches_found:
                agent_file = matches_found[0]
                break

        if agent_file and agent_file.exists():
            mtime = agent_file.stat().st_mtime
            use_cache = False
            if cache_file.exists():
                try:
                    cached = json.loads(cache_file.read_text())
                    if cached.get("mtime") == mtime:
                        agent_refuses = cached.get("refuses", [])
                        agent_mode = cached.get("refuses_mode", global_mode)
                        agent_permissions = cached.get("permissions")
                        agent_scope = cached.get("permissions_scope", [])
                        use_cache = True
                except Exception:
                    pass

            if not use_cache:
                content = agent_file.read_text(encoding="utf-8", errors="ignore")
                fm_match = re.match(r'^---\n(.*?)\n---', content, re.DOTALL)
                if fm_match:
                    fm_text = fm_match.group(1)

                    # refuses:
                    m = re.search(r'^refuses:\s*\n((?:\s+-[^\n]+\n?)+)', fm_text, re.MULTILINE)
                    if m:
                        for line in m.group(1).splitlines():
                            line = line.strip().lstrip("- \"'").rstrip("\"'")
                            if line:
                                agent_refuses.append(line)

                    # refuses_mode:
                    m = re.search(r'^refuses_mode:\s*(\w+)', fm_text, re.MULTILINE)
                    if m:
                        agent_mode = m.group(1)
                    if agent_mode == "off":
                        agent_refuses = []

                    # permissions:
                    m = re.search(r'^permissions:\s*(\S+)', fm_text, re.MULTILINE)
                    if m:
                        agent_permissions = m.group(1).strip()

                    # permissions_scope:
                    m = re.search(r'^permissions_scope:\s*\n((?:\s+-[^\n]+\n?)+)', fm_text, re.MULTILINE)
                    if m:
                        for line in m.group(1).splitlines():
                            line = line.strip().lstrip("- \"'").rstrip("\"'")
                            if line:
                                agent_scope.append(line)

                try:
                    cache_file.write_text(json.dumps({
                        "mtime": mtime,
                        "refuses": agent_refuses,
                        "refuses_mode": agent_mode,
                        "permissions": agent_permissions,
                        "permissions_scope": agent_scope,
                    }))
                except Exception:
                    pass

    effective_mode = agent_mode if agent_name else global_mode

    # ══════════════════════════════════════════════════════════
    # CHECK 1 — refuses: blocklist
    # ══════════════════════════════════════════════════════════
    all_refuses = list(set(global_refuses + agent_refuses))

    def matches_refuse(pattern, tool_pfx, tgt):
        if ":" not in pattern:
            return False
        pat_tool, pat_glob = pattern.split(":", 1)
        if pat_tool != tool_pfx:
            return False
        return fnmatch.fnmatch(tgt, pat_glob) or fnmatch.fnmatch(Path(tgt).name, pat_glob)

    matched_refuse = next((p for p in all_refuses if matches_refuse(p, tool_prefix, target)), None)

    if matched_refuse:
        _enforce("refuses", matched_refuse, effective_mode, agent_name, bypass_reason)
        sys.exit(0)  # refuses checked — if blocked, print was already sent; either way exit

    # ══════════════════════════════════════════════════════════
    # CHECK 2 — permissions: allowlist (edit/write only)
    # ══════════════════════════════════════════════════════════
    FILE_TOOLS = {"edit", "write", "multiedit"}
    if tool_prefix not in FILE_TOOLS:
        sys.exit(0)  # permissions: only applies to file mutations

    if not agent_permissions or agent_permissions in ("full", "off", ""):
        sys.exit(0)  # no permissions restriction

    if agent_permissions == "read-only":
        _enforce("permissions", "read-only (no writes allowed)", effective_mode, agent_name, bypass_reason)
        sys.exit(0)

    if agent_permissions == "scoped-write":
        if not agent_scope:
            sys.exit(0)  # misconfigured scope → fail-open (safe)
        allowed = any(fnmatch.fnmatch(target, glob) or fnmatch.fnmatch(Path(target).name, glob)
                      for glob in agent_scope)
        if not allowed:
            scope_str = ", ".join(agent_scope[:3]) + ("…" if len(agent_scope) > 3 else "")
            _enforce("permissions", f"scoped-write — hors scope [{scope_str}]",
                     effective_mode, agent_name, bypass_reason)

    sys.exit(0)

except Exception:
    sys.exit(0)  # fail-safe
PY
