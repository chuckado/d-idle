#!/bin/bash
# Lab Mac driver for ui/ (GUI work only on the lab Mac, never any other desktop). Needs ~/.config/d2lab/labmac.env (MACLAB_M4_SSH).
#   SHOT_SECTION=quests / MEASURE_SECTION=quests (shot, measure) open that section first (DIDLE_INITIAL_SECTION).
#   mac.sh sync | pub | check | build | locked | app | dmg | fake-start | fake-stop | shot OUT.png | measure | pull-shot FILE DEST
# locked = exit 3 when the Mac console is locked (stop and report; never work around it). app = release build, BUILD stamp, ad hoc
# inside-out sign and verify into $R/dist/d.idle-ui.app (a real identity is the owner's step, docs/ui-rc.md). dmg = app, then a .dmg
# next to it. Both refuse on a locked console. pull-dist FILE DEST copies a result back. docs/ui-rc.md has the RC checklist.
# app and dmg build with a private PUB_CACHE ($R/.pubcache-release, wiped each time) verified against pubspec.lock by verify_pubcache.py, and refuse a
# dirty or mismatched Flutter SDK (docs/ui-build.md, clean pub cache). check = pub get --enforce-lockfile, dart format, analyze, test. The Flutter SDK is the shared one under ~/maclab/flutterspike/flutter.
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
M() { ssh -o BatchMode=yes "$MACLAB_M4_SSH" "export PATH=\$HOME/maclab/flutterspike/flutter/bin:\$HOME/.gem/ruby/2.6.0/bin:\$PATH CI=1 LANG=en_US.UTF-8; $*"; }
# media_kit (H.264 video) is a CocoaPods plugin. The lab Mac has no brew and no root: install pod into the user gem dir the way the h264 prototype did
# (system Ruby 2.6 needs these pins first). A no-op once `pod` exists.
pod_setup() { M "command -v pod >/dev/null || { gem install --user-install ffi -v 1.15.5 && gem install --user-install nap -v 1.1.1 && gem install --user-install zeitwerk -v 2.6.18 && gem install --user-install i18n -v 1.14.8 && gem install --user-install cocoapods -v 1.11.3; }; command -v pod >/dev/null"; }
# Release builds (app, dmg) never use ~/.pub-cache: a private cache, wiped first, filled with pub get --enforce-lockfile, then every package is checked
# against pubspec.lock (fail closed). REL_SDK refuses a Flutter SDK that is not the pinned version or has local changes (a git checkout).
read -r -d '' REL_SDK <<'SH' || true
fail() { echo "RELEASE BUILD REFUSED: $1" >&2; exit 1; }; FL=$HOME/maclab/flutterspike/flutter; want=$(tr -d '[:space:]' <$R/ui/.flutter-version);
have=$(flutter --version --machine | sed -n 's/.*"frameworkVersion": *"\([^"]*\)".*/\1/p' | head -n 1); [ "$want" = "$have" ] || fail "Flutter $have, pinned $want";
if [ -d $FL/.git ]; then [ -z "$(git -C $FL status --porcelain)" ] || fail "Flutter SDK checkout is dirty"; fi; echo "flutter sdk $have clean"
SH
read -r -d '' REL_PUB <<'SH' || true
export PUB_CACHE=$HOME/$R/.pubcache-release; rm -rf $PUB_CACHE; mkdir -p $PUB_CACHE; cd $R/ui; l0=$(shasum -a 256 pubspec.lock); flutter pub get --enforce-lockfile;
[ "$l0" = "$(shasum -a 256 pubspec.lock)" ] || fail "pubspec.lock changed by pub get"; python3 -I ../tools/verify_pubcache.py verify --lock pubspec.lock --cache $PUB_CACHE --manifest ../pubcache-manifest.json
SH
# A token never rides on a command line (ps shows it to other local users, B7): shot takes SHOT_TOKEN_FILE, a path on the Mac (mode 0600).
[ -z "${SHOT_TOKEN:-}" ] || { echo 'SHOT_TOKEN is not supported (argv leaks it): put the token in a 0600 file on the Mac and set SHOT_TOKEN_FILE' >&2; exit 2; }
APP='build/macos/Build/Products/Release/didle_ui.app'
case ${1:-} in
sync) ssh -o BatchMode=yes "$MACLAB_M4_SSH" "mkdir -p $R/ui $R/bin"; rsync -a --delete --exclude build --exclude .dart_tool --exclude run --exclude ephemeral "$here"/ "$MACLAB_M4_SSH":$R/ui/
	# the fixture viewer reads the handler goldens by relative path from $R (an absent file is a 404: Orders showed "unavailable")
	ssh -o BatchMode=yes "$MACLAB_M4_SSH" "mkdir -p $R/internal/watch"; rsync -a --delete "$here"/../internal/watch/testdata/ "$MACLAB_M4_SSH":$R/internal/watch/testdata/ ;;
