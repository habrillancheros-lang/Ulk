#!/usr/bin/env bash
# accountability-report.sh — Rapport de l'audit trail Ulk (mutations Edit/Write/Bash/...)
# Usage : ./framework/tools/accountability-report.sh [--since YYYY-MM-DD] [--tool Edit] [--file <pattern>] [--json]
# Lit <cwd>/.ulk-reports/accountability.jsonl (écrit par tools/hooks/log-accountability.sh)
# Spec : framework/accountability/protocol.md

set -euo pipefail

LOG="${ULK_ACCOUNTABILITY_LOG:-$PWD/.ulk-reports/accountability.jsonl}"
READ_LOG="${ULK_READ_COVERAGE_LOG:-$PWD/.ulk-reports/read-coverage.jsonl}"
SINCE=""
FILTER_TOOL=""
FILTER_FILE=""
OUTPUT="text"
MODE="mutations"
BY_AGENT=""
SHOW_COST=""

while [[ $# -gt 0 ]]; do
  case "$1" in
    --since) SINCE="$2"; shift 2 ;;
    --tool)  FILTER_TOOL="$2"; shift 2 ;;
    --file)  FILTER_FILE="$2"; shift 2 ;;
    --json)  OUTPUT="json"; shift ;;
    --log)   LOG="$2"; shift 2 ;;
    --read-coverage) MODE="read-coverage"; shift ;;
    --by-agent) BY_AGENT="1"; shift ;;
    --cost)     SHOW_COST="1"; shift ;;
    --help|-h)
      echo "Usage: ./framework/tools/accountability-report.sh [OPTIONS]"
      echo ""
      echo "  --since YYYY-MM-DD   Filtrer depuis une date"
      echo "  --tool <name>        Filtrer par outil (Edit|Write|Bash|MultiEdit|NotebookEdit)"
      echo "  --file <pattern>     Filtrer par chemin (substring match)"
      echo "  --log <path>         Chemin du journal (défaut: \$PWD/.ulk-reports/accountability.jsonl)"
      echo "  --json               Sortie JSON machine-readable"
      echo "  --read-coverage      Rapport ratio doc loadable / doc lue (lit read-coverage.jsonl)"
      echo "  --by-agent           Grouper les mutations par agent (attribution v1.1)"
      echo "  --cost               Afficher le coût estimé par agent (1 tok ≈ 4 bytes, \$1.25/MTok cache write)"
      echo ""
      echo "Spec : framework/accountability/protocol.md"
      exit 0 ;;
    *) echo "Unknown option: $1" >&2; exit 1 ;;
  esac
done

# --- Read coverage mode (separate report, separate log) ---
if [ "$MODE" = "read-coverage" ]; then
  if [ ! -f "$READ_LOG" ]; then
    if [ "$OUTPUT" = "json" ]; then
      echo '{"status":"empty","reason":"no read-coverage journal","log":"'"$READ_LOG"'"}'
    else
      echo "Aucun journal read-coverage — activer avec : ./install.sh --with-accountability (puis recharger Claude Code)"
      echo "Journal attendu : $READ_LOG"
    fi
    exit 0
  fi
  if ! command -v python3 >/dev/null 2>&1; then
    echo "python3 requis pour générer le rapport" >&2
    exit 1
  fi
  python3 - "$READ_LOG" "$SINCE" "$FILTER_FILE" "$OUTPUT" <<'PYREAD'
import json, sys, collections, datetime

log_file, since_str, filter_file, output = sys.argv[1:5]
since = datetime.datetime.fromisoformat(since_str) if since_str else None

# Average bytes per line used as heuristic when offset/limit provided without full size info.
# Reads default to 2000 lines; a typical line is ~50-80 bytes for code, ~80-120 for prose.
AVG_LINE_BYTES = 70

per_file = collections.defaultdict(lambda: {"reads": 0, "size_bytes": 0, "bytes_loaded_est": 0, "full_reads": 0, "partial_reads": 0})
total_reads = 0
total_size = 0
total_loaded_est = 0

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
        if since:
            try:
                if datetime.datetime.fromisoformat(ts) < since:
                    continue
            except ValueError:
                pass
        target = entry.get("target") or ""
        if filter_file and filter_file not in target:
            continue
        details = entry.get("details") or {}
        size_b = details.get("size_bytes")
        offset = details.get("offset")
        limit = details.get("limit")

        if size_b is None:
            continue

        # Estimate bytes loaded: full read if no offset/limit, else min(limit*avg, size - offset_bytes_est)
        if offset is None and limit is None:
            loaded = size_b
            per_file[target]["full_reads"] += 1
        else:
            offset_lines = offset or 0
            limit_lines = limit or 2000
            offset_b = min(offset_lines * AVG_LINE_BYTES, size_b)
            remaining = max(size_b - offset_b, 0)
            loaded = min(limit_lines * AVG_LINE_BYTES, remaining)
            per_file[target]["partial_reads"] += 1

        per_file[target]["reads"] += 1
        # Keep the latest size we observed (file may have grown between reads)
        per_file[target]["size_bytes"] = max(per_file[target]["size_bytes"], size_b)
        per_file[target]["bytes_loaded_est"] += loaded
        total_reads += 1
        total_size += size_b
        total_loaded_est += loaded

