#!/bin/sh
# d.idle-ui.app in the shape of tools/macapp.sh (Info.plist keys, NSHighResolutionCapable), ad hoc signed with the hardened runtime.
# Usage: make_app.sh OUT_DIR   (run on the Mac after build.sh; fonts/ must exist next to main.c)
set -eu
cd "$(dirname "$0")"
out=${1:?out dir}; app=$out/d.idle-ui.app
rm -rf "$app"; mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
cp didle-raylib "$app/Contents/MacOS/didle-raylib"; cp panel.fs "$app/Contents/Resources/"; cp -R fonts "$app/Contents/Resources/fonts"
cat > "$app/Contents/Info.plist" <<'P'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleExecutable</key><string>didle-raylib</string>
<key>CFBundleIdentifier</key><string>local.didle.ui.raylibspike</string>
<key>CFBundleName</key><string>d.idle-ui</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleShortVersionString</key><string>0.0.0</string>
<key>LSMinimumSystemVersion</key><string>15.0</string>
<key>NSHighResolutionCapable</key><true/>
</dict></plist>
P
printf 'APPL????' > "$app/Contents/PkgInfo"
codesign --force --sign - --options runtime "$app/Contents/MacOS/didle-raylib"
codesign --force --sign - --options runtime "$app"
codesign --verify --deep --strict --verbose=2 "$app"
