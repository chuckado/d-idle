#!/bin/bash
# One command, one table: static gates + CPU/RSS gates + pixel diff, on the lab Mac mini (ui/tools/mac.sh). Exit 1 on a HARD fail.
#   ui/tools/gates.sh [--fast]     --fast skips the 2 x (60 s settle + 30 s) CPU measurement (static + pixel only)
# Hard: analyzer/format/test, focused and unfocused CPU <= 10 %, RSS <= 250 MB. INFO: active-use CPU, pixel rows while gates.conf is unset.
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
"$mac" shot gates-live.png >/dev/null 2>&1 && "$mac" pull-shot gates-live.png "$tmp/live.png" && shots+=(--shot "live=$tmp/live.png:$repo/docs/research/data/bake-flutter/bake-flutter-live.png")
if [ "${1:-}" = --fast ]; then echo '{"results":[]}' >"$tmp/m.json"; else
	"$mac" measure >"$tmp/m.json" 2>"$tmp/m.err"; [ -s "$tmp/m.json" ] || echo '{"results":[]}' >"$tmp/m.json"
fi
# the last line of measure output is the JSON object
tail -1 "$tmp/m.json" >"$tmp/m1.json"
python3 -I "$here/gates_cli.py" table --measure "$tmp/m1.json" "${pre[@]}" "${shots[@]}"
