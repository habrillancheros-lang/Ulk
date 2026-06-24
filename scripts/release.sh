#!/usr/bin/env bash
# ulk release — local equivalent of the release.yml GitHub Actions workflow
#
# Usage:
#   scripts/release.sh <version>          # full release (tag + goreleaser)
#   scripts/release.sh <version> --dry    # snapshot build, no publish, no tag
#
# Prerequisites:
#   GITHUB_TOKEN       — GitHub personal access token (write:packages + contents:write)
#   HOMEBREW_TAP_TOKEN — GitHub token for izo/homebrew-tap (contents:write)
#
# Examples:
#   scripts/release.sh v6.1.0
#   scripts/release.sh v6.1.0 --dry

set -euo pipefail

VERSION="${1:-}"
DRY="${2:-}"

# ── Validation ────────────────────────────────────────────────────────────────

if [ -z "$VERSION" ]; then
  echo "Usage: scripts/release.sh <version> [--dry]" >&2
  echo "       version: v6.1.0 (must start with 'v')" >&2
  exit 1
fi

if [[ ! "$VERSION" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-(rc|beta|alpha)\.[0-9]+)?$ ]]; then
  echo "Error: version must be semver (e.g. v6.1.0 or v6.1.0-rc.1)" >&2
  exit 1
fi

REPO_ROOT="$(git rev-parse --show-toplevel)"
CLI_DIR="$REPO_ROOT/framework/cli"

# ── Require goreleaser ────────────────────────────────────────────────────────

if ! command -v goreleaser >/dev/null 2>&1; then
  echo "Error: goreleaser not found. Install: brew install goreleaser" >&2
  exit 1
fi

# ── Dry run branch ────────────────────────────────────────────────────────────

if [ "$DRY" = "--dry" ]; then
  echo "→ Dry run: snapshot build (no tag, no publish)"
  cd "$CLI_DIR"
  goreleaser build --snapshot --clean
  echo ""
  echo "✓ Snapshot built in framework/cli/dist/"
  exit 0
fi

# ── Full release guards ───────────────────────────────────────────────────────

CURRENT_BRANCH="$(git rev-parse --abbrev-ref HEAD)"
if [ "$CURRENT_BRANCH" != "main" ]; then
  echo "Error: releases must be cut from 'main' (currently on '$CURRENT_BRANCH')" >&2
  exit 1
fi

if ! git diff --quiet HEAD; then
  echo "Error: working tree is dirty — commit or stash changes first" >&2
  exit 1
fi

# ── Version reconciliation guard ──────────────────────────────────────────────
# Public version surfaces must match the tag being cut. Sentinel against drift
# (équivalent du check de comptage d'agents dérivé de registry.json) : README
# badge + root package.json sont des surfaces manuelles qui dérivent silencieusement
# du tag goreleaser. On refuse de release tant qu'elles divergent.
SEMVER="${VERSION#v}"
PKG_VERSION="$(node -p "require('$REPO_ROOT/package.json').version" 2>/dev/null || echo '?')"
README_VERSION="$(grep -oE 'version-[0-9]+\.[0-9]+\.[0-9]+' "$REPO_ROOT/README.md" | head -1 | sed 's/version-//')"
if [ "$PKG_VERSION" != "$SEMVER" ] || [ "$README_VERSION" != "$SEMVER" ]; then
  echo "Error: version drift — tag=$SEMVER · package.json=$PKG_VERSION · README badge=$README_VERSION" >&2
  echo "  Align both to $SEMVER before releasing:" >&2
  echo "    npm pkg set version=$SEMVER" >&2
  echo "    sed -i '' 's/version-[0-9.]*-purple/version-$SEMVER-purple/' README.md" >&2
  exit 1
fi

if [ -z "${GITHUB_TOKEN:-}" ]; then
  echo "Error: GITHUB_TOKEN is not set" >&2
  echo "  export GITHUB_TOKEN=<your-token>  # needs: contents:write" >&2
  exit 1
fi

