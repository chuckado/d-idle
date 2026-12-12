#!/bin/bash
# Runs on the lab Mac. usage: run.sh NAME SECS [K=V ...]   Starts the release app as a real window (open -n, env K=V, stdout to run/NAME.out),
# brings it to the front, waits SECS, then stops only that app (by pid). Needs the proxy on 18962 (tools/proxy.dart).
set -u
cd "$(dirname "$0")/.." || exit 2
name=$1 secs=$2; shift 2
app=$PWD/build/macos/Build/Products/Release/didle_ui.app
mkdir -p run; : > run/$name.out
args=(--env D2_API=${D2_API:-http://127.0.0.1:18962})
for kv in "$@"; do args+=(--env "$kv"); done
open -n --stdout "$PWD/run/$name.out" --stderr "$PWD/run/$name.out" "${args[@]}" "$app"
sleep 2
pid=$(pgrep -f "$app/Contents/MacOS/didle_ui" | head -1)
echo "pid $pid" >> run/$name.out
osascript -e 'tell application "didle_ui" to activate' >/dev/null 2>&1
sleep "$secs"
[ -n "$pid" ] && kill "$pid" 2>/dev/null
sleep 1
cat run/$name.out
