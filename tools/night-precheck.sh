#!/usr/bin/env bash
# One GO / NO-GO table for the night start (run at 23:05 and again at 23:55; docs/process/night-2026-12-11-commands.md).
#   tools/night-precheck.sh [--quiet] [--json]
# READ-ONLY: it runs `night.sh ... --dry`, git fetch, and read-only commands on the worker host; it starts and kills nothing.
# Exit 0 = every check GO or WARN; exit 1 = at least one NO-GO. --quiet prints only the verdict and the non-GO rows; --json prints
# one JSON array of {id,status,name,evidence}. Every external command is an env override (PC_*) so tools/night-precheck_test.sh can fake it;
# labrun, systemctl and pgrep are looked up on PATH.
set -u
here=$(cd "$(dirname "$0")" && pwd); repo=$(cd "$here/.." && pwd)
. "$here/lib/portable.sh"
: "${PC_REPO:=$HOME/code/d2lod-bot}" "${PC_WT:=$HOME/code/d2lod-wt/nightrun}" "${PC_NIGHT:=$here/night.sh}" "${PC_MORNING:=$here/morning.sh}"
: "${PC_CFG:=bfaf8094fdc6}" "${PC_EFFCFG:=env -u D2BOT_RUN go run ./cmd/effcfg --app --check}" "${PC_PIN:=e882f88b}"
: "${PC_ROAMLOOP:=4173c0238}" "${PC_SOAKFREEZE:=244196ce3}" "${PC_TIMERS:=d2-nightly-race.timer d2-pg-nightly.timer d2-gate-measure.timer}"
: "${PC_DATE:=pt_date}" "${PC_AGENTS:=$repo/tools/agentreap.sh --list}" "${PC_HOST:=${D2_LABRUN_HOST:-}}" "${PC_MIN_FREE_GB:=20}" "${PC_TMP:=/tmp}"
: "${PC_CACHE:=$HOME/.cache/tick}" "${PC_SOAK_DIR:=$HOME/.cache/linuxsoak5}" "${PC_ANDY_BASE:=$HOME/.cache/andyrecert}" "${PC_TMP_MAX:=80}"
: "${PC_GAMING_FLAG:=${D2_GAMING_FLAG:-${XDG_RUNTIME_DIR:-$HOME/.cache}/d2-gaming-mode}}" "${PC_OWNER_RE:=steamapps|Pixels|Wow|PathOfExile|Diablo}" "${PC_PLAY_RE:=^d2play}" "${PC_AGENT_IGNORE:=mergeq}"
for _e in "$repo/local.env" "$PC_REPO/local.env"; do [ -n "$PC_HOST" ] || { [ -f "$_e" ] && PC_HOST=$(sed -n "s/^D2_LABRUN_HOST=//p" "$_e" | head -1); }; done
[ -n "$PC_HOST" ] || { echo "night-precheck: set D2_LABRUN_HOST (the labrun name of the worker host) or PC_HOST" >&2; exit 2; }
quiet=0 json=0
for a in "$@"; do case $a in --quiet) quiet=1 ;; --json) json=1 ;; *) echo "night-precheck: unknown flag $a (--quiet, --json)" >&2; exit 2 ;; esac; done