if [ -z "${HOMEBREW_TAP_TOKEN:-}" ]; then
  echo "Error: HOMEBREW_TAP_TOKEN is not set" >&2
  echo "  export HOMEBREW_TAP_TOKEN=<your-token>  # needs: contents:write on izo/homebrew-tap" >&2
  exit 1
fi

if git tag | grep -qx "$VERSION"; then
  echo "Error: tag $VERSION already exists" >&2
  exit 1
fi

# ── Confirm ───────────────────────────────────────────────────────────────────

echo "┌─────────────────────────────────────────────────┐"
echo "│  ulk release                                    │"
echo "│                                                 │"
printf "│  Version  : %-34s│\n" "$VERSION"
printf "│  Branch   : %-34s│\n" "$CURRENT_BRANCH"
printf "│  Commit   : %-34s│\n" "$(git rev-parse --short HEAD)"
echo "│                                                 │"
echo "│  This will:                                     │"
echo "│  · Run go test ./...                            │"
echo "│  · Create + push git tag                        │"
echo "│  · Build 6 binaries (GoReleaser)                │"
echo "│  · Publish GitHub Release                       │"
echo "│  · Update izo/homebrew-tap formula              │"
echo "└─────────────────────────────────────────────────┘"
echo ""
read -r -p "Proceed? [y/N] " CONFIRM
if [[ ! "$CONFIRM" =~ ^[Yy]$ ]]; then
  echo "Aborted."
  exit 0
fi

# ── Tests ─────────────────────────────────────────────────────────────────────

echo ""
echo "→ Running tests..."
cd "$CLI_DIR"
go test ./...
echo "✓ Tests passed"

# ── Tag ───────────────────────────────────────────────────────────────────────

cd "$REPO_ROOT"
echo ""
echo "→ Tagging $VERSION..."
git tag "$VERSION"
git push origin "$VERSION"
echo "✓ Tag pushed"

# ── GoReleaser ────────────────────────────────────────────────────────────────

echo ""
echo "→ Running GoReleaser..."
cd "$CLI_DIR"
# cosign + syft activent la signature des checksums et le SBOM (cf. .goreleaser.yml).
# En leur absence, on saute proprement au lieu de bloquer la release.
SKIP_FLAGS=""
if ! command -v cosign >/dev/null 2>&1 || ! command -v syft >/dev/null 2>&1; then
  echo "⚠️  cosign/syft absents — signature + SBOM sautés (brew install cosign syft pour activer)" >&2
  SKIP_FLAGS="--skip=sign,sbom"
fi
goreleaser release --clean $SKIP_FLAGS

# ── Upload to VPS (releases.regrets.app) ────────────────────────────────────

echo ""
echo "→ Uploading binaries to releases.regrets.app..."
RELEASE_DIR="/data/ulk-releases/$VERSION"
ssh vps "mkdir -p $RELEASE_DIR && chmod 755 $RELEASE_DIR"
rsync -avz --include="*.tar.gz" --include="*.zip" --include="checksums.txt" \
  --exclude="*" \
  "$CLI_DIR/dist/" \
  "vps:$RELEASE_DIR/"
ssh vps "chmod 644 $RELEASE_DIR/* && chmod 755 $RELEASE_DIR"

# Regenerate the landing page (index.html) pointing at the new version
INDEX_SRC="$REPO_ROOT/scripts/releases-index.html"
if [ -f "$INDEX_SRC" ]; then
  sed "s/__VERSION__/$VERSION/g" "$INDEX_SRC" | ssh vps "cat > /data/ulk-releases/index.html && chmod 644 /data/ulk-releases/index.html"
  echo "✓ Landing page updated → $VERSION"
fi
echo "✓ Uploaded: https://releases.regrets.app/$VERSION/" # nocheck

echo ""
echo "✓ Release $VERSION published"
echo "  GitHub   : https://github.com/izo/Ulk/releases/tag/$VERSION" # nocheck
echo "  VPS      : https://releases.regrets.app/$VERSION/" # nocheck
echo "  Homebrew : brew upgrade ulk"
