#!/usr/bin/env bash
# cli-report.sh — Rapport d'usage des CLIs trackés par le hook cli-telemetry
# Usage : ./tools/cli-report.sh [--since YYYY-MM-DD] [--cli gh]
# Lit ~/.claude/cli-usage.jsonl (écrit par tools/hooks/log-cli-usage.sh)

set -euo pipefail

LOG="$HOME/.claude/cli-usage.jsonl"
SINCE=""
FILTER_CLI=""

# Tokens économisés estimés par appel CLI (vs chargement MCP équivalent)
# Basé sur coût tool-call MCP ≈ 1500 tokens/appel (schema déjà chargé)
declare -A SAVINGS
SAVINGS[gh]=1500
SAVINGS[vercel]=1500
SAVINGS[neonctl]=1500
SAVINGS[apfel]=400
SAVINGS[rtk]=200
SAVINGS[stripe]=1500
SAVINGS[fly]=1500
SAVINGS[wrangler]=1500
SAVINGS[supabase]=1500
SAVINGS[gws]=800
SAVINGS[default]=800

while [[ $# -gt 0 ]]; do
  case "$1" in
    --since) SINCE="$2"; shift 2 ;;
    --cli)   FILTER_CLI="$2"; shift 2 ;;
    --help|-h)
      echo "Usage: ./tools/cli-report.sh [--since YYYY-MM-DD] [--cli <name>]"
      exit 0 ;;
    *) echo "Unknown option: $1" >&2; exit 1 ;;
  esac
done

if [ ! -f "$LOG" ]; then
  echo "Aucune donnée de télémétrie — activer avec : ./install.sh --with-cli-telemetry"
  exit 0
fi

if ! command -v python3 >/dev/null 2>&1; then
  echo "python3 requis pour générer le rapport" >&2
  exit 1
fi

python3 - "$LOG" "$SINCE" "$FILTER_CLI" <<'PY'
import json, sys, collections, datetime

log_file, since_str, filter_cli = sys.argv[1], sys.argv[2], sys.argv[3]

savings_map = {
    "gh": 1500, "vercel": 1500, "neonctl": 1500, "apfel": 400,
    "rtk": 200, "stripe": 1500, "fly": 1500, "wrangler": 1500,
    "supabase": 1500, "gws": 800,
}

since = datetime.datetime.fromisoformat(since_str) if since_str else None
counts = collections.Counter()
examples = collections.defaultdict(list)

with open(log_file) as f:
    for line in f:
        line = line.strip()
        if not line:
            continue
        try:
            entry = json.loads(line)
        except json.JSONDecodeError:
            continue
        ts = entry.get("ts", "")
        cli = entry.get("cli", "")
        cmd = entry.get("cmd", "")
        if since:
            try:
                entry_dt = datetime.datetime.fromisoformat(ts)
                if entry_dt < since:
                    continue
            except ValueError:
                pass
        if filter_cli and cli != filter_cli:
            continue
        counts[cli] += 1
        if len(examples[cli]) < 3:
            examples[cli].append(cmd[:60])

if not counts:
    print("Aucune donnée" + (f" depuis {since_str}" if since_str else "") + ".")
    sys.exit(0)

total_calls = sum(counts.values())
total_saved = sum(counts[c] * savings_map.get(c, 800) for c in counts)

period = f" (depuis {since_str})" if since_str else ""
print(f"\nCLI USAGE REPORT{period}")
print("═" * 50)
print(f"{'CLI':<12} {'Appels':>7}  {'Tokens estimés':>16}")
print("─" * 50)
for cli, n in counts.most_common():
    saved = n * savings_map.get(cli, 800)
    print(f"{cli:<12} {n:>7}    ~{saved:>12,}")
print("─" * 50)
print(f"{'Total':<12} {total_calls:>7}    ~{total_saved:>12,}")
print()
if filter_cli and filter_cli in examples:
    print(f"Exemples {filter_cli}:")
    for ex in examples[filter_cli]:
        print(f"  {ex}")
    print()
PY
