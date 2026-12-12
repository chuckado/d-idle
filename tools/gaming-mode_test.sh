#!/usr/bin/env bash
# Offline test of tools/gaming-mode: flag lifecycle, drop-in text, and the ExecCondition guard against a fake flag. Touches nothing real.
set -u
here=$(cd "$(dirname "$0")" && pwd); G=$here/gaming-mode
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
fails=0; ok() { echo "ok   $1"; }; bad() { echo "FAIL $1"; fails=$((fails+1)); }
export D2_GAMING_FLAG=$T/flag
"$G" status | grep -q 'gaming mode: off' && ok "off at start" || bad "start state"
"$G" on | grep -q 'gaming mode ON' && [ -e "$T/flag" ] && ok "on creates the flag" || bad "on"
"$G" status | grep -q 'gaming mode: ON since' && "$G" status | grep -q 'd2-autodeploy' && ok "status lists the quieted units" || bad "status"
"$G" status | grep -q 'watchdog.*not' && ok "status says watchdogs are not quieted" || bad "status watchdog line"
out=$("$G" dropins); echo "$out" | grep -c "ExecCondition=/bin/sh -c '! test -e $T/flag'" | grep -q '^7$' && ok "dry-run: 7 drop-ins, one condition each" || bad "dropins dry run: $out"
echo "$out" | grep -q 'watchdog' && bad "a watchdog is listed" || ok "no watchdog in the drop-ins"
"$G" dropins "$T/u" >/dev/null && [ "$(ls "$T/u" | wc -l)" = 7 ] && grep -q "test -e $T/flag" "$T/u/d2-autodeploy.service.d/10-gaming-mode.conf" && ok "dropins DIR writes 7 files" || bad "dropins write"
# the guard as systemd runs it: exit 1 (skip) while the flag exists, 0 once removed
cond=$(sed -n "s/^ExecCondition=//p" "$T/u/d2-autodeploy.service.d/10-gaming-mode.conf")
eval "$cond"; [ $? = 1 ] && ok "guard skips (exit 1) while the flag exists" || bad "guard with flag"
"$G" off >/dev/null; [ ! -e "$T/flag" ] && ok "off removes the flag" || bad "off"
eval "$cond"; [ $? = 0 ] && ok "guard runs (exit 0) without the flag" || bad "guard without flag"
# default flag path uses %t in the units
unset D2_GAMING_FLAG; "$G" dropins | grep -q "test -e %t/d2-gaming-mode" && ok "default drop-in uses %t" || bad "default %t"
if command -v systemd-analyze >/dev/null 2>&1; then
	printf '[Service]\nType=oneshot\nExecStart=/bin/true\n' > "$T/x.service"; d=$T/vu; mkdir -p "$d"; cp "$T/x.service" "$d/d2-x.service"
	"$G" dropins "$T/vu" >/dev/null; mkdir -p "$d/d2-x.service.d"; cp "$T/vu/d2-autodeploy.service.d/10-gaming-mode.conf" "$d/d2-x.service.d/"
	out=$(systemd-analyze --user verify "$d/d2-x.service" 2>&1); echo "$out" | grep -qi 'ExecCondition\|error' && bad "systemd-analyze: $out" || ok "systemd-analyze verify accepts the drop-in"
fi
[ "$fails" = 0 ] && echo "all ok" || { echo "$fails failed"; exit 1; }
