#!/usr/bin/env bash
# ledger.sh — journal d'audit des dispatches de sous-agents (fluado-style auditability).
# Append une ligne JSONL par sous-agent dispatché vers <repo>/.ulk-reports/subagents.jsonl.
# Coût token contrôleur : 0 (fichier local, n'invoque pas le LLM).
# Voir framework/agents/_shared/subagent-ledger-protocol.md
#
# Usage :
#   ledger.sh --agent <name> --status <done|blocked|partial> \
#             [--model <haiku|sonnet|opus>] [--slug <s>] [--dispatcher <name>] \
#             [--tests "<résumé>"] [--report <path>] [--tokens <N>] [--commits "<sha sha>"]
#
# Champs minimaux : --agent, --status. Le reste enrichit la piste d'audit.
# --dispatcher défaut : $ULK_CURRENT_AGENT, sinon "unknown".
set -euo pipefail

AGENT=""
STATUS=""
MODEL=""
SLUG=""
DISPATCHER=""
TESTS=""
REPORT=""
TOKENS=""
COMMITS=""

while [[ $# -gt 0 ]]; do
  case "$1" in
    --agent)      AGENT="$2"; shift 2 ;;
    --status)     STATUS="$2"; shift 2 ;;
    --model)      MODEL="$2"; shift 2 ;;
    --slug)       SLUG="$2"; shift 2 ;;
    --dispatcher) DISPATCHER="$2"; shift 2 ;;
    --tests)      TESTS="$2"; shift 2 ;;
    --report)     REPORT="$2"; shift 2 ;;
    --tokens)     TOKENS="$2"; shift 2 ;;
    --commits)    COMMITS="$2"; shift 2 ;;
    --help|-h)
      sed -n '2,18p' "$0" | sed 's/^# \{0,1\}//'
      exit 0 ;;
    *) echo "ledger.sh: option inconnue: $1" >&2; exit 1 ;;
  esac
done

if [ -z "$AGENT" ] || [ -z "$STATUS" ]; then
  echo "ledger.sh: --agent et --status sont requis (voir --help)" >&2
  exit 1
fi

case "$STATUS" in
  done|blocked|partial) ;;
  *) echo "ledger.sh: --status doit être done|blocked|partial (reçu: $STATUS)" >&2; exit 1 ;;
esac

if [ -n "$MODEL" ]; then
  case "$MODEL" in
    haiku|sonnet|opus) ;;
    *) echo "ledger.sh: attention — modèle non standard '$MODEL' (attendu haiku|sonnet|opus)" >&2 ;;
  esac
fi

[ -n "$DISPATCHER" ] || DISPATCHER="${ULK_CURRENT_AGENT:-unknown}"

# Résolution worktree-safe (cf. worktree-protocol.md) — le ledger vit dans le repo principal.
MAIN_REPO=$(cd "$(git rev-parse --git-common-dir 2>/dev/null)/.." && pwd) 2>/dev/null || MAIN_REPO=$(pwd)
REPORTS="$MAIN_REPO/.ulk-reports"
mkdir -p "$REPORTS"
LOG="$REPORTS/subagents.jsonl"

if ! command -v python3 >/dev/null 2>&1; then
  echo "ledger.sh: python3 requis pour un encodage JSON sûr" >&2
  exit 1
fi

export L_AGENT="$AGENT" L_STATUS="$STATUS" L_MODEL="$MODEL" L_SLUG="$SLUG" \
       L_DISPATCHER="$DISPATCHER" L_TESTS="$TESTS" L_REPORT="$REPORT" \
       L_TOKENS="$TOKENS" L_COMMITS="$COMMITS" \
       L_SESSION="${ULK_SESSION_ID:-}" L_LOG="$LOG"

python3 - <<'PY'
import json, os, datetime

def opt(name):
    v = os.environ.get(name, "")
    return v if v != "" else None

tokens = opt("L_TOKENS")
if tokens is not None:
    try:
        tokens = int(tokens)
    except ValueError:
        tokens = None

commits = opt("L_COMMITS")
commits = commits.split() if commits else []

record = {
    "ts": datetime.datetime.now().isoformat(timespec="seconds"),
    "kind": "subagent",
    "dispatcher": os.environ["L_DISPATCHER"],
    "agent": os.environ["L_AGENT"],
    "model": opt("L_MODEL"),
    "slug": opt("L_SLUG"),
    "status": os.environ["L_STATUS"],
    "tests": opt("L_TESTS"),
    "report": opt("L_REPORT"),
    "commits": commits,
    "token_estimate": tokens,
    "session": opt("L_SESSION"),
}

with open(os.environ["L_LOG"], "a", encoding="utf-8") as f:
    f.write(json.dumps(record, ensure_ascii=False) + "\n")
PY

printf '%s\n' "$LOG"
