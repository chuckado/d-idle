#!/usr/bin/env bash
# Tests of tools/buildstamp.sh (the BUILD stamp of tools/macapp.sh): fakes only, no signing.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
fail() { echo "FAIL: $*" >&2; exit 1; }
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
st() { "$here/buildstamp.sh" "$1"; }
mkb() { mkdir -p "$1/bin" "$1/d2d"; printf '1.2.3\nbot-commit abc\n' > "$1/VERSION"; printf 'didle' > "$1/didle"; printf 'ui1' > "$1/bin/ui"; ln -s ../didle "$1/bin/link"; }
mkb "$t/a"
s1=$(st "$t/a"); s2=$(st "$t/a")
case $s1 in sha256:????????????????????????????????????????????????????????????????) ;; *) fail "format: $s1" ;; esac
[ "$s1" = "$s2" ] || fail "not repeatable"
# only a file under bin/ changes (didle and VERSION identical): the stamp must change
printf 'ui2' > "$t/a/bin/ui"; s3=$(st "$t/a")
[ "$s3" != "$s1" ] || fail "bin/ change not seen"
# only a mode changes
printf 'ui1' > "$t/a/bin/ui"; [ "$(st "$t/a")" = "$s1" ] || fail "restore did not restore"
chmod 755 "$t/a/bin/ui"; [ "$(st "$t/a")" != "$s1" ] || fail "mode change not seen"
chmod 644 "$t/a/bin/ui"
# symlink target changes
rm "$t/a/bin/link"; ln -s ../VERSION "$t/a/bin/link"; [ "$(st "$t/a")" != "$s1" ] || fail "symlink target change not seen"
# order independent: same tree created in another order
mkdir -p "$t/b/d2d" "$t/b/bin"; ln -s ../didle "$t/b/bin/link"; printf 'ui1' > "$t/b/bin/ui"; printf 'didle' > "$t/b/didle"; printf '1.2.3\nbot-commit abc\n' > "$t/b/VERSION"
chmod 644 "$t/b/bin/ui"
[ "$(st "$t/b")" = "$s1" ] || fail "creation order changes the stamp"
# BUILD itself is excluded
printf 'x' > "$t/b/BUILD"; [ "$(st "$t/b")" = "$s1" ] || fail "BUILD file counted"
echo "buildstamp_test: ok"
