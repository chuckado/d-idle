#!/bin/bash
# Samples every endpoint the Flutter UI reads from a real bot's watch API into DIR/<name>.<n>.json (card uifinal).
# Runs on the builder next to a Proving Ground scenario that serves the watch API (a trigger.api or board scenario, ports 9300+10*slot).
#   ui/tools/botsample.sh DIR [SECONDS=900] [PORT_FROM=9300] [PORT_TO=9360]
# Waits for the scenario's watch token (SLOTS/*/pg-*/data/wtoken, default /data/d2d-lab/slots) and the first port that answers
# /api/config, then samples every 5 s for SECONDS once the API answered (waits up to 10 min for it). A Proving Ground bot run lasts about 90 s wall.
set -u
out=${1:?dir}; secs=${2:-900}; from=${3:-9300}; to=${4:-9360}
mkdir -p "$out"
wait_end=$(( $(date +%s) + 600 ))
slots=${SLOTS:-/data/d2d-lab/slots}
port=; tok=
while [ -z "$port" ] && [ "$(date +%s)" -lt "$wait_end" ]; do
	for p in $(seq "$from" 10 "$to"); do
		tf=$(ls -t "$slots"/*/pg-*/data/wtoken 2>/dev/null | head -1)
		[ -n "$tf" ] && tok=$(cat "$tf")
		curl -sf -m 2 -H "Authorization: Bearer $tok" "http://127.0.0.1:$p/api/config" >/dev/null 2>&1 && { port=$p; break; }
	done
	[ -n "$port" ] || { echo "$(date +%T) waiting: token=${tf:-none} listening=$(ss -ltn 2>/dev/null | grep -o '127.0.0.1:9[0-9]*' | tr '\n' ' ')" >&2; sleep 3; }
done
[ -n "$port" ] || { echo "no watch API found on $from..$to" >&2; exit 1; }
echo "watch API on $port" >&2
paths="config hero glance uptime quests alerts vault journal characters codex commands history loadout pause update/status update/settings hero/points log?tab=now"
n=0
end=$(( $(date +%s) + secs ))
while [ "$(date +%s)" -lt "$end" ]; do
	for p in $paths; do
		f=$(echo "$p" | tr '/?=' '___')
		curl -s -m 5 -H "Authorization: Bearer $tok" -o "$out/$f.$n.json" -w "$p %{http_code}\n" "http://127.0.0.1:$port/api/$p" >>"$out/status.txt" 2>/dev/null
	done
	if [ "$n" = 3 ]; then # the video stream headers and the first SSE bytes, as the app opens them
		{ echo "== /stream"; curl -s -m 4 -D - -o /dev/null -H "Authorization: Bearer $tok" "http://127.0.0.1:$port/stream?fps=2" | head -8
		  echo "== /api/events"; curl -s -N -m 4 -H "Authorization: Bearer $tok" -H "Accept: text/event-stream" "http://127.0.0.1:$port/api/events" | head -c 600; } >"$out/extra.txt" 2>&1
	fi
	n=$((n + 1)); sleep 5
done
