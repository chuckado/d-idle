#!/usr/bin/env bash
# Tests for tools/night.sh with fake date, load, nproc and labrun. No network, no game, nothing started.
set -u
here=$(cd "$(dirname "$0")" && pwd); N=$here/night.sh
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
fails=0
ok() { echo "ok   $1"; }
bad() { echo "FAIL $1"; fails=$((fails+1)); }
cat > "$T/date" <<'F'
#!/bin/sh
case "$*" in *%H%M*) echo "${FAKE_HM:-2200}" ;; *%H:%M*) echo "${FAKE_HM:-2200}" ;; *) /bin/date "$@" ;; esac
F
printf '#!/bin/sh\necho "fake labrun $*"\n' > "$T/labrun"; printf '#!/bin/sh\necho 4\n' > "$T/nproc"
chmod +x "$T/date" "$T/labrun" "$T/nproc"
# a repo with an origin whose main may or may not carry macsoakfix
mk() { # $1 name $2 yes|no
	git init -q --bare "$T/$1.git"; git clone -q "$T/$1.git" "$T/$1" 2>/dev/null
	mkdir -p "$T/$1/tools"; if [ "$2" = yes ]; then echo 'aborted=""; lastnote=""' > "$T/$1/tools/macsoak.sh"; else echo 'x=1' > "$T/$1/tools/macsoak.sh"; fi
	git -C "$T/$1" add -A; git -C "$T/$1" -c user.name=t -c user.email=t@t commit -qm c
	git -C "$T/$1" push -q origin HEAD:main 2>/dev/null; git -C "$T/$1" fetch -q origin
}
mk good yes; mk bad no
echo 0.1 0.1 0.1 1/1 1 > "$T/low"; echo 40.0 1 1 1/1 1 > "$T/high"
run() { NIGHT_DATE=$T/date NIGHT_NPROC=$T/nproc NIGHT_LABRUN=$T/labrun NIGHT_CACHE=$T/cache NIGHT_SOAK_DIR=$T/soak NIGHT_LABFORK=$T/fork \
	NIGHT_BASE=HEAD NIGHT_EFFCFG="echo d7bdc011c09b" "$N" "$@" 2>&1; }

out=$(NIGHT_LOADAVG=$T/low NIGHT_WT=$T/good run pin --dry); rc=$?
[ $rc = 0 ] && echo "$out" | grep -q 'macsoakfix on origin/main' && echo "$out" | grep -q 'would run' && [ ! -e "$T/cache/night-engine-commit.txt" ] && ok "pin --dry prints and writes nothing" || bad "pin --dry: $out"
out=$(NIGHT_LOADAVG=$T/low NIGHT_WT=$T/bad run pin --dry); rc=$?
[ $rc != 0 ] && echo "$out" | grep -q 'macsoakfix is not on origin/main' && ok "pin refuses without macsoakfix" || bad "pin no-fix: $out"
out=$(NIGHT_LOADAVG=$T/high NIGHT_WT=$T/good run pin --dry); rc=$?
[ $rc != 0 ] && echo "$out" | grep -q 'load1/core above' && ok "pin refuses on high load" || bad "pin load: $out"
out=$(NIGHT_LOADAVG=$T/high NIGHT_WT=$T/good run pin --dry --force); rc=$?
[ $rc = 0 ] && ok "pin --force overrides load" || bad "pin force: $out"
out=$(NIGHT_LOADAVG=$T/low NIGHT_WT=$T/good run pin); rc=$?
[ $rc = 0 ] && [ -s "$T/cache/night-engine-commit.txt" ] && ok "pin records the engine commit" || bad "pin real: $out"

mkdir -p "$T/fork/bin"; touch "$T/fork/bin/d2d.line20261209-e882f88b-linuxbuild"; ln -s d2d.old "$T/fork/bin/d2d.current"
out=$(NIGHT_LOADAVG=$T/low run flip --dry)
echo "$out" | grep -q 'rollback: ln -sfn d2d.old' && [ "$(readlink "$T/fork/bin/d2d.current")" = d2d.old ] && ok "flip --dry changes nothing, prints rollback" || bad "flip dry: $out"
out=$(NIGHT_LOADAVG=$T/high run flip --go); rc=$?
[ $rc != 0 ] && [ "$(readlink "$T/fork/bin/d2d.current")" = d2d.old ] && ok "flip refuses on load" || bad "flip load: $out"
out=$(NIGHT_LOADAVG=$T/low run flip --go)
[ "$(readlink "$T/fork/bin/d2d.current")" = d2d.line20261209-e882f88b-linuxbuild ] && ok "flip --go switches" || bad "flip go: $out"

