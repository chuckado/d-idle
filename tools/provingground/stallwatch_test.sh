#!/bin/bash
# Offline test of stallwatch.sh with fake bot logs and a fake clock (no game).
set -u
here=$(cd "$(dirname "$0")" && pwd); S=$here/stallwatch.sh
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT; fails=0
ok() { echo "ok   $1"; }; bad() { echo "FAIL $1"; fails=$((fails+1)); }
pace() { printf '{"msg":"pace","virtual":%s000000000}\n' "$1"; }
# normal ledger: virtual advances every sample
pace 100 > "$T/a.log"; out=$($S eval "$T/a.log" "$T/a.st" 600 1000); rc=$?
pace 160 >> "$T/a.log"; out2=$($S eval "$T/a.log" "$T/a.st" 600 1700); rc2=$?
[ $rc = 0 ] && [ $rc2 = 0 ] && [ -z "$out$out2" ] && ok "advancing clock: no stall" || bad "advancing: $rc $rc2 $out $out2"
# frozen clock
pace 42524 > "$T/b.log"; $S eval "$T/b.log" "$T/b.st" 600 1000 >/dev/null
out=$($S eval "$T/b.log" "$T/b.st" 600 1500); rc=$?
[ $rc = 0 ] && ok "frozen 500 s: below the limit" || bad "early: $rc"
out=$($S eval "$T/b.log" "$T/b.st" 600 1600); rc=$?
[ $rc = 75 ] && echo "$out" | grep -q '^STALLED: virtual clock frozen at 42524 s since ' && ok "frozen 600 s: STALLED line, exit 75" || bad "frozen: $rc $out"
# no pace line yet: not judged
echo '{"msg":"other"}' > "$T/c.log"; $S eval "$T/c.log" "$T/c.st" 0 5; [ $? = 0 ] && ok "no pace sample: not judged" || bad "nopace"
# poll: fake run that freezes; the watcher marks RUN.txt and stops our own sleeper
D=$T/row; mkdir -p "$D/out"; echo "row r" > "$D/RUN.txt"; pace 7 > "$D/out/x.bot.log"
sleep 30 & sp=$!
$S poll "$D" "$sp" 2 1; rc=$?
wait "$sp" 2>/dev/null
[ $rc = 75 ] && grep -q '^STALLED' "$D/RUN.txt" && grep -q '^INVALID-STALLED' "$D/RUN.txt" && ! kill -0 "$sp" 2>/dev/null && ok "poll: marks row, exits 75, run stopped" || bad "poll: $rc $(cat "$D/RUN.txt")"
# the STALLED timestamp through the portable date (the path macOS takes), fixed epoch 1000 = 1969-12-31 19:16:40 EST
pace 5 > "$T/d.log"; echo "5000000000 1000" > "$T/d.st"
out=$(PT_FORCE_FALLBACK=1 $S eval "$T/d.log" "$T/d.st" 600 1700); rc=$?
[ $rc = 75 ] && echo "$out" | grep -q 'since 1969-12-31 19:16:40 EST (unchanged for 700 s wall)' && ok "fallback date: STALLED timestamp" || bad "fallback date: $rc $out"
[ "$fails" = 0 ] && echo "all ok" || { echo "$fails failed"; exit 1; }
