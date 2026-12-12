#!/usr/bin/env bash
# Tripwire tests of tools/macsoak.sh (card soaktrip): synthetic samples.log files judged by `--verdict-only`, no bundle, no game.
# Each checkpoint (minute 10, hour 1, hour 2, hour 4, hour 8) has a pass case and one fail case per criterion, and a missing
# input must FAIL (never PASS/UNKNOWN).
set -eu
here=$(cd "$(dirname "$0")" && pwd)
fail() { echo "FAIL: $*" >&2; exit 1; }
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
FL=--vault-pay,--read-combat,--item-verbs

# mk NAME: start a folder; rec NAME ELAPSED_S CLVL AREA KILLS PLANSRC AUTOALLOC MERC DEF MEASURED FLAGS appends one sample.
# An empty argument is a missing input (the field is written empty or the line says unavailable).
mk() { mkdir "$tmp/$1"; printf '2026-12-09 10:30:34 start: Hero Sorceress game=/g plan=default\n2026-12-09 10:30:34 start ts=1000\n' > "$tmp/$1/samples.log"; sn=0; }
rec() {
  d=$tmp/$1; sn=$((sn + 1)); ts=$((1000 + $2))
  { echo "2026-12-09 11:00:00 sample $sn of 99"
    if [ -n "$3" ]; then echo "2026-12-09 11:00:00 progress ts=$ts clvl=$3 area=$4 kills=$5 deaths=0 xp=1"; else echo "2026-12-09 11:00:00 progress ts=$ts unavailable"; fi
    if [ -n "$6" ]; then echo "2026-12-09 11:00:00 plan name=x source=$6 stat=0 skill=0 ts=$ts"; else echo "2026-12-09 11:00:00 plan unavailable ts=$ts"; fi
    echo "2026-12-09 11:00:00 trip ts=$ts autoalloc=$7 merc=$8 def=$9 br=${12:+$((1000 + ${12}))} measured=${10} flags=${11} torso=${13-1}"; } >> "$d/samples.log"
}
v() { "$here/macsoak.sh" --verdict-only "$tmp/$1" | sed -n 's/.* 8-tripwires=\(.*\) 9-config=.*/\1/p'; }
want_pass() { r=$(v "$1"); [ "$r" = PASS ] || fail "$1: want PASS, got $r"; }
want_fail() { r=$(v "$1"); case $r in "FAIL("*"$2"*) ;; *) fail "$1: want FAIL containing '$2', got $r" ;; esac; }
want_na() { r=$(v "$1"); [ "$r" = NA ] || fail "$1: want NA, got $r"; }

# minute 10
mk m10ok;      rec m10ok 650 3 2 80 default 3 none 6 0 $FL;                 want_pass m10ok
mk m10noplan;  rec m10noplan 650 3 2 80 none 3 none 6 0 $FL;                want_fail m10noplan "plan source none"
mk m10noplan2; rec m10noplan2 650 3 2 80 "" 3 none 6 0 $FL;                 want_fail m10noplan2 "plan source missing"
mk m10noalloc; rec m10noalloc 650 3 2 80 default 0 none 6 0 $FL;            want_fail m10noalloc "no point spent"
mk m10noalloc2; rec m10noalloc2 650 3 2 80 default "" none 6 0 $FL;         want_fail m10noalloc2 "auto-alloc count missing"
mk m10meas;    rec m10meas 650 3 2 80 default 3 none 6 1 $FL;               want_fail m10meas "measured env"
mk m10lvl1;    rec m10lvl1 650 1 2 80 default 3 none 6 0 $FL;               want_fail m10lvl1 "hero level 1"
mk m10kills;   rec m10kills 650 3 2 5 default 3 none 6 0 $FL;               want_fail m10kills "kills 5 < 30"
mk m10noprog;  rec m10noprog 650 "" "" "" default 3 none 6 0 $FL;           want_fail m10noprog "hero level missing"
mk m10flag;    rec m10flag 650 3 2 80 default 3 none 6 0 --read-combat,--item-verbs; want_fail m10flag "engine flag --vault-pay missing"
mk m10noflags; rec m10noflags 650 3 2 80 default 3 none 6 0 "";             want_fail m10noflags "engine flag"
mk m10early;   rec m10early 300 1 2 3 none "" none 6 0 "";                  want_na m10early

