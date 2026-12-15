#!/usr/bin/env bash
# Tonight's worker-host sequence as one script (runbook: docs/process/night-runbook-2026-12-10.md).
#   tools/night.sh pin    [--dry] [--force]   22:00: advance the night worktree to origin/main, check, record the engine commit
#   tools/night.sh soak   [--dry] [--go]      arm the Linux stand-in soak (tools/linuxsoak-launch.sh; START_AT=HH:MM, default 00:00)
#   tools/night.sh flip   [--dry] [--go] [--force]  23:30: point d2d.current at the shipped build (rollback printed)
#   tools/night.sh drain  [--dry] [--go]      recert drain (NIGHT_SLOTS, default 3), waits for 00:00 itself; refuses after 00:20 EST (Sorceress needs 490 min; not with ANDY_CLASS=paladin)
#   tools/night.sh stop                       stop what soak/drain --go started (agentreap by registered name: andyrecert, linuxsoak5w, linuxsoak5e)
#   tools/night.sh status                     load, disk, registered agents, soak dirs, Mac run-F tail, next step
# soak --go and drain --go start DETACHED (own session, nohup, log $NIGHT_CACHE/<agent>-go.log): they survive the shell that ran them.
# --dry only prints and checks. Nothing starts or changes without its explicit flag (--go, or pin which edits only the night
# worktree). drain --go first PRE-WARMS the gear tables cache once, serially (NIGHT_WARM_CMD, default `go run ./cmd/d2tables --data
# $PG_DATA` in the night worktree; the slots otherwise re-extract it together and a bot reads a half-written armor.json), and checks
# $D2_TABLES_DIR (default ~/.cache/d2lod/tables)/stamp.json is valid JSON before the drain starts; ANDY_PREWARM=0 skips it. Nothing is ever killed. The night id (the date the window ends, EST) names tonight's folders: the soak run
# run-night-<id> and andyrecert/night-<id>; --go records them in $NIGHT_STATE, which tools/morning.sh reads. A folder that
# already holds a run is REFUSED with the mv command to move it; nothing is reused or moved silently. Commands are env-overridable for tools/night_test.sh.
set -euo pipefail

. "$(cd "$(dirname "$0")" && pwd)/lib/portable.sh"
: "${NIGHT_DATE:=pt_date}" "${NIGHT_LOADAVG:=/proc/loadavg}" "${NIGHT_NPROC:=pt_nproc}" "${NIGHT_LABRUN:=labrun}"
: "${NIGHT_WT:=$HOME/code/d2lod-wt/nightrun}" "${NIGHT_CACHE:=$HOME/.cache/tick}" "${NIGHT_SOAK_DIR:=$HOME/.cache/linuxsoak5}"
: "${NIGHT_LABFORK:=$HOME/d2d-lab/fork}" "${NIGHT_ENGINE:=d2d.line20261209-e882f88b-linuxbuild}"
: "${NIGHT_CFG:=7b7012c6c52b}" "${NIGHT_BASE:=1767faa24}" "${NIGHT_MAX_LOAD:=2}"
: "${NIGHT_EFFCFG:=env -u D2BOT_RUN go run ./cmd/effcfg --app --check}"
: "${NIGHT_ANDY_BASE:=$HOME/.cache/andyrecert}" "${NIGHT_STATE:=$NIGHT_CACHE/night-state.env}"
# The soak bundle of tonight (the 0.1.6 rc); override all five for another release. SOAK_* reach tools/linuxsoak-launch.sh.
: "${NIGHT_SOAK_BUNDLE:=$HOME/.cache/linuxsoak4/didle-0.1.6-linux-x86_64.tar.gz}" "${NIGHT_SOAK_TAG:=1767faa24}" "${NIGHT_SOAK_CFG:=bfaf8094fdc6}"
: "${NIGHT_SOAK_SHA:=997cf512b7e9a4ae4fcd499d61f3a1ef2eb2fef29afcf0923c00ab84c2b61416}" "${NIGHT_SLOTS:=3}"
here=$(cd "$(dirname "$0")" && pwd); repo=$(cd "$here/.." && pwd)
dry=0 go=0 force=0

