#!/usr/bin/env bash
# sentinel.sh — PreToolUse hook: cascade xavier+ed209 avant push, picsou+ed209 avant deploy (ULK-243)
# Installed to ~/.claude/hooks/sentinel.sh by install.sh --with-sentinel
#
# Triggers:
#   pre-push   : git push* | gh pr create | gh pr merge  → Xavier + ED-209 quick
#   pre-deploy : vercel* | fly deploy | railway up | render deploy | gh workflow run → Picsou + ED-209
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
import json, os, sys, re, time, calendar, subprocess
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
    # Two channels only, both unambiguous:
    #   1. SENTINEL_BYPASS=1 in the hook's real environment.
    #   2. SENTINEL_BYPASS=1 as a strict command *prefix* (Claude Code sets the
    #      var in the command string, not the env, because PreToolUse runs before
    #      the Bash tool executes).
    # The previous broad `re.search(...SENTINEL_BYPASS=1...)` matched the string
    # ANYWHERE in the command, so `echo "SENTINEL_BYPASS=1" && git push --force`
    # silently unlocked the gate. Removed — a mere mention must not bypass.
    if os.environ.get("SENTINEL_BYPASS") == "1":
        _log(".ulk-reports/sentinel-log.jsonl", {
            "ts": _ts(), "trigger": "bypass", "command": command[:200],
            "mode": "bypass", "action": "allowed", "reason": "env_bypass"
        })
        sys.exit(0)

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
    # Strip [BYPASS: ...] prefix for matching. Match case-insensitively for
    # BOTH push and deploy: on a case-insensitive filesystem (APFS) `Git push`
    # resolves and runs, so a case-sensitive PUSH match would let it bypass.
    cmd_clean = re.sub(r'^\[BYPASS:[^\]]+\]\s*', '', command).strip()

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
        if re.search(pat, cmd_clean, re.IGNORECASE):
            trigger = "pre-push"
            cascade = ["xavier", "ed209"]
            break

    if not trigger:
        for pat in DEPLOY_PATTERNS:
            if re.search(pat, cmd_clean, re.IGNORECASE):
                trigger = "pre-deploy"
                cascade = ["picsou", "ed209"]
                break

    if not trigger:
        sys.exit(0)

    # --- W2: extend pre-push cascade with verify (opt-in) ---
    # verify (65) enforces spec↔code conformance — the anti-entropy axis. Add it
    # to the pre-push cascade ONLY when the project is faru AND a backlog CARD.md
    # is part of what's being pushed. Never on a plain doc/config push (KISS).
    # Detection failures fail OPEN here (verify simply not required): the base
    # xavier+ed209 gate still holds, and a git subprocess hiccup must not block a
    # push. Enforcement (gate mode) still relies on verify's `pass` proof line.
    def _git_lines(args):
        try:
            out = subprocess.run(["git"] + args, capture_output=True, text=True, timeout=5)
            return out.stdout.splitlines() if out.returncode == 0 else []
        except Exception:
            return []

    def _git_first(args):
        lines = _git_lines(args)
        return lines[0].strip() if lines and lines[0].strip() else None

    def _push_range():
        # Prefer the upstream range (tracked branch). On a brand-new branch with
        # no upstream yet — the common "first push of a committed card" case —
        # fall back to the remote's default branch so verify is still enforced.
        upstream = _git_first(["rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{u}"])
        if upstream:
            return f"{upstream}..HEAD"
        default = _git_first(["rev-parse", "--abbrev-ref", "origin/HEAD"])
        if not default:
            for cand in ("origin/main", "origin/master"):
                if _git_first(["rev-parse", "--verify", "--quiet", cand]):
                    default = cand
                    break
        return f"{default}..HEAD" if default else None

    def _pushed_cards():
        # Cards changed in commits about to be pushed (push range) or still staged.
        # --diff-filter=d ignores deletions (an archived card is not "work").
        names = set(_git_lines(["diff", "--cached", "--name-only", "--diff-filter=d"]))
        rng = _push_range()
        if rng:
            names.update(_git_lines(["diff", "--name-only", "--diff-filter=d", rng]))
        return [n for n in names if n.startswith("docs/backlog/") and n.endswith("/CARD.md")]

    verify_cards = []
    if trigger == "pre-push" and Path("docs/backlog").is_dir():
        verify_cards = _pushed_cards()
        if verify_cards:
            cascade = cascade + ["verify"]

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

    # --- Gate proof-of-work ---
    # In `gate` mode the cleared flag alone is NOT sufficient — a `touch` the
    # same agent can fake is theatre. Require, for EACH cascade agent, a fresh
    # `pass` proof line in the log, written by that agent at the end of its run,
    # matching THIS trigger (a pre-deploy proof must not satisfy a pre-push).
    # Absent/empty/unreadable log ⇒ no provable proof ⇒ block (fail-closed: a
    # security gate must not open on a corrupt log). Only a genuine crash in the
    # surrounding hook code bubbles to the outer handler ⇒ exit 0.
    def _parse_ts(s):
        try:
            return calendar.timegm(time.strptime(s, "%Y-%m-%dT%H:%M:%SZ"))
        except Exception:
            return None

    def missing_proofs(agents, log_path, ttl, trig):
        seen = set()
        p = Path(log_path)
        if p.exists():
            try:
                lines = p.read_text().splitlines()[-500:]
            except Exception:
                # Unreadable/corrupt log → cannot prove anything → block.
                return list(agents)
            now = time.time()
            for line in lines:
                try:
                    e = json.loads(line)
                except Exception:
                    continue
                ag = e.get("agent")
                if ag in agents and e.get("result") == "pass" and e.get("trigger") == trig:
                    ts = _parse_ts(e.get("ts", ""))
                    # Lower bound guards against a forged/future ts staying
                    # "fresh" indefinitely; upper bound is the TTL window.
                    if ts is not None and 0 <= (now - ts) < ttl:
                        seen.add(ag)
        return [a for a in agents if a not in seen]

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
    if "verify" in cascade:
        entry["verify_cards"] = [d.split("/")[-2] for d in verify_cards]

    # --- Decide ---
    # bypass / log-mode always pass. gate requires fresh proof (flag ignored).
    # remind (default) and any other blocking mode accept the cleared flag.
    missing = None
    if bypass_reason:
        entry["action"] = "bypassed"
        _log(log_file, entry)
        sys.exit(0)
    if mode == "log":
        entry["action"] = "allowed"
        _log(log_file, entry)
        sys.exit(0)

    if mode == "gate":
        missing = missing_proofs(cascade, log_file, cleared_ttl, trigger)
        entry["proof_missing"] = missing
        if not missing:
            entry["action"] = "allowed"
            _log(log_file, entry)
            sys.exit(0)
    elif cleared:
        entry["action"] = "allowed"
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
            "Picsou (coûts) → ED-209 (sécurité)",
            "  1. picsou audit\n  2. ed209 mode=quick",
        ),
    }
    label, steps = cascade_steps[trigger]
    if "verify" in cascade:
        slugs = ", ".join(d.split("/")[-2] for d in verify_cards) or "cartes touchées"
        label += " → Verify (spec↔code)"
        steps += f"\n  3. verify — cartes : {slugs}"
    ttl_min = cleared_ttl // 60

    if mode == "gate":
        missing_str = ", ".join(missing) if missing else "—"
        msg = (
            f"🛡️  Sentinel [{trigger}] mode=gate — preuve de cascade manquante.\n"
            f"\n"
            f"Le flag .ulk/sentinel-cleared ne suffit pas en mode gate : chaque\n"
            f"agent doit avoir écrit une preuve `pass` fraîche (< {ttl_min} min).\n"
            f"Checks sans preuve fraîche : {missing_str}\n"
            f"\n"
            f"Lance la cascade — {label} :\n{steps}\n"
            f"\n"
            f"Chaque agent journalise sa preuve en fin de run, puis relance la commande.\n"
            f"\n"
            f"Override tracé : SENTINEL_BYPASS=1 ou [BYPASS: raison] en préfixe."
        )
    else:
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