est() { TZ=America/New_York $PC_DATE "$@"; }
hm=$(est +%H%M); now=$((10#${hm:0:2} * 60 + 10#${hm:2:2}))
# the date the window ends (08:30 EST), same rule as night.sh
if [ "$now" -lt 510 ]; then id=$(est +%F); else id=$(est -d tomorrow +%F); fi
# load limit: 8 at the 23:05 run, 6 from 23:45 on (right before the start)
if [ "$now" -ge 1425 ] || [ "$now" -lt 510 ]; then load_max=${PC_LOAD_MAX:-6}; else load_max=${PC_LOAD_MAX:-8}; fi
pin_due=0; [ "$now" -ge 510 ] && [ "$now" -lt 1410 ] && pin_due=1   # before 23:30 a stale pin is expected

rows=(); nogo=0
row() { # STATUS NAME EVIDENCE
	[ "$1" != NO-GO ] || nogo=$((nogo + 1))
	rows+=("$1|$2|$(printf '%s' "$3" | tr '\n' ' ' | cut -c1-230)")
}
remote() { labrun "$PC_HOST" -- "$@" 2>&1 | grep -v '^labrun: running'; return "${PIPESTATUS[0]}"; }

# 1 origin/main, night worktree, config hash
git -C "$PC_REPO" fetch -q origin 2>/dev/null || true
main=$(git -C "$PC_REPO" rev-parse --short=9 origin/main 2>/dev/null || echo none)
wtc=$(git -C "$PC_WT" rev-parse --short=9 HEAD 2>/dev/null || echo none)
if [ "$main" = none ]; then row NO-GO "origin/main" "cannot resolve origin/main in $PC_REPO"
elif [ "$main" = "$wtc" ]; then row GO "night worktree at origin/main" "origin/main $main = $PC_WT HEAD"
elif [ "$pin_due" = 1 ]; then row WARN "night worktree at origin/main" "PIN DUE: origin/main $main, night worktree $wtc (tools/night.sh pin at 23:30)"
else row NO-GO "night worktree at origin/main" "origin/main $main, night worktree $wtc: run tools/night.sh pin"; fi
cfg=$(cd "$PC_WT" 2>/dev/null && $PC_EFFCFG 2>&1 | tail -3 | tr '\n' ' ')
case $cfg in *"$PC_CFG"*) row GO "config hash $PC_CFG" "effcfg: $cfg" ;; *) row NO-GO "config hash $PC_CFG" "effcfg: ${cfg:-no output}" ;; esac

# 2 required fixes in main (ancestry or file presence)
anc() { git -C "$PC_REPO" merge-base --is-ancestor "$1" origin/main 2>/dev/null; }
filein() { git -C "$PC_REPO" cat-file -e "origin/main:$1" 2>/dev/null; }
anc "$PC_ROAMLOOP" && row GO "fix roamloop" "$PC_ROAMLOOP is an ancestor of origin/main" || row NO-GO "fix roamloop" "$PC_ROAMLOOP not in origin/main"
anc "$PC_SOAKFREEZE" && filein tools/soakvclock.sh && row GO "fix soakfreeze" "$PC_SOAKFREEZE in origin/main; tools/soakvclock.sh present" || row NO-GO "fix soakfreeze" "$PC_SOAKFREEZE or tools/soakvclock.sh missing in origin/main"
filein tools/provingground/stallwatch.sh && row GO "fix stallwatch" "tools/provingground/stallwatch.sh in origin/main" || row NO-GO "fix stallwatch" "tools/provingground/stallwatch.sh missing in origin/main"
miss=""; for f in tools/night.sh tools/morning.sh tools/linuxsoak-launch.sh tools/provingground/andyrecert.sh tools/lib/portable.sh; do filein "$f" || miss="$miss $f"; done
[ -z "$miss" ] && row GO "night tooling" "night.sh morning.sh linuxsoak-launch.sh andyrecert.sh portable.sh in origin/main" || row NO-GO "night tooling" "missing in origin/main:$miss"

# 3 nightly timers must not be active
for t in $PC_TIMERS; do
	s=$(systemctl --user is-active "$t" 2>&1 | head -1)
	[ "$s" != active ] && row GO "timer $t stopped" "is-active: ${s:-none}" || row NO-GO "timer $t stopped" "is-active: active (stop: systemctl --user stop $t)"
done

# 3b gaming mode (tools/gaming-mode) quiets the housekeeping timers; at night they should run again
[ -e "$PC_GAMING_FLAG" ] && row WARN "gaming mode off" "flag $PC_GAMING_FLAG exists: tools/gaming-mode off (housekeeping timers are quiet; the nightly runs are not affected)" || row GO "gaming mode off" "no flag $PC_GAMING_FLAG"

