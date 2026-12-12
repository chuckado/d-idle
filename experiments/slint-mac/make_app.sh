#!/bin/bash
# Builds d.idle-ui.app around the release binary in the way tools/macapp.sh builds d.idle.app (Info.plist from the same
# template fields, PkgInfo), signs it ad hoc inside out and verifies. Run on the Mac, in this directory, after
# `cargo build --release --features window`.  Usage: make_app.sh [version]
set -eu
v=${1:-0.0.0-spike}
app=d.idle-ui.app
rm -rf "$app"; mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
cp target/release/didle-slint "$app/Contents/MacOS/didle-ui"; chmod 755 "$app/Contents/MacOS/didle-ui"
cat > "$app/Contents/Info.plist" <<PL
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleDevelopmentRegion</key><string>en</string>
<key>CFBundleExecutable</key><string>didle-ui</string>
<key>CFBundleIdentifier</key><string>app.didle.ui</string>
<key>CFBundleInfoDictionaryVersion</key><string>6.0</string>
<key>CFBundleName</key><string>d.idle</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleShortVersionString</key><string>$v</string>
<key>CFBundleVersion</key><string>$v</string>
<key>LSApplicationCategoryType</key><string>public.app-category.utilities</string>
<key>LSMinimumSystemVersion</key><string>15.0</string>
<key>NSHighResolutionCapable</key><true/>
</dict></plist>
PL
printf 'APPL????' > "$app/Contents/PkgInfo"
# ad hoc, hardened runtime like tools/macsign.sh (no entitlements): the inner binary first, then the app
codesign --force --options runtime --sign - "$app/Contents/MacOS/didle-ui"
codesign --force --options runtime --sign - "$app"
codesign --verify --deep --strict --verbose=2 "$app" && echo "codesign verify: OK"
codesign -dv --verbose=2 "$app" 2>&1 | grep -E 'Identifier|flags|Signature|Format'
du -sk "$app" | awk '{print "bundle_kb=" $1}'
ls -l "$app/Contents/MacOS/didle-ui" | awk '{print "binary_bytes=" $5}'
