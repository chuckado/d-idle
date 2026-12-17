#!/bin/bash
# One command, one table: static gates + CPU/RSS gates + pixel diff, on the lab Mac mini (ui/tools/mac.sh). Exit 1 on a HARD fail.
#   ui/tools/gates.sh [--fast]     --fast measures only live and vault, 15 s settle + 10 s window (full: all nine sections, 60 s + 30 s each)
# Hard, for EVERY section (every shell section, opened by DIDLE_INITIAL_SECTION): analyzer/format/test,
# focused and unfocused CPU <= 10 %, RSS <= 250 MB; a section scenario that did not run is a FAIL. INFO: active-use CPU, pixel rows while gates.conf is unset.
# Needs the fake-data viewer binary (mac.sh fake-start) and a release build; this script builds and starts/stops them itself.
set -u
here=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$here/../.." && pwd)
mac="$here/mac.sh"
tmp=$(mktemp -d)
trap '"$mac" fake-stop >/dev/null 2>&1; rm -rf "$tmp"' EXIT
pre=()
step() { # name, command...
	local n=$1; shift
	if "$@" >"$tmp/$n.log" 2>&1; then pre+=(--pre "$n=PASS:ok"); else pre+=(--pre "$n=FAIL:$(tail -1 "$tmp/$n.log" | tr -d '\n')"); fi
}
"$mac" sync || exit 2
step static "$mac" check
"$mac" build >"$tmp/build.log" 2>&1 || { echo "build failed"; tail -5 "$tmp/build.log"; exit 2; }
"$mac" fake-start >"$tmp/fake.log" 2>&1 || { echo "fake data viewer not running (mac.sh fake-start)"; cat "$tmp/fake.log"; exit 2; }
shots=()
secs=(live vault quests alerts journal hero builds characters orders settings) # = shell.dart sections (test_gates.py checks); Progress and Video render inside live
ref="$repo/docs/research/data/bake-flutter"
[ "${1:-}" = --fast ] && secs=(live vault) # one default and one heavy section, short windows
for sec in "${secs[@]}"; do
	f=gates-$sec.png
	r="$ref/gates-$sec.png"; [ "$sec" = live ] && r="$ref/bake-flutter-live.png"
	SHOT_SECTION=$sec "$mac" shot "$f" >/dev/null 2>&1 && "$mac" pull-shot "$f" "$tmp/$sec.png" && shots+=(--shot "$sec=$tmp/$sec.png:$r")
done
meas=()
for sec in "${secs[@]}"; do
	# a section whose measurement did not produce JSON is simply absent: gates_cli then FAILs it (a gate that did not run)
	if [ "${1:-}" = --fast ]; then SETTLE=15 WINDOW=10 MEASURE_SECTION=$sec "$mac" measure >"$tmp/m-$sec.raw" 2>"$tmp/m-$sec.err"
	else MEASURE_SECTION=$sec "$mac" measure >"$tmp/m-$sec.raw" 2>"$tmp/m-$sec.err"; fi
	tail -1 "$tmp/m-$sec.raw" >"$tmp/m-$sec.json"
	[ -s "$tmp/m-$sec.json" ] || echo '{"results":[]}' >"$tmp/m-$sec.json"
	meas+=(--measure "$tmp/m-$sec.json")
done
python3 -I "$here/gates_cli.py" table "${meas[@]}" --sections "$(IFS=,; echo "${secs[*]}")" "${pre[@]}" "${shots[@]}"