# 4 worker host state
up=$(remote uptime); l1=$(printf '%s' "$up" | sed -n 's/.*load averages*: *\([0-9.]*\)[, ].*/\1/p' | head -1)
if [ -z "$l1" ]; then row NO-GO "worker host load" "no load in: $up"
elif awk -v l="$l1" -v m="$load_max" 'BEGIN{exit !(l < m)}'; then row GO "worker host load" "load1 $l1 < $load_max"
else row NO-GO "worker host load" "load1 $l1 >= $load_max"; fi
own=$(remote sh -c "pgrep -af '$PC_OWNER_RE'" | grep -v -e pgrep -e labrun -e 'sh -c' | cut -c1-120 | head -5)
[ -z "$own" ] && row GO "no owner game on worker host" "pgrep '$PC_OWNER_RE': none" || row NO-GO "no owner game on worker host" "found: $own"
play=$(remote docker ps --format '{{.Names}}' | grep -E "$PC_PLAY_RE" | tr '\n' ' ')
[ -z "$play" ] && row GO "play containers stopped" "docker ps: no $PC_PLAY_RE running" || row NO-GO "play containers stopped" "running: $play"
alive=$($PC_AGENTS 2>&1 | awk -v ig=" $PC_AGENT_IGNORE " '$NF=="alive" && index(ig, " " $1 " ") == 0 {print $1}' | sort -u | tr '\n' ' ')
[ -z "$alive" ] && row GO "no leftover agents" "agentreap --list: none alive (ignored: $PC_AGENT_IGNORE)" || row NO-GO "no leftover agents" "alive: $alive"
fk=$(remote sh -c 'df -Pk "$HOME" | tail -1' | awk '{print int($4/1048576)}')
[ -n "$fk" ] && [ "$fk" -gt "$PC_MIN_FREE_GB" ] && row GO "worker host disk" "$fk GB free > $PC_MIN_FREE_GB" || row NO-GO "worker host disk" "${fk:-?} GB free (need > $PC_MIN_FREE_GB)"
tp=$(df -P "$PC_TMP" 2>/dev/null | tail -1 | awk '{gsub("%","",$5); print $5}')
[ -n "$tp" ] && [ "$tp" -lt "$PC_TMP_MAX" ] && row GO "$PC_TMP use" "$tp% < $PC_TMP_MAX%" || row NO-GO "$PC_TMP use" "${tp:-?}% (need < $PC_TMP_MAX%)"

# 5 engine pin and the pin state of the night worktree
fp=$(sed -n 's/.*"commit": *"\([0-9a-f]\{8\}\).*/\1/p' "$PC_WT/release/fork-pins.json" 2>/dev/null | head -1)
[ "$fp" = "$PC_PIN" ] && row GO "engine pin $PC_PIN" "release/fork-pins.json commit $fp" || row NO-GO "engine pin $PC_PIN" "release/fork-pins.json commit '${fp:-none}'"
pd=$($PC_NIGHT pin --dry 2>&1); prc=$?
rec=$(cat "$PC_CACHE/night-engine-commit.txt" 2>/dev/null | cut -c1-9)
if [ "$prc" != 0 ]; then row NO-GO "night.sh pin --dry" "rc $prc: $(printf '%s' "$pd" | tail -2)"
elif [ -n "$rec" ] && [ "$rec" = "$main" ]; then row GO "pin current" "night-engine-commit.txt $rec = origin/main"
elif [ "$pin_due" = 1 ]; then row WARN "pin current" "PIN DUE: recorded '${rec:-none}', origin/main $main"
else row NO-GO "pin current" "stale: recorded '${rec:-none}', origin/main $main: run tools/night.sh pin"; fi

