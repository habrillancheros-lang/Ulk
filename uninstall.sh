#!/bin/bash
# ulk — Uninstall Script (wrapper)
# Délègue au binaire Go dans bin/ulk.
#
# Usage: ./uninstall.sh [OPTIONS]   (identique à ulk uninstall)

set -e

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
BIN="$SCRIPT_DIR/bin/ulk"

if [ ! -x "$BIN" ]; then
    echo "  ✗ Binaire bin/ulk absent. Lancez ./install.sh pour le compiler." >&2
    exit 1
fi

exec "$BIN" uninstall "$@"
