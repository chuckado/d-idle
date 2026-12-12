#!/bin/bash
# Re-sign a Flutter macOS .app ad hoc, inside-out, and verify it (card 54800, docs/research/flutter-codesign-recipe-2026-12-10.md).
# usage: resign-adhoc.sh path/to/App.app   (macOS only; signs in place, so run it on a copy)
set -eu
app=${1:?usage: resign-adhoc.sh App.app}
[ -d "$app/Contents" ] || { echo "not an app bundle: $app" >&2; exit 2; }
sign() { codesign --force --sign - --timestamp=none "$@"; }
# 1. nested code, deepest first: dylibs and helper executables, then frameworks (versioned frameworks are signed as the bundle, not per file)
for d in Frameworks PlugIns Helpers XPCServices; do
	[ -d "$app/Contents/$d" ] || continue
	for x in "$app/Contents/$d"/*.dylib "$app/Contents/$d"/*.xpc "$app/Contents/$d"/*.appex; do [ -e "$x" ] && sign "$x"; done
	for x in "$app/Contents/$d"/*.framework; do [ -e "$x" ] && sign "$x"; done
done
# 2. the app itself last: its seal records the cdhash of every nested item
sign "$app"
# 3. both checks: strict+deep on the bundle, and each nested framework alone
codesign --verify --strict --deep --verbose=2 "$app"
for x in "$app/Contents/Frameworks"/*.framework; do [ -e "$x" ] && codesign --verify --strict --verbose=2 "$x"; done
echo "resign-adhoc: ok $app"
