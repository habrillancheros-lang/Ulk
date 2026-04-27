#!/usr/bin/env bash
# accountability-report.sh — Rapport de l'audit trail Ulk (mutations Edit/Write/Bash/...)
# Usage : ./framework/tools/accountability-report.sh [--since YYYY-MM-DD] [--tool Edit] [--file <pattern>] [--json]
# Lit <cwd>/.ulk-reports/accountability.jsonl (écrit par tools/hooks/log-accountability.sh)
# Spec : framework/accountability/protocol.md

set -euo pipefail

LOG="${ULK_ACCOUNTABILITY_LOG:-$PWD/.ulk-reports/accountability.jsonl}"
SINCE=""
FILTER_TOOL=""
FILTER_FILE=""
OUTPUT="text"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --since) SINCE="$2"; shift 2 ;;
    --tool)  FILTER_TOOL="$2"; shift 2 ;;
    --file)  FILTER_FILE="$2"; shift 2 ;;
    --json)  OUTPUT="json"; shift ;;
    --log)   LOG="$2"; shift 2 ;;
    --help|-h)
      echo "Usage: ./framework/tools/accountability-report.sh [OPTIONS]"
      echo ""
      echo "  --since YYYY-MM-DD   Filtrer depuis une date"
      echo "  --tool <name>        Filtrer par outil (Edit|Write|Bash|MultiEdit|NotebookEdit)"
      echo "  --file <pattern>     Filtrer par chemin (substring match)"
      echo "  --log <path>         Chemin du journal (défaut: \$PWD/.ulk-reports/accountability.jsonl)"
      echo "  --json               Sortie JSON machine-readable"
      echo ""
      echo "Spec : framework/accountability/protocol.md"
      exit 0 ;;
    *) echo "Unknown option: $1" >&2; exit 1 ;;
  esac
done

if [ ! -f "$LOG" ]; then
  if [ "$OUTPUT" = "json" ]; then
    echo '{"status":"empty","reason":"no journal","log":"'"$LOG"'"}'
  else
    echo "Aucun audit trail — activer avec : ./install.sh --with-accountability"
    echo "Journal attendu : $LOG"
  fi
  exit 0
fi

if ! command -v python3 >/dev/null 2>&1; then
  echo "python3 requis pour générer le rapport" >&2
  exit 1
fi

python3 - "$LOG" "$SINCE" "$FILTER_TOOL" "$FILTER_FILE" "$OUTPUT" <<'PY'
import json, sys, collections, datetime

log_file, since_str, filter_tool, filter_file, output = sys.argv[1:6]

since = datetime.datetime.fromisoformat(since_str) if since_str else None

per_tool = collections.Counter()
per_target = collections.Counter()
total_bytes = 0
total = 0
last_per_tool = {}
samples = collections.defaultdict(list)
sessions = set()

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
        tool = entry.get("tool", "")
        target = entry.get("target") or "—"
        details = entry.get("details") or {}
        session = entry.get("session")

        if since:
            try:
                if datetime.datetime.fromisoformat(ts) < since:
                    continue
            except ValueError:
                pass
        if filter_tool and tool != filter_tool:
            continue
        if filter_file and filter_file not in (target or ""):
            continue

        total += 1
        per_tool[tool] += 1
        per_target[target] += 1
        b = details.get("bytes_changed")
        if isinstance(b, int):
            total_bytes += b
        last_per_tool[tool] = ts
        if session:
            sessions.add(session)
        if len(samples[tool]) < 3:
            head = details.get("command_head") or target
            samples[tool].append(f"{ts[:19]}  {head}")

if output == "json":
    print(json.dumps({
        "total": total,
        "per_tool": dict(per_tool),
        "top_targets": per_target.most_common(10),
        "total_bytes_changed": total_bytes,
        "sessions": len(sessions),
        "last_per_tool": last_per_tool,
        "filters": {
            "since": since_str or None,
            "tool": filter_tool or None,
            "file": filter_file or None,
        },
    }, indent=2))
    sys.exit(0)

if total == 0:
    print("Aucune entrée" + (f" depuis {since_str}" if since_str else "") + ".")
    sys.exit(0)

filters_repr = []
if since_str: filters_repr.append(f"depuis {since_str}")
if filter_tool: filters_repr.append(f"tool={filter_tool}")
if filter_file: filters_repr.append(f"file~{filter_file}")
period = " (" + " · ".join(filters_repr) + ")" if filters_repr else ""

print(f"\nACCOUNTABILITY REPORT{period}")
print("═" * 60)
print(f"  Total mutations : {total}")
print(f"  Sessions        : {len(sessions)}")
print(f"  Bytes changed   : ~{total_bytes:,}")
print()
print(f"  {'Tool':<14} {'Count':>7}   {'Last':>20}")
print("  " + "─" * 50)
for tool, n in per_tool.most_common():
    last = last_per_tool.get(tool, "")[:19]
    print(f"  {tool:<14} {n:>7}   {last:>20}")
print()
print(f"  Top 10 targets")
print("  " + "─" * 50)
for tgt, n in per_target.most_common(10):
    short = tgt if len(tgt) <= 50 else "…" + tgt[-49:]
    print(f"  {n:>4}  {short}")
print()
if filter_tool and filter_tool in samples:
    print(f"  Exemples {filter_tool} :")
    for ex in samples[filter_tool]:
        print(f"    {ex}")
    print()
PY
