#!/usr/bin/env bash
# ledger-report.sh — Rapport du journal d'audit des sous-agents.
# Lit <repo>/.ulk-reports/subagents.jsonl (écrit par ledger.sh).
# Usage : ledger-report.sh [--since YYYY-MM-DD] [--agent <name>] [--status <s>] [--model <m>] [--cost] [--json]
# Voir framework/agents/_shared/subagent-ledger-protocol.md
set -euo pipefail

MAIN_REPO=$(cd "$(git rev-parse --git-common-dir 2>/dev/null)/.." && pwd) 2>/dev/null || MAIN_REPO=$(pwd)
LOG="${ULK_SUBAGENT_LEDGER:-$MAIN_REPO/.ulk-reports/subagents.jsonl}"
SINCE=""
F_AGENT=""
F_STATUS=""
F_MODEL=""
OUTPUT="text"
SHOW_COST=""

while [[ $# -gt 0 ]]; do
  case "$1" in
    --since)  SINCE="$2"; shift 2 ;;
    --agent)  F_AGENT="$2"; shift 2 ;;
    --status) F_STATUS="$2"; shift 2 ;;
    --model)  F_MODEL="$2"; shift 2 ;;
    --log)    LOG="$2"; shift 2 ;;
    --cost)   SHOW_COST="1"; shift ;;
    --json)   OUTPUT="json"; shift ;;
    --help|-h)
      echo "Usage: ledger-report.sh [OPTIONS]"
      echo "  --since YYYY-MM-DD   Filtrer depuis une date"
      echo "  --agent <name>       Filtrer par sous-agent"
      echo "  --status <s>         Filtrer par status (done|blocked|partial)"
      echo "  --model <m>          Filtrer par modèle (haiku|sonnet|opus)"
      echo "  --cost               Afficher le coût estimé (token_estimate)"
      echo "  --json               Sortie JSON machine-readable"
      echo "  --log <path>         Chemin du journal (défaut: .ulk-reports/subagents.jsonl)"
      exit 0 ;;
    *) echo "Unknown option: $1" >&2; exit 1 ;;
  esac
done

if [ ! -f "$LOG" ]; then
  if [ "$OUTPUT" = "json" ]; then
    echo '{"status":"empty","reason":"no ledger","log":"'"$LOG"'"}'
  else
    echo "Aucun journal de sous-agents — les contrôleurs l'alimentent via ledger.sh."
    echo "Journal attendu : $LOG"
  fi
  exit 0
fi

if ! command -v python3 >/dev/null 2>&1; then
  echo "python3 requis pour générer le rapport" >&2
  exit 1
fi

python3 - "$LOG" "$SINCE" "$F_AGENT" "$F_STATUS" "$F_MODEL" "$OUTPUT" "$SHOW_COST" <<'PY'
import json, sys, collections, datetime

log_file, since_str, f_agent, f_status, f_model, output, show_cost = sys.argv[1:8]
show_cost = show_cost == "1"
since = datetime.datetime.fromisoformat(since_str) if since_str else None
# Coût cache-write conservateur (Sonnet) : $1.25 / 1M tokens
COST_PER_MTOKEN = 1.25

total = 0
per_agent = collections.defaultdict(lambda: {"runs": 0, "tokens": 0, "done": 0, "blocked": 0, "partial": 0})
per_model = collections.Counter()
per_status = collections.Counter()
per_dispatcher = collections.Counter()
total_tokens = 0
last_per_agent = {}

with open(log_file, encoding="utf-8") as f:
    for line in f:
        line = line.strip()
        if not line:
            continue
        try:
            e = json.loads(line)
        except json.JSONDecodeError:
            continue
        ts = e.get("ts", "")
        if since:
            try:
                if datetime.datetime.fromisoformat(ts) < since:
                    continue
            except ValueError:
                pass
        agent = e.get("agent") or "unknown"
        status = e.get("status") or "unknown"
        model = e.get("model") or "—"
        if f_agent and agent != f_agent:
            continue
        if f_status and status != f_status:
            continue
        if f_model and model != f_model:
            continue

        total += 1
        tok = e.get("token_estimate")
        tok = tok if isinstance(tok, (int, float)) else 0
        total_tokens += tok
        per_agent[agent]["runs"] += 1
        per_agent[agent]["tokens"] += tok
        if status in ("done", "blocked", "partial"):
            per_agent[agent][status] += 1
        per_model[model] += 1
        per_status[status] += 1
        per_dispatcher[e.get("dispatcher") or "unknown"] += 1
        last_per_agent[agent] = ts

agent_rows = sorted(per_agent.items(), key=lambda kv: -kv[1]["runs"])

if output == "json":
    print(json.dumps({
        "total": total,
        "total_token_estimate": round(total_tokens),
        "by_agent": [
            {"agent": a, "runs": v["runs"], "token_estimate": round(v["tokens"]),
             "done": v["done"], "blocked": v["blocked"], "partial": v["partial"],
             "cost_usd_estimate": round(v["tokens"] / 1_000_000 * COST_PER_MTOKEN, 6)}
            for a, v in agent_rows
        ],
        "by_model": dict(per_model),
        "by_status": dict(per_status),
        "by_dispatcher": dict(per_dispatcher),
        "filters": {"since": since_str or None, "agent": f_agent or None,
                    "status": f_status or None, "model": f_model or None},
    }, indent=2))
    sys.exit(0)

if total == 0:
    print("Aucun dispatch de sous-agent enregistré" + (f" depuis {since_str}" if since_str else "") + ".")
    sys.exit(0)

filters = []
if since_str: filters.append(f"depuis {since_str}")
if f_agent:   filters.append(f"agent={f_agent}")
if f_status:  filters.append(f"status={f_status}")
if f_model:   filters.append(f"model={f_model}")
period = " (" + " · ".join(filters) + ")" if filters else ""

print(f"\nSUBAGENT LEDGER{period}")
print("═" * 64)
print(f"  Total dispatches : {total}")
print(f"  Token estimate   : ~{round(total_tokens):,}")
print(f"  Status           : " + " · ".join(f"{k}={v}" for k, v in per_status.most_common()))
print(f"  Models           : " + " · ".join(f"{k}={v}" for k, v in per_model.most_common()))
print()

header = f"  {'Agent':<22} {'Runs':>5} {'OK':>4} {'Blk':>4} {'Part':>4} {'Tokens':>9}"
if show_cost:
    header += f"  {'Cost(USD)':>11}"
print("  By agent (sorted by runs)")
print("  " + "─" * (len(header) - 2))
print(header)
print("  " + "─" * (len(header) - 2))
for a, v in agent_rows:
    a_short = a if len(a) <= 22 else a[:21] + "…"
    line = f"  {a_short:<22} {v['runs']:>5} {v['done']:>4} {v['blocked']:>4} {v['partial']:>4} {round(v['tokens']):>9,}"
    if show_cost:
        line += f"  ${v['tokens'] / 1_000_000 * COST_PER_MTOKEN:>10.6f}"
    print(line)
print()
print("  Dispatchers : " + " · ".join(f"{k}({v})" for k, v in per_dispatcher.most_common()))
print()
PY
