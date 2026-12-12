#!/usr/bin/env bash
# Self-test of tools/soakvclock.sh (fake bot.log and samples.log, fake clock) and of the macsoak verdict criterion 10.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
fail() { echo "FAIL: $*" >&2; exit 1; }
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
pace() { printf '{"msg":"pace","virtual":%s}\n' "$1" >> "$tmp/bot.log"; }
s() { "$here/soakvclock.sh" "$tmp/samples.log" "$tmp/bot.log" "$tmp/st" 600 "$1"; }
: > "$tmp/samples.log"
s 1000                       # no pace line yet: nothing written
[ ! -s "$tmp/samples.log" ] || fail "no pace line must write nothing"
pace 5000000000000; s 1000; s 1300
grep -q STALLED "$tmp/samples.log" && fail "5 min frozen is under the limit"
s 1600
grep -q 'STALLED: virtual clock frozen at 5000 s' "$tmp/samples.log" || fail "10 min frozen must write the marker"
v() { TRIP_SHIPPED=0 "$here/macsoak.sh" --verdict-only "$tmp"; }
echo "2026-12-10 10:00:00 sample 1 of 1" >> "$tmp/samples.log"
v | grep -q ' 10-vclock=FAIL(STALLED: virtual clock frozen at 5000 s' || fail "verdict must fail 10-vclock: $(v)"
# a moving clock: no marker, PASS
rm -f "$tmp/st" "$tmp/samples.log" "$tmp/bot.log"; : > "$tmp/samples.log"
pace 1000000000000; s 1000; pace 1600000000000; s 1600; pace 2200000000000; s 2200
grep -q STALLED "$tmp/samples.log" && fail "moving clock must not stall"
echo "2026-12-10 10:00:00 sample 1 of 1" >> "$tmp/samples.log"
v | grep -q ' 10-vclock=PASS$' || fail "moving clock: want 10-vclock=PASS: $(v)"
echo "soakvclock_test: ok"
