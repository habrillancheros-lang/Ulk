#!/usr/bin/env bash
# generate-appcast.sh — append a new <item> to site/public/appcast.xml
#
# Reads the signed DMG produced by sign-and-notarize.sh and emits a Sparkle 2
# <item> entry, then injects it into site/public/appcast.xml at the top of the
# <channel> (newest-first ordering).
#
# Usage:
#   ./scripts/generate-appcast.sh <version> <dmg-path> [--release-notes-html <path>]
#
# Example:
#   ./scripts/generate-appcast.sh 0.3.0 build/Ulk-0.3.0.dmg \
#       --release-notes-html notes-0.3.0.html

set -euo pipefail

cd "$(dirname "$0")/../../../.."   # repo root

VERSION="${1:-}"
DMG="${2:-}"
NOTES_HTML=""

shift 2 || true
while [ $# -gt 0 ]; do
    case "$1" in
        --release-notes-html) NOTES_HTML="$2"; shift 2 ;;
        *) echo "::error::unknown arg $1"; exit 1 ;;
    esac
done

[ -n "$VERSION" ] || { echo "::error::version required"; exit 1; }
[ -f "$DMG" ] || { echo "::error::DMG not found at $DMG"; exit 1; }
[ -f "$DMG.eddsa" ] || { echo "::error::Sparkle signature not found at $DMG.eddsa — run sign-and-notarize.sh first"; exit 1; }

APPCAST="site/public/appcast.xml"
[ -f "$APPCAST" ] || { echo "::error::appcast not found at $APPCAST"; exit 1; }

# sign_update outputs a single line like:
#   sparkle:edSignature="..." length="..."
SIG_LINE=$(cat "$DMG.eddsa")
DOWNLOAD_URL="https://github.com/izo/Ulk/releases/download/macos-v$VERSION/$(basename "$DMG")"
PUBDATE=$(LC_ALL=C date -u "+%a, %d %b %Y %H:%M:%S +0000")

NOTES_BLOCK=""
if [ -n "$NOTES_HTML" ] && [ -f "$NOTES_HTML" ]; then
    NOTES_BLOCK="            <description><![CDATA[$(cat "$NOTES_HTML")]]></description>"
fi

NEW_ITEM=$(cat <<EOF
        <item>
            <title>Version $VERSION</title>
            <pubDate>$PUBDATE</pubDate>
            <sparkle:version>$VERSION</sparkle:version>
            <sparkle:shortVersionString>$VERSION</sparkle:shortVersionString>
            <sparkle:minimumSystemVersion>14.0</sparkle:minimumSystemVersion>
$NOTES_BLOCK
            <enclosure url="$DOWNLOAD_URL" $SIG_LINE type="application/octet-stream" />
        </item>
EOF
)

# Insert the new <item> right after the last </item>… or right after <channel>
# if the appcast contains no items yet. Use a Python helper for safe editing.
python3 - "$APPCAST" "$NEW_ITEM" <<'PY'
import sys, pathlib, re

path = pathlib.Path(sys.argv[1])
new_item = sys.argv[2]
src = path.read_text(encoding="utf-8")

# Insert right after the opening <channel ...> tag or after the existing <description>
match = re.search(r"(<description>[^<]*</description>\s*)", src)
if match:
    insert_at = match.end()
else:
    match = re.search(r"<channel[^>]*>\s*", src)
    if not match:
        sys.exit("appcast.xml: <channel> opener not found")
    insert_at = match.end()

src = src[:insert_at] + "\n" + new_item + "\n" + src[insert_at:]
path.write_text(src, encoding="utf-8")
print(f"✓ Appended new <item> for version into {path}")
PY

echo
echo "✓ $APPCAST updated. Commit and push to trigger the site/ deploy."
