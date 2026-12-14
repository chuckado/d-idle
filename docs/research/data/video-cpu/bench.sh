#!/bin/bash
# bench.sh LABEL focus|unfocus [SECS] [APP]: app against the MJPEG harness, ps %cpu,rss every 2 s
R=$HOME/maclab/uivideocpu; L=$1; MODE=$2; SECS=${3:-120}; APP=${4:-$R/ui/build/macos/Build/Products/Release/didle_ui.app}
cd $R; mkdir -p run
if ! curl -s 127.0.0.1:18942/api/config >/dev/null; then
  (perl -e 'alarm 3000; exec @ARGV' bin/uishots serve --addr 127.0.0.1:18941 >run/fake.log 2>&1 & echo $! >run/fake.pid)
  sleep 1
  (perl -e 'alarm 3000; exec @ARGV' python3 mjpeg_server.py http://127.0.0.1:18941 18942 frames >run/srv.log 2>&1 & echo $! >run/srv.pid)
  sleep 2
fi
umask 077; echo bench >run/token
open -n --env DIDLE_UI_ADDR=http://127.0.0.1:18942 --env DIDLE_UI_TOKEN_FILE=$R/run/token --env DIDLE_INITIAL_SECTION=live -a $APP
sleep 3; PID=$(pgrep -n didle_ui); echo "pid $PID"
if [ $MODE = focus ]; then osascript -e 'tell application "didle_ui" to activate' 2>&1; else osascript -e 'tell application "Finder" to activate' 2>&1; fi
sleep 20
FRONT=$(osascript -e 'tell application "System Events" to get name of first process whose frontmost is true' 2>&1); echo "front: $FRONT"
ct() { ps -o time= -p $PID | awk -F'[:.]' '{print $1*60+$2+$3/100}'; }
C0=$(ct); T0=$(date +%s); n=$((SECS/2)); : >run/$L.csv
for i in $(seq $n); do ps -o %cpu=,rss= -p $PID >>run/$L.csv; sleep 2; done
awk -v l=$L '{c+=$1; if($2>m)m=$2; r+=$2} END{printf "%s: n=%d mean_cpu=%.1f%% mean_rss=%.0fMB max_rss=%.0fMB\n", l, NR, c/NR, r/NR/1024, m/1024}' run/$L.csv
C1=$(ct); T1=$(date +%s); echo "$L CPUTIME delta: $(echo "$C0 $C1 $T0 $T1" | awk '{printf "%.1f%% of one core over %ds", ($2-$1)/($4-$3)*100, $4-$3}')"
[ -n "${SAMPLE:-}" ] && sample $PID 5 -file run/$L.sample.txt >/dev/null 2>&1
kill $PID
