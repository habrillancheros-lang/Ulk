#!/bin/bash
# ulk — Remote Installation
#
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/izo/ulk/main/install-remote.sh | bash
#   curl -fsSL https://raw.githubusercontent.com/izo/ulk/main/install-remote.sh | bash -s -- --with-teams
#   curl -fsSL https://raw.githubusercontent.com/izo/ulk/main/install-remote.sh | bash -s -- --version 4.1.0
#
# Note: the main() wrapper is intentional — bash 3.2 (macOS) cannot lseek on a pipe
# (used in `curl | bash -s` installs), so the function body is parsed entirely before
# any execution, preventing stdin mis-alignment from forks inside the script.

set -euo pipefail

main() {
  local REPO="izo/ulk"
  local VERSION=""
  local TMP_DIR
  TMP_DIR=$(mktemp -d)

  # Parse --version flag (consumed here, remaining args forwarded to install.sh)
  local FORWARD_ARGS=()
  while [ $# -gt 0 ]; do
    case "$1" in
      --version) VERSION="$2"; shift ;;
      --version=*) VERSION="${1#--version=}" ;;
      *) FORWARD_ARGS+=("$1") ;;
    esac
    shift
  done

  cleanup() { rm -rf "$TMP_DIR"; }
  trap cleanup EXIT

  # Resolve version: explicit > latest release > fallback to main
  if [ -z "$VERSION" ]; then
    VERSION="$(curl -sL "https://api.github.com/repos/$REPO/releases/latest" \
      | grep -oE '"tag_name":\s*"v?[^"]*"' | head -1 | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' || true)"
  fi

  if [ -n "$VERSION" ]; then
    local BRANCH="v${VERSION}"
  else
    local BRANCH="main"
  fi

  # Colors (respects NO_COLOR)
  if [ -n "${NO_COLOR+x}" ] || [ "${TERM:-}" = "dumb" ]; then
    G=""; C=""; D=""; B=""; NC=""
  else
    G='\033[0;32m'; C='\033[0;36m'; D='\033[2m'; B='\033[1m'; NC='\033[0m'
  fi

  echo
  printf "  ${C}${B}ulk${NC}  ${D}— AI Development Toolkit${NC}\n"
  printf "  ${D}source: github.com/%s  ref: %s${NC}\n" "$REPO" "$BRANCH"
  echo

  # Download sources
  printf "  ${D}→${NC} Downloading from GitHub...\n"
  local TARBALL="$TMP_DIR/ulk.tar.gz"
  curl -sfL "https://github.com/$REPO/archive/$BRANCH.tar.gz" -o "$TARBALL"
  tar xz -C "$TMP_DIR" -f "$TARBALL"
  # Auto-detect directory name — GitHub uses the repo display name (may differ in case from slug)
  local EXTRACT_DIR
  EXTRACT_DIR=$(tar tzf "$TARBALL" 2>/dev/null | head -1 | cut -d/ -f1)
  local SOURCE_DIR="$TMP_DIR/$EXTRACT_DIR"

  if [ ! -f "$SOURCE_DIR/install.sh" ]; then
    printf "  ✗ Failed to extract repository (ref: %s)\n" "$BRANCH" >&2
    exit 1
  fi

  # Verify SHA256 checksum if available (published alongside each release)
  local CHECKSUM_URL="https://github.com/$REPO/releases/download/v${VERSION}/install.sh.sha256"
  if [ -n "$VERSION" ] && command -v sha256sum >/dev/null 2>&1; then
    local EXPECTED
    EXPECTED=$(curl -sfL "$CHECKSUM_URL" 2>/dev/null | awk '{print $1}' || true)
    if [ -n "$EXPECTED" ]; then
      local ACTUAL
      ACTUAL=$(sha256sum "$SOURCE_DIR/install.sh" | awk '{print $1}')
      if [ "$ACTUAL" != "$EXPECTED" ]; then
        printf "  ✗ SHA256 mismatch — aborting (expected: %s, got: %s)\n" "$EXPECTED" "$ACTUAL" >&2
        exit 1
      fi
      printf "  ${G}✓${NC} SHA256 verified\n"
    fi
  elif [ -n "$VERSION" ] && command -v shasum >/dev/null 2>&1; then
    local EXPECTED
    EXPECTED=$(curl -sfL "$CHECKSUM_URL" 2>/dev/null | awk '{print $1}' || true)
    if [ -n "$EXPECTED" ]; then
      local ACTUAL
      ACTUAL=$(shasum -a 256 "$SOURCE_DIR/install.sh" | awk '{print $1}')
      if [ "$ACTUAL" != "$EXPECTED" ]; then
        printf "  ✗ SHA256 mismatch — aborting (expected: %s, got: %s)\n" "$EXPECTED" "$ACTUAL" >&2
        exit 1
      fi
      printf "  ${G}✓${NC} SHA256 verified\n"
    fi
  fi

  printf "  ${G}✓${NC} Sources downloaded\n\n"

  # Run install.sh from extracted sources
  exec bash "$SOURCE_DIR/install.sh" ${FORWARD_ARGS[@]+"${FORWARD_ARGS[@]}"}
}

main "$@"
