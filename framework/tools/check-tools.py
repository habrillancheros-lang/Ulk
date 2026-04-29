#!/usr/bin/env python3
"""
check-tools.py — CLI Tools diagnostic for ulk
Reads tools/cli-registry.json and checks availability of each tool.

Usage:
  python3 tools/check-tools.py [registry_path] [--no-color] [--missing-recommended]
  python3 tools/check-tools.py tools/cli-registry.json
  python3 tools/check-tools.py --analyze-deps /path/to/project [--json]
  python3 tools/check-tools.py --impact [--analyze-deps DIR]

Flags:
  --missing-recommended     Output only missing recommended/essential tools (for post-install hint)
  --analyze-deps DIR        Scan project dir and recommend relevant CLIs only
  --impact                  Show which agents are blocked/degraded by each missing CLI
  --json                    Output JSON (used with --analyze-deps by install.sh)
  --no-color / --plain      Disable ANSI colors

Called by install.sh --check (cmd_check) and install.sh post-install hint.
Testable independently: python3 tools/check-tools.py
"""

import glob
import json
import os
import subprocess
import sys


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


def _get_check(t):
    """Return the check command for a tool, or None if not checkable."""
    check = t.get("check")
    if check:
        return check
    cmd = t.get("command")
    if cmd:
        return f"{cmd} --version"
    return None


def _colors(no_color):
    if no_color:
        return {"G":"","Y":"","R":"","D":"","B":"","C":"","NC":""}
    return {"G":"\033[0;32m","Y":"\033[0;33m","R":"\033[0;31m",
            "D":"\033[2m","B":"\033[1m","C":"\033[0;36m","NC":"\033[0m"}


def _find_missing_tools(registry_path, priorities):
    """Return list of (tool_dict, install_cmd|None) for missing tools in given priorities."""
    with open(registry_path) as f:
        tools = json.load(f).get("tools", [])
    missing = []
    for t in tools:
        if t.get("priority", "optional") not in priorities:
            continue
        check = _get_check(t)
        if not check:
            continue
        available, _ = _run_check(check)
        if not available:
            install = t.get("install", {})
            cmd = install.get("macos") or install.get("global")
            missing.append((t, cmd))
    return missing


# ── Project detection rules ────────────────────────────────────────────────────