out=$(NIGHT_LOADAVG=$T/low FAKE_HM=0030 run drain --dry); rc=$?
[ $rc != 0 ] && echo "$out" | grep -q 'after 00:20 EST' && ok "drain refuses after 00:20" || bad "drain late: $out"
out=$(NIGHT_LOADAVG=$T/low FAKE_HM=0600 run drain --go); rc=$?
[ $rc != 0 ] && echo "$out" | grep -q 'after 00:20 EST' && ok "drain --go refuses at 06:00" || bad "drain 0600: $out"

# soak: the repo launcher, a fake bundle (tarball with a didle that names the tag), a stale-folder refusal and the window rule
mkdir -p "$T/pk/didle-9"; printf '#!/bin/sh\necho "didle 9 bot commit abc1234"\n' > "$T/pk/didle-9/didle"; chmod +x "$T/pk/didle-9/didle"
tar -czf "$T/b.tar.gz" -C "$T/pk" didle-9; sha=$(sha256sum "$T/b.tar.gz" | cut -d' ' -f1)
soak() { NIGHT_ID=2026-12-12 NIGHT_WT=$T/good NIGHT_SOAK_BUNDLE=$T/b.tar.gz NIGHT_SOAK_SHA=$sha NIGHT_SOAK_TAG=abc1234 NIGHT_SOAK_CFG=c NIGHT_SOAK_GAME_SRC=$T/g \
	NIGHT_STATE=$T/state.env NIGHT_LOADAVG=$T/low run soak "$@"; }
out=$(SOAK_HOURS=1 START_AT=00:00 soak --dry); rc=$?
[ $rc = 0 ] && echo "$out" | grep -q 'run night-2026-12-12 in .*/soak/run-night-2026-12-12; start .* EST, end .* EST' && [ ! -e "$T/soak/run-night-2026-12-12" ] && [ ! -e "$T/state.env" ] && ok "soak --dry prints start/end, creates nothing" || bad "soak dry: $out"
out=$(SOAK_HOURS=8 START_AT=03:00 soak --dry); rc=$?
[ $rc != 0 ] && echo "$out" | grep -q 'ends after the window end' && ok "soak refuses an 8 h run that ends after 08:30" || bad "soak window: $out"
mkdir -p "$T/soak/run-night-2026-12-12/out"; echo x > "$T/soak/run-night-2026-12-12/out/samples.log"
out=$(SOAK_HOURS=1 soak --dry); rc=$?
[ $rc != 0 ] && echo "$out" | grep -q 'not empty.*mv ' && [ -s "$T/soak/run-night-2026-12-12/out/samples.log" ] && ok "soak refuses a stale run folder, prints the mv, moves nothing" || bad "soak stale: $out"
out=$(NIGHT_ID=2026-12-12 NIGHT_WT=$T/good NIGHT_SOAK_BUNDLE=$T/none NIGHT_LOADAVG=$T/low run soak --dry); rc=$?
[ $rc != 0 ] && echo "$out" | grep -q 'bundle .* does not exist' && ok "soak refuses a missing bundle" || bad "soak bundle: $out"
grep -q 'NIGHT_WT:=$HOME/code/d2lod-wt/nightrun' "$N" && ok "night worktree defaults to nightrun" || bad "default worktree"
mkdir -p "$T/andy/night-2026-12-12/level.x-6110"; echo 'rc 0' > "$T/andy/night-2026-12-12/level.x-6110/RUN.txt"
out=$(NIGHT_ID=2026-12-12 NIGHT_ANDY_BASE=$T/andy NIGHT_LOADAVG=$T/low FAKE_HM=2300 run drain --dry); rc=$?
[ $rc != 0 ] && echo "$out" | grep -q 'already holds runs.*mv ' && [ -f "$T/andy/night-2026-12-12/level.x-6110/RUN.txt" ] && ok "drain refuses stale seeds, prints the mv, moves nothing" || bad "drain stale: $out"

