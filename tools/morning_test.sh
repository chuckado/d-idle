#!/usr/bin/env bash
# Tests for tools/morning.sh with fakes only (no lab, no network). Fails at runtime when the script is absent.
set -u
here=$(cd "$(dirname "$0")" && pwd); M=$here/morning.sh
[ -x "$M" ] || { echo "FAIL morning.sh missing or not executable: $M"; exit 1; }
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
fails=0
ok() { echo "ok   $1"; }
bad() { echo "FAIL $1"; fails=$((fails+1)); }
printf '#!/bin/sh\necho "${FAKE_HM:-0300}"\n' > "$T/date"; chmod +x "$T/date"
printf '#!/bin/sh\necho 4\n' > "$T/nproc"; chmod +x "$T/nproc"
printf '#!/bin/sh\necho "${FAKE_TIMER:-inactive}"\n' > "$T/systemctl"; chmod +x "$T/systemctl"
echo "0.5 0.5 0.5 1/1 1" > "$T/load"
printf 'AGENT PID PGID AGE TTL ALIVE\nandyrecert 1 1 10s 100 alive\nandyrecert 2 2 10s 100 alive\n' > "$T/agents.txt"
printf 'cat %s/agents.txt' "$T" > "$T/agents.cmd"
A=$T/andy; mkdir -p "$A/level.x-sorc-b-recert-6110/out" "$A/level.x-sorc-b-recert-6111/out"
printf 'row r class Sorceress seed 6110\nstart x\nrc 0\n' > "$A/level.x-sorc-b-recert-6110/RUN.txt"
printf 'row r class Sorceress seed 6111\nstart x\n' > "$A/level.x-sorc-b-recert-6111/RUN.txt"
echo '{"results":[{"id":"r","asserts":[{"kind":"boss_killed","ok":true}]}]}' > "$A/level.x-sorc-b-recert-6110/out/results.json"
S=$T/samples.log; printf '2026-12-11 02:00:00 sample 1 of 48\n2026-12-11 02:10:00 sample 2 of 48\n' > "$S"
printf '#1 failed   agent/x p5 12-11 01:00 EST  boom\n#2 running  agent/y p5 12-11 01:00 EST\n' > "$T/mq.txt"
mkdir -p "$T/cut/tools" "$T/cut/docs/probes"; printf '#!/bin/sh\necho "G1 MISSING t"\necho "missing=1 partial=0"\n' > "$T/cut/tools/didle-gate-check.sh"; chmod +x "$T/cut/tools/didle-gate-check.sh"
printf "NIGHT_ID=2026-12-12\nNIGHT_ANDY_OUT=%s\nNIGHT_SOAK_OUT=%s\n" "$A" "$T" > "$T/state"
run() {
	MORNING_DATE=$T/date MORNING_NPROC=$T/nproc MORNING_LOADAVG=$T/load MORNING_AGENTS="sh $T/agents.cmd" MORNING_STATE=${FAKE_STATE:-$T/state} \
	MORNING_MERGEQ="cat $T/mq.txt" MORNING_GATE_CUT=$T/cut MORNING_GATE=tools/didle-gate-check.sh \
	MORNING_SYSTEMCTL=$T/systemctl MORNING_G3_DIR=$T/g3 MORNING_MAC_CMD="${FAKE_MAC:-printf 'N=30\nLAST=l\nSTOP=\nVERDICT=\n'}" "$M" 2>&1
}
out=$(run); rc=$?
[ $rc = 0 ] && ok "runs, exit 0" || bad "exit $rc: $out"
echo "$out" | grep -q 'slots alive: 2' && ok "counts alive slots" || bad "slots: $out"
echo "$out" | grep -q '6110  finished rc 0; boss_killed: KILL' && ok "finished seed with kill result" || bad "kill: $out"
echo "$out" | grep -q '6111  running; kill result: not yet' && ok "running seed" || bad "running: $out"
echo "$out" | grep -q 'INVALID-STALLED' && bad "stalled shown without a stalled row" || ok "no stalled row, no banner"
mkdir -p "$A/level.x-sorc-b-recert-6112/out"; printf 'row r class Sorceress seed 6112\nSTALLED: virtual clock frozen at 42524 s since 2026-12-11 03:08:21 EST (unchanged for 600 s wall)\nINVALID-STALLED exit 75, not a try, not a pass\n' > "$A/level.x-sorc-b-recert-6112/RUN.txt"
out2=$(run); echo "$out2" | grep -q 'STALLED ROWS' && echo "$out2" | grep -q 'INVALID-STALLED 6112: STALLED: virtual clock frozen at 42524 s' && ok "stalled row printed prominently" || bad "stalled: $out2"
rm -rf "$A/level.x-sorc-b-recert-6112"
# VOID label: rc 3 with no boss_killed assert, the breaker's VOID row, and a BREAKER marker
V=$A/level.x-sorc-b-recert-6113; mkdir -p "$V/out"; printf 'row r class Sorceress seed 6113\nstart x\nrc 3\n' > "$V/RUN.txt"
V2=$A/level.x-sorc-b-recert-6114; mkdir -p "$V2/out"; printf 'row r class Sorceress seed 6114\nVOID fast-fail rc 3 after 41 s (not a try)\n' > "$V2/RUN.txt"
echo 'boom' > "$A/BREAKER"
out=$(run)
echo "$out" | grep -q '6113  VOID (bot crashed: see out/\*.bot.log' && ! echo "$out" | grep '6113' | grep -q 'no assert' && ok "rc 3 without a measured event reads VOID" || bad "void rc3: $out"
echo "$out" | grep -q '6114  VOID (bot crashed' && echo "$out" | grep -q 'VOID rows: 2' && ok "fast-fail VOID row counted" || bad "void row: $out"
echo "$out" | grep -q 'BREAKER OPEN: boom' && ok "BREAKER marker shown" || bad "breaker: $out"
echo "$out" | grep -q '6110  finished rc 0; boss_killed: KILL' && ok "a real finished run is unchanged" || bad "regress: $out"
rm -rf "$V" "$V2" "$A/BREAKER"
echo "$out" | grep -q 'running: 2/48 samples' && ok "soak sample count" || bad "soak: $out"
echo "$out" | grep -q 'samples 30/48' && ok "Mac sample count" || bad "mac: $out"
echo "$out" | grep -q '#1 failed' && ok "mergeq failed list" || bad "mergeq: $out"
echo "$out" | grep -q 'G1 MISSING' && ok "gate table shown" || bad "gate: $out"
echo "$out" | grep -q 'wait: the drain ends' && ok "next: drain alive first" || bad "next: $out"
printf 'AGENT PID PGID AGE TTL ALIVE\n' > "$T/agents.txt"
out=$(FAKE_MAC="printf 'N=48\nLAST=l\nSTOP=stop exit 0\nVERDICT=1-no-crash=PASS\n'" run)
echo "$out" | grep -q 'finished: stop exit 0' && echo "$out" | grep -q 'verdict: 1-no-crash=PASS' && ok "Mac G finished shows verdict" || bad "mac done: $out"
echo "$out" | grep -q 'wait for the Linux soak' && ok "next: wait for the soak" || bad "next fetch: $out"
printf '2026-12-11 08:00:00 stop exit 0\n' >> "$S"
mkdir -p "$T/g3/run-G"; echo x > "$T/g3/run-G/samples.log"
out=$(FAKE_MAC="printf 'N=48\nLAST=l\nSTOP=s\nVERDICT=v\n'" run)
out=$(FAKE_MAC="printf 'N=48\nLAST=l\nSTOP=s\nVERDICT=v\n'" run)
echo "$out" | grep -q 'start d2-pg-nightly.timer d2-nightly-race.timer' && ok "next: restart timers" || bad "next timers: $out"
printf 'AGENT PID PGID AGE TTL ALIVE\nandyrecert 1 1 10s 100 alive\n' > "$T/agents.txt"
out=$(FAKE_MAC="printf 'N=48\nLAST=l\nSTOP=s\nVERDICT=v\n'" run)
echo "$out" | grep -q 'wait: the drain ends at 08:30' && ok "next: wait while drain alive" || bad "next drain: $out"
out=$(FAKE_STATE=$T/none run)
echo "$out" | grep -q 'night UNKNOWN' && echo "$out" | grep -q 'no run folders yet' && echo "$out" | grep -q 'no night state' && ok "no state: nothing guessed" || bad "no state: $out"
out=$(PT_FORCE_FALLBACK=1 MORNING_STATE=$T/none MORNING_LOADAVG=$T/load MORNING_AGENTS="sh $T/agents.cmd" MORNING_MERGEQ="cat $T/mq.txt" MORNING_SYSTEMCTL=$T/systemctl MORNING_G3_DIR=$T/g3 "$M" 2>&1)
echo "$out" | grep -qE '^== morning.*[0-9]{4}-[0-9]{2}-[0-9]{2} [0-9]{2}:[0-9]{2} EST' && ok "portable date and nproc helpers (fallback path) in the banner" || bad "fallback banner: $out"
[ "$fails" = 0 ] && echo "all ok" || { echo "$fails failed"; exit 1; }
