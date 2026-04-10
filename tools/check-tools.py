#!/usr/bin/env python3
"""
check-tools.py — CLI Tools diagnostic for ulk
Reads tools/cli-registry.json and checks availability of each tool.

Usage:
  python3 tools/check-tools.py [registry_path] [--no-color]
  python3 tools/check-tools.py tools/cli-registry.json

Called by install.sh --check (cmd_check function).
Testable independently: python3 tools/check-tools.py
"""

import json
import sys
import subprocess
import os


def main():
    # Arguments: optional registry path, optional --no-color flag
    args = sys.argv[1:]

    # Determine registry path
    script_dir = os.path.dirname(os.path.abspath(__file__))
    default_registry = os.path.join(script_dir, "cli-registry.json")

    registry_path = default_registry
    no_color_flag = False

    for arg in args:
        if arg in ("--no-color", "--plain"):
            no_color_flag = True
        elif not arg.startswith("-"):
            registry_path = arg

    # Color support detection
    no_color = (
        no_color_flag
        or os.environ.get("NO_COLOR")
        or os.environ.get("TERM") == "dumb"
        or not sys.stdout.isatty()
    )

    G = "" if no_color else "\033[0;32m"
    Y = "" if no_color else "\033[0;33m"
    R = "" if no_color else "\033[0;31m"
    D = "" if no_color else "\033[2m"
    B = "" if no_color else "\033[1m"
    NC = "" if no_color else "\033[0m"

    # Load registry
    if not os.path.exists(registry_path):
        print(f"  {R}Error:{NC} registry not found: {registry_path}", file=sys.stderr)
        sys.exit(1)

    with open(registry_path) as f:
        data = json.load(f)

    tools = data.get("tools", [])
    ok_n = 0

    for t in tools:
        cmd = t.get("command")
        if not cmd:
            continue  # MCP-only, skip

        name = t.get("name", cmd)
        check = t.get("check", f"{cmd} --version")
        prio = t.get("priority", "optional")

        try:
            r = subprocess.run(
                check, shell=True, capture_output=True, text=True, timeout=3
            )
            available = r.returncode == 0
        except subprocess.TimeoutExpired:
            available = False

        if available:
            ver = (r.stdout.strip() or r.stderr.strip()).split("\n")[0][:28]
            mark = f"{G}✓{NC}"
            ok_n += 1
        else:
            ver = "not installed"
            mark = f"{R}✗{NC}" if prio == "essential" else f"{Y}○{NC}"
            install = t.get("install", {})
            hint = install.get("global") or install.get("macos") or ""
            if hint:
                ver = f"not installed  {D}install: {hint}{NC}"

        print(f"  {mark}  {cmd:<20} {D}{ver}{NC}")

    print()

    # Score
    total = sum(1 for t in tools if t.get("command"))
    color = G if ok_n == total else Y
    print(f"  {color}{ok_n}/{total}{NC} tools available")

    # Exit code: 0 if all essential tools available
    essential_missing = sum(
        1
        for t in tools
        if t.get("command")
        and t.get("priority") == "essential"
        and not _is_available(t.get("check", f"{t['command']} --version"))
    )
    sys.exit(1 if essential_missing > 0 else 0)


def _is_available(check_cmd):
    """Returns True if the check command exits with code 0."""
    try:
        r = subprocess.run(
            check_cmd, shell=True, capture_output=True, timeout=3
        )
        return r.returncode == 0
    except subprocess.TimeoutExpired:
        return False


if __name__ == "__main__":
    main()