# hour 1 (the minute-10 record passes first)
h1() { mk "$1"; rec "$1" 650 3 2 80 default 3 none 6 0 $FL; rec "$1" 3650 "$2" 2 900 default 9 none "$3" 0 $FL; }
h1 h1ok 5 20;    want_pass h1ok
h1 h1lvl 3 20;   want_fail h1lvl "clvl 3 < 4"
h1 h1gear 5 6;   want_fail h1gear "no gear equipped"
h1 h1nogear 5 ""; want_fail h1nogear "def missing"
h1 h1nolvl "" 20; want_fail h1nolvl "clvl missing"

# merc: owed only after Blood Raven (br= is the epoch the sampler first saw the kill). rec gets the br value in field 12.
# Before Blood Raven a merc of none passes; 30 min after it fails; and Blood Raven missing at hour 6 fails.
h2() { h1 "$1" 5 20; rec "$1" 7250 7 3 1500 default 20 "$2" 30 0 $FL; }
h2 h2ok rogue;   want_pass h2ok
h2 h2none none;  want_pass h2none          # clvl 7, merc none, Blood Raven not reached: healthy
h2 h2miss "";    want_pass h2miss
mk mrbr;  rec mrbr 650 3 2 80 default 3 none 6 0 $FL; rec mrbr 7250 7 3 1500 default 20 none 30 0 $FL 8000
rec mrbr 9500 8 3 1700 default 22 none 30 0 $FL 8000;   want_pass mrbr     # 1500 s after: inside the 1800 s grace
rec mrbr 10000 8 3 1800 default 22 none 30 0 $FL 8000;  want_fail mrbr "no merc hired 2000s after Blood Raven"
# a merc hired then dead (merc=none again) for over the grace must NOT trip; never hired still trips (mrbr above)
mk mrdead; rec mrdead 650 3 2 80 default 3 none 6 0 $FL; rec mrdead 9000 8 3 1500 default 22 rogue 30 0 $FL 8000
rec mrdead 10500 9 3 1800 default 22 none 30 0 $FL 8000; rec mrdead 11000 9 3 1900 default 22 none 30 0 $FL 8000; want_pass mrdead
# SOAK_MERC_TRIPWIRE=0 waives the check (player-managed merc policy)
mk mrwave; rec mrwave 650 3 2 80 default 3 none 6 0 $FL; rec mrwave 7250 7 3 1500 default 20 none 30 0 $FL 8000; rec mrwave 10000 8 3 1800 default 22 none 30 0 $FL 8000
r=$(SOAK_MERC_TRIPWIRE=0 "$here/macsoak.sh" --verdict-only "$tmp/mrwave" | sed -n 's/.* 8-tripwires=\(.*\) 9-config=.*/\1/p'); [ "$r" = PASS ] || fail "mrwave: want PASS with waiver, got $r"
mk mrok;  rec mrok 650 3 2 80 default 3 none 6 0 $FL; rec mrok 9900 9 3 1700 default 22 rogue 30 0 $FL 8000; want_pass mrok
mk mrmiss; rec mrmiss 650 3 2 80 default 3 none 6 0 $FL; rec mrmiss 9900 9 3 1700 default 22 "" 30 0 $FL 8000; want_fail mrmiss "merc missing"
mk h6no;  rec h6no 650 3 2 80 default 3 none 6 0 $FL; rec h6no 21650 12 4 9000 default 60 none 30 0 $FL; want_fail h6no "Blood Raven not dead after 21600s"
mk h6ok;  rec h6ok 650 3 2 80 default 3 none 6 0 $FL; rec h6ok 21650 12 4 9000 default 60 rogue 30 0 $FL 15000; want_pass h6ok