out=$(NIGHT_LOADAVG=$T/low FAKE_HM=2315 MAC_LABRUN_HOST=mac run status | grep '^night: next'); echo "$out" | grep -q 'flip at 23:30' && ok "status next step by clock" || bad "status: $out"
out=$(PT_FORCE_FALLBACK=1 NIGHT_NPROC=$T/nproc NIGHT_LOADAVG=$T/low NIGHT_LABRUN=$T/labrun NIGHT_CACHE=$T/cache NIGHT_SOAK_DIR=$T/soak NIGHT_LABFORK=$T/fork NIGHT_BASE=HEAD NIGHT_EFFCFG="echo d7bdc011c09b" "$N" status 2>&1)
echo "$out" | grep -qE '^night: EST [0-9]{4}-[0-9]{2}-[0-9]{2} [0-9]{2}:[0-9]{2}$' && ok "default date helper (fallback path) prints the EST clock" || bad "fallback date: $out"
# tree-for-the-label line and the Paladin class filter after 00:20 (fake worktree good: clean, HEAD on origin/main)
out=$(NIGHT_WT=$T/good NIGHT_ID=2026-12-13 NIGHT_ANDY_BASE=$T/andy NIGHT_LOADAVG=$T/low FAKE_HM=2330 run drain --dry)
echo "$out" | grep -q 'night: tree: clean, HEAD .* ancestor of origin/main' && ok "drain --dry: tree line clean" || bad "tree clean: $out"
echo dirty > "$T/good/junk.txt"
out=$(NIGHT_WT=$T/good NIGHT_ID=2026-12-13 NIGHT_ANDY_BASE=$T/andy NIGHT_LOADAVG=$T/low FAKE_HM=2330 run drain --dry)
echo "$out" | grep -q 'NO-GO tree: 1 uncommitted' && ok "drain --dry: dirty tree NO-GO" || bad "tree dirty: $out"
rm -f "$T/good/junk.txt"
out=$(ANDY_CLASS=paladin NIGHT_WT=$T/good NIGHT_ID=2026-12-13 NIGHT_ANDY_BASE=$T/andy NIGHT_LOADAVG=$T/low FAKE_HM=0100 run drain --dry)
echo "$out" | grep -q 'after 00:20' && bad "paladin after 00:20 must not hit the Sorceress rule: $out" || ok "ANDY_CLASS=paladin skips the 00:20 Sorceress rule"
# a registered andyrecert (own registry) refuses a second drain; an unrelated registered name does not
export D2D_PROCS_DIR=$T/procs
"$here/agentrun.sh" decoyname --ttl 60 -- sleep 30 & sleep 1
out=$(NIGHT_ID=2026-12-14 NIGHT_ANDY_BASE=$T/andy NIGHT_LOADAVG=$T/low FAKE_HM=2330 run drain --dry); echo "$out" | grep -q 'already registered' && bad "unrelated agent blocks drain: $out" || ok "drain ignores an unrelated registered agent"
"$here/agentrun.sh" andyrecert --ttl 60 -- sleep 30 & sleep 1
out=$(NIGHT_ID=2026-12-14 NIGHT_ANDY_BASE=$T/andy NIGHT_LOADAVG=$T/low FAKE_HM=2330 run drain --go); rc=$?
[ $rc != 0 ] && echo "$out" | grep -q 'andyrecert is already registered' && ok "second drain --go refuses while andyrecert is registered" || bad "double drain: $out"
"$here/agentreap.sh" andyrecert >/dev/null; "$here/agentreap.sh" decoyname >/dev/null; wait
unset D2D_PROCS_DIR
# tables pre-warm: drain --go runs NIGHT_WARM_CMD once BEFORE the drain command starts, and refuses when stamp.json is not valid JSON
export D2D_PROCS_DIR=$T/procs2 D2_TABLES_DIR=$T/tables
tom=$(TZ=America/New_York date -d tomorrow +%F)
printf '#!/bin/sh\necho "warm $(date +%%s%%N)" >> "%s/order"\nmkdir -p "%s"\nprintf "%%s" "${FAKE_STAMP:-{\\"schema\\":1}}" > "%s/stamp.json"\n' "$T" "$D2_TABLES_DIR" "$D2_TABLES_DIR" > "$T/warm"
printf '#!/bin/sh\nif [ -s "%s/stamp.json" ]; then echo "drain saw-stamp" >> "%s/order"; else echo "drain NO-stamp" >> "%s/order"; fi\nsleep 6\n' "$D2_TABLES_DIR" "$T" "$T" > "$T/drain"
chmod +x "$T/warm" "$T/drain"
dr() { NIGHT_ID=$tom NIGHT_WT=$T/good NIGHT_ANDY_BASE=$T/andy2 NIGHT_STATE=$T/state2.env NIGHT_LOADAVG=$T/low FAKE_HM=2330 NIGHT_DETACH_WAIT=2 NIGHT_WARM_CMD=${WARMC:-$T/warm} NIGHT_DRAIN_CMD=$T/drain run drain "$@"; }
rm -f "$T/order"; out=$(dr --go); rc=$?; sleep 1
[ $rc = 0 ] && [ "$(sed -n 1p "$T/order")" != "" ] && sed -n 1p "$T/order" | grep -q '^warm' && sed -n 2p "$T/order" | grep -q 'drain saw-stamp' && ok "pre-warm runs first, the drain starts only after the stamp exists" || bad "order ($rc): $(cat "$T/order" 2>&1) $out"
"$here/agentreap.sh" andyrecert >/dev/null; wait
rm -rf "$T/andy2" "$T/order" "$D2_TABLES_DIR"; out=$(FAKE_STAMP='{broken' dr --go); rc=$?
[ $rc != 0 ] && echo "$out" | grep -q 'not valid JSON' && ! grep -q '^drain' "$T/order" && ok "invalid stamp.json refuses before any slot starts" || bad "bad stamp ($rc): $out $(cat "$T/order" 2>&1)"
rm -rf "$T/andy2" "$T/order" "$D2_TABLES_DIR"; out=$(ANDY_PREWARM=0 dr --go); rc=$?; sleep 1
[ $rc = 0 ] && ! grep -q '^warm' "$T/order" && grep -q 'drain NO-stamp' "$T/order" && ok "ANDY_PREWARM=0 skips the warm step" || bad "skip ($rc): $out $(cat "$T/order" 2>&1)"
"$here/agentreap.sh" andyrecert >/dev/null; wait
# a failing or hanging pre-warm warns and the drain still starts (the hang is cut at NIGHT_WARM_TIMEOUT)
rm -rf "$T/andy2" "$T/order" "$D2_TABLES_DIR"; out=$(WARMC=false dr --go); rc=$?; sleep 1
[ $rc = 0 ] && echo "$out" | grep -q 'WARN pre-warm failed' && grep -q 'drain NO-stamp' "$T/order" && ok "failed pre-warm: WARN, the drain starts" || bad "warm fail ($rc): $out $(cat "$T/order" 2>&1)"
"$here/agentreap.sh" andyrecert >/dev/null; wait
rm -rf "$T/andy2" "$T/order" "$D2_TABLES_DIR"; t0=$(date +%s); out=$(NIGHT_WARM_TIMEOUT=1 WARMC="sleep 60" dr --go); rc=$?; el=$(( $(date +%s) - t0 )); sleep 1
[ $rc = 0 ] && [ "$el" -lt 30 ] && echo "$out" | grep -q 'WARN pre-warm failed (rc 124' && grep -q 'drain NO-stamp' "$T/order" && ok "hung pre-warm cut at the limit ($el s), the drain starts" || bad "warm hang ($rc, $el s): $out $(cat "$T/order" 2>&1)"
"$here/agentreap.sh" andyrecert >/dev/null; wait
unset D2D_PROCS_DIR D2_TABLES_DIR
[ "$fails" = 0 ] && echo "night_test: all ok" || { echo "night_test: $fails failed"; exit 1; }
