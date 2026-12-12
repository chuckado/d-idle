#!/usr/bin/env bash
# One-screen morning status for the CURRENT night: the run folders come from the night state that tools/night.sh --go wrote.
#   tools/morning.sh
# READ-ONLY: prints; never writes, kills or starts anything (the gate check and the ledger scan only read files).
# Every external command is an env override so tools/morning_test.sh can run it with fakes:
#   MORNING_DATE MORNING_LOADAVG MORNING_NPROC MORNING_AGENTS (agentreap --list) MORNING_ANDY_OUT MORNING_SOAK_LOG
#   MORNING_MAC_CMD (prints N=, LAST=, STOP=, VERDICT= lines) MORNING_MERGEQ (mergeq list) MORNING_CUT (release worktree)
#   MORNING_GATE (gate check command, run inside MORNING_CUT) MORNING_SYSTEMCTL MORNING_G3_DIR MORNING_SOAK_TOTAL
# State file (MORNING_STATE, default ~/.cache/tick/night-state.env): NIGHT_ID, NIGHT_ANDY_OUT, NIGHT_SOAK_OUT. Without it the line
# says so and the old fixed folders are NOT guessed. MAC_LABRUN_HOST (Mac worker) and MAC_SOAK_OUT (the Mac run's out folder,
# also accepted as NIGHT_MAC_OUT in the state file) enable the Mac line; unset skips it. MORNING_GATE_CUT (a release worktree)
# plus MORNING_GATE (gate check command) enable the gate table; both unset skips it.
set -u
here=$(cd "$(dirname "$0")" && pwd); repo=$(cd "$here/.." && pwd)
. "$(cd "$(dirname "$0")" && pwd)/lib/portable.sh"
: "${MORNING_DATE:=pt_date}" "${MORNING_LOADAVG:=/proc/loadavg}" "${MORNING_NPROC:=pt_nproc}"
: "${MORNING_STATE:=$HOME/.cache/tick/night-state.env}"
[ ! -f "$MORNING_STATE" ] || { set -a; . "$MORNING_STATE"; set +a; }
: "${MORNING_AGENTS:=$repo/tools/agentreap.sh --list}" "${MORNING_ANDY_OUT:=${NIGHT_ANDY_OUT:-}}"
: "${MORNING_SOAK_LOG:=${NIGHT_SOAK_OUT:+$NIGHT_SOAK_OUT/samples.log}}" "${MORNING_SOAK_TOTAL:=48}"
: "${MORNING_MERGEQ:=$HOME/code/d2lod-ops/tools/mergeq.sh list}" "${MORNING_CUT:=${MORNING_GATE_CUT:-}}" "${MORNING_GATE:=}"
: "${MORNING_SYSTEMCTL:=systemctl --user is-active}" "${MORNING_G3_DIR:=$HOME/.cache/g3prep/final}"
: "${MAC_SOAK_OUT:=${NIGHT_MAC_OUT:-}}"
mac_ok=; [ -z "${MORNING_MAC_CMD:-}" ] || mac_ok=1; [ -z "${MAC_LABRUN_HOST:-}" ] || [ -z "$MAC_SOAK_OUT" ] || mac_ok=1
: "${MORNING_MAC_CMD:=labrun ${MAC_LABRUN_HOST:-NOHOST} -- sh -c 'f=${MAC_SOAK_OUT:-NOOUT}; echo N=\$(grep -c \" sample [0-9]* of [0-9]*\$\" \$f/samples.log); echo LAST=\$(tail -n 1 \$f/samples.log | cut -c1-160); echo STOP=\$(grep -m1 \"stop exit\" \$f/samples.log | cut -c1-160); echo VERDICT=\$(tail -n 2 \$f/verdict.txt 2>/dev/null | tr \"\\n\" \" \" | cut -c1-300)'}"
est() { TZ=America/New_York $MORNING_DATE "$@"; }
hm=$(est +%H%M); now=$((10#${hm:0:2} * 60 + 10#${hm:2:2}))

echo "== morning, night ${NIGHT_ID:-UNKNOWN (no state file)} ==  $(est '+%F %H:%M') EST   load $(pt_loadavg "$MORNING_LOADAVG" | cut -d' ' -f1-3) on $($MORNING_NPROC) cores"

echo "-- Andariel drain (recert, ${MORNING_ANDY_OUT:-no night state})"
agents=$($MORNING_AGENTS 2>&1 || true)
alive=$(printf '%s\n' "$agents" | awk '$1=="andyrecert" && $NF=="alive"' | wc -l | tr -d " ")
echo "slots alive: $alive"
drain_done=0; ndirs=0; void_n=0
for d in ${MORNING_ANDY_OUT:+"$MORNING_ANDY_OUT"/level.*-[0-9]*}; do
	[ -d "$d" ] && [ -f "$d/RUN.txt" ] || continue
	ndirs=$((ndirs + 1)); id=$(basename "$d"); seed=${id##*-}; cls=$(sed -n 's/.* class \([A-Za-z]*\) seed.*/\1/p' "$d/RUN.txt" | head -1)
	r=$(find "$d/out" -name results.json 2>/dev/null | head -1)
	# VOID: the breaker's fast-fail row, or rc 3 with no measured event (no boss_killed assert, or status VOID): the bot or the tooling died, not a try
	void=
	if grep -q '^VOID' "$d/RUN.txt"; then void=1
	elif grep -q '^rc 3$' "$d/RUN.txt" && { [ -z "$r" ] || [ "$(jq -r '[.. | objects | select(.kind? == "boss_killed")] | length' "$r" 2>/dev/null || echo 0)" = 0 ] || jq -e '[.. | objects | select(.status? == "VOID")] | length > 0' "$r" >/dev/null 2>&1; }; then void=1; fi
	if [ -n "$void" ]; then st="VOID (bot crashed: see out/*.bot.log; not a try, the seed can be rerun)"; void_n=$((void_n + 1)); grep -q '^rc ' "$d/RUN.txt" && drain_done=$((drain_done + 1))
	elif grep -q '^rc ' "$d/RUN.txt"; then st="finished $(grep '^rc ' "$d/RUN.txt" | tail -1)"; drain_done=$((drain_done + 1))
	elif grep -q '^ttl' "$d/RUN.txt"; then st="killed at window end (not a try)"
	else st="running"; fi
	kill="kill result: not yet"
	[ -z "$void" ] || kill="no measured event"
	if [ -n "$r" ] && [ -z "$void" ]; then
		kill="boss_killed: $(jq -r '[.. | objects | select(.kind? == "boss_killed")] | first | (if . == null then "no assert" elif .ok then "KILL" else "MISS (" + ((.got // "?") | tostring) + ")" end)' "$r" 2>/dev/null || echo "unreadable")"
		l=$(find "$d" -name ledger.jsonl 2>/dev/null | head -1); [ -z "$l" ] || kill="$kill, ledger $(jq -rs '[.[] | .run_label // empty] | last // "no label"' "$l" 2>/dev/null)"
	fi
	arm=$(sed -n 's/^tapskip *//p' "$d/RUN.txt" | head -1)
	printf '  %-9s %s  %s; %s; arm tapskip %s\n' "${cls:-?}" "$seed" "$st" "$kill" "${arm:-unrecorded}"
	printf '            metrics: python3 -I tools/provingground/rowmetrics.py %s\n' "$d"
done
[ "$ndirs" -gt 0 ] || echo "  no run folders yet"
[ "$void_n" -eq 0 ] || echo "  VOID rows: $void_n (not tries; see RUN.txt and out/*.bot.log)"
[ -z "${MORNING_ANDY_OUT:-}" ] || [ ! -f "$MORNING_ANDY_OUT/BREAKER" ] || echo "  *** BREAKER OPEN: $(cut -c1-200 "$MORNING_ANDY_OUT/BREAKER")"
# INVALID-STALLED rows (tools/provingground/stallwatch.sh): shown prominently, they are neither a try nor a pass
stalled=$(for d in ${MORNING_ANDY_OUT:+"$MORNING_ANDY_OUT"/level.*-[0-9]*}; do [ -f "$d/RUN.txt" ] && grep -q '^INVALID-STALLED' "$d/RUN.txt" && echo "  *** INVALID-STALLED ${d##*-}: $(grep -m1 '^STALLED' "$d/RUN.txt" | cut -c1-140)"; done)
[ -z "$stalled" ] || { echo "!!!!!!!! STALLED ROWS (bot froze the virtual clock; not a try, not a pass) !!!!!!!!"; echo "$stalled"; }
[ "$alive" -eq 0 ] || echo "  drain still running (window ends 08:30 EST)"

echo "-- Linux soak (${MORNING_SOAK_LOG:-no night state})"
soak_done=0
if [ -n "$MORNING_SOAK_LOG" ] && [ -f "$MORNING_SOAK_LOG" ]; then
	n=$(grep -c ' sample [0-9]* of [0-9]*$' "$MORNING_SOAK_LOG")
	if grep -q 'stop exit' "$MORNING_SOAK_LOG"; then soak_done=1; echo "finished: $n/$MORNING_SOAK_TOTAL samples; $(grep -m1 'stop exit' "$MORNING_SOAK_LOG" | cut -c1-120)"
	else echo "running: $n/$MORNING_SOAK_TOTAL samples; last: $(tail -n 1 "$MORNING_SOAK_LOG" | cut -c1-140)"; fi
	grep -q ' TRIPWIRE: ' "$MORNING_SOAK_LOG" && echo "  TRIPWIRE line present: $(grep -m1 ' TRIPWIRE: ' "$MORNING_SOAK_LOG" | cut -c1-140)"
else echo "no samples.log (soak not started, or no night state)"; fi

echo "-- Mac soak"
g_done=0
if [ -z "$mac_ok" ]; then
	echo "skipped: set MAC_LABRUN_HOST (the Mac worker's labrun name) and MAC_SOAK_OUT (the Mac run's out folder)"
else
	m=$(eval "$MORNING_MAC_CMD" 2>/dev/null | grep -E '^(N|LAST|STOP|VERDICT)=' || true)
	g() { printf '%s\n' "$m" | sed -n "s/^$1=//p" | head -1; }
	if [ -z "$m" ]; then echo "unreachable (labrun gave nothing)"
	else
		echo "samples $(g N)/48 (planned 48 x 600 s)"; echo "last: $(g LAST)"
		if [ -n "$(g STOP)" ]; then g_done=1; echo "finished: $(g STOP)"; echo "verdict: $(g VERDICT)"; fi
	fi
fi

echo "-- mergeq failed"
mq=$($MORNING_MERGEQ 2>&1 || true)
f=$(printf '%s\n' "$mq" | grep -E '^#[0-9]+ +failed ' | tail -5)
[ -n "$f" ] && printf '%s\n' "$f" || echo "  none"
echo "  running: $(printf '%s\n' "$mq" | grep -cE '^#[0-9]+ +running ')"

echo "-- nightly timers"
for t in d2-pg-nightly.timer d2-nightly-race.timer d2-gate-measure.timer; do printf '  %s: %s\n' "$t" "$($MORNING_SYSTEMCTL $t 2>&1 | head -1)"; done

echo "-- gates (optional)"
if [ -n "$MORNING_CUT" ] && [ -n "$MORNING_GATE" ] && [ -d "$MORNING_CUT" ]; then
	(cd "$MORNING_CUT" && $MORNING_GATE 2>&1) | sed 's/^/  /'
else echo "  skipped: set MORNING_GATE_CUT (release worktree) and MORNING_GATE (gate check command) to run it"; fi

echo "-- next"
timer=$($MORNING_SYSTEMCTL d2-pg-nightly.timer 2>&1 | head -1)
if [ -z "${NIGHT_ID:-}" ] && [ -z "$MORNING_ANDY_OUT" ]; then next="no night state ($MORNING_STATE): run tools/night.sh status; nothing here is guessed"
elif [ "$alive" -gt 0 ]; then next="wait: the drain ends at 08:30 EST"
elif [ -n "$mac_ok" ] && [ "$g_done" != 1 ]; then next="wait for the Mac soak to finish, then tools/macsoak-gate-evidence.sh --fetch (STANDIN_RUN and MAC_LABRUN_HOST as for the Mac run)"
elif [ -n "$MORNING_SOAK_LOG" ] && [ "$soak_done" != 1 ]; then next="wait for the Linux soak (its ttl ends it), then tools/linuxsoak-gate-evidence.sh ${MORNING_SOAK_LOG%/out/samples.log}"
elif [ "$timer" != active ]; then next="systemctl --user start d2-pg-nightly.timer d2-nightly-race.timer"
else next="python3 -I tools/provingground/andyrecert.py report --ledger <ledger.jsonl> --write docs/probes/andariel-table-<engine>-${NIGHT_ID:-DATE}.md"; fi
echo "  $next"
