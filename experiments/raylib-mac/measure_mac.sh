#!/bin/bash
# Mac measurement driver (run ON the lab Mac, from the folder that holds uishots, sse_front.py and app/): measure_mac.sh PHASE
# Phases: paint | idle | scroll | glow | all. Starts its own fixture server and SSE front on ports 28961/28962 and stops them on exit.
# Windows are the app's own (no screen capture). GPU figure: ioreg "Device Utilization %" sampled once per second (no root needed).
set -u
cd "$(dirname "$0")"
to() { perl -e 'alarm shift; exec @ARGV' -- "$@"; }
./uishots serve -addr 127.0.0.1:28961 >/tmp/rl-uis.log 2>&1 & U=$!
python3 sse_front.py --listen 127.0.0.1:28962 --upstream 127.0.0.1:28961 >/tmp/rl-sse.log 2>&1 & P=$!
trap 'kill $U $P $G 2>/dev/null' EXIT
G=
sleep 2
cd app
API=127.0.0.1:28962
gpu() { # gpu SECS LABEL: mean of Device Utilization % over SECS seconds
  local n=$1 s=0 c=0 v
  for _ in $(seq 1 $n); do v=$(ioreg -r -d 1 -c IOAccelerator | grep -o '"Device Utilization %"=[0-9]*' | head -1 | grep -o '[0-9]*$'); s=$((s+${v:-0})); c=$((c+1)); sleep 1; done
  echo "GPU $2 mean_util_pct=$(echo "scale=1; $s/$c" | bc) over ${c}s"
}
app() { # app static|hover SECS [flags]: one vault run in the background, its pid in A
  local m=$1 n=$2; shift 2
  if [ $m = hover ]; then (to 40 ./didle-raylib --api $API --view vault --hover 450,470 --idle $n "$@" | grep -E "RSS t=1|CPU") & else (to 40 ./didle-raylib --api $API --view vault --idle $n "$@" | grep -E "RSS t=1|CPU") & fi
  A=$!
}
ph=${1:-all}
if [ $ph = paint ] || [ $ph = all ]; then
  for i in 1 2 3 4 5 6; do to 30 ./didle-raylib --api $API --view live --quit-ms 400 | grep -E "FIRSTPAINT"; done
fi
if [ $ph = idle ] || [ $ph = all ]; then
  echo "== idle, live view, SSE every 2 s, event-waiting loop (60 s)"; to 90 ./didle-raylib --api $API --view live --idle 60 | grep -E "RSS|IDLE|CPU"
  echo "== idle, live view, continuous vsync loop (30 s)"; to 60 ./didle-raylib --api $API --view live --idle 30 --cont | grep -E "RSS|IDLE|CPU"
fi
if [ $ph = scroll ] || [ $ph = all ]; then
  for i in 1 2 3; do echo "== scroll run $i"; to 40 ./didle-raylib --api $API --bench scroll | grep -E "SCROLL|RSS after|WINDOW|GL "; done
fi
if [ $ph = glow ] || [ $ph = all ]; then
  echo "== vault hover (tooltip + halo), 20 s each"
  echo "-- static vault, no hover, event waiting"; app vault_static 20; gpu 20 static_novhover; wait $A
  echo "-- hover, effects on, focused"; app hover 20; gpu 20 hover_effects_on; wait $A
  echo "-- hover, effects on, focused, halo capped at 30 fps"; app hover 20 --glow-fps 30; gpu 20 hover_effects_on_30fps; wait $A
  echo "-- hover, effects off"; app hover 20 --no-effects; gpu 20 hover_effects_off; wait $A
  echo "-- hover, effects on, window unfocused (Finder activated 4 s in)"; app hover 20; sleep 4; open -a Finder; gpu 16 hover_unfocused; wait $A
fi
