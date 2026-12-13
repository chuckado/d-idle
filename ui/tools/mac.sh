#!/bin/bash
# Lab Mac driver for ui/ (GUI work only on the lab Mac, never any other desktop). Needs ~/.config/d2lab/labmac.env (MACLAB_M4_SSH).
#   SHOT_SECTION=quests / MEASURE_SECTION=quests (shot, measure) open that section first (DIDLE_INITIAL_SECTION).
#   mac.sh sync | pub | check | build | fake-start | fake-stop | shot OUT.png | measure | pull-shot FILE DEST
# check = pub get --enforce-lockfile, dart format, analyze, test. The Flutter SDK is the shared one under ~/maclab/flutterspike/flutter.
# Fake data: the repo's fixture viewer (go run ./tools/uishots serve), cross-built for darwin/arm64 into $UI_FAKE_BIN, behind ssproxy.py (SSE).
set -eu
. "${LABMAC_ENV:-$HOME/.config/d2lab/labmac.env}" 2>/dev/null || true
: "${MACLAB_M4_SSH:?set MACLAB_M4_SSH}"
here=$(cd "$(dirname "$0")/.." && pwd)
# Several UI agents share the Mac: UI_MAC_DIR (a private dir under ~, needs its own bin/uishots) and UI_FAKE_PORT (viewer; the SSE proxy takes +1)
# keep their syncs, apps and ports apart. Defaults are the shared dir and 18941.
R=${UI_MAC_DIR:-maclab/flutterslice1}
FP=${UI_FAKE_PORT:-18941}
PP=$((FP + 1))
M() { ssh -o BatchMode=yes "$MACLAB_M4_SSH" "export PATH=\$HOME/maclab/flutterspike/flutter/bin:\$PATH CI=1; $*"; }
APP='build/macos/Build/Products/Release/didle_ui.app'
case ${1:-} in
sync) ssh -o BatchMode=yes "$MACLAB_M4_SSH" "mkdir -p $R/ui $R/bin"; rsync -a --delete --exclude build --exclude .dart_tool --exclude run --exclude ephemeral "$here"/ "$MACLAB_M4_SSH":$R/ui/
	# the fixture viewer reads the handler goldens by relative path from $R (an absent file is a 404: Orders showed "unavailable")
	ssh -o BatchMode=yes "$MACLAB_M4_SSH" "mkdir -p $R/internal/watch"; rsync -a --delete "$here"/../internal/watch/testdata/ "$MACLAB_M4_SSH":$R/internal/watch/testdata/ ;;
pub) M "cd $R/ui && df -h / | tail -1 && flutter --version | head -1 && flutter pub get" ;;
check) M "cd $R/ui && flutter pub get --enforce-lockfile && dart format --set-exit-if-changed . && flutter analyze && flutter test" ;;
build) M "cd $R/ui && flutter build macos --release 2>&1 | tail -3" ;;
fake-start) # TTL 40 min each; pid files under $R/run
	M "mkdir -p $R/run && cd $R && (perl -e 'alarm 2400; exec @ARGV' bin/uishots serve --addr 127.0.0.1:$FP >run/fake.log 2>&1 & echo \$! >run/fake.pid) && sleep 1 && (perl -e 'alarm 2400; exec @ARGV' python3 ui/tools/ssproxy.py http://127.0.0.1:$FP $PP 5 >run/proxy.log 2>&1 & echo \$! >run/proxy.pid) && sleep 1 && curl -s 127.0.0.1:$PP/api/config" ;;
fake-stop) M "cd $R && for f in run/proxy.pid run/fake.pid; do [ -f \$f ] && kill \$(cat \$f) 2>/dev/null; rm -f \$f; done; true" ;;
shot) M "cd $R/ui && mkdir -p run && DIDLE_INITIAL_SECTION=${SHOT_SECTION:-live} SHOT_OUT=\$PWD/run/${2:-shot.png} DIDLE_UI_ADDR=http://127.0.0.1:$PP perl -e 'alarm 30; exec @ARGV' $APP/Contents/MacOS/didle_ui" ;;
pull-shot) scp -q "$MACLAB_M4_SSH:$R/ui/run/${2:?file}" "${3:?dest}" ;;
measure) M "cd $R/ui && MEASURE_SECTION=${MEASURE_SECTION:-live} python3 tools/measure.py $APP http://127.0.0.1:$PP ${SETTLE:-60} ${WINDOW:-30}" ;;
*) echo "usage: $0 sync|pub|check|build|fake-start|fake-stop|shot|pull-shot|measure" >&2; exit 2 ;;
esac
