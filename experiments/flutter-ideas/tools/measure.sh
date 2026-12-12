#!/bin/bash
# Runs on the lab Mac. usage: measure.sh SCENARIO...   Each: real window via `open -n`, 25 s warm-up, then 30 s of sampling:
# RSS (ps, MB), CPU (ps cputime delta, % of one core), top's CPU of WindowServer (5 s sample), and the app's own FRAMES lines (build+raster p50/p95/over 16.7 ms).
# Starts and stops only its own app by pid. The Mac is shared: the load line is printed so a noisy run can be told.
set -u
cd "$(dirname "$0")/.." || exit 2
app=$PWD/build/macos/Build/Products/Release/didle_ui.app
mkdir -p run
secs() { awk -F'[:.]' '{ if (NF==3) print $1*60+$2+$3/100; else print $1*3600+$2*60+$3+$4/100 }'; }
for sc in "$@"; do
  case $sc in
    inv)          envs="START=inventory" ;;
    inv-hover)    envs="START=inventory HOVER=rin" ;;
    inv-active)   envs="START=inventory HOVER=rin ACTIVE=1" ;;
    map-active)   envs="START=map ACTIVE=1" ;;
    map-large-active) envs="START=map-large ACTIVE=1" ;;
    map)          envs="START=map" ;;
    map-auto)     envs="START=map AUTO=1" ;;
    map-large)    envs="START=map-large" ;;
    map-large-auto) envs="START=map-large AUTO=1" ;;
    feed30)       envs="START=feed FEED_FPS=30" ;;
    feed10)       envs="START=feed FEED_FPS=10" ;;
    feed30-nodecode) envs="START=feed FEED_FPS=30 FEED_DECODE=0" ;;
    idle-col)     envs="START=idle" ;;
    idle-exp30)   envs="START=idle-expanded FEED_FPS=30" ;;
    idle-exp30-full) envs="START=idle-expanded FEED_FPS=30 DECODE_W=800" ;;
    idle-exp10)   envs="START=idle-expanded FEED_FPS=10" ;;
    idle-exp5)    envs="START=idle-expanded FEED_FPS=5" ;;
    none) ws=$(top -l 2 -s 5 -n 15 -stats command,cpu 2>/dev/null | awk '/^WindowServer/ {v=$2} END {print v}'); echo "none (no app): windowserver=${ws}% load=$(sysctl -n vm.loadavg | tr -d '{}')"; continue ;;
    *) echo "unknown $sc"; continue ;;
  esac
  args=(--env D2_API=http://127.0.0.1:18962 --env STATS=1)
  for kv in $envs; do args+=(--env "$kv"); done
  : > run/m-$sc.out
  open -n --stdout "$PWD/run/m-$sc.out" --stderr "$PWD/run/m-$sc.out" "${args[@]}" "$app"
  sleep 2; pid=$(pgrep -f "$app/Contents/MacOS/didle_ui" | head -1)
  osascript -e 'tell application "didle_ui" to activate' >/dev/null 2>&1
  sleep 23
  t0=$(ps -o time= -p "$pid" | secs)
  ws=$(top -l 2 -s 5 -n 15 -stats command,cpu 2>/dev/null | awk '/^WindowServer/ {v=$2} END {print v}')
  sleep 25
  t1=$(ps -o time= -p "$pid" | secs); rss=$(ps -o rss= -p "$pid")
  echo "$sc: rss=$((rss/1024))MB cpu=$(awk -v a="$t0" -v b="$t1" 'BEGIN{printf "%.2f", (b-a)/30*100}')% windowserver=${ws}% load=$(sysctl -n vm.loadavg | tr -d '{}')"
  grep FRAMES "run/m-$sc.out" | tail -4
  kill "$pid" 2>/dev/null; sleep 2
done