locked) M "ioreg -n Root -d1 -a | grep -A1 CGSSessionScreenIsLocked | grep -q true && { echo 'lab Mac console is LOCKED: stop and report' >&2; exit 3; }; echo 'console not locked'" ;;
app|dmg) "$0" locked; pod_setup
	ver=$(sed -n 's/^version: *\([^+ ]*\).*/\1/p' "$here/pubspec.yaml" | head -n 1)
	commit=$(git -C "$here" rev-parse HEAD 2>/dev/null || echo unknown); [ -z "$(git -C "$here" status --porcelain -- . 2>/dev/null)" ] || commit="$commit-dirty"
	date=$(git -C "$here" log -1 --format=%cI 2>/dev/null || echo unknown)
	ssh -o BatchMode=yes "$MACLAB_M4_SSH" "mkdir -p $R/tools"; rsync -a "$here"/../tools/macsign.sh "$here"/../tools/buildstamp.sh "$here"/tools/verify_pubcache.py "$MACLAB_M4_SSH":$R/tools/
	M "R=$R; set -e; $REL_SDK; $REL_PUB && flutter build macos --release 2>&1 | tail -3 && [ \"\$l0\" = \"\$(shasum -a 256 pubspec.lock)\" ] && rm -rf ../dist && mkdir -p ../dist && cp ../pubcache-manifest.json ../dist/ && ditto $APP ../dist/d.idle-ui.app && ../tools/macsign.sh --stamp-ui --version $ver --commit $commit --date $date ../dist/d.idle-ui.app && env -u CI -u GITHUB_ACTIONS ../tools/macsign.sh --adhoc-test --app ../dist/d.idle-ui.app && cat ../dist/d.idle-ui.app/Contents/Resources/BUILD"
	if [ "$1" = dmg ]; then M "cd $R/dist && rm -f d.idle-ui-$ver.dmg && hdiutil create -quiet -volname 'd.idle window' -srcfolder d.idle-ui.app -ov -format UDZO d.idle-ui-$ver.dmg && shasum -a 256 d.idle-ui-$ver.dmg && ls -l d.idle-ui-$ver.dmg"; fi ;;
pull-dist) scp -q "$MACLAB_M4_SSH:$R/dist/${2:?file}" "${3:?dest}" ;;
pub) pod_setup; M "cd $R/ui && df -h / | tail -1 && flutter --version | head -1 && flutter pub get" ;;
check) pod_setup; M "cd $R/ui && flutter pub get --enforce-lockfile && dart format --set-exit-if-changed . && flutter analyze && flutter test" ;;
build) pod_setup; M "cd $R/ui && flutter build macos --release 2>&1 | tail -3" ;;
fake-start) # TTL 40 min each; pid files under $R/run
	M "mkdir -p $R/run && cd $R && (perl -e 'alarm 2400; exec @ARGV' bin/uishots serve --addr 127.0.0.1:$FP >run/fake.log 2>&1 & echo \$! >run/fake.pid) && sleep 1 && (perl -e 'alarm 2400; exec @ARGV' python3 ui/tools/ssproxy.py http://127.0.0.1:$FP $PP 5 >run/proxy.log 2>&1 & echo \$! >run/proxy.pid) && sleep 1 && curl -s 127.0.0.1:$PP/api/config" ;;
fake-stop) M "cd $R && for f in run/proxy.pid run/fake.pid; do [ -f \$f ] && kill \$(cat \$f) 2>/dev/null; rm -f \$f; done; true" ;;
shot) M "cd $R/ui && mkdir -p run && DIDLE_INITIAL_SECTION=${SHOT_SECTION:-live} ${D2_SIZE:+D2_SIZE=$D2_SIZE} ${D2_FULLSCREEN:+D2_FULLSCREEN=$D2_FULLSCREEN} ${SHOT_DELAY_MS:+SHOT_DELAY_MS=$SHOT_DELAY_MS} ${SHOT_FORCE_MS:+SHOT_FORCE_MS=$SHOT_FORCE_MS} ${SHOT_TOKEN_FILE:+DIDLE_UI_TOKEN_FILE=$SHOT_TOKEN_FILE} SHOT_OUT=\$PWD/run/${2:-shot.png} DIDLE_UI_ADDR=${SHOT_ADDR:-http://127.0.0.1:$PP} perl -e 'alarm 30; exec @ARGV' $APP/Contents/MacOS/didle_ui" ;;
pull-shot) scp -q "$MACLAB_M4_SSH:$R/ui/run/${2:?file}" "${3:?dest}" ;;
measure) M "cd $R/ui && MEASURE_SECTION=${MEASURE_SECTION:-live} python3 tools/measure.py $APP http://127.0.0.1:$PP ${SETTLE:-60} ${WINDOW:-30}" ;;
*) echo "usage: $0 sync|pub|check|build|locked|app|dmg|pull-dist|fake-start|fake-stop|shot|pull-shot|measure" >&2; exit 2 ;;
esac