def _scan_project(project_dir):
    """
    Scan project_dir for evidence of CLI usage.
    Returns dict: {cli_id: [reasons]} for all detected CLIs.
    """
    evidence = {}

    def add(cli_id, reason):
        evidence.setdefault(cli_id, []).append(reason)

    d = project_dir

    # ── VCS & CI ────────────────────────────────────────────────────────────────
    if os.path.isdir(os.path.join(d, ".github")):
        add("gh", ".github/ détecté")
    if os.path.isfile(os.path.join(d, ".gitignore")) or os.path.isdir(os.path.join(d, ".git")):
        add("gh", "dépôt git détecté")

    # ── Deploy ──────────────────────────────────────────────────────────────────
    if os.path.isfile(os.path.join(d, "vercel.json")) or \
       os.path.isfile(os.path.join(d, "vercel.ts")):
        add("vercel", "vercel.json/ts détecté")
    if os.path.isfile(os.path.join(d, "fly.toml")):
        add("fly", "fly.toml détecté")
    if os.path.isfile(os.path.join(d, "wrangler.toml")) or \
       glob.glob(os.path.join(d, "wrangler.*.toml")):
        add("wrangler", "wrangler.toml détecté")

    # ── Containers & Infra ──────────────────────────────────────────────────────
    if os.path.isfile(os.path.join(d, "Dockerfile")) or \
       os.path.isfile(os.path.join(d, "docker-compose.yml")) or \
       os.path.isfile(os.path.join(d, "docker-compose.yaml")):
        add("docker", "Dockerfile/docker-compose détecté")
    if os.path.isdir(os.path.join(d, "kubernetes")) or \
       os.path.isdir(os.path.join(d, "k8s")):
        add("kubectl", "kubernetes/ détecté")

    # ── Go ──────────────────────────────────────────────────────────────────────
    if os.path.isfile(os.path.join(d, "go.mod")):
        add("gh", "go.mod (projet Go)")
        add("docker", "go.mod (Docker probable)")

    # ── PHP / SPIP / WordPress ──────────────────────────────────────────────────
    if os.path.isfile(os.path.join(d, "composer.json")):
        add("composer", "composer.json détecté")
    if os.path.isfile(os.path.join(d, "spip.php")) or \
       os.path.isdir(os.path.join(d, "ecrire")):
        add("spip", "SPIP détecté (spip.php / ecrire/)")
        add("composer", "SPIP détecté")
    if os.path.isfile(os.path.join(d, "wp-config.php")) or \
       os.path.isdir(os.path.join(d, "wp-content")):
        add("wp-cli", "WordPress détecté")

    # ── Apple / Swift ──────────────────────────────────────────────────────────
    xcodeproj = (
        glob.glob(os.path.join(d, "*.xcodeproj")) +
        glob.glob(os.path.join(d, "*.xcworkspace"))
    )
    if xcodeproj or os.path.isfile(os.path.join(d, "Package.swift")):
        add("asc", "projet Xcode/Swift détecté")

    # ── Flutter / Android ──────────────────────────────────────────────────────
    if os.path.isfile(os.path.join(d, "pubspec.yaml")):
        add("bundletool", "pubspec.yaml (Flutter) détecté")

    # ── package.json deps ──────────────────────────────────────────────────────
    pkg_path = os.path.join(d, "package.json")
    if os.path.isfile(pkg_path):
        try:
            pkg = json.load(open(pkg_path))
            all_deps = {}
            all_deps.update(pkg.get("dependencies", {}))
            all_deps.update(pkg.get("devDependencies", {}))
            scripts_str = json.dumps(pkg.get("scripts", {}))

            if "vercel" in all_deps or "vercel" in scripts_str:
                add("vercel", "package.json: dep vercel")
            if "@supabase/supabase-js" in all_deps or "supabase" in all_deps:
                add("supabase", "package.json: @supabase/supabase-js")
                add("pgcli", "package.json: Supabase (PostgreSQL)")
            if "stripe" in all_deps:
                add("stripe", "package.json: stripe")
            if "resend" in all_deps:
                add("resend", "package.json: resend")
            if "drizzle-orm" in all_deps or "@prisma/client" in all_deps or "prisma" in all_deps:
                add("pgcli", "package.json: ORM SQL (drizzle/prisma)")
                add("neonctl", "package.json: ORM SQL (probable Neon/PG)")
            if any(k.startswith("@shadcn") or k == "shadcn" for k in all_deps) or \
               "shadcn" in scripts_str:
                add("shadcn", "package.json: shadcn/ui")
            if "@notionhq/client" in all_deps or "notion-client" in all_deps:
                add("notion", "package.json: SDK Notion")
            if "@linear/sdk" in all_deps:
                add("linear", "package.json: SDK Linear")
            if "wrangler" in all_deps:
                add("wrangler", "package.json: wrangler")
            if "pandoc" in all_deps or "pandoc-bin" in all_deps:
                add("pandoc", "package.json: pandoc")
        except Exception:
            pass

    # ── .env* files ─────────────────────────────────────────────────────────────
    env_files = [".env", ".env.local", ".env.example", ".env.development"]
    for ef in env_files:
        env_path = os.path.join(d, ef)
        if not os.path.isfile(env_path):
            continue
        try:
            content = open(env_path).read().upper()
            if "STRIPE" in content:
                add("stripe", f"{ef}: STRIPE_*")
            if "SUPABASE" in content:
                add("supabase", f"{ef}: SUPABASE_*")
                add("pgcli", f"{ef}: SUPABASE (PostgreSQL)")
            if "NEON" in content or "NEON.TECH" in content:
                add("neonctl", f"{ef}: NEON_* / neon.tech")
                add("pgcli", f"{ef}: Neon (PostgreSQL)")
            if "RESEND" in content:
                add("resend", f"{ef}: RESEND_*")
            if "NOTION" in content:
                add("notion", f"{ef}: NOTION_*")
            if "LINEAR" in content:
                add("linear", f"{ef}: LINEAR_*")
            if "CLOUDFLARE" in content or "CF_" in content:
                add("wrangler", f"{ef}: CLOUDFLARE_*")
            if "FLY_" in content:
                add("fly", f"{ef}: FLY_*")
            if "VERCEL" in content:
                add("vercel", f"{ef}: VERCEL_*")
            if "DATABASE_URL" in content or "POSTGRES" in content or "PG_" in content:
                add("pgcli", f"{ef}: DATABASE_URL/POSTGRES")
        except Exception:
            pass

    # ── Always useful for any project using ulk ─────────────────────────────────
    add("gh", "recommandé (ulk + git)")
    add("jq", "recommandé (ulk)")
    add("gum", "recommandé (ulk UX)")
    add("rtk", "recommandé (ulk token savings)")

    return evidence


