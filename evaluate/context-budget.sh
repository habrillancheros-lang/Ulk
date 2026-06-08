#!/usr/bin/env bash
# evaluate/context-budget.sh — mesure le budget tokens de CLAUDE.md vs baseline
#
# Usage:
#   ./evaluate/context-budget.sh                  # rapport seul
#   ./evaluate/context-budget.sh --fail-over 3500 # exit 1 si tokens > 3500
#
# Exemple d'intégration Coolify / hook pre-push :
#   ./evaluate/context-budget.sh --fail-over 3600

set -euo pipefail

BASELINE_TOKENS=4005
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CLAUDE_MD="$SCRIPT_DIR/../CLAUDE.md"

if [ ! -f "$CLAUDE_MD" ]; then
  echo "error: CLAUDE.md not found at $CLAUDE_MD" >&2
  exit 1
fi

TOKENS=$(python3 -c "
import math, sys
text = open(sys.argv[1]).read()
print(math.ceil(len(text) / 4))
" "$CLAUDE_MD")

GAIN_PCT=$(python3 -c "print(round((1 - $TOKENS / $BASELINE_TOKENS) * 100, 1))")

echo "CLAUDE.md token budget"
echo "  baseline : $BASELINE_TOKENS tok  (2026-06-01)"
echo "  actuel   : $TOKENS tok"
echo "  gain     : −${GAIN_PCT}%"

# Parse --fail-over N
MAX_TOKENS=0
for arg in "$@"; do
  case "$arg" in
    --fail-over=*) MAX_TOKENS="${arg#*=}" ;;
    --fail-over)   shift; MAX_TOKENS="${1:-0}" ;;
  esac
done

if [ "$MAX_TOKENS" -gt 0 ] 2>/dev/null && [ "$TOKENS" -gt "$MAX_TOKENS" ]; then
  echo "  FAIL: $TOKENS tokens > budget $MAX_TOKENS" >&2
  exit 1
fi
