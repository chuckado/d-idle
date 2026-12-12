#!/bin/bash
# Frozen-virtual-clock watchdog for a drain row (card stallwatch; seed 6111 ran 5.4 h at one virtual second, docs/probes/seed-6111-roam-done-stall-2026-12-11.md).
#   stallwatch.sh eval BOTLOG STATE LIMIT_S [NOW]   one sample: reads the last `"msg":"pace"` "virtual" value of BOTLOG (ns) and compares it
#                                                    with STATE ("<virtual> <wall epoch first seen>"); exit 0 ok, 75 STALLED (unchanged for
#                                                    >= LIMIT_S wall seconds; prints the STALLED line). NOW (epoch) is for tests.
#   stallwatch.sh poll RUNDIR PID LIMIT_S POLL_S     loop while PID lives; on a stall append the STALLED + INVALID-STALLED lines to
#                                                    RUNDIR/RUN.txt, TERM PID (the caller's own run) and exit 75. No bot.log yet = no verdict.
# A row with no pace sample at all is not judged (the bot has not started playing). Exit 75 = EX_TEMPFAIL, "INVALID-STALLED": not a try, not a pass.
set -u
. "$(cd "$(dirname "$0")" && pwd)/../lib/portable.sh"
last_virtual() { # newest pace line's virtual value, empty if none
	tail -c 400000 "$1" 2>/dev/null | grep '"msg":"pace"' | tail -n 1 | sed -n 's/.*"virtual":\([0-9]*\).*/\1/p'
}
eval_one() {
	log=$1; st=$2; lim=$3; now=${4:-$(date +%s)}
	v=$(last_virtual "$log"); [ -n "$v" ] || return 0
	if [ -f "$st" ] && read -r pv pw < "$st" && [ "$pv" = "$v" ]; then
		if [ $((now - pw)) -ge "$lim" ]; then
			echo "STALLED: virtual clock frozen at $((v / 1000000000)) s since $(TZ=America/New_York pt_date -d "@$pw" '+%F %H:%M:%S') EST (unchanged for $((now - pw)) s wall)"
			return 75
		fi
		return 0
	fi
	echo "$v $now" > "$st"; return 0
}
case ${1:-} in
eval) [ $# -ge 4 ] || { echo "usage: stallwatch.sh eval BOTLOG STATE LIMIT_S [NOW]" >&2; exit 2; }; shift; eval_one "$@" ;;
poll)
	[ $# -eq 5 ] || { echo "usage: stallwatch.sh poll RUNDIR PID LIMIT_S POLL_S" >&2; exit 2; }
	d=$2; pid=$3; lim=$4; poll=$5; st=$d/.stallwatch.state
	while kill -0 "$pid" 2>/dev/null; do
		sleep "$poll"
		log=$(find "$d/out" -name '*.bot.log' 2>/dev/null | head -1); [ -n "$log" ] || continue
		msg=$(eval_one "$log" "$st" "$lim"); rc=$?
		if [ "$rc" -eq 75 ]; then
			{ echo "$msg"; echo "INVALID-STALLED exit 75, not a try, not a pass"; } >> "$d/RUN.txt"
			kill -TERM "$pid" 2>/dev/null; exit 75
		fi
	done ;;
*) sed -n 2,8p "$0"; exit 2 ;;
esac
