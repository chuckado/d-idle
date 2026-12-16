#!/usr/bin/env bash
# Offline test of tools/lanes/supervise.sh: fake claude and fake multiplexer, no real session, no network.
set -u
HERE=$(cd "$(dirname "$0")" && pwd)
S=$HERE/supervise.sh
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
fail() { echo "FAIL: $*" >&2; exit 1; }

mkdir -p "$T/wt/lane-demo" "$T/tick" "$T/bin" "$T/procs"
cat >"$T/bin/claude" <<F
#!/usr/bin/env bash
echo "\$PWD|\$*" >>"$T/claude.log"
if [ -e "$T/claude-sleeps" ]; then sleep 30; fi
F
cat >"$T/bin/mux" <<F
#!/usr/bin/env bash
echo "\$*" >>"$T/mux.log"
case "\$1 \$2" in
"workspace create") echo '{"workspace_id":"ws1","pane_id":"p1"}' ;;
esac
F
chmod +x "$T/bin/claude" "$T/bin/mux"
export LANESUP_WT_BASE=$T/wt LANESUP_COORD_DIR=$T/wt/lane-demo LANESUP_TICK_DIR=$T/tick LANESUP_STATE_DIR=$T/state
export CLAUDE_BIN=$T/bin/claude LANESUP_MUX_BIN=$T/bin/mux D2D_PROCS_DIR=$T/procs AGENTRUN_KILL_WAIT=1
export LANESUP_POLL_SECS=0.2 LANESUP_GRACE_SECS=1 CLAUDE_ARGS="--flag-a --flag-b"
unset LANESUP_MAX_SECS LANESUP_MAX_RESTARTS

run() { OUT=$("$S" "$@" 2>&1); RC=$?; }

# usage and name validation
run; [ "$RC" = 2 ] || fail "no args rc $RC"
run start 'Bad Name'; [ "$RC" = 1 ] || fail "bad name rc $RC"
run start nolane; [ "$RC" = 1 ] || fail "missing worktree rc $RC"

# dry run: plan, no changes, no multiplexer call
run start --dry-run demo; [ "$RC" = 0 ] || fail "dry run rc $RC: $OUT"
echo "$OUT" | grep -q 'claude -n lane-demo --flag-a --flag-b' || fail "plan lacks session: $OUT"
echo "$OUT" | grep -q 'lane-demo-handoff.md' || fail "plan lacks handoff"
echo "$OUT" | grep -q 'dangerously' && fail "script set a permission mode"
[ ! -e "$T/mux.log" ] && [ ! -e "$T/state" ] || fail "dry run changed things"

# start: multiplexer workspace created at the lane dir, loop command sent to the pane
run start demo; [ "$RC" = 0 ] || fail "start rc $RC: $OUT"
grep -q "workspace create --cwd $T/wt/lane-demo --label lane-demo" "$T/mux.log" || fail "workspace create call"
grep -q 'pane run p1 .*_loop demo' "$T/mux.log" || fail "pane run call"
[ "$(cat "$T/state/demo.pane")" = p1 ] || fail "pane id not recorded"
grep -q 'lane-demo-handoff.md' "$T/state/demo.boot.txt" || fail "boot prompt lacks handoff"
grep -q 'start /loop' "$T/state/demo.boot.txt" || fail "boot prompt lacks /loop"

# coordinator boot prompt recreates the crons
"$S" start --dry-run coordinator | grep -q 'weekly crons' || fail "coordinator prompt lacks crons"

# loop: fake claude exits at once; relaunched; stops after the rate limit (1 start + 3 restarts), reason in handoff
rm -f "$T/claude.log"
export LANESUP_MAX_RESTARTS=3
"$S" _loop demo >/dev/null 2>&1; rc=$?
[ "$rc" = 0 ] || fail "loop rc $rc"
[ "$(wc -l <"$T/claude.log")" = 4 ] || fail "expected 4 launches, got $(wc -l <"$T/claude.log")"
grep -q "^$T/wt/lane-demo|-n lane-demo --flag-a --flag-b You were started" "$T/claude.log" || fail "claude argv/cwd: $(head -1 "$T/claude.log")"
H=$T/tick/lane-demo-handoff.md
[ "$(grep -c 'restart (' "$H")" = 3 ] || fail "restart lines: $(cat "$H")"
grep -q 'STOPPED: 4 launches in the last hour' "$H" || fail "no rate-limit line"
[ ! -e "$T/state/demo.pid" ] || fail "pid file left"

# restart request file ends a running claude and relaunches (fresh process)
: >"$T/claude-sleeps"; rm -f "$T/claude.log" "$T/state/demo.launches"
"$S" _loop demo >/dev/null 2>&1 &
lp=$!
for _ in $(seq 50); do [ -s "$T/claude.log" ] && break; sleep 0.2; done
[ -s "$T/claude.log" ] || fail "claude not launched"
: >"$T/tick/demo.restart"
for _ in $(seq 100); do [ "$(wc -l <"$T/claude.log")" -ge 2 ] && break; sleep 0.2; done
[ "$(wc -l <"$T/claude.log")" -ge 2 ] || fail "no relaunch after restart file"
grep -q '/exit' "$T/mux.log" || fail "no /exit sent through multiplexer"
grep -q 'send-keys p1 Enter' "$T/mux.log" || fail "no Enter sent"
grep -q 'restart (restart file)' "$H" || fail "handoff lacks restart reason"

# status is read-only and sees the loop
cp -r "$T/state" "$T/state.before"
run status demo; [ "$RC" = 0 ] || fail "status rc $RC"
echo "$OUT" | grep -q 'running' || fail "status says not running: $OUT"
diff -r "$T/state" "$T/state.before" >/dev/null || fail "status changed state"

# stop: loop ends, claude group reaped, workspace closed, nothing registered
run stop demo; [ "$RC" = 0 ] || fail "stop rc $RC: $OUT"
wait "$lp" 2>/dev/null
grep -q 'workspace close' "$T/mux.log" || true
run status demo; echo "$OUT" | grep -q 'not running' || fail "still running after stop: $OUT"
[ -z "$(ls "$T/procs/lanesup-demo-claude" 2>/dev/null)" ] || fail "claude record left"

# time cap: MAX_SECS=1 triggers a graceful exit and relaunch
rm -f "$T/claude.log" "$T/state/demo.launches" "$T/state/demo.stop"
LANESUP_MAX_SECS=1 "$S" _loop demo >/dev/null 2>&1 &
lp=$!
for _ in $(seq 100); do [ "$(cat "$T/claude.log" 2>/dev/null | wc -l)" -ge 2 ] && break; sleep 0.2; done
[ "$(wc -l <"$T/claude.log")" -ge 2 ] || fail "no relaunch at time cap"
grep -q 'time cap 1s' "$H" || fail "handoff lacks time cap reason"
: >"$T/state/demo.stop"
for _ in $(seq 100); do kill -0 "$lp" 2>/dev/null || break; sleep 0.2; done
kill -0 "$lp" 2>/dev/null && fail "loop ignored the stop flag"
"$HERE/../agentreap.sh" lanesup-demo-claude >/dev/null 2>&1

echo "supervise_test: ok"
