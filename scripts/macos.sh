#!/bin/bash
# Run on a Mac from the repository root with portable downloads in downloads/.
set -euo pipefail
version=$(tr -d '\r\n' < scripts/version.txt)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
app="$tmp/image/Quiet Move.app"
resources="$app/Contents/Resources"
bin="$app/Contents/MacOS/QuietMove"
mkdir -p "$resources" "$(dirname "$bin")" "$tmp/logo.iconset"
tar -xzf "downloads/QuietMove-Mac-Intel-$version.tar.gz" -C "$resources" NOTICES.txt START-HERE.txt
for size in 16 32 128 256 512; do
  prefix="$tmp/logo.iconset/icon_${size}x${size}"
  sips -z "$size" "$size" cmd/quietmove/icons/logo.png --out "$prefix.png"
  sips -z "$((size*2))" "$((size*2))" cmd/quietmove/icons/logo.png --out "$prefix@2x.png"
done
iconutil -c icns "$tmp/logo.iconset" -o "$resources/logo.icns"
cat > "$app/Contents/Info.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>CFBundleIdentifier</key><string>io.github.trydalv.quietmove</string>
<key>CFBundleName</key><string>Quiet Move</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleExecutable</key><string>QuietMove</string>
<key>CFBundleIconFile</key><string>logo.icns</string>
<key>CFBundleShortVersionString</key><string>$(echo "$version" | cut -d- -f1 | cut -c2-)</string>
<key>CFBundleVersion</key><string>$(echo "$version" | cut -d- -f1 | cut -c2-)</string>
</dict></plist>
EOF
plutil -lint "$app/Contents/Info.plist"
tar -xzf "downloads/QuietMove-Mac-Intel-$version.tar.gz" -C "$tmp" QuietMove
mv "$tmp/QuietMove" "$tmp/amd64"
tar -xzf "downloads/QuietMove-Mac-Apple-Silicon-M-Series-$version.tar.gz" -C "$tmp" QuietMove
mv "$tmp/QuietMove" "$tmp/arm64"
lipo -create "$tmp/arm64" "$tmp/amd64" -output "$bin"
codesign --force --sign - "$app"
ln -s /Applications "$tmp/image/Applications"
hdiutil create -volname "Quiet Move" -srcfolder "$tmp/image" -format UDZO -ov "downloads/QuietMove-Mac-Universal-$version.dmg"