# 6 soak and drain dry runs
soak=$($PC_NIGHT soak --dry 2>&1); src=$?
if [ "$src" != 0 ]; then
	case $soak in *"run pin again"*) [ "$pin_due" = 1 ] && st=WARN || st=NO-GO; row $st "soak --dry" "refused until pinned (PIN DUE): $(printf '%s' "$soak" | tail -1)" ;; *) row NO-GO "soak --dry" "rc $src: $(printf '%s' "$soak" | tail -2)" ;; esac
else
	sl=$(printf '%s' "$soak" | grep -o 'start [0-9-]* 00:00[^;]*end [0-9-]* [0-9:]*' | head -1)
	et=$(printf '%s' "$sl" | sed -n 's/.*end [0-9-]* \([0-9]*\):\([0-9]*\).*/\1\2/p')
	if [ -n "$sl" ] && [ "$((10#${et:-9999}))" -le 830 ]; then row GO "soak --dry" "run night-$id; $sl; window end 08:30"
	else row NO-GO "soak --dry" "start 00:00 / end <= 08:30 not shown: $(printf '%s' "$soak" | tail -2)"; fi
fi
drain=$($PC_NIGHT drain --dry 2>&1); drc=$?
seeds=$(printf '%s\n' "$drain" | sed -n 's/.*slot [0-9]* would run .* \(61[0-9][0-9]\) .*/\1/p' | sort -u | tr '\n' ' ')
nslots=$(printf '%s\n' "$drain" | grep -c 'would run')
bad=$(printf '%s' "$seeds" | tr ' ' '\n' | grep -v -e '^$' -e '^611[012]$')
if [ "$drc" = 0 ] && [ "$nslots" = 3 ] && [ -z "$bad" ] && printf '%s' "$seeds" | grep -q 6110; then row GO "drain --dry (3 slots)" "3 slots, seeds ${seeds}(6110-6112); ttl to 08:35 EST"
else row NO-GO "drain --dry (3 slots)" "rc $drc, $nslots slots, seeds '${seeds}': $(printf '%s' "$drain" | tail -2)"; fi

# 7 stale folders of this night id
stale=""; for d in "$PC_SOAK_DIR/run-night-$id" "$PC_ANDY_BASE/night-$id"; do [ -d "$d" ] && [ -n "$(ls -A "$d" 2>/dev/null)" ] && stale="$stale $d"; done
[ -z "$stale" ] && row GO "no stale run folders" "night-$id: none under $PC_SOAK_DIR, $PC_ANDY_BASE" || row NO-GO "no stale run folders" "present (mv them aside):$stale"

# 8 morning.sh with no state
mo=$(MORNING_STATE=$(mktemp -u)/none "$PC_MORNING" 2>&1 | grep -m1 'no night state')
[ -n "$mo" ] && row GO "morning.sh without state" "$(printf '%s' "$mo" | cut -c1-120)" || row NO-GO "morning.sh without state" "'no night state' message missing"

# output
if [ "$json" = 1 ]; then
	je() { printf '%s' "$1" | sed 's/\\/\\\\/g; s/"/\\"/g'; }
	n=0; printf '['; for r in "${rows[@]}"; do IFS='|' read -r s nm ev <<<"$r"; n=$((n + 1)); [ "$n" = 1 ] || printf ','; printf '{"id":%d,"status":"%s","name":"%s","evidence":"%s"}' "$n" "$s" "$(je "$nm")" "$(je "$ev")"; done; printf ']\n'
else
	[ "$quiet" = 1 ] || echo "night precheck $(est '+%F %H:%M') EST, night id $id, load limit $load_max"
	for r in "${rows[@]}"; do IFS='|' read -r s nm ev <<<"$r"; { [ "$quiet" = 1 ] && [ "$s" = GO ]; } || printf '%-5s %-34s %s\n' "$s" "$nm" "$ev"; done
	[ "$nogo" = 0 ] && echo "VERDICT: GO (${#rows[@]} checks)" || echo "VERDICT: NO-GO ($nogo of ${#rows[@]} checks)"
fi
[ "$nogo" = 0 ]