# body armor: slot 3 must be worn at the first sample with clvl >= 8; arg 13 is torso (0 = not worn, "" = unknown)
mk tor0; rec tor0 650 3 2 80 default 3 none 6 0 $FL; rec tor0 7250 8 3 1500 default 20 none 30 0 $FL "" 0; want_fail tor0 "no body armor worn at clvl 8"
mk tor1; rec tor1 650 3 2 80 default 3 none 6 0 $FL; rec tor1 7250 8 3 1500 default 20 none 30 0 $FL "" 1; want_pass tor1
mk torx; rec torx 650 3 2 80 default 3 none 6 0 $FL; rec torx 7250 8 3 1500 default 20 none 30 0 $FL "" "";  want_fail torx "torso missing"
mk torlow; rec torlow 650 3 2 80 default 3 none 6 0 $FL; rec torlow 3650 5 2 900 default 9 none 20 0 $FL "" 0; want_pass torlow

# hour 4: clvl and the areas reached so far
h4() { h2 "$1" rogue; rec "$1" 14450 "$2" "$3" 3000 default 40 rogue 30 0 $FL 8000; }
h4 h4ok 11 4;    want_pass h4ok
h4 h4lvl 9 4;    want_pass h4lvl   # record-only: clvl 9 at 4 h only adds a NOTE to the verdict line
[ "$("$here/macsoak.sh" --verdict-only "$tmp/h4lvl" | grep -c 'NOTE record-only: h4: clvl 9 < 10')" = 1 ] || fail "h4lvl: no record-only note"
mk h4lvl8; rec h4lvl8 650 3 2 80 default 3 none 6 0 $FL; rec h4lvl8 14450 9 4 3000 default 40 rogue 30 0 $FL 8000
rec h4lvl8 28850 12 4 5000 default 70 rogue 30 0 $FL 8000; want_fail h4lvl8 "clvl 12 < 14"   # the final floor still fails
mk h4never; rec h4never 650 3 2 80 default 3 none 6 0 $FL; rec h4never 3650 5 1 900 default 9 none 20 0 $FL
rec h4never 7250 7 1 1500 default 20 rogue 30 0 $FL; rec h4never 14450 11 1 3000 default 40 rogue 30 0 $FL
want_fail h4never "never left the Rogue Encampment"

# hour 8: above the stall level 13
h8() { h4 "$1" 11 4; rec "$1" 28850 "$2" 4 5000 default 70 rogue 30 0 $FL 8000; }
h8 h8ok 15;      want_pass h8ok
h8 h8stall 13;   want_fail h8stall "clvl 13 < 14"

# TRIP_SHIPPED=1 (shipped config, no player): no gear, no merc, no Blood Raven, no post-cap floors; m10 and the h1 level stay
sw() { r=$(TRIP_SHIPPED=1 v "$1"); [ "$r" = "$2" ] || fail "shipped $1: want $2, got $r"; }
swf() { r=$(TRIP_SHIPPED=1 v "$1"); case $r in "FAIL("*"$2"*) ;; *) fail "shipped $1: want FAIL containing '$2', got $r" ;; esac; }
sw h1gear PASS; sw h1nogear PASS; sw h6no PASS; sw h4lvl PASS; sw h4never PASS; sw h8stall PASS; sw mrmiss PASS; sw tor0 PASS
swf h1lvl "clvl 3 < 4"; swf m10noplan "plan source none"; swf m10kills "kills 5 < 30"; swf m10flag "engine flag"; swf m10noalloc "no point spent"
# and without it the same folders still fail
want_fail h1gear "no gear equipped"; want_fail h6no "Blood Raven not dead"; want_fail tor0 "no body armor"

# shipped run parked by the cap (ADR 0036): criterion 2 and the h1+ checkpoints pass; the same samples unparked still fail
pk() { echo "2026-12-09 11:00:00 playcap enabled=true remainingSec=0 parked=$2" >> "$tmp/$1/samples.log"; }
v2() { TRIP_SHIPPED=$2 "$here/macsoak.sh" --verdict-only "$tmp/$1" | sed -n 's/.* 2-no-stall=\([A-Z]*\) .*/\1/p'; }
parkrun() {  # NAME PARKED(true|false): playing to 1 h, then the same kills and xp for 7 h at clvl 3
  mk "$1"; rec "$1" 650 3 2 80 default 3 none 6 0 $FL; pk "$1" false
  rec "$1" 3650 3 2 120 default 3 none 6 0 $FL; pk "$1" "$2"
  for t in 4250 8000 14450 28850; do rec "$1" $t 3 2 120 default 3 none 6 0 $FL; pk "$1" "$2"; done
}
parkrun parked true;  parkrun notparked false
[ "$(v2 parked 1)" = PASS ] || fail "parked shipped: want 2-no-stall PASS, got $(v2 parked 1)"
r=$(TRIP_SHIPPED=1 v parked); [ "$r" = PASS ] || fail "parked shipped tripwires: want PASS, got $r"
[ "$(v2 notparked 1)" = FAIL ] || fail "stalled not parked, shipped: want FAIL"
swf notparked "clvl 3 < 4"
[ "$(v2 parked 0)" = FAIL ] || fail "parked but stand-in run: want FAIL (unchanged)"
r=$(v parked); case $r in FAIL*) ;; *) fail "parked stand-in tripwires: want FAIL, got $r" ;; esac