def _impact_report(registry_path, no_color, project_dir=None):
    """
    Show which agents are blocked/degraded by each missing CLI.
    If project_dir is given, restrict to CLIs relevant to that project.
    """
    c = _colors(no_color)
    G, Y, R, D, B, C, NC = c["G"], c["Y"], c["R"], c["D"], c["B"], c["C"], c["NC"]

    with open(registry_path) as f:
        registry = json.load(f)

    tools = registry.get("tools", [])

    # If project_dir given, filter to relevant CLI ids
    relevant_ids = None
    if project_dir and os.path.isdir(project_dir):
        evidence = _scan_project(project_dir)
        relevant_ids = set(evidence.keys())

    # Classify agents for impact level
    HIGH_IMPACT = {
        "bruce", "blackemperor", "install.sh", "all agents",
        "godspeed", "2b3", "lovecraft",
    }

    blocked = []   # essential CLIs missing
    degraded = []  # recommended/optional CLIs missing

    for t in tools:
        if relevant_ids and t["id"] not in relevant_ids:
            continue

        check = _get_check(t)
        if not check:
            continue

        available, _ = _run_check(check)
        if available:
            continue

        required_by = t.get("required_by", [])
        if not required_by:
            continue

        prio = t.get("priority", "optional")
        entry = {
            "id": t["id"],
            "name": t.get("name", t["id"]),
            "priority": prio,
            "install": t.get("install", {}),
            "required_by": required_by,
        }
        if prio == "essential":
            blocked.append(entry)
        else:
            degraded.append(entry)

    if not blocked and not degraded:
        scope = f"projet {os.path.basename(os.path.abspath(project_dir))}" if project_dir else "tous les CLIs"
        print(f"\n  {G}{B}Aucun impact détecté{NC} — tous les CLIs requis sont installés ({scope}).\n")
        return

    scope_label = f" (projet : {os.path.basename(os.path.abspath(project_dir))})" if project_dir else ""
    print(f"\n  {B}{C}Rapport d'impact — CLIs manquants{NC}{D}{scope_label}{NC}\n")

    def _render_agents(required_by):
        parts = []
        for agent in required_by:
            is_high = any(h in agent for h in HIGH_IMPACT)
            color = R if is_high else Y
            parts.append(f"{color}{agent}{NC}")
        return "  ·  ".join(parts)

    def _install_hint(install):
        return (
            install.get("global") or
            install.get("macos") or
            install.get("note") or
            "—"
        )[:60]

    if blocked:
        print(f"  {R}{B}Bloquants{NC}  {D}(essentiels — certains agents ne fonctionnent pas){NC}")
        for e in blocked:
            hint = _install_hint(e["install"])
            agents_str = _render_agents(e["required_by"])
            print(f"\n  {R}✗{NC}  {B}{e['name']}{NC}  {D}→ {hint}{NC}")
            print(f"     Agents affectés ({len(e['required_by'])}) : {agents_str}")
        print()

    if degraded:
        print(f"  {Y}{B}Dégradants{NC}  {D}(recommandés — agents fonctionnent mais avec moins de capacités){NC}")
        for e in degraded:
            hint = _install_hint(e["install"])
            agents_str = _render_agents(e["required_by"])
            print(f"\n  {Y}○{NC}  {B}{e['name']}{NC}  {D}→ {hint}{NC}")
            print(f"     Agents affectés ({len(e['required_by'])}) : {agents_str}")
        print()

    total = len(blocked) + len(degraded)
    print(f"  {D}─── {total} CLI(s) manquant(s) · {len(blocked)} bloquant(s) · {len(degraded)} dégradant(s){NC}")
    print(f"  {D}→ ./install.sh --install-deps{' ' + project_dir if project_dir else ''}  pour installer{NC}\n")


