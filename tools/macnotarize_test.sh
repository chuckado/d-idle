#!/usr/bin/env bash
# Test of tools/macnotarize.sh: it prints the steps in order and runs nothing.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
fail() { echo "FAIL: $*" >&2; exit 1; }
o=$("$here/macnotarize.sh" --version 1.2.3 /x/d.idle.app) || fail "run"
case $o in *"macsign.sh --audit"*"codesign --verify --deep --strict"*"notarytool submit '<OUT_DIR>/d.idle-1.2.3-app.zip' --keychain-profile \"\$MACSIGN_NOTARY_PROFILE\" --wait"*"stapler staple '/x/d.idle.app'"*"stapler validate '/x/d.idle.app'"*"hdiutil create"*"notarytool submit '<OUT_DIR>/d.idle-1.2.3.dmg'"*"stapler staple '<OUT_DIR>/d.idle-1.2.3.dmg'"*"spctl -a -vvv -t open"*) ;; *) fail "steps or order: $o" ;; esac
"$here/macnotarize.sh" >/dev/null 2>&1 && fail "no app accepted"
echo "macnotarize_test: ok"
