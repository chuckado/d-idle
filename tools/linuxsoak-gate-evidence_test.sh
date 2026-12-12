#!/usr/bin/env bash
# Self-test of tools/linuxsoak-gate-evidence.sh with synthetic out folders (no bundle, no game, no M4).
set -eu
here=$(cd "$(dirname "$0")" && pwd); ev=$here/linuxsoak-gate-evidence.sh
fail() { echo "FAIL: $*" >&2; exit 1; }
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
SHA=997cf512b7e9a4ae4fcd499d61f3a1ef2eb2fef29afcf0923c00ab84c2b61416
BIND="binding at=%s bot=1767faa24f671d28bb8d724fca3ad3db8e7fd1b8 repo=1767faa24f671d28bb8d724fca3ad3db8e7fd1b8 didle_sha256=aa bundle_sha256=$SHA cfg=bfaf8094fdc6 expected=bfaf8094fdc6 features=ok"
# mk NAME SAMPLES PLANNED PARKED(0|1) FINISHED(0|1) [extra line]
mk() {
  d=$tmp/$1; mkdir "$d"; L=$d/samples.log
  printf '2026-12-10 09:00:00 start ts=1000\n2026-12-10 09:00:00 planned %s samples x 600s = 480 min\n' "$3" > "$L"
  printf "2026-12-10 09:00:20 $BIND\n" start >> "$L"
  i=1; while [ "$i" -le "$2" ]; do
    ts=$((1000 + i * 600))
    { echo "2026-12-10 10:00:00 sample $i of $3"; echo '"running": true'
      echo "2026-12-10 10:00:00 progress ts=$ts clvl=$((3 + i / 4)) area=3 kills=$((i * 40)) deaths=0 xp=$((i * 500))"
      echo "2026-12-10 10:00:00 disk datafreeMB=9000 homefreeMB=9000 logkb=3000"
      echo "2026-12-10 10:00:00 plan name=x source=default stat=0 skill=0 ts=$ts"
      echo "2026-12-10 10:00:00 playcap enabled=true remainingSec=0 parked=$4"
      echo "2026-12-10 10:00:00 trip ts=$ts autoalloc=3 merc=rogue def=8 br=1100 measured=0 flags=--vault-pay,--read-combat,--item-verbs torso=1"
      echo "5 800000 01:00 /b/d2d/d2d"; } >> "$L"
    i=$((i + 1))
  done
  [ -z "${6:-}" ] || echo "$6" >> "$L"
  if [ "$5" = 1 ]; then printf '2026-12-10 17:00:00 stop exit 0\n2026-12-10 17:00:20 after stop: no bundle process left\n' >> "$L"; printf "2026-12-10 17:00:30 $BIND\n" end >> "$L"; echo 'ok' > "$d/d2bot.log"; fi
}
mk dok 48 48 false 1
out=$("$ev" "$tmp/dok"); printf '%s\n' "$out" | grep -q '^GATE G2: MET' || fail "full run should be MET: $out"
mk dip 8 48 false 0
out=$("$ev" "$tmp/dip"); printf '%s\n' "$out" | grep -q '^GATE G2: PARTIAL.*not finished' || fail "in progress should be PARTIAL"
mk dshort 12 12 false 1; out=$("$ev" "$tmp/dshort"); printf '%s\n' "$out" | grep -q '^GATE G2: PARTIAL.*not 8 h' || fail "short run"
mk dtrip 20 48 false 1 '2026-12-10 12:00:00 TRIPWIRE: h4: x'; out=$("$ev" "$tmp/dtrip"); printf '%s\n' "$out" | grep -q '^GATE G2: PARTIAL.*tripwire' || fail "tripped run"
mk dbad 48 48 false 1; sed -i 's/bot=1767faa24f/bot=deadbeef0/' "$tmp/dbad/samples.log"; out=$("$ev" "$tmp/dbad"); printf '%s\n' "$out" | grep -q '^GATE G2: PARTIAL.*binding' || fail "bad binding"
mk dlow 48 48 false 1; sed -i 's/clvl=[0-9]* area/clvl=11 area/' "$tmp/dlow/samples.log"; out=$("$ev" "$tmp/dlow"); printf '%s\n' "$out" | grep -q '^GATE G2: PARTIAL.*clvl' || fail "low final clvl"
out=$("$ev" "$tmp/dok/.."/dok/); printf '%s\n' "$out" | grep -q '^GATE G2: MET' || fail "dir with samples.log"
if [ -d "$HOME/.cache/linuxsoak4/run-D/out" ]; then out=$("$ev" "$HOME/.cache/linuxsoak4/run-D/out"); printf '%s\n' "$out" | grep -q '^GATE G2: PARTIAL' || fail "old run-D must be PARTIAL"; fi
# frozen virtual clock (soakfreeze): a STALLED line fails criterion 10; a moving clock does not
mk dfrz 48 48 false 1 '2026-12-10 12:00:00 vclock virtual=900
2026-12-10 12:10:00 vclock virtual=900
2026-12-10 12:10:00 STALLED: virtual clock frozen at 900 s since 2026-12-10 12:00:00 EST (unchanged for 600 s wall)'
out=$("$ev" "$tmp/dfrz"); printf '%s\n' "$out" | grep -q '^GATE G2: PARTIAL.*10-vclock=FAIL.*STALLED: virtual clock frozen at 900 s' || fail "frozen clock must fail criterion 10: $out"
mk dmov 48 48 false 1 '2026-12-10 12:00:00 vclock virtual=900
2026-12-10 12:10:00 vclock virtual=1500'
out=$("$ev" "$tmp/dmov"); printf '%s\n' "$out" | grep -q '^GATE G2: MET' || fail "moving clock must stay MET: $out"
echo "linuxsoak-gate-evidence_test: ok"
