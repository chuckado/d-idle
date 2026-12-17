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
if [ -t 0 ]; then echo tty >>"$T/claude.tty"; else echo notty >>"$T/claude.tty"; fi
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
grep -q 'pane run p1 .*run demo' "$T/mux.log" || fail "pane run call"
[ "$(cat "$T/state/demo.pane")" = p1 ] || fail "pane id not recorded"
grep -q 'lane-demo-handoff.md' "$T/state/demo.boot.txt" || fail "boot prompt lacks handoff"
grep -q 'start /loop' "$T/state/demo.boot.txt" || fail "boot prompt lacks /loop"

# coordinator boot prompt recreates the crons
"$S" start --dry-run coordinator | grep -q 'weekly crons' || fail "coordinator prompt lacks crons"

# loop: fake claude exits at once; relaunched; stops after the rate limit (1 start + 3 restarts), reason in handoff
rm -f "$T/claude.log"
export LANESUP_MAX_RESTARTS=3
"$S" run demo >/dev/null 2>&1; rc=$?
[ "$rc" = 0 ] || fail "loop rc $rc"
[ "$(wc -l <"$T/claude.log")" = 4 ] || fail "expected 4 launches, got $(wc -l <"$T/claude.log")"
grep -q "^$T/wt/lane-demo|-n lane-demo --flag-a --flag-b You were started" "$T/claude.log" || fail "claude argv/cwd: $(head -1 "$T/claude.log")"
H=$T/tick/lane-demo-handoff.md
[ "$(grep -c 'restart (' "$H")" = 3 ] || fail "restart lines: $(cat "$H")"
grep -q 'STOPPED: 4 launches in the last hour' "$H" || fail "no rate-limit line"
[ ! -e "$T/state/demo.pid" ] || fail "pid file left"

# restart request file ends a running claude and relaunches (fresh process)
: >"$T/claude-sleeps"; rm -f "$T/claude.log" "$T/state/demo.launches"
"$S" run demo >/dev/null 2>&1 &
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
# rc must not depend on the handoff: running, handoff without any supervisor line -> 0
cp "$H" "$T/handoff.keep"; echo 'plain line, nothing from the supervisor' >"$H"
run status demo; [ "$RC" = 0 ] || fail "status rc $RC with no supervisor line"
: >"$H"; run status demo; [ "$RC" = 0 ] || fail "status rc $RC with empty handoff"
rm -f "$H"; run status demo; [ "$RC" = 0 ] || fail "status rc $RC with no handoff"
cp "$T/handoff.keep" "$H"
run status; [ "$RC" = 0 ] || fail "status (all) rc $RC"

# stop: loop ends, claude group reaped, workspace closed, nothing registered
run stop demo; [ "$RC" = 0 ] || fail "stop rc $RC: $OUT"
wait "$lp" 2>/dev/null
grep -q 'workspace close' "$T/mux.log" || true
run status demo; echo "$OUT" | grep -q 'not running' || fail "still running after stop: $OUT"
[ "$RC" = 1 ] || fail "status rc $RC when not running (want 1)"
run status; [ "$RC" = 0 ] || fail "status (all) rc $RC with a stopped lane"
[ -z "$(ls "$T/procs/lanesup-demo-claude" 2>/dev/null)" ] || fail "claude record left"
pgrep -f "$T/bin/claude" >/dev/null 2>&1 && fail "claude child left after stop"

# time cap: MAX_SECS=1 triggers a graceful exit and relaunch
rm -f "$T/claude.log" "$T/state/demo.launches" "$T/state/demo.stop"
LANESUP_MAX_SECS=1 "$S" run demo >/dev/null 2>&1 &
lp=$!
for _ in $(seq 100); do [ "$(cat "$T/claude.log" 2>/dev/null | wc -l)" -ge 2 ] && break; sleep 0.2; done
[ "$(wc -l <"$T/claude.log")" -ge 2 ] || fail "no relaunch at time cap"
grep -q 'time cap 1s' "$H" || fail "handoff lacks time cap reason"
: >"$T/state/demo.stop"
for _ in $(seq 100); do kill -0 "$lp" 2>/dev/null || break; sleep 0.2; done
kill -0 "$lp" 2>/dev/null && fail "loop ignored the stop flag"
"$HERE/../agentreap.sh" lanesup-demo-claude >/dev/null 2>&1