if output == "json":
    files_payload = []
    for path, agg in sorted(per_file.items(), key=lambda kv: -kv[1]["bytes_loaded_est"]):
        ratio = (agg["bytes_loaded_est"] / agg["size_bytes"]) if agg["size_bytes"] else 0.0
        files_payload.append({
            "path": path,
            "reads": agg["reads"],
            "full_reads": agg["full_reads"],
            "partial_reads": agg["partial_reads"],
            "size_bytes": agg["size_bytes"],
            "bytes_loaded_est": agg["bytes_loaded_est"],
            "coverage_ratio": round(ratio, 3),
        })
    global_ratio = (total_loaded_est / total_size) if total_size else 0.0
    print(json.dumps({
        "total_reads": total_reads,
        "total_size_bytes": total_size,
        "total_bytes_loaded_est": total_loaded_est,
        "global_coverage_ratio": round(global_ratio, 3),
        "per_file": files_payload,
        "filters": {"since": since_str or None, "file": filter_file or None},
        "heuristic": {"avg_line_bytes": AVG_LINE_BYTES, "note": "bytes_loaded_est is an approximation based on line count × AVG_LINE_BYTES for partial reads"},
    }, indent=2))
    sys.exit(0)

if total_reads == 0:
    print("Aucune lecture enregistrée" + (f" depuis {since_str}" if since_str else "") + ".")
    sys.exit(0)

global_ratio = (total_loaded_est / total_size) if total_size else 0.0
print(f"\nREAD COVERAGE REPORT")
print("═" * 70)
print(f"  Total reads             : {total_reads}")
print(f"  Unique files            : {len(per_file)}")
print(f"  Cumulative file size    : ~{total_size:,} bytes")
print(f"  Cumulative bytes loaded : ~{total_loaded_est:,} bytes (estimate)")
print(f"  Global coverage ratio   : {global_ratio:.1%}")
print(f"  Heuristic               : partial reads estimated at {AVG_LINE_BYTES} bytes/line")
print()
print(f"  Top files by bytes loaded")
print("  " + "─" * 66)
print(f"  {'Reads':>5} {'Cov':>6}  {'Size':>10}  Path")
top = sorted(per_file.items(), key=lambda kv: -kv[1]["bytes_loaded_est"])[:15]
for path, agg in top:
    ratio = (agg["bytes_loaded_est"] / agg["size_bytes"]) if agg["size_bytes"] else 0.0
    short = path if len(path) <= 45 else "…" + path[-44:]
    print(f"  {agg['reads']:>5} {ratio:>6.1%}  {agg['size_bytes']:>10,}  {short}")
print()
print("  Lecture : un ratio > 100% = relectures multiples. Un ratio < 20% sur un gros fichier")
print("  = candidat à /symbols (LSP) ou à un Read ciblé avec offset/limit.")
PYREAD
  exit 0
fi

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

python3 - "$LOG" "$SINCE" "$FILTER_TOOL" "$FILTER_FILE" "$OUTPUT" "$BY_AGENT" "$SHOW_COST" <<'PY'
import json, sys, collections, datetime

log_file, since_str, filter_tool, filter_file, output, by_agent, show_cost = sys.argv[1:8]
by_agent = by_agent == "1"
show_cost = show_cost == "1"
# Cache write rate: $1.25 / 1M tokens (Sonnet approximation — conservative floor)
COST_PER_MTOKEN = 1.25

since = datetime.datetime.fromisoformat(since_str) if since_str else None

per_tool = collections.Counter()
per_target = collections.Counter()
total_bytes = 0
total_tokens = 0
total = 0
last_per_tool = {}
samples = collections.defaultdict(list)
sessions = set()
per_agent = collections.defaultdict(lambda: {"mutations": 0, "bytes": 0, "tokens": 0})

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
        agent = entry.get("agent") or "unknown"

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
        tok = entry.get("token_estimate")
        if isinstance(b, int):
            total_bytes += b
        if isinstance(tok, (int, float)):
            total_tokens += tok
        last_per_tool[tool] = ts
        if session:
            sessions.add(session)
        if len(samples[tool]) < 3:
            head = details.get("command_head") or target
            samples[tool].append(f"{ts[:19]}  {head}")
        per_agent[agent]["mutations"] += 1
        per_agent[agent]["bytes"] += b if isinstance(b, int) else 0
        per_agent[agent]["tokens"] += tok if isinstance(tok, (int, float)) else 0

agent_rows = sorted(per_agent.items(), key=lambda kv: -kv[1]["tokens"])

if output == "json":
    agent_payload = []
    for ag, agg in agent_rows:
        cost_usd = (agg["tokens"] / 1_000_000) * COST_PER_MTOKEN
        agent_payload.append({
            "agent": ag,
            "mutations": agg["mutations"],
            "bytes_changed": agg["bytes"],
            "token_estimate": round(agg["tokens"]),
            "cost_usd_estimate": round(cost_usd, 6),
        })
    print(json.dumps({
        "total": total,
        "per_tool": dict(per_tool),
        "top_targets": per_target.most_common(10),
        "total_bytes_changed": total_bytes,
        "total_token_estimate": round(total_tokens),
        "sessions": len(sessions),
        "last_per_tool": last_per_tool,
        "by_agent": agent_payload,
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
print(f"  Token estimate  : ~{round(total_tokens):,}")
print()

if by_agent:
    cost_col = show_cost
    header = f"  {'Agent':<22} {'Mutations':>9} {'Tokens':>10}"
    if cost_col:
        header += f"  {'Cost (USD)':>12}"
    print(f"  By agent (sorted by token estimate)")
    print("  " + "─" * (50 + (14 if cost_col else 0)))
    print(header)
    print("  " + "─" * (50 + (14 if cost_col else 0)))
    for ag, agg in agent_rows:
        cost_usd = (agg["tokens"] / 1_000_000) * COST_PER_MTOKEN
        ag_short = ag if len(ag) <= 22 else ag[:21] + "…"
        line = f"  {ag_short:<22} {agg['mutations']:>9} {round(agg['tokens']):>10,}"
        if cost_col:
            line += f"  ${cost_usd:>11.6f}"
        print(line)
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
