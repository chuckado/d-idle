#!/usr/bin/env bash
# Dry-run test of tools/macapp.sh (no Mac, no keychain, no network).
set -eu
here=$(cd "$(dirname "$0")" && pwd)
fail() { echo "FAIL: $*" >&2; exit 1; }
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
b="$t/didle-1.2.3"; mkdir -p "$b/bin" "$b/d2d/lib"; printf '1.2.3\nd2d-commit x\n' > "$b/VERSION"
: > "$t/launcher"; : > "$t/menubar"
id="Developer ID Application: T (ABC)"

env -u MACSIGN_IDENTITY "$here/macapp.sh" --dry-run --launcher "$t/launcher" --menubar "$t/menubar" "$b" >/dev/null 2>&1 && fail "missing identity accepted"
MACSIGN_IDENTITY=- "$here/macapp.sh" --dry-run --launcher "$t/launcher" --menubar "$t/menubar" "$b" >/dev/null 2>&1 && fail "ad hoc identity accepted"
MACSIGN_IDENTITY="Apple Development: x (ABC)" "$here/macapp.sh" --dry-run --launcher "$t/launcher" --menubar "$t/menubar" "$b" >/dev/null 2>&1 && fail "Apple Development accepted"
MACSIGN_IDENTITY="$id" "$here/macapp.sh" --dry-run --notarize --launcher "$t/launcher" --menubar "$t/menubar" "$b" >/dev/null 2>&1 && fail "notarize without profile accepted"
CI=true "$here/macapp.sh" --dry-run --adhoc-test --launcher "$t/launcher" --menubar "$t/menubar" "$b" >/dev/null 2>&1 && fail "adhoc-test accepted in CI"
mkdir "$b/data"; MACSIGN_IDENTITY="$id" "$here/macapp.sh" --dry-run --launcher "$t/launcher" --menubar "$t/menubar" "$b" >/dev/null 2>&1 && fail "bundle with data accepted"; rmdir "$b/data"
printf 'dev\n' > "$b/VERSION"; MACSIGN_IDENTITY="$id" "$here/macapp.sh" --dry-run --launcher "$t/launcher" --menubar "$t/menubar" "$b" >/dev/null 2>&1 && fail "dev version accepted"
printf '1.2.3\n' > "$b/VERSION"

o=$(MACSIGN_IDENTITY="$id" MACSIGN_NOTARY_PROFILE=p "$here/macapp.sh" --dry-run --notarize --dmg --launcher "$t/launcher" --menubar "$t/menubar" "$b") || fail "dry-run"
ord() { printf '%s\n' "$o" | grep -n -- "$1" | head -1 | cut -d: -f1; }
n1=$(ord 'macsign.sh --sign-only'); n2=$(ord 'sign .*Contents/MacOS/d.idle$'); n3=$(ord 'sign .*d.idle.app$')
[ -n "$n1" ] && [ -n "$n2" ] && [ -n "$n3" ] || fail "missing sign steps: $o"
[ "$n1" -lt "$n2" ] && [ "$n2" -lt "$n3" ] || fail "not inside-out"
case $o in *"--options runtime --timestamp --sign $id"*"codesign --verify --deep --strict"*"notarytool submit"*"stapler staple"*"hdiutil create -volname d.idle 1.2.3"*"UDZO"*"stapler staple"*) ;; *) fail "step order: $o" ;; esac
case $o in *"bundle/BUILD"*"buildstamp.sh"*|*"buildstamp.sh"*"bundle/BUILD"*) ;; *) fail "no buildstamp.sh BUILD step" ;; esac
# the helper is signed (hardened runtime) before the launcher and the app; without --menubar it is compiled with swiftc
m=$(ord 'sign .*Contents/MacOS/d.idle-menubar$')
[ -n "$m" ] && [ "$m" -lt "$n2" ] && [ "$m" -gt "$n1" ] || fail "helper not signed inside-out"
case $o in *"--options runtime --timestamp --identifier app.didle.app.menubar --sign $id"*) ;; *) fail "helper without hardened runtime" ;; esac
s2=$(MACSIGN_IDENTITY="$id" "$here/macapp.sh" --dry-run --launcher "$t/launcher" "$b") || fail "dry-run without --menubar"
case $s2 in *"swiftc -O -swift-version 5 -o "*"release/macos/menubar/main.swift"*) ;; *) fail "no swiftc step: $s2" ;; esac
case $o in *"ln -s /Applications"*) ;; *) fail "step order: $o" ;; esac
case $o in *'spctl -a -vvv -t open --context context:primary-signature'*) ;; *) fail "no dmg spctl" ;; esac
case $o in *"AppIcon.icns"*"Info.plist"*) ;; *) ;; esac
a=$("$here/macapp.sh" --dry-run --adhoc-test --launcher "$t/launcher" --menubar "$t/menubar" "$b") || fail "adhoc dry-run"
case $a in *"--options runtime"*) fail "adhoc used the hardened runtime" ;; esac
# the app is not in the games category (card trayquit: a games category made macOS treat the menu bar helper as a game)
grep -q "public.app-category.utilities" release/macos/Info.plist.in && ! grep -q 'app-category.games' release/macos/Info.plist.in || { echo "macapp_test: Info.plist.in category must be utilities"; exit 1; }
# --ffmpeg: copied to bin/ffmpeg in the bundle copy before the stamp; a placeholder pin is refused outside --adhoc-test
f="$t/ffmpeg"; printf 'x' > "$f"
o=$(MACSIGN_IDENTITY="$id" "$here/macapp.sh" --dry-run --launcher "$t/launcher" --menubar "$t/menubar" --ffmpeg "$f" "$b") || fail "ffmpeg dry-run"
case $o in *"cp $f "*"/bundle/bin/ffmpeg"*"chmod 755 "*"/bundle/bin/ffmpeg"*) ;; *) fail "ffmpeg not placed: $o" ;; esac
echo "macapp_test: ok"
