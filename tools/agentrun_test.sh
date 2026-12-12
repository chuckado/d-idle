#!/bin/bash
# Offline test of tools/agentrun.sh (needs no game): exit code passthrough, TTL (124), registry record, group cleanup.
# Runs on Linux and macOS; D2D_PROCS_DIR and GOTMPDIR point into a temp dir.
set -u
here=$(cd "$(dirname "$0")" && pwd); A=$here/agentrun.sh
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT; fails=0
ok() { echo "ok   $1"; }; bad() { echo "FAIL $1"; fails=$((fails+1)); }
export D2D_PROCS_DIR=$T/procs GOTMPDIR=$T/gotmp AGENTRUN_KILL_WAIT=1
"$A" t1 -- sh -c 'exit 5'; [ $? = 5 ] && ok "exit code passes through" || bad "exit code"
[ -z "$(ls "$T/procs/t1" 2>/dev/null)" ] && ok "record removed after a normal exit" || bad "record left: $(ls "$T/procs/t1")"
s=$(date +%s); "$A" t2 --ttl 2 -- sh -c 'echo $$ > "$0"; sleep 30' "$T/pid" 2>/dev/null; rc=$?; e=$(date +%s)
[ $rc = 124 ] && [ $((e - s)) -le 10 ] && ok "ttl exceeded: exit 124 after about 2 s" || bad "ttl: rc $rc after $((e - s)) s"
sleep 0.5; ! kill -0 "$(cat "$T/pid")" 2>/dev/null && ok "ttl: the whole group is gone" || bad "ttl: child still alive"
"$A" t3 -- sh -c 'sleep 1; cat "$D2D_PROCS_DIR"/t3/* > "$0"; ps -o pid=,pgid= -p $$ > "$0.pg"' "$T/rec"
set -- $(cat "$T/rec"); rpid=$1 rpgid=$2; set -- $(cat "$T/rec.pg")
[ "$rpid" = "$rpgid" ] && [ "$rpid" = "$1" ] && [ "$1" = "$2" ] && ok "child is its own group leader (pid == pgid), record holds it" || bad "record/pgid: [$(cat "$T/rec")] [$(cat "$T/rec.pg")]"
"$A" bad name 2>/dev/null; [ $? = 2 ] && ok "usage error exits 2" || bad "usage"
[ "$fails" = 0 ] && echo "agentrun_test: all ok" || { echo "agentrun_test: $fails failed"; exit 1; }