# the verdict never prints UNKNOWN for a tripwire on an empty log, and a missing folder is an error
mkdir "$tmp/empty"; : > "$tmp/empty/samples.log"
r=$(v empty); case $r in FAIL*) ;; *) fail "empty samples.log: want FAIL, got $r" ;; esac

# live loop: a fake bundle with no bot log and no plan must be aborted at the first checkpoint, stopped cleanly, exit 3
mkdir -p "$tmp/fb"
cat > "$tmp/fb/didle" <<'F'
#!/bin/sh
case $1 in
  --version) echo "didle 0.0.0 fake" ;;
  --background) echo started ;;
  status) echo '{"level":"running","running":true,"dashboard":"http://127.0.0.1:1","log_dir":""}' ;;
  stop) echo stopped; : > "$0.stopped" ;;
esac
F
chmod +x "$tmp/fb/didle"
rc=0; TRIP_M10_S=1 "$here/macsoak.sh" --bundle "$tmp/fb" --game /g --name H --class Sorceress --hours 1 --interval 2 --settle 0 --out "$tmp/live" >/dev/null 2>&1 || rc=$?
[ "$rc" = 3 ] || fail "live abort: want exit 3, got $rc"
[ -f "$tmp/fb/didle.stopped" ] || fail "live abort did not run didle stop"
grep -q 'TRIPWIRE: m10' "$tmp/live/samples.log" || fail "no TRIPWIRE line"
grep -q 'ABORTED by tripwire' "$tmp/live/verdict.txt" || fail "verdict has no ABORTED line"

# record-only tripwire note under set -u (card macsoakfix): the live loop wrote `$lastnote` before it was set and run-E died at the
# first note. Take the init line and the note line from the script itself and run the note path twice (same note, then a new one).
(
  set -eu
  note() { echo "$*" >> "$tmp/lastnote.out"; }
  eval "$(grep -m1 '^aborted=""; lastnote=""' "$here/macsoak.sh")"
  line=$(grep -m1 'WARNING record-only tripwire' "$here/macsoak.sh" | sed 's/^ *//')
  for twn in "h4: clvl 9 < 10" "h4: clvl 9 < 10" "h4: clvl 8 < 10"; do eval "$line"; done
) || fail "record-only tripwire note path failed under set -u (lastnote unset?)"
[ "$(grep -c 'WARNING record-only' "$tmp/lastnote.out")" = 2 ] || fail "record-only note: want 2 lines (dedupe), got $(grep -c 'WARNING record-only' "$tmp/lastnote.out")"

# binding (card soakbind): a fake effcfg prints a hash that depends on --state, so the effective and expected hashes differ
# exactly when the state dir changes the config; the verdict's 9-config is judged from the `binding` lines.
cat > "$tmp/effcfg" <<'F'
#!/bin/sh
h=aaaaaaaaaaaa; chk=0
for a in "$@"; do case $a in --state) st=1 ;; --check) chk=1 ;; esac; done
[ -z "${st:-}" ] || [ ! -f "$EFF_TUNED" ] || h=bbbbbbbbbbbb
printf '{\n  "app": true,\n  "hash": "%s"\n}\n' "$h"
exit "$EFF_CHK"
F
chmod +x "$tmp/effcfg"
mkdir -p "$tmp/fb/data/instances/1/state"
cat > "$tmp/fb/didle" <<'F'
#!/bin/sh
case $1 in
  --version) echo "didle 0.1.6 (bot commit 1767faa24f671d28bb8d724fca3ad3db8e7fd1b8)" ;;
  --background) echo started ;;
  status) echo '{"level":"running","running":true,"dashboard":"http://127.0.0.1:1","log_dir":""}' ;;
  stop) echo stopped ;;
