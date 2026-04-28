#!/usr/bin/env bash
# mcp-budget-check.sh — ULK-CM1
#
# Mesure et cap la sortie d'une commande verbeuse (typiquement un appel MCP
# ou CLI tiers) selon le manifest context-budget de l'agent appelant.
#
# Usage:
#   mcp-budget-check.sh --threshold 4000 --strategy truncate -- <command...>
#   mcp-budget-check.sh --threshold 4000 --strategy summarize -- gh pr list
#   echo "..." | mcp-budget-check.sh --threshold 4000 --strategy truncate
#
# Strategies:
#   truncate   — garde les N premiers tokens (≈4 chars/token), ajoute marker
#   summarize  — délègue à apfel/ollama si dispo, sinon truncate (fallback)
#   paginate   — affiche un warning et la sortie complète (l'agent doit re-call)
#   none       — passthrough complet (à éviter)
#
# Exit codes:
#   0   = ok (sortie capée ou non)
#   1   = bad usage
#   2   = command failed (preserve original exit)

set -euo pipefail

THRESHOLD=4000
STRATEGY="truncate"
CMD=()

# ─── Parse args ───────────────────────────────────────────────────────────────

while [[ $# -gt 0 ]]; do
  case "$1" in
    --threshold) THRESHOLD="$2"; shift 2 ;;
    --strategy)  STRATEGY="$2";  shift 2 ;;
    --) shift; CMD=("$@"); break ;;
    -h|--help)
      sed -n '2,30p' "$0" | sed 's/^# \{0,1\}//'
      exit 0
      ;;
    *)
      echo "Unknown arg: $1" >&2
      exit 1
      ;;
  esac
done

# ─── Capture input ────────────────────────────────────────────────────────────

if [[ ${#CMD[@]} -gt 0 ]]; then
  RAW="$("${CMD[@]}" 2>&1)" || RC=$?
  RC=${RC:-0}
else
  RAW="$(cat)"
  RC=0
fi

# ─── Token estimation (4 chars ≈ 1 token, approximation) ──────────────────────

CHARS=$(printf '%s' "$RAW" | wc -c)
EST_TOKENS=$(( CHARS / 4 ))

# ─── Within budget : passthrough ──────────────────────────────────────────────

if [[ $EST_TOKENS -le $THRESHOLD ]]; then
  printf '%s\n' "$RAW"
  exit "$RC"
fi

# ─── Over budget : apply strategy ─────────────────────────────────────────────

CHARS_BUDGET=$(( THRESHOLD * 4 ))

case "$STRATEGY" in
  none)
    printf '%s\n' "$RAW"
    ;;

  truncate)
    printf '%s' "$RAW" | head -c "$CHARS_BUDGET"
    printf '\n\n[…tronqué — %s tokens estimés sur %s, budget %s]\n' \
      "$EST_TOKENS" "$EST_TOKENS" "$THRESHOLD" >&2
    ;;

  paginate)
    printf '%s\n' "$RAW"
    printf '\n[⚠ %s tokens estimés > budget %s — penser à paginer le prochain appel]\n' \
      "$EST_TOKENS" "$THRESHOLD" >&2
    ;;

  summarize)
    if command -v apfel >/dev/null 2>&1; then
      printf '%s' "$RAW" | apfel -q "Résume cette sortie en gardant les éléments structurels (nombres, noms, statuts) et en supprimant le bruit. Réponds en français, max ${THRESHOLD} tokens." 2>/dev/null || {
        printf '%s' "$RAW" | head -c "$CHARS_BUDGET"
        printf '\n\n[…tronqué — apfel a échoué, fallback truncate]\n' >&2
      }
    elif command -v ollama >/dev/null 2>&1 && ollama list 2>/dev/null | grep -q "gemma3:1b"; then
      printf '%s' "$RAW" | ollama run gemma3:1b "Résume en gardant les éléments clés (chiffres, noms, statuts), max ${THRESHOLD} tokens, en français." 2>/dev/null || {
        printf '%s' "$RAW" | head -c "$CHARS_BUDGET"
        printf '\n\n[…tronqué — ollama a échoué, fallback truncate]\n' >&2
      }
    else
      printf '%s' "$RAW" | head -c "$CHARS_BUDGET"
      printf '\n\n[…tronqué — aucun LLM local pour summarize, fallback truncate (%s/%s tokens)]\n' \
        "$EST_TOKENS" "$THRESHOLD" >&2
    fi
    ;;

  *)
    echo "Unknown strategy: $STRATEGY" >&2
    exit 1
    ;;
esac

exit "$RC"
