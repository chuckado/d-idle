#!/bin/bash
# UI CI pin check, shared by the ui-mac and ui-linux jobs.
#
# Verifies against release/ui-pins.json: ui/.flutter-version equals the pinned
# Flutter version, sha256 of ui/pubspec.lock equals the pinned hash, the
# media_kit versions in the lock equal the pins, and (when a Flutter SDK is on
# PATH) the SDK commit matches and `flutter pub get --enforce-lockfile` works.
# Without an SDK the pub step is skipped with a message (still exit 0).
#
# RULE: bump the pin in the same commit that changes ui/pubspec.lock (or
# ui/.flutter-version). New hash: sha256sum ui/pubspec.lock.
#
# Exit codes: 0 all checks passed (or pub step skipped), 1 a pin mismatch or a
# failing pub get, 2 usage or missing/unreadable input file.
# Env (tests): UI_DIR (default ui), UI_PINS (default release/ui-pins.json),
# UI_CI_NO_PUB=1 skips the SDK steps.
# Optional bundle licence check: `--bundle DIR` (or env UI_BUNDLE) names a built
# app or bundle; it fails when a file named *hangul* exists under it or when
# flutter_assets/NOTICES.Z holds CC BY-SA text (owner decision
# 2026-12-14: characters' hangul.txt is non-shipped test data). Absent: skipped.
set -uo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
ui=${UI_DIR:-$root/ui}
pins=${UI_PINS:-$root/release/ui-pins.json}
bundle=${UI_BUNDLE:-}
while [ $# -gt 0 ]; do
	case $1 in
	--bundle) [ $# -ge 2 ] || { echo "ui-ci-check: --bundle needs a directory" >&2; exit 2; }; bundle=$2; shift 2 ;;
	*) echo "ui-ci-check: unknown argument $1" >&2; exit 2 ;;
	esac
done

for f in "$pins" "$ui/.flutter-version" "$ui/pubspec.lock"; do
	[ -r "$f" ] || { echo "ui-ci-check: cannot read $f" >&2; exit 2; }
done
pin() { python3 -I -c 'import json,sys; d=json.load(open(sys.argv[1]))
for k in sys.argv[2].split("."): d=d[k]
print(d)' "$pins" "$1" 2>/dev/null; }
want_ver=$(pin flutter.version); want_sha=$(pin flutter.commit); want_lock=$(pin pubspec_lock_sha256)
if [ -z "$want_ver" ] || [ -z "$want_sha" ] || [ -z "$want_lock" ]; then
	echo "ui-ci-check: $pins is missing flutter.version, flutter.commit or pubspec_lock_sha256" >&2; exit 2
fi

bad=0
fail() { echo "ui-ci-check: $1" >&2; bad=1; }

have_ver=$(tr -d ' \t\r\n' <"$ui/.flutter-version")
[ "$have_ver" = "$want_ver" ] || fail ".flutter-version is $have_ver, pin is $want_ver"

have_lock=$(sha256sum "$ui/pubspec.lock" | cut -d' ' -f1)
[ "$have_lock" = "$want_lock" ] || fail "pubspec.lock sha256 is $have_lock, pin is $want_lock (bump release/ui-pins.json in the same commit as the lock)"

for p in media_kit media_kit_video media_kit_libs_linux media_kit_libs_macos_video; do
	w=$(pin media_kit.$p)
	h=$(awk -v n="  $p:" '$0==n{f=1;next} f&&/^    version:/{gsub(/"/,"",$2);print $2;exit}' "$ui/pubspec.lock")
	[ "$h" = "$w" ] || fail "$p is ${h:-absent} in the lock, pin is $w"
done

pub=skipped
if [ -n "${UI_CI_NO_PUB:-}" ] || ! command -v flutter >/dev/null 2>&1; then
	echo "ui-ci-check: no Flutter SDK on PATH (or UI_CI_NO_PUB set): skipping SDK commit and pub get checks"
else
	rev=$(flutter --version --machine 2>/dev/null | python3 -I -c 'import json,sys; print(json.load(sys.stdin).get("frameworkRevision",""))')
	[ "$rev" = "$want_sha" ] || fail "flutter SDK revision is ${rev:-unknown}, pin is $want_sha"
	if (cd "$ui" && flutter pub get --enforce-lockfile >/dev/null 2>&1); then pub=ok; else pub=failed; fail "flutter pub get --enforce-lockfile failed"; fi
fi

if [ -z "$bundle" ]; then
	echo "ui-ci-check: no --bundle (or UI_BUNDLE): skipping bundle licence check"
elif [ ! -d "$bundle" ]; then
	echo "ui-ci-check: bundle $bundle is not a directory" >&2; exit 2
else
	hits=$(find "$bundle" -iname '*hangul*' 2>/dev/null)
	[ -z "$hits" ] || fail "bundle holds a file named hangul (CC BY-SA test data): $(echo "$hits" | head -n 3 | tr '\n' ' ')"
	while IFS= read -r n; do
		if gzip -dc "$n" 2>/dev/null | grep -qi -e 'Attribution-ShareAlike' -e 'CC BY-SA'; then
			fail "$n contains CC BY-SA text"
		fi
	done < <(find "$bundle" -path '*flutter_assets/NOTICES.Z' 2>/dev/null)
fi

if [ $bad -eq 0 ]; then echo "ui-ci-check: OK flutter=$want_ver lock=${have_lock:0:12} pub=$pub"; exit 0; fi
echo "ui-ci-check: FAIL flutter=$have_ver lock=${have_lock:0:12} pub=$pub"; exit 1
