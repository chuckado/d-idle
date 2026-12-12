#!/bin/bash
# Offline test of tools/lib/portable.sh: every helper on its native path and, with PT_FORCE_FALLBACK=1, on the fallback path
# (the path macOS takes). Fake clocks: PT_NOW for the python date, fixed epochs otherwise. Runs on Linux and macOS (bash 3.2).
set -u
here=$(cd "$(dirname "$0")" && pwd)
. "$here/portable.sh"
fails=0; ok() { echo "ok   $1"; }; bad() { echo "FAIL $1"; fails=$((fails+1)); }
export TZ=EST5

for mode in native fallback; do
	if [ $mode = fallback ]; then export PT_FORCE_FALLBACK=1; else unset PT_FORCE_FALLBACK; fi
	# timeout: 124 on expiry, command's own code otherwise, -k kills a TERM-ignoring child
	( pt_timeout 1 sleep 5 ); [ $? = 124 ] && ok "$mode: pt_timeout expiry exits 124" || bad "$mode: timeout expiry"
	( pt_timeout 5 sh -c 'exit 7' ); [ $? = 7 ] && ok "$mode: pt_timeout passes the exit code" || bad "$mode: timeout rc"
	s=$(date +%s)
	rc=$(bash -c 'bash -c ". \"\$0\"; pt_timeout -k 1 1 sh -c \"trap \\\"\\\" TERM; exec sleep 20\"" "$0" 2>/dev/null; echo $?' "$here/portable.sh" 2>/dev/null); e=$(date +%s)
	{ [ $rc = 124 ] || [ $rc = 137 ]; } && [ $((e - s)) -le 6 ] && ok "$mode: pt_timeout -k ends a TERM-ignoring child (rc $rc)" || bad "$mode: timeout -k took $((e - s)) s"
	pt_timeout 30 sleep 30 & tp=$!; sleep 0.3; kill -TERM $tp; wait $tp 2>/dev/null
	! kill -0 $tp 2>/dev/null && ok "$mode: TERM to the timeout process stops it" || bad "$mode: TERM"
	# date: fixed epoch, relative specs against PT_NOW, HH:MM, date+time
	[ "$(pt_date -d @0 +%F_%T)" = 1969-12-31_19:00:00 ] && ok "$mode: pt_date -d @0 in EST5" || bad "$mode: @0 $(pt_date -d @0 +%F_%T)"
	now=$(PT_FORCE_FALLBACK=1 pt_date -d "2026-12-11 12:00" +%s)
	for spec in "today 00:00|2026-12-11 00:00" "tomorrow 08:30|2026-12-12 08:30" "yesterday 23:15|2026-12-10 23:15" "08:35|2026-12-11 08:35" "2026-12-13 08:35|2026-12-13 08:35" "2026-12-11 tomorrow 08:30|2026-12-12 08:30"; do
		got=$(PT_NOW=$now pt_date -d "${spec%%|*}" '+%F %H:%M'); want=${spec##*|}
		[ $mode = native ] && continue # GNU date has no fake clock; the fallback is the code under test
		[ "$got" = "$want" ] && ok "$mode: pt_date -d '${spec%%|*}'" || bad "$mode: '${spec%%|*}' got '$got' want '$want'"
	done
	[ "$(pt_date -d "2026-12-11 tomorrow 08:30" +%s)" = "$(PT_FORCE_FALLBACK=1 pt_date -d "2026-12-11 tomorrow 08:30" +%s)" ] && [ "$(pt_date -d "2026-12-11 08:35" +%s)" = "$(PT_FORCE_FALLBACK=1 pt_date -d "2026-12-11 08:35" +%s)" ] && ok "$mode: native and fallback agree on dated specs" || bad "$mode: disagree"
	( pt_date -d "garbage in" +%s ) >/dev/null 2>&1; [ $? != 0 ] && ok "$mode: pt_date rejects garbage" || bad "$mode: garbage accepted"
	# setsid: the command becomes a group leader (pid == pgid; BSD ps has no sid column) and $! is that pid
	pt_setsid sh -c 'echo $$ > "$0"; ps -o pgid= -p $$ > "$0.sid"; sleep 0.2' "$here/.pt_sid.$$" & sp=$!; wait $sp
	pid=$(cat "$here/.pt_sid.$$"); sid=$(tr -d ' ' < "$here/.pt_sid.$$.sid"); rm -f "$here/.pt_sid.$$" "$here/.pt_sid.$$.sid"
	[ "$pid" = "$sp" ] && [ "$pid" = "$sid" ] && ok "$mode: pt_setsid keeps the pid and makes it its own group (session) leader" || bad "$mode: setsid pid=$pid bg=$sp sid=$sid"
	# starttime: stable for one process, different token once it is gone
	sleep 5 & q=$!; a=$(pt_starttime $q); b=$(pt_starttime $q)
	[ -n "$a" ] && [ "$a" = "$b" ] && ok "$mode: pt_starttime stable ($a)" || bad "$mode: starttime '$a' '$b'"
	kill $q; wait $q 2>/dev/null; pt_starttime $q >/dev/null 2>&1; [ $? != 0 ] && ok "$mode: pt_starttime fails for a dead pid" || bad "$mode: dead pid"
	# sha256: sha256sum format, same hash on every path; file, stdin, several files
	printf abc > "$here/.pt_h.$$"; want=ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad
	[ "$(pt_sha256 "$here/.pt_h.$$")" = "$want  $here/.pt_h.$$" ] && ok "$mode: pt_sha256 file" || bad "$mode: sha256 file '$(pt_sha256 "$here/.pt_h.$$")'"
	[ "$(pt_sha256 < "$here/.pt_h.$$")" = "$want  -" ] && ok "$mode: pt_sha256 stdin" || bad "$mode: sha256 stdin"
	[ "$(pt_sha256 "$here/.pt_h.$$" "$here/.pt_h.$$" | wc -l | tr -d ' ')" = 2 ] && ok "$mode: pt_sha256 two files" || bad "$mode: sha256 two"
	rm -f "$here/.pt_h.$$"
	# loadavg: a given file is passed through; the default yields three numbers
	echo "0.50 0.40 0.30 1/200 999" > "$here/.pt_l.$$"; [ "$(pt_loadavg "$here/.pt_l.$$")" = "0.50 0.40 0.30 1/200 999" ] && ok "$mode: pt_loadavg file passthrough" || bad "$mode: loadavg file"; rm -f "$here/.pt_l.$$"
	l=$(pt_loadavg | cut -d' ' -f1-3); echo "$l" | grep -Eq '^[0-9]+([.,][0-9]+)? [0-9]+([.,][0-9]+)? [0-9]+([.,][0-9]+)?$' && ok "$mode: pt_loadavg default ($l)" || bad "$mode: loadavg default '$l'"
	[ "$(pt_nproc)" -ge 1 ] 2>/dev/null && ok "$mode: pt_nproc" || bad "$mode: nproc"
done
echo; [ $fails = 0 ] && echo "portable_test: all ok" || { echo "portable_test: $fails FAILED"; exit 1; }
