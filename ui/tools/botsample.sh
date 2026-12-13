#!/bin/bash
# Samples every endpoint the Flutter UI reads from a real bot's watch API into DIR/<name>.<n>.json (card uifinal).
# Runs on the builder next to a Proving Ground scenario that serves the watch API (a trigger.api or board scenario, ports 9300+10*slot).
#   ui/tools/botsample.sh DIR [SECONDS=900] [PORT_FROM=9300] [PORT_TO=9360]
# Waits for the first port that answers /api/config, then samples every 15 s until SECONDS passed. Loopback needs no token.
set -u
out=${1:?dir}; secs=${2:-900}; from=${3:-9300}; to=${4:-9360}
mkdir -p "$out"
end=$(( $(date +%s) + secs ))
port=
while [ -z "$port" ] && [ "$(date +%s)" -lt "$end" ]; do
	for p in $(seq "$from" 10 "$to"); do
		curl -sf -m 2 "http://127.0.0.1:$p/api/config" >/dev/null 2>&1 && { port=$p; break; }
	done
	[ -n "$port" ] || sleep 3
done
[ -n "$port" ] || { echo "no watch API found on $from..$to" >&2; exit 1; }
echo "watch API on $port" >&2
paths="config hero glance uptime quests alerts vault journal characters codex commands history loadout pause update/status update/settings update/check hero/points log?tab=all"
n=0
while [ "$(date +%s)" -lt "$end" ]; do
	for p in $paths; do
		f=$(echo "$p" | tr '/?=' '___')
		curl -s -m 5 -o "$out/$f.$n.json" -w "$p %{http_code}\n" "http://127.0.0.1:$port/api/$p" >>"$out/status.txt" 2>/dev/null
	done
	n=$((n + 1)); sleep 15
done
