#!/bin/bash
# ulk — Diagnostic Skills (wrapper)
# Délègue au binaire Go dans bin/ulk.
#
# Usage: ./diagnostic-skills.sh [OPTIONS]   (identique à ulk verify)

set -e

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
BIN="$SCRIPT_DIR/bin/ulk"

if [ ! -x "$BIN" ]; then
    echo "  ✗ Binaire bin/ulk absent. Lancez ./install.sh pour le compiler." >&2
    exit 1
fi

exec "$BIN" verify "$@"
