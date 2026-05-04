#!/usr/bin/env bash
set -euo pipefail
DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
if [ ! -x "$DIR/bin/ulk" ]; then
  (cd "$DIR/framework/cli" && go build -o "$DIR/bin/ulk" .)
fi
exec "$DIR/bin/ulk" uninstall --all "$@"
