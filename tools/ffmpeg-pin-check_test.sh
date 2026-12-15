#!/usr/bin/env bash
# Offline test of tools/ffmpeg-pin-check.sh against the committed manifest and mutated copies.
set -u
cd "$(dirname "$0")/.."
s=tools/ffmpeg-pin-check.sh; m=release/macos/ffmpeg.manifest
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
fail=0
ok()  { "$@" >"$tmp/o" 2>&1 || { echo "FAIL (want ok): $*"; cat "$tmp/o"; fail=1; }; }
bad() { "$@" >"$tmp/o" 2>&1 && { echo "FAIL (want error): $*"; fail=1; }; }
mut() { sed "$1" "$m" > "$tmp/m"; }

ok bash $s
# the placeholder must be refused at release time; use a temp copy so this case does not depend on the real pin
sed "s/^sha256=.*/sha256=REPLACE_WITH_SHA256_OF_THE_BUILT_UNSIGNED_FFMPEG_AFTER_THE_FIRST_DRY_RUN/" "$m" > "$tmp/ph"
bad bash $s --require-binary-pin "$tmp/ph"
ok bash $s --require-binary-pin $m
mut "s/^sha256=.*/sha256=$(printf 'a%.0s' $(seq 64))/"; ok bash $s --require-binary-pin "$tmp/m"
mut 's/^sha256=.*/sha256=abc/'; bad bash $s "$tmp/m"
mut 's/^source_sha256=.*/source_sha256=1a4d/'; bad bash $s "$tmp/m"
mut 's/^source_sha256=.*/source_sha256=1A4D394AE63D190A526CD052EB4415C156B5C5E2DF37EFAB41A7DE0B8FDE2433/'; bad bash $s "$tmp/m"
mut 's/^source_url=.*/source_url=http:\/\/ffmpeg.org\/releases\/ffmpeg-9.1.tar.xz/'; bad bash $s "$tmp/m"
mut 's/^source_url=.*/source_url=https:\/\/example.org\/ffmpeg-9.1.tar.xz/'; bad bash $s "$tmp/m"
mut 's/^configure=/configure=--enable-gpl /'; bad bash $s "$tmp/m"
mut 's/^configure=/configure=--enable-version3 /'; bad bash $s "$tmp/m"
mut 's/ --enable-encoder=h264_videotoolbox//'; bad bash $s "$tmp/m"
mut 's/ --disable-everything//'; bad bash $s "$tmp/m"
mut 's/^license=.*/license=gpl/'; bad bash $s "$tmp/m"
mut 's/^patches=.*/patches=local.patch/'; bad bash $s "$tmp/m"
mut '/^expect_encoders=/d'; bad bash $s "$tmp/m"
mut 's/^expect_buildconf_absent=.*/expect_buildconf_absent=--enable-libx264/'; bad bash $s "$tmp/m"
# macapp.sh still reads sha256= from this manifest: a 64-hex pin must reach its check (the file here is not a Mach-O)
[ "$(sed -n 's/^sha256=//p' $m | head -n 1)" != "" ] || { echo "FAIL: no sha256= for macapp.sh"; fail=1; }
[ $fail = 0 ] && echo "ffmpeg-pin-check_test: ok"
exit $fail
