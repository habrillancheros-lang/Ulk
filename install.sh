#!/bin/bash
# ulk — Installation Script (wrapper)
# Délègue au binaire Go dans bin/ulk ou le compile à la volée.
#
# Usage: ./install.sh [OPTIONS]   (identique à ulk install)
#
# Installation one-liner depuis GitHub:
#   curl -fsSL https://raw.githubusercontent.com/izo/ulk/main/install-remote.sh | bash

set -e

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
BIN="$SCRIPT_DIR/bin/ulk"

# Build le binaire si absent ou si le source est plus récent
if [ ! -x "$BIN" ] || [ "$SCRIPT_DIR/cmd/ulk/main.go" -nt "$BIN" ]; then
    if command -v go > /dev/null 2>&1; then
        echo "  → Compilation du binaire ulk..."
        (cd "$SCRIPT_DIR/cmd/ulk" && go build -o "$BIN" .)
        echo "  ✓ Binaire prêt : $BIN"
    else
        echo "  ✗ Go non installé et binaire bin/ulk absent." >&2
        echo "    Installer Go (https://go.dev/dl/) puis relancer." >&2
        exit 1
    fi
fi

exec "$BIN" install "$@"
