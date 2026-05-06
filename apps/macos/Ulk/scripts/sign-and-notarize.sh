#!/usr/bin/env bash
# sign-and-notarize.sh — local release pipeline for Ulk.app
#
# Produces a signed, notarized, stapled DMG ready to upload as a GitHub release
# asset.  Used by .github/workflows/macos-release.yml AND for ad-hoc local
# releases.
#
# Required environment variables:
#   APPLE_TEAM_ID            10-character team ID, e.g. ABCD123456
#   APPLE_SIGNING_IDENTITY   Exact name from `security find-identity -v -p codesigning`
#                            e.g. "Developer ID Application: Mathieu Drouet (ABCD123456)"
#   APPLE_NOTARY_PROFILE     Keychain profile name created via:
#                              xcrun notarytool store-credentials \
#                                "$APPLE_NOTARY_PROFILE" \
#                                --apple-id "you@example.com" \
#                                --team-id "$APPLE_TEAM_ID" \
#                                --password <app-specific-password>
#   SPARKLE_PRIVATE_KEY_FILE Path to the Sparkle EdDSA private key (NEVER committed)
#                            Generate once with:
#                              ./bin/generate_keys
#                              # outputs the public key — paste it into Info.plist
#                              # SUPublicEDKey, save the private key file securely
#
# Usage:
#   ./scripts/sign-and-notarize.sh [version]
#
# Output:
#   build/Ulk-<version>.dmg            signed, notarized, stapled
#   build/Ulk-<version>.dmg.eddsa      Sparkle signature (one line: "edSignature=...; length=...")

set -euo pipefail

cd "$(dirname "$0")/.."

VERSION="${1:-$(grep -m1 'MARKETING_VERSION:' project.yml | awk -F'"' '{print $2}')}"
APP_NAME="Ulk"
BUNDLE_ID="app.regrets.ulk"
BUILD_DIR="build"
ARCHIVE="$BUILD_DIR/$APP_NAME.xcarchive"
EXPORT_DIR="$BUILD_DIR/export"
APP_PATH="$EXPORT_DIR/$APP_NAME.app"
DMG_PATH="$BUILD_DIR/$APP_NAME-$VERSION.dmg"

: "${APPLE_TEAM_ID:?must be set}"
: "${APPLE_SIGNING_IDENTITY:?must be set}"
: "${APPLE_NOTARY_PROFILE:?must be set}"
: "${SPARKLE_PRIVATE_KEY_FILE:?must be set}"

[ -f "$SPARKLE_PRIVATE_KEY_FILE" ] || {
    echo "::error::Sparkle private key file not found: $SPARKLE_PRIVATE_KEY_FILE"
    exit 1
}

echo "→ Generating Xcode project from project.yml"
command -v xcodegen >/dev/null || { echo "::error::xcodegen not installed (brew install xcodegen)"; exit 1; }
xcodegen generate --use-cache

echo "→ Archiving Release config"
rm -rf "$BUILD_DIR"
xcodebuild archive \
    -project "$APP_NAME.xcodeproj" \
    -scheme "$APP_NAME" \
    -configuration Release \
    -destination "generic/platform=macOS" \
    -archivePath "$ARCHIVE" \
    DEVELOPMENT_TEAM="$APPLE_TEAM_ID" \
    CODE_SIGN_IDENTITY="$APPLE_SIGNING_IDENTITY" \
    CODE_SIGN_STYLE=Manual \
    | xcpretty || true

echo "→ Exporting .app from archive"
mkdir -p "$EXPORT_DIR"
EXPORT_PLIST="$BUILD_DIR/ExportOptions.plist"
cat > "$EXPORT_PLIST" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>method</key><string>developer-id</string>
    <key>teamID</key><string>$APPLE_TEAM_ID</string>
    <key>signingStyle</key><string>manual</string>
    <key>stripSwiftSymbols</key><true/>
</dict>
</plist>
EOF
xcodebuild -exportArchive \
    -archivePath "$ARCHIVE" \
    -exportPath "$EXPORT_DIR" \
    -exportOptionsPlist "$EXPORT_PLIST" \
    | xcpretty || true

[ -d "$APP_PATH" ] || { echo "::error::Export failed — $APP_PATH missing"; exit 1; }

echo "→ Verifying codesign"
codesign --verify --deep --strict --verbose=2 "$APP_PATH"

echo "→ Building DMG"
command -v create-dmg >/dev/null || {
    echo "::warning::create-dmg not installed — falling back to hdiutil"
    hdiutil create -volname "$APP_NAME" -srcfolder "$APP_PATH" -ov -format UDZO "$DMG_PATH"
}
if command -v create-dmg >/dev/null; then
    create-dmg --volname "$APP_NAME $VERSION" --window-size 540 380 \
        --icon-size 96 --icon "$APP_NAME.app" 140 190 \
        --app-drop-link 400 190 --no-internet-enable \
        "$DMG_PATH" "$APP_PATH" || true
fi

echo "→ Signing DMG"
codesign --sign "$APPLE_SIGNING_IDENTITY" "$DMG_PATH"

echo "→ Submitting DMG to notary service (this can take several minutes)"
xcrun notarytool submit "$DMG_PATH" \
    --keychain-profile "$APPLE_NOTARY_PROFILE" \
    --wait

echo "→ Stapling notary ticket"
xcrun stapler staple "$DMG_PATH"
xcrun stapler validate "$DMG_PATH"

echo "→ Computing Sparkle EdDSA signature"
SIGN_TOOL="${SPARKLE_SIGN_TOOL:-./build/Sparkle/sign_update}"
if [ ! -x "$SIGN_TOOL" ]; then
    SIGN_TOOL=$(find ~/Library/Developer/Xcode/DerivedData -name sign_update -type f 2>/dev/null | head -1)
fi
[ -x "$SIGN_TOOL" ] || {
    echo "::error::sign_update tool not found. Build the project once or set SPARKLE_SIGN_TOOL."
    exit 1
}

"$SIGN_TOOL" -f "$SPARKLE_PRIVATE_KEY_FILE" "$DMG_PATH" > "$DMG_PATH.eddsa"
echo "→ Sparkle signature written to $DMG_PATH.eddsa:"
cat "$DMG_PATH.eddsa"

echo
echo "✓ Release artefact ready: $DMG_PATH"
echo "✓ Sparkle signature:     $DMG_PATH.eddsa"
echo
echo "Next steps:"
echo "  1. Upload $DMG_PATH as a GitHub release asset"
echo "  2. Run scripts/generate-appcast.sh to update site/public/appcast.xml"
