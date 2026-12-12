#!/bin/sh
# clockcheck.sh: warn before an oracle run on the stock 1.14d game when the
# host clock is near the 2^31 ms rollover (docs/research/enginehaz-2026-12-05.md).
# usage: clockcheck.sh [--ms N] [--margin-hours H] | --selftest
# Without --ms the value is the host uptime from /proc/uptime (U: whether the
# game's timeGetTime counts from host boot or from wineserver start).
# Exit 0 ok, 1 near or past the boundary, 2 usage or unreadable clock.
LIMIT=2147483648

# check MS MARGIN_HOURS: prints a verdict line, returns 0 ok, 1 warn.
check() {
	ms=$1
	margin=$(($2 * 3600000))
	left=$((LIMIT - ms))
	if [ "$left" -le 0 ]; then
		echo "FAIL clock $ms ms is past 2^31 ms: the stock simulation is stopped"
		return 1
	fi
	if [ "$left" -le "$margin" ]; then
		echo "WARN clock $ms ms, $((left / 60000)) min to the 2^31 ms rollover: restart the host or wineserver first"
		return 1
	fi
	echo "OK clock $ms ms, $((left / 3600000)) h to the 2^31 ms rollover"
	return 0
}

selftest() {
	bad=0
	t() { # name ms margin want
		check "$2" "$3" >/dev/null
		got=$?
		[ "$got" = "$4" ] || { echo "selftest $1: want $4 got $got"; bad=1; }
	}
	t fresh 1000 24 0
	t mid 1000000000 24 0
	t edge-outside 2060000000 24 0
	t edge-inside 2100000000 24 1
	t one-ms-left 2147483647 1 1
	t exact 2147483648 24 1
	t past 2200000000 24 1
	t zero-margin-ok 2147483000 0 0
	[ "$bad" = 0 ] && echo "selftest ok"
	return $bad
}

MS= MARGIN=24
while [ $# -gt 0 ]; do
	case $1 in
	--selftest) selftest; exit $? ;;
	--ms) MS=$2; shift 2 ;;
	--margin-hours) MARGIN=$2; shift 2 ;;
	*) echo "usage: $0 [--ms N] [--margin-hours H] | --selftest" >&2; exit 2 ;;
	esac
done
if [ -z "$MS" ]; then
	up=$(cut -d' ' -f1 /proc/uptime 2>/dev/null) || exit 2
	[ -n "$up" ] || exit 2
	MS=$(echo "$up" | awk '{printf "%d", $1 * 1000}')
fi
case $MS$MARGIN in *[!0-9]*) echo "numbers only" >&2; exit 2 ;; esac
check "$MS" "$MARGIN"
