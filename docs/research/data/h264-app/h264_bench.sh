#!/bin/bash
# h264_bench.sh LABEL focus|unfocus MODE [SECS=120]: runs ON the lab Mac. The release app against h264_server.py in MODE
# (h264|mjpeg|refuse|hang); ps %cpu and rss of the app every 2 s, cputime delta, and the CPU of the VideoToolbox XPC helpers.
# Needs $R/bin/uishots, $R/frames (JPEGs), $R/h264_server.py and, for MODE h264, the reverse tunnel to the encoder on 127.0.0.1:$H264PORT.
R=$HOME/maclab/uih264app; L=$1; SC=$2; MODE=$3; SECS=${4:-120}; H264PORT=${H264PORT:-18950}
APP=${APP:-$R/ui/build/macos/Build/Products/Release/didle_ui.app}
cd $R; mkdir -p run
for f in run/srv.pid run/fake.pid; do [ -f $f ] && kill $(cat $f) 2>/dev/null; rm -f $f; done
sleep 1
(perl -e 'alarm 3000; exec @ARGV' bin/uishots serve --addr 127.0.0.1:18941 >run/fake.log 2>&1 & echo $! >run/fake.pid); sleep 1
(perl -e 'alarm 3000; exec @ARGV' python3 h264_server.py http://127.0.0.1:18941 18942 frames 127.0.0.1:$H264PORT $MODE bench >run/srv.log 2>&1 & echo $! >run/srv.pid); sleep 2
umask 077; echo bench >run/token
open -n --env DIDLE_UI_ADDR=http://127.0.0.1:18942 --env DIDLE_UI_TOKEN_FILE=$R/run/token --env DIDLE_INITIAL_SECTION=live -a $APP
sleep 3; PID=$(pgrep -n didle_ui); echo "pid $PID"
if [ $SC = focus ]; then osascript -e 'tell application "System Events" to set frontmost of (first process whose unix id is '$PID') to true' 2>&1; else osascript -e 'tell application "Finder" to activate' 2>&1; fi
sleep 20
echo "front: $(osascript -e 'tell application "System Events" to get name of first process whose frontmost is true' 2>&1)"
echo "server saw: $(grep -c 'GET /stream.h264' run/srv.log) h264 requests, $(grep -c 'GET /stream?' run/srv.log) mjpeg requests"
ct() { ps -o time= -p $1 | awk -F'[:.]' '{print $1*60+$2+$3/100}'; }
vt() { for p in $(pgrep -f VTDecoderXPCService); do ct $p; done | awk '{s+=$1} END{print s+0}'; }
C0=$(ct $PID); V0=$(vt); T0=$(date +%s); n=$((SECS/2)); : >run/$L.csv
for i in $(seq $n); do ps -o %cpu=,rss= -p $PID >>run/$L.csv; sleep 2; done
awk -v l=$L '{c+=$1; if($2>m)m=$2; r+=$2} END{printf "%s: n=%d mean_cpu=%.1f%% mean_rss=%.0fMB max_rss=%.0fMB\n", l, NR, c/NR, r/NR/1024, m/1024}' run/$L.csv
C1=$(ct $PID); V1=$(vt); T1=$(date +%s)
echo "$L CPUTIME delta: $(echo "$C0 $C1 $T0 $T1" | awk '{printf "%.1f%% of one core over %ds", ($2-$1)/($4-$3)*100, $4-$3}'); VT helper: $(echo "$V0 $V1 $T0 $T1" | awk '{printf "%.1f%%", ($2-$1)/($4-$3)*100}')"
echo "server log paths: $(awk '{print $1" "$2}' run/srv.log | sed 's/\?.*/?.../' | sort | uniq -c | sort -rn | head -6 | tr '\n' ';')"
kill $PID; sleep 1; for f in run/srv.pid run/fake.pid; do [ -f $f ] && kill $(cat $f) 2>/dev/null; rm -f $f; done
