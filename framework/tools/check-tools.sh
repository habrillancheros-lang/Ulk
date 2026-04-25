#!/usr/bin/env bash
# check-tools.sh — Wrapper pour check-tools.py (ULK-101)
# Permet d'invoquer le diagnostic sans savoir que c'est du Python.
#
# Usage : ./tools/check-tools.sh [args...]
#   ./tools/check-tools.sh                    # diagnostic complet
#   ./tools/check-tools.sh --install          # installer les outils essentiels/recommandés manquants
#   ./tools/check-tools.sh --install-all      # installer aussi les optionnels
#   ./tools/check-tools.sh --missing-recommended
#   ./tools/check-tools.sh --no-color

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PY_SCRIPT="$SCRIPT_DIR/check-tools.py"

if ! command -v python3 >/dev/null 2>&1; then
  echo "❌ python3 non trouvé — requis pour check-tools"
  echo "   Installer : brew install python3"
  exit 1
fi

exec python3 "$PY_SCRIPT" "$@"