def _analyze_deps(project_dir, registry_path, no_color, output_json):
    """
    Scan project_dir and display relevant CLI recommendations.
    If output_json: print JSON list for install.sh to parse.
    """
    c = _colors(no_color)
    G, Y, R, D, B, C, NC = c["G"], c["Y"], c["R"], c["D"], c["B"], c["C"], c["NC"]

    if not os.path.isdir(project_dir):
        print(f"  {R}Erreur:{NC} répertoire introuvable : {project_dir}", file=sys.stderr)
        sys.exit(1)

    with open(registry_path) as f:
        registry = json.load(f)

    tools_by_id = {t["id"]: t for t in registry.get("tools", [])}

    evidence = _scan_project(project_dir)

    # Build result list: only CLIs present in registry
    results = []
    for cli_id, reasons in evidence.items():
        t = tools_by_id.get(cli_id)
        if not t:
            continue
        check = _get_check(t)
        available = False
        ver = ""
        if check:
            available, ver = _run_check(check)
        results.append({
            "id": cli_id,
            "name": t.get("name", cli_id),
            "available": available,
            "ver": ver,
            "reasons": reasons,
            "check": check or "",
            "install": t.get("install", {}),
            "priority": t.get("priority", "optional"),
        })

    # Deduplicate (keep first occurrence, reasons already merged in evidence)
    seen = set()
    unique = []
    for r in results:
        if r["id"] not in seen:
            seen.add(r["id"])
            unique.append(r)
    results = unique

    if output_json:
        print(json.dumps(results))
        return

    # ── Human-readable output ──────────────────────────────────────────────────
    project_name = os.path.basename(os.path.abspath(project_dir))
    print(f"\n  {B}{C}Analyse du projet : {project_name}{NC}")
    print(f"  {D}{os.path.abspath(project_dir)}{NC}\n")

    installed = [r for r in results if r["available"]]
    missing   = [r for r in results if not r["available"]]

    if installed:
        print(f"  {B}{G}Installés{NC}  ({len(installed)})")
        for r in installed:
            reasons_short = r["reasons"][0]
            print(f"  {G}✓{NC}  {r['name']:<28} {D}{r['ver']:<20}  {reasons_short}{NC}")
        print()

    if missing:
        print(f"  {B}{Y}Manquants{NC}  ({len(missing)})")
        for r in missing:
            inst = r["install"]
            hint = inst.get("global") or inst.get("macos") or inst.get("note") or "—"
            hint_short = hint[:55] + ("…" if len(hint) > 55 else "")
            reasons_short = r["reasons"][0]
            print(f"  {Y}○{NC}  {r['name']:<28} {D}{hint_short:<56}  {reasons_short}{NC}")
        print()
        print(f"  {D}→ ./install.sh --install-deps {project_dir}  pour installer les manquants{NC}")
    else:
        print(f"  {G}{B}Tous les CLIs détectés sont installés.{NC}")

    print()


def _install_missing(registry_path, no_color, priorities=("essential", "recommended")):
    """
    Find missing tools and install them via their macos/global install command.
    Skips tools without an installable command (note-only or MCP-only).
    """
    c = _colors(no_color)
    G, Y, R, D, B, NC = c["G"], c["Y"], c["R"], c["D"], c["B"], c["NC"]

    missing = _find_missing_tools(registry_path, priorities)

    if not missing:
        print(f"\n  {G}{B}Tous les outils sont déjà installés.{NC}\n")
        return

    installable = [(t, cmd) for t, cmd in missing if cmd]
    manual      = [(t, cmd) for t, cmd in missing if not cmd]

    print(f"\n  {B}Outils manquants :{NC}  ({len(missing)} trouvés)\n")
    for t, cmd in installable:
        mark = f"{Y}○{NC}"
        print(f"  {mark}  {t.get('name', t['id']):<28}  {D}{cmd}{NC}")
    for t, _ in manual:
        install = t.get("install", {})
        note = install.get("note", "installation manuelle requise")
        print(f"  {D}—{NC}  {t.get('name', t['id']):<28}  {D}{note}{NC}")

    if not installable:
        print(f"\n  {D}Aucun outil installable automatiquement.{NC}\n")
        return

    print(f"\n  {D}→ {len(installable)} outil(s) seront installés via brew/npm.{NC}")
    try:
        confirm = input(f"\n  Continuer ? [o/N] ").strip().lower()
    except (EOFError, KeyboardInterrupt):
        print(f"\n  {Y}Annulé.{NC}\n")
        return
    if confirm not in ("o", "oui", "y", "yes"):
        print(f"\n  {Y}Annulé.{NC}\n")
        return

    print()
    failed = []
    for t, cmd in installable:
        name = t.get("name", t["id"])
        print(f"  {D}→ {cmd}{NC}")
        try:
            ret = subprocess.run(cmd, shell=True, timeout=300)
        except subprocess.TimeoutExpired:
            print(f"  {R}✗{NC}  {name} — timeout (5 min)\n")
            failed.append(name)
            continue
        if ret.returncode == 0:
            print(f"  {G}✓{NC}  {name} installé\n")
        else:
            print(f"  {R}✗{NC}  {name} — échec (code {ret.returncode})\n")
            failed.append(name)

    if failed:
        print(f"  {R}Échec :{NC} {', '.join(failed)}")
        print(f"  {D}Lancez les commandes manuellement ci-dessus.{NC}\n")
        sys.exit(1)
    else:
        print(f"  {G}{B}Installation terminée.{NC}\n")