# agentrun's guardian kills the group when its wrapper dies, so the wrapper must not be tied to the caller's shell (HUP, tool timeout)
detach() { # AGENT CMD...: start CMD under agentrun's registry name, then check it registered
	local name=$1 log=$NIGHT_CACHE/$1-go.log; shift; mkdir -p "$NIGHT_CACHE"
	( cd "$repo" && pt_setsid nohup tools/agentrun.sh "$name" "$@" >"$log" 2>&1 </dev/null & )
	sleep "${NIGHT_DETACH_WAIT:-3}"
	"$repo/tools/agentreap.sh" --list 2>/dev/null | awk -v n="$name" '$1==n && $NF=="alive"{f=1} END{exit !f}' || { tail -5 "$log" >&2; die "$name is not registered after start (log $log)"; }
	say "$name started detached; log $log; stop with tools/night.sh stop"
}

say() { printf 'night: %s\n' "$*"; }
die() { printf 'night: REFUSED: %s\n' "$*" >&2; exit 1; }
est() { TZ=America/New_York $NIGHT_DATE "$@"; }
# minutes since midnight EST
now_min() { local hm; hm=$(est +%H%M); echo $((10#${hm:0:2} * 60 + 10#${hm:2:2})); }

# the date the window ends (08:30 EST): today before 08:30, else tomorrow
night_id() { local m; m=$(now_min); if [ "$m" -lt 510 ]; then est +%F; else est -d tomorrow +%F; fi; }
record() { mkdir -p "$(dirname "$NIGHT_STATE")"; { grep -v "^$1=" "$NIGHT_STATE" 2>/dev/null || true; echo "$1=$2"; } > "$NIGHT_STATE.tmp"; mv "$NIGHT_STATE.tmp" "$NIGHT_STATE"; }

load_check() {
	local l n
	l=$(pt_loadavg "$NIGHT_LOADAVG" | cut -d' ' -f1); n=$($NIGHT_NPROC)
	say "load1 $l on $n cores (limit $NIGHT_MAX_LOAD per core)"
	if awk -v l="$l" -v n="$n" -v m="$NIGHT_MAX_LOAD" 'BEGIN{exit !(l/n > m)}'; then
		[ "$force" = 1 ] || die "load1/core above $NIGHT_MAX_LOAD (use --force to override)"
		say "load is high, continuing because of --force"
	fi
}

macsoak_fix_on() { # $1 = git ref or a worktree path marker; prints the matching line
	git -C "$NIGHT_WT" show "$1:tools/macsoak.sh" 2>/dev/null | grep -n 'lastnote=' | head -1
}

cmd_pin() {
	say "pin: fetch origin, check macsoakfix, advance $NIGHT_WT, check config hash, record the engine commit"
	load_check
	[ -e "$NIGHT_WT/.git" ] || die "$NIGHT_WT is not a worktree"
	say "git fetch origin"
	git -C "$NIGHT_WT" fetch -q origin
	local fix; fix=$(macsoak_fix_on origin/main) || true
	[ -n "$fix" ] || die "macsoakfix is not on origin/main (no lastnote= in tools/macsoak.sh)"
	say "macsoakfix on origin/main: $fix"
	if [ "$dry" = 1 ]; then
		say "would run: git -C $NIGHT_WT checkout --detach origin/main"
		say "would run in the worktree: $NIGHT_EFFCFG (expect $NIGHT_CFG)"
		say "would write $NIGHT_CACHE/night-engine-commit.txt = $(git -C "$NIGHT_WT" rev-parse --short origin/main)"
		diffstat origin/main
		return
	fi
	git -C "$NIGHT_WT" checkout -q --detach origin/main
	local c; c=$(git -C "$NIGHT_WT" rev-parse HEAD)
	say "night worktree at $c ($(git -C "$NIGHT_WT" log -1 --format=%s))"
	local out; out=$(cd "$NIGHT_WT" && $NIGHT_EFFCFG 2>&1) || true
	case $out in *"$NIGHT_CFG"*) say "config hash $NIGHT_CFG: ok" ;; *) printf '%s\n' "$out" | tail -5; die "config hash is not $NIGHT_CFG" ;; esac
	diffstat HEAD
	mkdir -p "$NIGHT_CACHE"; echo "$c" > "$NIGHT_CACHE/night-engine-commit.txt"
	say "wrote $NIGHT_CACHE/night-engine-commit.txt"
}

diffstat() {
	say "git diff --stat $NIGHT_BASE..$1 (combat boss nav town)"
	git -C "$NIGHT_WT" diff --stat "$NIGHT_BASE..$1" -- internal/combat internal/boss internal/nav internal/town
}

cmd_soak() {
	local launch=$repo/tools/linuxsoak-launch.sh id run
	id=${NIGHT_ID:-$(night_id)}; run=${NIGHT_SOAK_RUN:-night-$id}
	say "soak: arm the Linux stand-in soak run-$run from the night worktree (START_AT=${START_AT:-00:00} EST)"
	[ -x "$launch" ] || die "$launch does not exist"
	local wt=${WT:-$NIGHT_WT}
	[ "$wt" = "$NIGHT_WT" ] || die "WT=$wt is not the night worktree $NIGHT_WT"
	[ -f "$wt/tools/macsoak.sh" ] || die "$wt has no tools/macsoak.sh"
	grep -q 'lastnote=' "$wt/tools/macsoak.sh" || die "$wt/tools/macsoak.sh lacks macsoakfix (run pin first)"
	if [ -f "$NIGHT_CACHE/night-engine-commit.txt" ]; then
		[ "$(cat "$NIGHT_CACHE/night-engine-commit.txt")" = "$(git -C "$wt" rev-parse HEAD)" ] || die "night worktree HEAD differs from night-engine-commit.txt (run pin again)"
	else say "WARN no night-engine-commit.txt (pin not run)"; fi
	if "$repo/tools/agentreap.sh" --list 2>/dev/null | grep -q '^linuxsoak5w\b'; then die "linuxsoak5w is already registered"; fi
	export WT=$wt SOAK_RUN=$run SOAK_BASE=$NIGHT_SOAK_DIR SOAK_BUNDLE=$NIGHT_SOAK_BUNDLE SOAK_TAG=$NIGHT_SOAK_TAG SOAK_CFG=$NIGHT_SOAK_CFG SOAK_SHA=$NIGHT_SOAK_SHA
	say "launcher check (SOAK_DRY=1):"
	SOAK_DRY=1 "$launch" || die "launcher refused (see above)"
	say "command: WT=$wt SOAK_RUN=$run tools/agentrun.sh linuxsoak5w --ttl 86400 -- $launch"
	[ "$dry" = 0 ] && [ "$go" = 1 ] || { say "dry: not started (pass --go)"; return; }
	record NIGHT_ID "$id"; record NIGHT_SOAK_OUT "$NIGHT_SOAK_DIR/run-$run/out"
	detach linuxsoak5w --ttl 86400 -- "$launch"
}

cmd_flip() {
	local link=$NIGHT_LABFORK/bin/d2d.current cur
	cur=$(readlink "$link" || echo none)
	say "flip: d2d.current -> $cur; target $NIGHT_ENGINE"
	load_check
	[ -e "$NIGHT_LABFORK/bin/$NIGHT_ENGINE" ] || die "$NIGHT_LABFORK/bin/$NIGHT_ENGINE does not exist"
	say "rollback: ln -sfn $cur $link   (run from $NIGHT_LABFORK/bin; known good rollback target d2d.rebase-20261208-e1c33aac-linuxbuild)"
	[ "$cur" != "$NIGHT_ENGINE" ] || { say "already on the shipped build"; return; }
	say "command: ln -sfn $NIGHT_ENGINE $link"
	[ "$dry" = 0 ] && [ "$go" = 1 ] || { say "dry: not changed (pass --go)"; return; }
	ln -sfn "$NIGHT_ENGINE" "$link"
	say "now -> $(readlink "$link"); the first night run is the live smoke; roll back if it does not start"
}

# The label needs a clean tree and a cut commit on main (run-labels.md): print one line, never refuse (the owner reads the dry run)
tree_check() {
	local wt=$NIGHT_WT head dirty pinned
	[ -e "$wt/.git" ] || { say "tree: $wt is not a worktree (cannot check the label)"; return; }
	head=$(git -C "$wt" rev-parse HEAD); dirty=$(git -C "$wt" status --porcelain | wc -l | tr -d ' ')
	pinned=$(cat "$NIGHT_CACHE/night-engine-commit.txt" 2>/dev/null || true)
	if [ "$dirty" != 0 ]; then say "NO-GO tree: $dirty uncommitted or untracked paths in $wt: runs read Unverified"
	elif ! git -C "$wt" merge-base --is-ancestor "$head" origin/main 2>/dev/null; then say "NO-GO tree: HEAD ${head:0:9} is not an ancestor of origin/main (as of the last fetch): runs read Unverified"
	elif [ -n "$pinned" ] && [ "$pinned" != "$head" ]; then say "NO-GO tree: HEAD ${head:0:9} differs from night-engine-commit.txt ${pinned:0:9}"
	else say "tree: clean, HEAD ${head:0:9} is an ancestor of origin/main (as of the last fetch): Earned is possible"; fi
}

# extract the gear tables once, serially, before the slots start; a stamp that is not valid JSON refuses the drain (stamp.json is written last)
prewarm() {
	[ "${ANDY_PREWARM:-1}" != 0 ] || { say "pre-warm skipped (ANDY_PREWARM=0)"; return; }
	local stamp=${D2_TABLES_DIR:-${XDG_CACHE_HOME:-$HOME/.cache}/d2lod/tables}/stamp.json
	export D2_DATA_DIR=${D2_DATA_DIR:-${PG_DATA:-}}
	say "pre-warm: ${NIGHT_WARM_CMD:-go run ./cmd/d2tables --data $D2_DATA_DIR}"
	[ -n "$D2_DATA_DIR" ] || { say "WARN pre-warm: PG_DATA/D2_DATA_DIR is empty, slots extract the tables on their own"; return; }
	local wt=${NIGHT_WARM_TIMEOUT:-300} rc=0
	( cd "$NIGHT_WT" && pt_timeout -k 10 "$wt" bash -c "${NIGHT_WARM_CMD:-go run ./cmd/d2tables --data \"\$D2_DATA_DIR\"}" ) || rc=$?
	if [ "$rc" != 0 ]; then say "WARN pre-warm failed (rc $rc, limit ${wt}s), slots extract the tables on their own"; return; fi
	[ -s "$stamp" ] || { say "WARN pre-warm left no $stamp, slots extract the tables on their own"; return; }
	python3 -I -c 'import json,sys; json.load(open(sys.argv[1]))' "$stamp" 2>/dev/null || die "$stamp is not valid JSON (nothing started)"
	say "pre-warm ok: $stamp"
}

cmd_drain() {
	local m; m=$(now_min)
	say "drain: recert drain on the shipped engine (EST $(est +%H:%M))"
	# 00:20 to 08:30: a Sorceress run (490 min) can no longer finish before the window end
	# ANDY_CLASS=paladin has no 490 min rule: andyrecert.sh refuses a start that cannot finish (ANDY_HERO_PAL_MIN)
	if [ "$m" -ge 20 ] && [ "$m" -lt 510 ] && [ "$(echo "${ANDY_CLASS:-}" | tr 'A-Z' 'a-z')" != paladin ]; then die "after 00:20 EST: a Sorceress slot needs 490 min and the window ends 08:30, so it cannot start now"; fi
	# like soak: no second detached drain (a second one would double the slots; the arming folder is still empty before 00:00, so the folder check below cannot see it)
	if "$repo/tools/agentreap.sh" --list 2>/dev/null | awk '$1=="andyrecert" && $NF=="alive"{f=1} END{exit !f}'; then die "andyrecert is already registered (a drain is armed or running; tools/night.sh stop first)"; fi
	local id andy; id=${NIGHT_ID:-$(night_id)}; andy=$NIGHT_ANDY_BASE/night-$id
	if [ -d "$andy" ] && [ -n "$(ls -A "$andy" 2>/dev/null)" ]; then
		die "$andy already holds runs (done seeds would be skipped silently). Move it: mv $andy $andy-$(est +%m%d)-old"
	fi
	export ANDY_OUT=$andy ANDY_SLOTS=${ANDY_SLOTS:-$NIGHT_SLOTS}
	say "ANDY_OUT=$ANDY_OUT ANDY_SLOTS=$ANDY_SLOTS"
	export LABFORK=$NIGHT_LABFORK
	export PG_D2D_BIN=$LABFORK/bin/$NIGHT_ENGINE PG_DATA=$HOME/d2d-lab/data PG_HERO_CORPUS=$HOME/d2d-lab/hero-corpus
	say "LABFORK=$LABFORK PG_D2D_BIN=$PG_D2D_BIN PG_DATA=$PG_DATA PG_HERO_CORPUS=$PG_HERO_CORPUS"
	[ "$(readlink "$LABFORK/bin/d2d.current" || true)" = "$NIGHT_ENGINE" ] || say "WARN d2d.current is not the shipped build (flip not done)"
	tree_check
	say "tools/provingground/andyrecert.sh drain --dry"
	"$repo/tools/provingground/andyrecert.sh" drain --dry || die "drain --dry failed"
	# the drain waits for 00:00 itself, so the ttl runs from arming to 08:35 EST (a fixed 31000 s would cut a 00:00 start at 08:06)
	local ttl; ttl=$(( $(est -d "$id 08:35" +%s) - $(est +%s) ))
	# LONG-RUN (andyrecert.sh checks the owner confirm in the dry run above): the ttl follows ANDY_WIN_END plus 5 min
	[ "${ANDY_LONG_RUN:-}" = yes ] && ttl=$(( $(est -d "$id ${ANDY_WIN_END:-08:30}" +%s) + 300 - $(est +%s) ))
	[ "$ttl" -gt 3600 ] || die "ttl to 08:35 EST on $id is only $ttl s: wrong night id? (NIGHT_ID=$id)"
	say "command: ANDY_OUT=$andy ANDY_SLOTS=$ANDY_SLOTS tools/agentrun.sh andyrecert --ttl $ttl -- ${NIGHT_DRAIN_CMD:-tools/provingground/andyrecert.sh drain}"
	[ "${ANDY_PREWARM:-1}" = 0 ] || say "pre-warm (before the slots; ANDY_PREWARM=0 skips): ${NIGHT_WARM_CMD:-go run ./cmd/d2tables --data $PG_DATA}"
	[ "$dry" = 0 ] && [ "$go" = 1 ] || { say "dry: not started (pass --go)"; return; }
	prewarm
	record NIGHT_ID "$id"; record NIGHT_ANDY_OUT "$andy"
	# shellcheck disable=SC2086
	detach andyrecert --ttl "$ttl" -- ${NIGHT_DRAIN_CMD:-tools/provingground/andyrecert.sh drain}
}

cmd_stop() { # reaps only registered groups (agentreap checks pid and starttime); never pkill
	local a
	for a in andyrecert linuxsoak5w linuxsoak5e; do
		say "stop $a"; "$repo/tools/agentreap.sh" "$a" 2>&1 || true
	done
	"$repo/tools/agentreap.sh" --list 2>&1 || true
	say "if a process of ours still shows (pgrep -af d2scenario), stop it by its registered agent name only"
}

cmd_status() {
	say "EST $(est '+%F %H:%M')"
	say "load: $(pt_loadavg "$NIGHT_LOADAVG")  cores: $($NIGHT_NPROC)"
	df -h "$HOME" | tail -1
	say "registered agents:"; "$repo/tools/agentreap.sh" --list 2>&1 || true
	say "soak run dirs:"; ls -d "$NIGHT_SOAK_DIR"/run-* 2>/dev/null || echo "  none"
	say "night state ($NIGHT_STATE):"; cat "$NIGHT_STATE" 2>/dev/null | sed 's/^/  /' || true; [ -f "$NIGHT_STATE" ] || echo "  none yet"
	say "d2d.current -> $(readlink "$NIGHT_LABFORK/bin/d2d.current" || echo none)"
	say "Mac soak tail:"
	if [ -n "${MAC_LABRUN_HOST:-}" ] && [ -n "${MAC_SOAK_OUT:-}" ]; then $NIGHT_LABRUN "$MAC_LABRUN_HOST" -- sh -c "tail -n 5 $MAC_SOAK_OUT/samples.log" 2>&1 | tail -8 || true
	else echo "  MAC_LABRUN_HOST and MAC_SOAK_OUT (the Mac run's out folder) must both be set: skipped"; fi
	local m; m=$(now_min)
	if [ "$m" -lt 20 ]; then say "next: drain at 00:00 (start-by 00:20)"
	elif [ "$m" -lt 510 ]; then say "next: nothing; Sorceress start-by (00:20) has passed, window ends 08:30"
	elif [ "$m" -lt 1320 ]; then say "next: pin then soak at 22:00"
	elif [ "$m" -lt 1410 ]; then say "next: pin and soak if not done, flip at 23:30"
	else say "next: flip now if not done, then drain at 00:00"; fi
}

[ $# -ge 1 ] || { sed -n 2,10p "$0"; exit 2; }
sub=$1; shift
for a in "$@"; do
	case $a in --dry) dry=1 ;; --go) go=1 ;; --force) force=1 ;; *) die "unknown flag $a" ;; esac
done
case $sub in pin|soak|flip|drain|stop|status) "cmd_$sub" ;; *) die "unknown subcommand $sub" ;; esac
