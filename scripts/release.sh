#!/usr/bin/env bash
# ulk release — local equivalent of the release.yml GitHub Actions workflow
#
# Usage:
#   scripts/release.sh <version>           # full release (tag + goreleaser)
#   scripts/release.sh <version> --dry     # snapshot build, no publish, no tag
#   scripts/release.sh <version> --yes     # non-interactive (skip confirmation)
#   scripts/release.sh <version> --yes --dry
#
# Prerequisites:
#   GITHUB_TOKEN       — GitHub personal access token (write:packages + contents:write)
#                        Fallback: $(gh auth token) si gh CLI configuré
#   HOMEBREW_TAP_TOKEN — GitHub token for izo/homebrew-tap (contents:write)
#                        Fallback: $(gh auth token) si gh CLI a un accès write sur le tap
#
# Examples:
#   scripts/release.sh v7.1.0
#   scripts/release.sh v7.1.0 --yes        # invocable depuis Claude Code / CI
#   scripts/release.sh v7.1.0 --dry

set -euo pipefail

VERSION="${1:-}"
DRY=""
YES=""

for arg in "${@:2}"; do
  case "$arg" in
    --dry) DRY=1 ;;
    --yes|-y) YES=1 ;;
  esac
done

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

if [ -n "$DRY" ]; then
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

# GITHUB_TOKEN : fallback automatique via gh CLI si configuré
if [ -z "${GITHUB_TOKEN:-}" ]; then
  if command -v gh >/dev/null 2>&1; then
    GITHUB_TOKEN="$(gh auth token 2>/dev/null)" || true
  fi
fi
if [ -z "${GITHUB_TOKEN:-}" ]; then
  echo "Error: GITHUB_TOKEN is not set" >&2
  echo "  export GITHUB_TOKEN=<your-token>  # needs: contents:write" >&2
  echo "  ou: gh auth login  (gh CLI)" >&2
  exit 1
fi
export GITHUB_TOKEN

# HOMEBREW_TAP_TOKEN : fallback automatique via gh CLI si configuré.
# Le token gh doit avoir un accès en écriture sur izo/homebrew-tap (scope `repo`) —
# c'est le cas d'un PAT/OAuth gh du propriétaire du tap. Évite d'exiger un secret
# dédié quand gh est déjà authentifié avec les droits suffisants.
if [ -z "${HOMEBREW_TAP_TOKEN:-}" ]; then
  if command -v gh >/dev/null 2>&1; then
    HOMEBREW_TAP_TOKEN="$(gh auth token 2>/dev/null)" || true
  fi
fi
if [ -z "${HOMEBREW_TAP_TOKEN:-}" ]; then
  echo "Error: HOMEBREW_TAP_TOKEN is not set" >&2
  echo "  export HOMEBREW_TAP_TOKEN=<your-token>  # needs: contents:write on izo/homebrew-tap" >&2
  echo "  ou: gh auth login  (gh CLI, si le compte a un accès write sur le tap)" >&2
  exit 1
fi
export HOMEBREW_TAP_TOKEN

if git tag | grep -qx "$VERSION"; then
  TAG_COMMIT="$(git rev-list -n 1 "$VERSION")"
  HEAD_COMMIT="$(git rev-parse HEAD)"
  if [ "$TAG_COMMIT" != "$HEAD_COMMIT" ]; then
    echo "Error: tag $VERSION already exists but points to $TAG_COMMIT (HEAD is $HEAD_COMMIT)" >&2
    exit 1
  fi
  echo "→ Tag $VERSION already on HEAD — skip tag creation"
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
if [ -z "$YES" ]; then
  read -r -p "Proceed? [y/N] " CONFIRM
  if [[ ! "$CONFIRM" =~ ^[Yy]$ ]]; then
    echo "Aborted."
    exit 0
  fi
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
if ! git tag | grep -qx "$VERSION"; then
  echo "→ Tagging $VERSION..."
  git tag "$VERSION"
  git push origin "$VERSION"
  echo "✓ Tag pushed"
fi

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

# Deploy the self-hosted pixel font used by the landing page wordmark (no Google runtime dep).
# Idempotent: the font rarely changes, but re-pushing keeps a rebuilt VPS reproducible.
FONT_SRC="$REPO_ROOT/scripts/releases-assets/geist-pixel.woff2"
if [ -f "$FONT_SRC" ]; then
  ssh vps "mkdir -p /data/ulk-releases/fonts"
  rsync -az "$FONT_SRC" "vps:/data/ulk-releases/fonts/geist-pixel.woff2"
  ssh vps "chmod 644 /data/ulk-releases/fonts/geist-pixel.woff2"
  echo "✓ Landing page font deployed (geist-pixel.woff2)"
fi
echo "✓ Uploaded: https://releases.regrets.app/$VERSION/" # nocheck

echo ""
echo "✓ Release $VERSION published"
echo "  GitHub   : https://github.com/izo/Ulk/releases/tag/$VERSION" # nocheck
echo "  VPS      : https://releases.regrets.app/$VERSION/" # nocheck
echo "  Homebrew : brew upgrade ulk"
