#!/usr/bin/env bash
# review-package.sh <base>..<head> [slug] — génère un paquet de review dans le workspace.
# Contenu : commit list + --stat + diff complet du range. Le reviewer lit le diff via le
# fichier, pas via le chat (gain token). Re-review = nouveau slug → fichier distinct.
# Voir framework/agents/_shared/subagent-handoff-protocol.md
set -euo pipefail

RANGE="${1:?usage: review-package.sh <base>..<head> [slug]}"
SLUG="${2:-review}"

WS=$(dirname "$0")/workspace.sh
WS=$(bash "$WS")

PKG="$WS/review-$SLUG.md"
{
  printf '# Review package — %s (%s)\n\n' "$SLUG" "$RANGE"
  printf '## Commits\n\n'
  git log --oneline "$RANGE"
  printf '\n## Stat\n\n'
  git diff --stat "$RANGE"
  printf '\n## Diff complet\n\n```diff\n'
  git diff "$RANGE"
  printf '```\n'
} > "$PKG"

printf '%s\n' "$PKG"
