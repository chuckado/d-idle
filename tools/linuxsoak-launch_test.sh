#!/usr/bin/env bash
# Tests for tools/linuxsoak-launch.sh with a fake bundle, effcfg, worktree and agentrun. Nothing real starts.
set -u
here=$(cd "$(dirname "$0")" && pwd); L=$here/linuxsoak-launch.sh
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
fails=0; ok() { echo "ok   $1"; }; bad() { echo "FAIL $1"; fails=$((fails+1)); }
mkdir -p "$T/pk/didle-9" "$T/wt/tools" "$T/g" "$T/eff" "$T/base"
git init -q "$T/eff"; git -C "$T/eff" -c user.name=t -c user.email=t@t commit -q --allow-empty -m c; tag=$(git -C "$T/eff" rev-parse --short HEAD)
printf '#!/bin/sh\necho "didle 9 bot commit '$tag'"\n' > "$T/pk/didle-9/didle"; chmod +x "$T/pk/didle-9/didle"
tar -czf "$T/b.tar.gz" -C "$T/pk" didle-9; sha=$(sha256sum "$T/b.tar.gz" | cut -d' ' -f1)
touch "$T/wt/tools/macsoak.sh" "$T/g/Game.exe"
printf '#!/bin/sh\nprintf "AGENTRUN %%s\\n" "$*"\n' > "$T/wt/tools/agentrun.sh"; chmod +x "$T/wt/tools/agentrun.sh"
printf '#!/bin/sh\necho "{\\"hash\\": \\"cfg1\\"}"\n' > "$T/effcfg"; chmod +x "$T/effcfg"
export SOAK_BASE=$T/base SOAK_BUNDLE=$T/b.tar.gz SOAK_SHA=$sha SOAK_CFG=cfg1 WT=$T/wt SOAK_GAME_SRC=$T/g SOAK_EFFCFG=$T/effcfg SOAK_EFFREPO=$T/eff SOAK_HOURS=1 HOME_FAKE=1
out=$(SOAK_RUN=r1 SOAK_TAG=$tag START_AT=now "$L" 2>&1); rc=$?
[ $rc = 0 ] && echo "$out" | grep -q "AGENTRUN linuxsoak5e --ttl 4200 -- tools/macsoak.sh --bundle $T/base/run-r1/bundle/didle-9" && ok "starts macsoak under agentrun with derived ttl" || bad "start: $out"
out=$(SOAK_RUN=r1 SOAK_TAG=$tag START_AT=now "$L" 2>&1); [ $? = 0 ] && ok "empty out/ is reusable" || bad "reuse empty: $out"
echo x > "$T/base/run-r1/out/samples.log"
out=$(SOAK_RUN=r1 SOAK_TAG=$tag START_AT=now "$L" 2>&1); rc=$?
[ $rc != 0 ] && echo "$out" | grep -q 'REFUSED: .*not empty' && ok "stale out/ refused" || bad "stale: $out"
out=$(SOAK_RUN=r2 SOAK_TAG=deadbee START_AT=now "$L" 2>&1); rc=$?
[ $rc != 0 ] && echo "$out" | grep -q 'not commit deadbee' && ok "wrong tag refused" || bad "tag: $out"
out=$(env -u SOAK_RUN SOAK_TAG=$tag "$L" 2>&1); rc=$?
[ $rc != 0 ] && echo "$out" | grep -q 'SOAK_RUN is required' && ok "no hidden defaults: run id required" || bad "need: $out"
# the start/end/window lines are identical on the GNU date and on the portable fallback (the macOS path)
a=$(SOAK_RUN=r2 SOAK_TAG=$tag SOAK_DRY=1 START_AT="2030-01-02 01:00" "$L" 2>&1); b=$(PT_FORCE_FALLBACK=1 SOAK_RUN=r2 SOAK_TAG=$tag SOAK_DRY=1 START_AT="2030-01-02 01:00" "$L" 2>&1)
[ -n "$a" ] && [ "$a" = "$b" ] && echo "$a" | grep -q 'start 2030-01-02 01:00 EST' && ok "dry plan equal on native and fallback date" || bad "dry: [$a] vs [$b]"
[ "$fails" = 0 ] && echo "launch_test: all ok" || { echo "launch_test: $fails failed"; exit 1; }
