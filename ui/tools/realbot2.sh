#!/bin/bash
# Non-game real-bot check (card uireal2), ON THE BUILDER: starts one Proving Ground scenario (lab d2d, no game.exe) in the
# background, samples the watch API with botsample.sh, then posts pause and resume to the answer port as HttpLiveApi.post does.
#   labrun BUILDER --lane long --pull rb2 -- ui/tools/realbot2.sh OUTDIR
set -u
out=${1:-rb2}; mkdir -p "$out"
tools/provingground/run.sh -id board.sm.stop-cascades -class Paladin -seed 11 -parallel 1 >"$out/pg.log" 2>&1 &
pg=$!
(
	slots=${SLOTS:-/data/d2d-lab/slots}
	for i in $(seq 1 120); do
		tf=$(ls -t "$slots"/*/pg-*/data/wtoken 2>/dev/null | head -1); tok=
		[ -n "$tf" ] && tok=$(cat "$tf")
		for p in 9300 9310 9320 9330; do
			curl -sf -m 2 -H "Authorization: Bearer $tok" "http://127.0.0.1:$p/api/config" >/dev/null 2>&1 && break 2
		done
		sleep 2; p=
	done
	[ -n "${p:-}" ] || exit 0
	sleep 20
	{ for on in true false; do
		curl -s -m 5 -w ' %{http_code}\n' -X POST -H "Authorization: Bearer $tok" -H 'Content-Type: application/json' -d "{\"on\":$on}" "http://127.0.0.1:$((p + 1))/api/pause"
		curl -s -m 5 -w ' %{http_code}\n' -H "Authorization: Bearer $tok" "http://127.0.0.1:$p/api/pause"
		sleep 3
	done; } >"$out/pause.txt" 2>&1
) &
ui/tools/botsample.sh "$out/sample" 100
wait "$pg" 2>/dev/null
tail -5 "$out/pg.log"