esac
F
git -C "$tmp" init -q repo; git -C "$tmp/repo" -c user.name=t -c user.email=t@t commit -q --allow-empty -m x
bc=$(git -C "$tmp/repo" rev-parse HEAD)
sed -i "s/1767faa24f671d28bb8d724fca3ad3db8e7fd1b8/$bc/" "$tmp/fb/didle"
runb() { # NAME TUNED(0|1) CHK(0|1)
  rm -f "$tmp/tuned"; [ "$2" = 0 ] || : > "$tmp/tuned"
  EFF_TUNED="$tmp/tuned" EFF_CHK=$3 "$here/macsoak.sh" --bundle "$tmp/fb" --game /g --name H --class Sorceress --hours 1 --samples 1 --interval 1 --settle 0 \
    --effcfg-bin "$tmp/effcfg" --effcfg-repo "$tmp/repo" --bundle-sha256 abc123 --out "$tmp/$1" >/dev/null 2>&1 || true
}
c9() { sed -n 's/.* 9-config=\(.*\) (deaths.*/\1/p' "$tmp/$1/verdict.txt" | head -n 1; }
runb bindok 0 0;  [ "$(c9 bindok)" = PASS ] || fail "binding ok: got $(c9 bindok)"
grep -q 'bundle_sha256=abc123' "$tmp/bindok/BINDING.md" || fail "BINDING.md lacks the bundle sha"
grep -q 'planned 1 samples x 1s' "$tmp/bindok/BINDING.md" || fail "BINDING.md lacks the planned duration"
grep -q 'ran 1 of 1 samples' "$tmp/bindok/verdict.txt" || fail "verdict lacks ran K of N"
runb bindmis 1 0; case $(c9 bindmis) in "FAIL(cfg bbbbbbbbbbbb != expected aaaaaaaaaaaa"*) ;; *) fail "binding mismatch: got $(c9 bindmis)" ;; esac
runb bindchk 0 1; case $(c9 bindchk) in "FAIL(features check fail"*) ;; *) fail "binding features: got $(c9 bindchk)" ;; esac
mkdir "$tmp/bindnone"; printf 'x sample 1 of 1\n' > "$tmp/bindnone/samples.log"
[ "$("$here/macsoak.sh" --verdict-only "$tmp/bindnone" | sed -n 's/.* 9-config=\([A-Z]*\).*/\1/p')" = UNKNOWN ] || fail "no binding line must be UNKNOWN"

# the thresholds are one table at the top of the script
grep -q 'TRIP_H1_CLVL=\${TRIP' "$here/macsoak.sh" || fail "threshold table missing"
echo "macsoak_test: ok"

# criterion 5 (card g2rejudge): the by-design tray helper after stop is ignored, a leftover d2d or bot is not
v5() { "$here/macsoak.sh" --verdict-only "$tmp/$1" | sed -n 's/.* 5-clean-stop=\([A-Z]*\) .*/\1/p'; }
mk5() { mk "$1"; printf '2026-12-09 12:00:00 stopping\n%b2026-12-09 12:00:03 stop exit 0\n%s\n' "$2" "$3" >> "$tmp/$1/samples.log"; }
mk5 c5old  'didle: stopped\n' '1151401 /b/bundle/didle-0.1.6/didle'
[ "$(v5 c5old)" = PASS ] || fail "c5old: old-style tray-only leftover must PASS"
mk5 c5tray 'didle: stopped\n' '1151401 /b/bundle/didle --data /d tray run'
[ "$(v5 c5tray)" = PASS ] || fail "c5tray: tray run line must PASS"
mk5 c5d2d  'didle: stopped\n' '1151402 /b/bundle/d2d'
[ "$(v5 c5d2d)" = FAIL ] || fail "c5d2d: leftover d2d must FAIL"
mk5 c5bot  '' '1151401 /b/bundle/didle-0.1.6/didle'
[ "$(v5 c5bot)" = FAIL ] || fail "c5bot: leftover didle without 'didle: stopped' must FAIL"
echo "macsoak criterion 5 tests ok"
