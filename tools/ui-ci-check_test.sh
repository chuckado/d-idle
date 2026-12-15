#!/bin/bash
# Tests for tools/ui-ci-check.sh on a temp copy of the pin files (no Flutter SDK needed).
set -uo pipefail
here=$(cd "$(dirname "$0")" && pwd)
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
fail=0
ok() { echo "ok   $1"; }
bad() { echo "FAIL $1"; fail=1; }
mk() { rm -rf "$t/ui"; mkdir "$t/ui"; cp "$here/../ui/pubspec.lock" "$here/../ui/.flutter-version" "$t/ui/"; }
run() { UI_DIR=$t/ui UI_PINS=${PINS:-$here/../release/ui-pins.json} UI_CI_NO_PUB=1 "$here/ui-ci-check.sh" >"$t/out" 2>&1; echo $?; }
expect() { # name want-rc
	local rc; rc=$(run)
	if [ "$rc" = "$2" ]; then ok "$1"; else bad "$1 (rc=$rc want $2: $(cat "$t/out"))"; fi
}
mk; expect pass 0
grep -q 'OK' "$t/out" && ok summary-line || bad summary-line
mk; echo "# drift" >>"$t/ui/pubspec.lock"; expect lock-mismatch 1
mk; echo 3.0.0 >"$t/ui/.flutter-version"; expect version-mismatch 1
mk; rm "$t/ui/pubspec.lock"; expect missing-lock 2
mk; PINS=$t/none.json expect missing-pins 2
bun() { # name want-rc dir
	UI_DIR=$t/ui UI_PINS=$here/../release/ui-pins.json UI_CI_NO_PUB=1 "$here/ui-ci-check.sh" --bundle "$3" >"$t/out" 2>&1; local rc=$?
	if [ "$rc" = "$2" ]; then ok "$1"; else bad "$1 (rc=$rc want $2: $(cat "$t/out"))"; fi
}
mkb() { rm -rf "$t/b"; mkdir -p "$t/b/flutter_assets"; echo notices | gzip >"$t/b/flutter_assets/NOTICES.Z"; }
mk; mkb; bun bundle-clean 0 "$t/b"
mkb; : >"$t/b/flutter_assets/hangul.txt"; bun bundle-hangul-file 1 "$t/b"
mkb; echo 'Creative Commons Attribution-ShareAlike 3.0' | gzip >"$t/b/flutter_assets/NOTICES.Z"; bun bundle-ccbysa 1 "$t/b"
mkb; bun bundle-missing-dir 2 "$t/nope"
exit $fail
