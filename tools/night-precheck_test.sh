#!/usr/bin/env bash
# Tests for tools/night-precheck.sh with PATH shims (labrun, systemctl) and fake night.sh/morning.sh/effcfg/agents. Nothing real is touched.
set -u; PCARGS=
here=$(cd "$(dirname "$0")" && pwd); P=$here/night-precheck.sh
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
fails=0; ok() { echo "ok   $1"; }; bad() { echo "FAIL $1"; fails=$((fails+1)); }
mkdir -p "$T/bin" "$T/state"
cat > "$T/bin/labrun" <<'F'
#!/bin/sh
shift 2
case "$*" in
uptime*) echo " 23:05:00 up 3 days, 1 user, load average: ${F_LOAD:-1.20}, 1.0, 1.0" ;;
*pgrep*) [ -z "${F_OWNER:-}" ] || echo "4242 /x/Steam/steamapps/common/Game/game" ;;
docker*) [ -z "${F_PLAY:-}" ] || echo d2play-20261108; echo tdarr-node ;;
*df*) echo "/dev/x 1000000000 1 ${F_FREE:-100000000} 1% /home" ;;
esac
F
cat > "$T/bin/systemctl" <<'F'
#!/bin/sh
case " $F_ACTIVE " in *" $3 "*) echo active ;; *) echo inactive ;; esac
F
chmod +x "$T/bin/"*
# a repo: origin/main carries the fixes; the night worktree is a clone at the same commit
git init -q --bare "$T/o.git"; git clone -q "$T/o.git" "$T/r" 2>/dev/null
mkdir -p "$T/r/tools/lib" "$T/r/tools/provingground" "$T/r/release"
for f in tools/night.sh tools/morning.sh tools/linuxsoak-launch.sh tools/provingground/andyrecert.sh tools/lib/portable.sh tools/provingground/stallwatch.sh tools/soakvclock.sh; do echo x > "$T/r/$f"; done
echo '{"commit": "e882f88b00000000"}' > "$T/r/release/fork-pins.json"
git -C "$T/r" add -A; git -C "$T/r" -c user.name=t -c user.email=t@t commit -qm c; git -C "$T/r" push -q origin HEAD:main 2>/dev/null
git -C "$T/r" fetch -q origin; fix=$(git -C "$T/r" rev-parse --short=9 HEAD)
git clone -q -b main "$T/o.git" "$T/wt" 2>/dev/null
mkdir -p "$T/cache"; echo "$(git -C "$T/r" rev-parse HEAD)" > "$T/cache/night-engine-commit.txt"
cat > "$T/night.sh" <<'F'
#!/bin/sh
case "$1 $2" in
"pin --dry") exit "${F_PINRC:-0}" ;;
"soak --dry") echo "night: soak: run night-x; start 2026-12-12 00:00 EST, end 2026-12-12 ${F_SOAKEND:-08:00} EST, window end 08:30 EST"; exit 0 ;;
"drain --dry") echo "slot 1 would run a Sorceress 6110 (1 min left)"; echo "slot 2 would run a Sorceress 6111 (1 min left)"; echo "slot 3 would run a Sorceress ${F_SEED3:-6112} (1 min left)" ;;
esac
F
cat > "$T/morning.sh" <<'F'
#!/bin/sh
echo "next: no night state (x): nothing guessed"
F
printf '#!/bin/sh\necho "mergeq 1 1 1 1 alive"\n[ -z "$F_AGENT" ] || echo "andyrecert 2 2 1 1 alive"\n' > "$T/agents"
printf '#!/bin/sh\ncase "$*" in *%%H%%M*) echo "${F_HM:-2305}" ;; *-d\\ tomorrow*) echo 2026-12-12 ;; *) echo 2026-12-11 ;; esac\n' > "$T/date"
printf '#!/bin/sh\necho "{ \\"hash\\": \\"${F_CFG:-bfaf8094fdc6}\\" }"\n' > "$T/effcfg"
chmod +x "$T/night.sh" "$T/morning.sh" "$T/agents" "$T/date" "$T/effcfg"
run() { # env assignments in the caller
	env PC_HOST=w PATH=$T/bin:$PATH PC_REPO=$T/r PC_WT=$T/wt PC_NIGHT=$T/night.sh PC_MORNING=$T/morning.sh PC_EFFCFG=$T/effcfg PC_DATE=$T/date PC_AGENTS=$T/agents \
	PC_GAMING_FLAG=$T/gflag PC_CACHE=$T/cache PC_SOAK_DIR=$T/soak PC_ANDY_BASE=$T/andy PC_ROAMLOOP=$fix PC_SOAKFREEZE=$fix PC_TMP=$T "${@:-X=1}" "$P" $PCARGS 2>&1
}
exp() { # NAME EXPECT-NOGO-TEXT env...
	local name=$1 want=$2; shift 2
	local out; out=$(run "$@"); local rc=$?
	if [ -z "$want" ]; then [ $rc = 0 ] && echo "$out" | grep -q 'VERDICT: GO' && ok "$name" || bad "$name: rc $rc: $out"
	else [ $rc = 1 ] && echo "$out" | grep -q "^NO-GO.*$want" && ok "$name" || bad "$name: rc $rc: $out"; fi
}
exp "all GO" "" F_ACTIVE= 
touch "$T/gflag"; out=$(run F_ACTIVE=); echo "$out" | grep -q "^WARN.*gaming mode off" && echo "$out" | grep -q "VERDICT: GO" && ok "gaming mode flag is a WARN, not NO-GO" || bad "gaming flag: $out"
rm -f "$T/gflag"
exp "timer active" "timer d2-pg-nightly" F_ACTIVE=d2-pg-nightly.timer
exp "gate-measure timer active" "timer d2-gate-measure.*systemctl --user stop" F_ACTIVE=d2-gate-measure.timer
exp "high load" "load1 9.5" F_LOAD=9.5
exp "load 7 passes at 23:05 but not at 23:55" "" F_LOAD=7
out=$(run F_LOAD=7 F_HM=2355); echo "$out" | grep -q '^NO-GO.*load1 7 >= 6' && ok "load limit 6 at 23:55" || bad "load 23:55: $out"
exp "owner game" "found:" F_OWNER=1
exp "play container" "running: d2play" F_PLAY=1
exp "leftover agent" "alive: andyrecert" F_AGENT=1
exp "low disk" "GB free" F_FREE=1000
exp "bad config hash" "effcfg" F_CFG=deadbeef0000
exp "pin --dry fails" "pin --dry" F_PINRC=1
exp "soak ends too late" "start 00:00 / end" F_SOAKEND=09:00
exp "bad drain seed" "drain --dry" F_SEED3=6120
exp "missing roamloop" "roamloop" PC_ROAMLOOP=0000000
exp "wrong engine pin" "engine pin" PC_PIN=aaaaaaaa
mkdir -p "$T/andy/night-2026-12-12"; touch "$T/andy/night-2026-12-12/x"
exp "stale run folder" "present" F_ACTIVE=
rm -rf "$T/andy"
echo old > "$T/cache/night-engine-commit.txt"
exp "stale pin after 23:30" "pin current" F_HM=2340
out=$(run F_HM=2305); echo "$out" | grep -q '^WARN.*PIN DUE' && ok "stale pin before 23:30 is PIN DUE" || bad "pin due: $out"
printf '#!/bin/sh\necho nothing\n' > "$T/morning.sh"
exp "morning message missing" "morning.sh" F_ACTIVE=
echo "$T" >/dev/null
PCARGS=--json out=$(run F_ACTIVE=); echo "$out" | grep -q '^\[{"id":1,"status":' && ok "--json" || bad "json: $out"
PCARGS=--quiet out=$(run F_ACTIVE= F_LOAD=9.5); echo "$out" | grep -qv '^GO' && ! echo "$out" | grep -q '^GO ' && ok "--quiet hides GO rows" || bad "quiet: $out"
[ "$fails" = 0 ] && echo "night-precheck_test: all ok" || { echo "night-precheck_test: $fails failed"; exit 1; }
