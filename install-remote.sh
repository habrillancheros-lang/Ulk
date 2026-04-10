#!/bin/bash
# ulk — Remote Installation
#
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/izo/ulk/main/install-remote.sh | bash
#   curl -fsSL https://raw.githubusercontent.com/izo/ulk/main/install-remote.sh | bash -s -- --with-teams

set -e

REPO="izo/ulk"
BRANCH="main"
TMP_DIR=$(mktemp -d)

cleanup() { rm -rf "$TMP_DIR"; }
trap cleanup EXIT

# Colors (respects NO_COLOR)
if [ -n "${NO_COLOR+x}" ] || [ "${TERM:-}" = "dumb" ]; then
  G=""; C=""; D=""; B=""; NC=""
else
  G='\033[0;32m'; C='\033[0;36m'; D='\033[2m'; B='\033[1m'; NC='\033[0m'
fi

echo
printf "  ${C}${B}ulk${NC}  ${D}— AI Development Toolkit${NC}\n"
printf "  ${D}source: github.com/%s${NC}\n" "$REPO"
echo

# Download sources
printf "  ${D}→${NC} Downloading from GitHub...\n"
curl -sL "https://github.com/$REPO/archive/$BRANCH.tar.gz" | tar xz -C "$TMP_DIR"
SOURCE_DIR="$TMP_DIR/ulk-$BRANCH"

if [ ! -d "$SOURCE_DIR/commands" ]; then
  printf "  ✗ Failed to extract repository\n" >&2
  exit 1
fi
printf "  ${G}✓${NC} Sources downloaded\n\n"

# Run install.sh from extracted sources
exec bash "$SOURCE_DIR/install.sh" "$@"