def main():
    args = sys.argv[1:]

    script_dir = os.path.dirname(os.path.abspath(__file__))
    default_registry = os.path.join(script_dir, "cli-registry.json")

    registry_path = default_registry
    no_color_flag = False
    mode_missing = False
    mode_missing_json = False
    mode_analyze = False
    mode_impact = False
    mode_install = False
    install_all = False
    analyze_dir = None
    output_json = False

    i = 0
    while i < len(args):
        arg = args[i]
        if arg in ("--no-color", "--plain"):
            no_color_flag = True
        elif arg == "--missing-recommended":
            mode_missing = True
        elif arg == "--missing-json":
            mode_missing_json = True
        elif arg == "--impact":
            mode_impact = True
        elif arg == "--install":
            mode_install = True
        elif arg == "--install-all":
            mode_install = True
            install_all = True
        elif arg == "--analyze-deps":
            mode_analyze = True
            i += 1
            if i < len(args):
                analyze_dir = args[i]
        elif arg == "--json":
            output_json = True
        elif not arg.startswith("-"):
            registry_path = arg
        i += 1

    no_color = (
        no_color_flag
        or os.environ.get("NO_COLOR")
        or os.environ.get("TERM") == "dumb"
        or (not sys.stdout.isatty() and not mode_missing and not output_json)
    )

    c = _colors(no_color)
    G, Y, R, D, B, C, NC = c["G"], c["Y"], c["R"], c["D"], c["B"], c["C"], c["NC"]

    if not os.path.exists(registry_path):
        print(f"  {R}Error:{NC} registry not found: {registry_path}", file=sys.stderr)
        sys.exit(1)

    # ── Mode: --missing-json (machine-readable, used by install.sh TUI) ─────────
    if mode_missing_json:
        missing = _find_missing_tools(registry_path, ("essential", "required", "recommended"))
        result = []
        for t, cmd in missing:
            result.append({
                "id": t["id"],
                "name": t.get("name", t["id"]),
                "priority": t.get("priority", "optional"),
                "install_cmd": cmd or "",
                "note": t.get("install", {}).get("note", ""),
            })
        print(json.dumps(result))
        return

    # ── Mode: --impact [--analyze-deps DIR] ──────────────────────────────────
    if mode_impact:
        _impact_report(registry_path, no_color, project_dir=analyze_dir)
        return

    # ── Mode: --install / --install-all ──────────────────────────────────────
    if mode_install:
        priorities = ("essential", "required", "recommended", "optional") if install_all else ("essential", "required", "recommended")
        _install_missing(registry_path, no_color, priorities=priorities)
        return

    # ── Mode: --analyze-deps DIR ──────────────────────────────────────────────
    if mode_analyze:
        if not analyze_dir:
            print(f"  {R}Erreur:{NC} --analyze-deps requiert un répertoire", file=sys.stderr)
            sys.exit(1)
        _analyze_deps(analyze_dir, registry_path, no_color, output_json)
        return

    with open(registry_path) as f:
        data = json.load(f)

    tools = data.get("tools", [])

    # ── Mode: --missing-recommended ───────────────────────────────────────────
    if mode_missing:
        missing = _find_missing_tools(registry_path, ("essential", "required", "recommended"))

        if not missing:
            return

        print(f"\n  {Y}○  CLIs recommandés manquants :{NC}")
        for t, _ in missing:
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

    by_prio = {"essential": [], "recommended": [], "optional": [], "mcp-only": []}
    for t in tools:
        prio = t.get("priority", "optional")
        by_prio.setdefault(prio, []).append(t)

    for prio_key, label, color in [
        ("essential",    "Essentiels",   R),
        ("required",     "Requis (base ulk)", R),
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
                    ver = "non installé"
                    if hint:
                        ver = f"non installé  {D}→ {hint[:45]}{NC}"
                mark = f"{R}✗{NC}" if prio == "essential" else f"{Y}○{NC}"
                if prio == "essential":
                    essential_missing.append(name)

            print(f"  {mark}  {name:<28} {D}{ver}{NC}")

    print()
    color = G if ok_n == total_n else (R if essential_missing else Y)
    print(f"  {color}{B}{ok_n}/{total_n}{NC} outils disponibles")

    if essential_missing:
        print(f"\n  {R}✗  Essentiels manquants :{NC} {', '.join(essential_missing)}")
        print(f"  {D}  ulk ne peut pas fonctionner sans ces outils.{NC}")

    print()
    sys.exit(1 if essential_missing else 0)


if __name__ == "__main__":
    main()
