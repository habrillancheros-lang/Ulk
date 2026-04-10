#!/bin/bash
# ulk — CLI Tools & Skills Diagnostic (wrapper)
# Délègue au binaire Go dans bin/ulk.
#
# Usage: ./tools/check-tools.sh [OPTIONS]   (identique à ulk check)

set -e

SCRIPT_DIR="$(cd "$(dirname "$(cd "$(dirname "$0")" && pwd)")" && pwd)"
BIN="$SCRIPT_DIR/bin/ulk"

if [ ! -x "$BIN" ]; then
    echo "  ✗ Binaire bin/ulk absent. Lancez ./install.sh pour le compiler." >&2
    exit 1
fi

exec "$BIN" check "$@"
