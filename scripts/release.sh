#!/bin/sh
# scripts/release.sh — the universal Mac app, signed with the Developer ID and notarized,
# and the Windows installers for x64 and Arm, put online at sebastian.lzhgus.com/download/
# (R2 bucket sebastian-downloads).
#
#   scripts/release.sh               build, notarize, check, upload
#   scripts/release.sh --no-upload   stop after the check (build/release/<platform>/)
#
# Bump version in mygo.config.ts first. Needs, set up once on this Mac:
#   - the Developer ID certificate in the login keychain
#   - a notarytool keychain profile (NOTARY_PROFILE, default AGENT_KANBAN_NOTARY;
#     any profile of team T247WTJV77 does)
#   - the update key of `mygo keygen`, in KEY below; installed apps take only updates
#     signed with it, so keep a copy in the password manager
#   - NSIS for the Windows installers (brew install makensis)
#   - wrangler logged in to Cloudflare (`npx wrangler login`)
#   - drive_key.go, Google's OAuth client for Google Drive (README, Releasing)
# The Windows installers are unsigned (no windows.certificate in mygo.config.ts), so
# SmartScreen warns before the first run.
# The update manifest goes up last: installed apps see the new version only once
# everything it points at is there.
set -eu
cd "$(dirname "$0")/.."
KEY="$HOME/Library/Application Support/mygo/update-keys/sebastian/mygo-update.key"
OUT=build/release
DIR="$OUT/darwin-universal"
BUCKET=sebastian-downloads
WRANGLER="${WRANGLER:-npx --yes wrangler@4}"

[ -f "$KEY" ] || { echo "no update key at $KEY" >&2; exit 1; }
[ -f drive_key.go ] || { echo "no drive_key.go: the release couldn't connect to Google Drive" >&2; exit 1; }
export MACOS_SIGNING_IDENTITY="${MACOS_SIGNING_IDENTITY:-Developer ID Application: Zhihao Li (T247WTJV77)}"
export NOTARY_PROFILE="${NOTARY_PROFILE:-AGENT_KANBAN_NOTARY}"
MYGO_UPDATER_PRIVATE_KEY="$(cat "$KEY")"
export MYGO_UPDATER_PRIVATE_KEY

step() { printf '\n== %s\n' "$*"; }

step "Build, sign, notarize"
rm -rf "$OUT"
# makensis (the Windows installers) aborts with bad_alloc under no locale.
LANG=en_US.UTF-8 LC_ALL=en_US.UTF-8 bunx mygo build -platform darwin/universal,windows/amd64,windows/arm64 -o "$OUT"

VERSION=$(plutil -extract CFBundleShortVersionString raw "$DIR/Sebastian.app/Contents/Info.plist")
DMG="sebastian-$VERSION.dmg"
ARCHIVE="sebastian-$VERSION-darwin-universal.tar.gz"
MANIFEST=update-darwin-universal.json

step "Check Sebastian $VERSION"
codesign --verify --deep --strict "$DIR/Sebastian.app"
codesign -dv "$DIR/Sebastian.app" 2>&1 | grep -q "TeamIdentifier=T247WTJV77" || { echo "not signed with the Developer ID" >&2; exit 1; }
xcrun stapler validate "$DIR/Sebastian.app"
xcrun stapler validate "$DIR/$DMG"
spctl --assess --type execute "$DIR/Sebastian.app"
spctl --assess --type open --context context:primary-signature "$DIR/$DMG"
for m in "$DIR/$MANIFEST" "$OUT"/windows-*/update-windows-*.json; do
	grep -q "\"version\": \"$VERSION\"" "$m" || { echo "$m is not for $VERSION" >&2; exit 1; }
done
for arch in amd64 arm64; do
	grep -q " sebastian-setup-$VERSION-$arch.exe\$" "$OUT/SHA256SUMS" || { echo "SHA256SUMS has no Windows $arch installer" >&2; exit 1; }
done
ls -lh "$DIR/$DMG" "$DIR/$ARCHIVE" "$OUT"/windows-*/sebastian-*

[ "${1:-}" = "--no-upload" ] && { echo "built, not uploaded: $DIR"; exit 0; }

put() { # put FILE CONTENT-TYPE CACHE-CONTROL
	$WRANGLER r2 object put "$BUCKET/$(basename "$1")" --file "$1" --content-type "$2" --cache-control "$3" --remote
}
step "Upload to R2"
put "$DIR/$ARCHIVE" application/gzip "public, max-age=31536000, immutable"
put "$DIR/$DMG" application/x-apple-diskimage "public, max-age=31536000, immutable"
for arch in amd64 arm64; do
	put "$OUT/windows-$arch/sebastian-$VERSION-windows-$arch.tar.gz" application/gzip "public, max-age=31536000, immutable"
	put "$OUT/windows-$arch/sebastian-setup-$VERSION-$arch.exe" application/vnd.microsoft.portable-executable "public, max-age=31536000, immutable"
done
put "$DIR/install.sh" text/plain no-cache
put "$OUT/windows-amd64/install.ps1" text/plain no-cache
put "$OUT/SHA256SUMS" text/plain no-cache
put "$OUT/windows-amd64/update-windows-amd64.json" application/json no-cache
put "$OUT/windows-arm64/update-windows-arm64.json" application/json no-cache
put "$DIR/$MANIFEST" application/json no-cache

step "Online"
curl -fsS "https://sebastian.lzhgus.com/download/$MANIFEST" | grep "\"version\": \"$VERSION\"" >/dev/null &&
	echo "done: https://sebastian.lzhgus.com/download/latest → $DMG" ||
	echo "uploaded; https://sebastian.lzhgus.com/download/$MANIFEST does not show $VERSION yet (is the site deployed?)"
