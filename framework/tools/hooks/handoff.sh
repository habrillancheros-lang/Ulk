#!/bin/sh
# handoff.sh — ulk session handoff helper
# Used by Stop and SessionStart hooks.
# MODE: stop | session_start
# 0 Claude tokens. Pure bash.

MODE="${1:-stop}"
HANDOFF="docs/_handoff/HANDOFF.md"

if [ "$MODE" = "session_start" ]; then
  [ ! -f "$HANDOFF" ] && exit 0

  # Check age (cross-platform: macOS stat -f %m / Linux stat -c %Y)
  MTIME=$(stat -f %m "$HANDOFF" 2>/dev/null || stat -c %Y "$HANDOFF" 2>/dev/null || echo "0")
  NOW=$(date +%s)
  AGE_DAYS=$(( (NOW - MTIME) / 86400 ))

  if [ "$AGE_DAYS" -ge 7 ]; then
    exit 0
  fi

  printf '📋 HANDOFF — session reprise (%sd)\n' "$AGE_DAYS"
  printf '─────────────────────────────────────────\n'
  cat "$HANDOFF"
  printf '─────────────────────────────────────────\n'
  exit 0
fi

# MODE: stop
[ ! -d .git ] && exit 0

if [ ! -f "$HANDOFF" ]; then
  printf '💡 Handoff: /ulk:handoff avant de quitter — pas de HANDOFF.md\n'
  exit 0
fi

# Check if file was updated in the last 30 minutes
MTIME=$(stat -f %m "$HANDOFF" 2>/dev/null || stat -c %Y "$HANDOFF" 2>/dev/null || echo "0")
NOW=$(date +%s)
AGE_MIN=$(( (NOW - MTIME) / 60 ))

if [ "$AGE_MIN" -gt 30 ]; then
  printf '💡 Handoff: /ulk:handoff pour mettre à jour le snapshot (%dmin depuis le dernier)\n' "$AGE_MIN"
fi
