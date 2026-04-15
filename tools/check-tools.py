#!/usr/bin/env python3
"""
check-tools.py — CLI Tools diagnostic for ulk
Reads tools/cli-registry.json and checks availability of each tool.

Usage:
  python3 tools/check-tools.py [registry_path] [--no-color] [--missing-recommended]
  python3 tools/check-tools.py tools/cli-registry.json

Flags:
  --missing-recommended   Output only missing recommended/essential tools (for post-install hint)
  --no-color / --plain    Disable ANSI colors

Called by install.sh --check (cmd_check) and install.sh post-install hint.
Testable independently: python3 tools/check-tools.py
"""

import json
import sys
import subprocess
import os


def _run_check(check_cmd, timeout=3):
    """Run a shell check, return (available, stdout+stderr line 1)."""
    try:
        r = subprocess.run(
            check_cmd, shell=True, capture_output=True, text=True, timeout=timeout
        )
        first_line = (r.stdout.strip() or r.stderr.strip()).split("\n")[0][:32]
        return r.returncode == 0, first_line
    except subprocess.TimeoutExpired:
        return False, "timeout"


def main():
    args = sys.argv[1:]

    script_dir = os.path.dirname(os.path.abspath(__file__))
    default_registry = os.path.join(script_dir, "cli-registry.json")

    registry_path = default_registry
    no_color_flag = False
    mode_missing = False

    for arg in args:
        if arg in ("--no-color", "--plain"):
            no_color_flag = True
        elif arg == "--missing-recommended":
            mode_missing = True
        elif not arg.startswith("-"):
            registry_path = arg

    no_color = (
        no_color_flag
        or os.environ.get("NO_COLOR")
        or os.environ.get("TERM") == "dumb"
        or (not sys.stdout.isatty() and not mode_missing)
    )

    G  = "" if no_color else "\033[0;32m"
    Y  = "" if no_color else "\033[0;33m"
    R  = "" if no_color else "\033[0;31m"
    D  = "" if no_color else "\033[2m"
    B  = "" if no_color else "\033[1m"
    C  = "" if no_color else "\033[0;36m"
    NC = "" if no_color else "\033[0m"

    if not os.path.exists(registry_path):
        print(f"  {R}Error:{NC} registry not found: {registry_path}", file=sys.stderr)
        sys.exit(1)

    with open(registry_path) as f:
        data = json.load(f)

    tools = data.get("tools", [])

    # ── Mode: --missing-recommended ───────────────────────────────────────────
    # Compact output for post-install hint in install.sh
    if mode_missing:
        missing = []
        for t in tools:
            prio = t.get("priority", "optional")
            if prio not in ("essential", "recommended"):
                continue
            check = _get_check(t)
            if not check:
                continue
            available, _ = _run_check(check)
            if not available:
                missing.append(t)

        if not missing:
            return

        print(f"\n  {Y}○  CLIs recommandés manquants :{NC}")
        for t in missing:
            name = t.get("name", t["id"])
            install = t.get("install", {})
            hint = install.get("global") or install.get("macos") or install.get("note") or ""
            hint_short = hint[:60] + ("…" if len(hint) > 60 else "")
            print(f"     {D}{name:<28}{NC}  {D}{hint_short}{NC}")
        print(f"\n  {D}→ ./install.sh --install-deps  pour les installer{NC}")
        return

    # ── Mode: full diagnostic ─────────────────────────────────────────────────
    ok_n = 0
    total_n = 0
    essential_missing = []

    # Group by priority for cleaner output
    by_prio = {"essential": [], "recommended": [], "optional": [], "mcp-only": []}
    for t in tools:
        prio = t.get("priority", "optional")
        by_prio.setdefault(prio, []).append(t)

    for prio_key, label, color in [
        ("essential",    "Essentiels",   R),
        ("recommended",  "Recommandés",  C),
        ("optional",     "Optionnels",   D),
        ("mcp-only",     "MCP uniquement", D),
    ]:
        group = by_prio.get(prio_key, [])
        if not group:
            continue

        print(f"\n  {B}{color}{label}{NC}")

        for t in group:
            check = _get_check(t)
            check_type = t.get("check_type", "cli")
            name = t.get("name", t.get("command") or t["id"])
            prio = t.get("priority", "optional")

            # MCP-only and config entries without a check: just label them
            if not check:
                print(f"  {D}—{NC}  {name:<28} {D}mcp-only{NC}")
                continue

            total_n += 1
            available, ver = _run_check(check)

            if available:
                ok_n += 1
                if check_type == "config":
                    ver = "configurée"
                mark = f"{G}✓{NC}"
            else:
                if check_type == "config":
                    ver = "non configurée"
                    install = t.get("install", {})
                    env_hint = install.get("note", "")
                    if env_hint:
                        ver = f"non configurée  {D}{env_hint[:50]}{NC}"
                else:
                    install = t.get("install", {})
                    hint = install.get("global") or install.get("macos") or ""
                    ver = f"non installé"
                    if hint:
                        ver = f"non installé  {D}→ {hint[:45]}{NC}"
                mark = f"{R}✗{NC}" if prio == "essential" else f"{Y}○{NC}"
                if prio == "essential":
                    essential_missing.append(name)

            print(f"  {mark}  {name:<28} {D}{ver}{NC}")

    # ── Score ─────────────────────────────────────────────────────────────────
    print()
    color = G if ok_n == total_n else (R if essential_missing else Y)
    print(f"  {color}{B}{ok_n}/{total_n}{NC} outils disponibles")

    if essential_missing:
        print(f"\n  {R}✗  Essentiels manquants :{NC} {', '.join(essential_missing)}")
        print(f"  {D}  ulk ne peut pas fonctionner sans ces outils.{NC}")

    print()
    sys.exit(1 if essential_missing else 0)


def _get_check(t):
    """Return the check command for a tool, or None if not checkable."""
    check = t.get("check")
    if check:
        return check
    cmd = t.get("command")
    if cmd:
        return f"{cmd} --version"
    return None


if __name__ == "__main__":
    main()
