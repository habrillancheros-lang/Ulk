#!/usr/bin/env bash
# sentinel.sh — PreToolUse hook: cascade xavier+ed209 avant push, killbill+ed209 avant deploy (ULK-243)
# Installed to ~/.claude/hooks/sentinel.sh by install.sh --with-sentinel
#
# Triggers:
#   pre-push   : git push* | gh pr create | gh pr merge  → Xavier + ED-209 quick
#   pre-deploy : vercel* | fly deploy | railway up | render deploy | gh workflow run → Killbill + ED-209
#
# Cleared flag: .ulk/sentinel-cleared  (valid for cleared_ttl_seconds, default 1800)
# Override: SENTINEL_BYPASS=1 | [BYPASS: reason] prefix | sentinel_mode: off in .ulk/config.json
#
# Fail-safe: any error → silent exit 0

set +e
command -v python3 >/dev/null 2>&1 || exit 0

HOOK_INPUT="$(cat)"
export HOOK_INPUT

python3 - <<'PY'
import json, os, sys, re, time
from pathlib import Path

try:
    raw = os.environ.get("HOOK_INPUT", "")
    try:
        data = json.loads(raw)
    except Exception:
        sys.exit(0)

    tool_name = data.get("tool_name", "")
    tool_input = data.get("tool_input", {})

    # Sentinel only intercepts Bash
    if tool_name != "Bash":
        sys.exit(0)

    command = tool_input.get("command", "").strip()
    if not command:
        sys.exit(0)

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

    # --- Session bypass ---
    # Check both the hook process env AND inline `SENTINEL_BYPASS=1` / `export SENTINEL_BYPASS=1`
    # in the command string, because the hook runs before bash executes so `export X=1 && git push`
    # never sets X in the hook's environment.
    inline_bypass = bool(re.search(r'(?:^|[\s;&|]|export\s+)SENTINEL_BYPASS=1\b', command))
    if os.environ.get("SENTINEL_BYPASS") == "1" or inline_bypass:
        _log(".ulk-reports/sentinel-log.jsonl", {
            "ts": _ts(), "trigger": "bypass", "command": command[:200],
            "mode": "bypass", "action": "allowed",
            "reason": "env_bypass" if os.environ.get("SENTINEL_BYPASS") == "1" else "inline_bypass"
        })
        sys.exit(0)

    # Inline env var prefix: SENTINEL_BYPASS=1 git push ... (Claude Code sets it in the command string,
    # not in the hook process environment, because PreToolUse runs before the Bash tool executes)
    if re.match(r'^SENTINEL_BYPASS=1\s+', command):
        _log(".ulk-reports/sentinel-log.jsonl", {
            "ts": _ts(), "trigger": "bypass", "command": command[:200],
            "mode": "bypass", "action": "allowed", "reason": "cmd_prefix_bypass"
        })
        sys.exit(0)

    # --- One-shot bypass ---
    bypass_match = re.match(r'^\[BYPASS:\s*([^\]]+)\]', command)
    bypass_reason = bypass_match.group(1).strip() if bypass_match else None

    # --- Load config ---
    # Default to "log" (non-blocking) when no .ulk/config.json exists — the hook
    # is installed globally and must not block pushes in non-ulk projects.
    # "remind" (blocking) only activates when explicitly set in .ulk/config.json.
    cleared_ttl = 1800
    log_file = ".ulk-reports/sentinel-log.jsonl"
    config_path = Path(".ulk/config.json")
    if not config_path.exists():
        sys.exit(0)
    mode = "remind"
    if config_path.exists():
        try:
            cfg = json.loads(config_path.read_text())
            sc = cfg.get("sentinel", {})
            mode = sc.get("mode", mode)
            cleared_ttl = int(sc.get("cleared_ttl_seconds", cleared_ttl))
            log_file = sc.get("log_file", log_file)
            if mode == "off":
                sys.exit(0)
        except Exception:
            pass

    # --- Classify trigger ---
    cmd_lower = command.lower()

    # Strip [BYPASS: ...] prefix for matching
    cmd_clean = re.sub(r'^\[BYPASS:[^\]]+\]\s*', '', command).strip()
    cmd_clean_lower = cmd_clean.lower()

    PUSH_PATTERNS = [
        r'\bgit\s+push\b',
        r'\bgh\s+pr\s+create\b',
        r'\bgh\s+pr\s+merge\b',
    ]
    DEPLOY_PATTERNS = [
        r'\bvercel\b',
        r'\bnpx\s+vercel\b',
        r'\bfly\s+deploy\b',
        r'\brailway\s+up\b',
        r'\brender\s+deploy\b',
        r'\bgh\s+workflow\s+run\b',
    ]

    trigger = None
    cascade = []

    for pat in PUSH_PATTERNS:
        if re.search(pat, cmd_clean):
            trigger = "pre-push"
            cascade = ["xavier", "ed209"]
            break

    if not trigger:
        for pat in DEPLOY_PATTERNS:
            if re.search(pat, cmd_clean_lower):
                trigger = "pre-deploy"
                cascade = ["killbill", "ed209"]
                break

    if not trigger:
        sys.exit(0)

    # --- Check cleared flag ---
    cleared = False
    cleared_path = Path(".ulk/sentinel-cleared")
    if cleared_path.exists() and not bypass_reason:
        try:
            mtime = cleared_path.stat().st_mtime
            if (time.time() - mtime) < cleared_ttl:
                cleared = True
        except Exception:
            pass

    # --- Log entry ---
    entry = {
        "ts": _ts(),
        "trigger": trigger,
        "command": command[:200],
        "mode": mode,
        "cleared": cleared,
        "cascade": cascade,
        "action": None,
    }
    if bypass_reason:
        entry["bypass_reason"] = bypass_reason

    # --- Decide ---
    if cleared or bypass_reason or mode == "log":
        entry["action"] = "allowed" if not bypass_reason else "bypassed"
        _log(log_file, entry)
        sys.exit(0)

    # Block with instructions
    entry["action"] = "blocked"
    _log(log_file, entry)

    cascade_steps = {
        "pre-push": (
            "Xavier (contexte/comptes) → ED-209 (sécurité rapide)",
            "  1. xavier\n  2. ed209 mode=quick",
        ),
        "pre-deploy": (
            "Killbill (coûts) → ED-209 (sécurité)",
            "  1. killbill audit\n  2. ed209 mode=quick",
        ),
    }
    label, steps = cascade_steps[trigger]
    ttl_min = cleared_ttl // 60

    msg = (
        f"🛡️  Sentinel [{trigger}] — cascade requise : {label}\n"
        f"\n"
        f"Étapes :\n{steps}\n"
        f"\n"
        f"Ensuite, déverrouiller :\n"
        f"  touch .ulk/sentinel-cleared   (valide {ttl_min} min)\n"
        f"\n"
        f"Override : SENTINEL_BYPASS=1 ou [BYPASS: raison] en préfixe."
    )

    print(json.dumps({"decision": "block", "reason": msg}))
    sys.exit(0)

except Exception:
    sys.exit(0)
PY