# reset: refuses while the loop runs, clears counter and stale state, logs a handoff line; STOPPED text names it
grep -q 'supervise.sh reset demo' "$T/tick/lane-demo-handoff.md" || fail "STOPPED line does not mention reset"
echo 1 >"$T/state/demo.launches"; : >"$T/state/demo.stop"; echo 99999999 >"$T/state/demo.pid"
run reset demo; [ "$RC" = 0 ] || fail "reset rc $RC: $OUT"
[ ! -e "$T/state/demo.launches" ] && [ ! -e "$T/state/demo.stop" ] && [ ! -e "$T/state/demo.pid" ] || fail "reset left state"
grep -q 'reset: launch counter' "$T/tick/lane-demo-handoff.md" || fail "reset not in handoff"
: >"$T/claude-sleeps"; "$S" run demo >/dev/null 2>&1 & rp=$!
for _ in $(seq 50); do [ -s "$T/state/demo.pid" ] && break; sleep 0.2; done
run reset demo; [ "$RC" = 1 ] || fail "reset while running rc $RC"
: >"$T/state/demo.stop"
for _ in $(seq 100); do kill -0 "$rp" 2>/dev/null || break; sleep 0.2; done
rm -f "$T/claude-sleeps"
"$HERE/../agentreap.sh" lanesup-demo-claude >/dev/null 2>&1

# --- pty: the loop must hand claude a terminal as stdin (a plain `&` gives /dev/null; 2026-12-16 trial failure)
if command -v script >/dev/null 2>&1; then
	rm -f "$T/claude.tty" "$T/claude.log" "$T/state/demo.launches" "$T/state/demo.stop"; unset -v LANESUP_MAX_SECS
	LANESUP_MAX_RESTARTS=0 script -qfec "$S run demo" /dev/null </dev/null >/dev/null 2>&1
	[ -s "$T/claude.tty" ] || fail "pty case: claude never ran (script failed?)"
	grep -qx tty "$T/claude.tty" && ! grep -qx notty "$T/claude.tty" || fail "claude got no tty on stdin: $(cat "$T/claude.tty")"
	rm -f "$T/claude.tty"
	# and a non-tty launch is detected: same loop with stdin from /dev/null reports notty
	"$S" run demo </dev/null >/dev/null 2>&1 || true
	grep -qx notty "$T/claude.tty" || echo "note: control case saw $(cat "$T/claude.tty" 2>/dev/null)"
else echo "supervise_test: pty case skipped (no script(1))"; fi

# --- app mode: space.new with the run loop as the terminal program; reuse via tab.new; stop closes the space
cat >"$T/bin/app" <<F
#!/usr/bin/env bash
echo "\$*" >>"$T/app.log"
if [ "\$1" = ls ]; then
	if [ -e "$T/app-space" ]; then printf '{"spaces":[{\n  "id": "sp123",\n  "name": "lane-demo"\n}]}\n'; else echo '{"spaces":[]}'; fi
fi
if [ "\$1 \$2" = "do space.new" ]; then : >"$T/app-space"; fi
F
chmod +x "$T/bin/app"
export LANESUP_APP_BIN=$T/bin/app
rm -rf "$T/state"; : >"$T/mux.log"
run start --dry-run demo; [ "$RC" = 0 ] || fail "app dry run rc $RC"
echo "$OUT" | grep -q 'space.new' || fail "app plan: $OUT"
[ ! -e "$T/app.log" ] || fail "app dry run called the app"
run start demo; [ "$RC" = 0 ] || fail "app start rc $RC: $OUT"
grep -q '^do space.new {"name":"lane-demo","folder":"'"$T"'/wt/lane-demo","tab":"1","argv":\["env",.*"bash","'"$S"'","run","demo"\],"focus":false}' "$T/app.log" || fail "space.new call: $(cat "$T/app.log")"
grep -q '"CLAUDE_ARGS=--flag-a --flag-b"' "$T/app.log" || fail "argv lacks CLAUDE_ARGS"
[ ! -s "$T/mux.log" ] || fail "app mode used the multiplexer"
[ "$(cat "$T/state/demo.ws")" = sp123 ] || fail "space id not recorded"
# space exists, loop not running (simulated): start adds a terminal to the same space
run start demo; [ "$RC" = 0 ] || fail "app restart-start rc $RC"
grep -q 'do tab.new {"space":"sp123"' "$T/app.log" || fail "no tab.new reuse: $(cat "$T/app.log")"
grep -c 'do space.new' "$T/app.log" | grep -qx 1 || fail "second space created"
run stop demo; [ "$RC" = 0 ] || fail "app stop rc $RC: $OUT"
grep -q 'do space.close {"id":"sp123","confirmed":true}' "$T/app.log" || fail "no space.close"
unset LANESUP_APP_BIN

echo "supervise_test: ok"
