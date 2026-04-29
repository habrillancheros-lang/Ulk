#!/usr/bin/env bash
# refusal-report.sh — Read and filter .ulk-reports/refusal-log.jsonl (ULK-241)
# Usage: ./framework/tools/refusal-report.sh [--agent NAME] [--since YYYY-MM-DD] [--blocked] [--bypassed]

LOG=".ulk-reports/refusal-log.jsonl"
FILTER_AGENT="" FILTER_SINCE="" FILTER_ACTION=""

while [[ $# -gt 0 ]]; do
  case "$1" in
    --agent)   FILTER_AGENT="$2"; shift 2 ;;
    --since)   FILTER_SINCE="$2"; shift 2 ;;
    --blocked) FILTER_ACTION="blocked"; shift ;;
    --bypassed) FILTER_ACTION="bypassed"; shift ;;
    *) shift ;;
  esac
done

if [[ ! -f "$LOG" ]]; then
  echo "No refusal log found at $LOG"
  exit 0
fi

python3 - <<PY
import json, sys
from pathlib import Path

log = Path("$LOG")
filter_agent = "$FILTER_AGENT"
filter_since = "$FILTER_SINCE"
filter_action = "$FILTER_ACTION"

entries = []
for line in log.read_text().splitlines():
    line = line.strip()
    if not line:
        continue
    try:
        e = json.loads(line)
    except Exception:
        continue
    if filter_agent and e.get("agent") != filter_agent:
        continue
    if filter_since and e.get("ts", "") < filter_since:
        continue
    if filter_action and e.get("action") != filter_action:
        continue
    entries.append(e)

if not entries:
    print("No entries match the filters.")
    sys.exit(0)

print(f"{'Timestamp':<22} {'Agent':<16} {'Tool':<10} {'Pattern':<30} {'Mode':<8} {'Action':<10}")
print("-" * 100)
for e in entries:
    print(f"{e.get('ts',''):<22} {e.get('agent',''):<16} {e.get('tool',''):<10} "
          f"{e.get('pattern',''):<30} {e.get('mode',''):<8} {e.get('action',''):<10}"
          + (f"  [{e.get('reason','')}]" if e.get('reason') else ""))

print(f"\nTotal: {len(entries)} entries")
blocked = sum(1 for e in entries if e.get('action') == 'blocked')
bypassed = sum(1 for e in entries if e.get('action') == 'bypassed')
allowed = sum(1 for e in entries if e.get('action') == 'allowed')
print(f"  blocked={blocked}  bypassed={bypassed}  allowed(log-mode)={allowed}")
PY
