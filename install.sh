#!/usr/bin/env bash
set -euo pipefail
DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
NEWEST_SRC=$(find "$DIR/framework/cli" -name "*.go" -newer "$DIR/bin/ulk" 2>/dev/null | head -1 || true)
if [ ! -x "$DIR/bin/ulk" ] || [ -n "$NEWEST_SRC" ]; then
  git -C "$DIR" fetch --tags --quiet 2>/dev/null || true  # clones sans tags (sandbox/shallow) → version réelle
  ULK_VERSION=$(git -C "$DIR" describe --tags --abbrev=0 2>/dev/null | sed 's/^v//' || echo "dev")
  (cd "$DIR/framework/cli" && go build -ldflags "-X github.com/izo/ulk/cmd.version=${ULK_VERSION}" -o "$DIR/bin/ulk" .)
fi
# macOS Sequoia+: re-sign ad-hoc binaries to satisfy Gatekeeper
_resign() { [[ "$(uname)" == "Darwin" ]] && command -v codesign &>/dev/null && [[ -x "$1" ]] && codesign --force --sign - "$1" 2>/dev/null && echo "✓ $(basename "$1") re-signed (macOS)" || true; }
_resign "$DIR/bin/ulk"
# Route top-level commands (bare or --prefixed) directly to ulk
arg="${1:-}"; cmd="${arg#--}"
case "$cmd" in
  check|verify|doctor|status|rollback|uninstall|migrate|update|install-deps)
    exec "$DIR/bin/ulk" "$cmd" "${@:2}" ;;
  self-update)
    "$DIR/bin/ulk" self-update "${@:2}"; _resign "${HOME}/.local/bin/ulk" ;;
  *)
    "$DIR/bin/ulk" install "$@"; _resign "${HOME}/.local/bin/ulk" ;;
esac
