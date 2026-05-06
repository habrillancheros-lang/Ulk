#!/usr/bin/env bash
set -euo pipefail
DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
NEWEST_SRC=$(find "$DIR/framework/cli" -name "*.go" -newer "$DIR/bin/ulk" 2>/dev/null | head -1)
if [ ! -x "$DIR/bin/ulk" ] || [ -n "$NEWEST_SRC" ]; then
  (cd "$DIR/framework/cli" && go build -o "$DIR/bin/ulk" .)
fi
# Route top-level commands (bare or --prefixed) directly to ulk
arg="${1:-}"; cmd="${arg#--}"
case "$cmd" in
  check|verify|doctor|status|self-update|rollback|uninstall|migrate|update|install-deps)
    exec "$DIR/bin/ulk" "$cmd" "${@:2}" ;;
  *)
    exec "$DIR/bin/ulk" install "$@" ;;
esac
