#!/usr/bin/env bash
set -euo pipefail
DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
NEWEST_SRC=$(find "$DIR/framework/cli" -name "*.go" -newer "$DIR/bin/ulk" 2>/dev/null | head -1)
if [ ! -x "$DIR/bin/ulk" ] || [ -n "$NEWEST_SRC" ]; then
  (cd "$DIR/framework/cli" && go build -o "$DIR/bin/ulk" .)
fi
exec "$DIR/bin/ulk" install "$@"
