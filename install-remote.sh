#!/bin/bash
# ulk v5 — Remote Installation (binary downloader)
#
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/izo/ulk/main/install-remote.sh | bash
#   curl -fsSL https://raw.githubusercontent.com/izo/ulk/main/install-remote.sh | bash -s -- --with-teams
#   curl -fsSL https://raw.githubusercontent.com/izo/ulk/main/install-remote.sh | bash -s -- --version 5.0.0

set -euo pipefail

REPO="izo/ulk"
INSTALL_DIR="${ULK_INSTALL_DIR:-/usr/local/bin}"
VERSION=""
TMP_DIR=$(mktemp -d)
trap 'rm -rf "$TMP_DIR"' EXIT

G='\033[0;32m'; D='\033[0;34m'; R='\033[0;31m'; NC='\033[0m'

FORWARD_ARGS=()
while [ $# -gt 0 ]; do
  case "$1" in
    --version) VERSION="$2"; shift 2 ;;
    --version=*) VERSION="${1#--version=}"; shift ;;
    *) FORWARD_ARGS+=("$1"); shift ;;
  esac
done

# Detect OS and arch
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)
case "$ARCH" in
  x86_64)  ARCH="x86_64" ;;
  aarch64|arm64) ARCH="arm64" ;;
  *) printf "${R}✗${NC} Unsupported architecture: %s\n" "$ARCH" >&2; exit 1 ;;
esac
case "$OS" in
  darwin) OS_LABEL="Darwin" ;;
  linux)  OS_LABEL="Linux" ;;
  *) printf "${R}✗${NC} Unsupported OS: %s\n" "$OS" >&2; exit 1 ;;
esac

printf "${D}→${NC} ulk installer (binary)\n"
printf "  Platform : %s/%s\n" "$OS_LABEL" "$ARCH"

# Resolve version
if [ -z "$VERSION" ]; then
  VERSION=$(curl -sfL "https://api.github.com/repos/$REPO/releases/latest" \
    | grep '"tag_name"' | sed 's/.*"v\([^"]*\)".*/\1/' | head -1)
  [ -z "$VERSION" ] && { printf "${R}✗${NC} Could not fetch latest release\n" >&2; exit 1; }
fi
printf "  Version  : v%s\n" "$VERSION"

ASSET="ulk_${VERSION}_${OS_LABEL}_${ARCH}.tar.gz"
DOWNLOAD_URL="https://github.com/$REPO/releases/download/v${VERSION}/${ASSET}"
CHECKSUM_URL="https://github.com/$REPO/releases/download/v${VERSION}/checksums.txt"

# Download binary archive
printf "${D}→${NC} Downloading %s…\n" "$ASSET"
curl -fL --progress-bar "$DOWNLOAD_URL" -o "$TMP_DIR/$ASSET"

# Verify SHA256
if curl -sfL "$CHECKSUM_URL" -o "$TMP_DIR/checksums.txt" 2>/dev/null; then
  EXPECTED=$(grep "$ASSET" "$TMP_DIR/checksums.txt" | awk '{print $1}')
  if [ -n "$EXPECTED" ]; then
    if command -v sha256sum >/dev/null 2>&1; then
      ACTUAL=$(sha256sum "$TMP_DIR/$ASSET" | awk '{print $1}')
    else
      ACTUAL=$(shasum -a 256 "$TMP_DIR/$ASSET" | awk '{print $1}')
    fi
    [ "$ACTUAL" != "$EXPECTED" ] && {
      printf "${R}✗${NC} SHA256 mismatch (expected: %s, got: %s)\n" "$EXPECTED" "$ACTUAL" >&2
      exit 1
    }
    printf "  ${G}✓${NC} SHA256 verified\n"
  fi
fi

# Extract and install
tar xz -C "$TMP_DIR" -f "$TMP_DIR/$ASSET"
mkdir -p "$INSTALL_DIR"
install -m 755 "$TMP_DIR/ulk" "$INSTALL_DIR/ulk"
printf "  ${G}✓${NC} ulk installed → %s/ulk\n\n" "$INSTALL_DIR"

# Run ulk install
exec "$INSTALL_DIR/ulk" install ${FORWARD_ARGS[@]+"${FORWARD_ARGS[@]}"}
