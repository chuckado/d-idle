#!/bin/bash
# Lab Mac driver for the h264 prototype (never any other desktop). UI_MAC_DIR (default maclab/uih264) is a private dir under ~.
#   mac.sh sync | build | run URL [TOKEN] | measure URL SCENARIO [SECS] | shot OUT.png | pull FILE DEST
# CocoaPods is needed by media_kit and is not installed on the lab Mac by default: `gem install --user-install cocoapods -v 1.11.3` (system Ruby 2.6 needs ffi 1.15.5, nap 1.1.1, zeitwerk 2.6.18, i18n 1.14.8 pinned first).
# Same console rule as ui/tools/mac.sh: exit 3 when locked, stop and report.
set -eu
. "${LABMAC_ENV:-$HOME/.config/d2lab/labmac.env}" 2>/dev/null || true
: "${MACLAB_M4_SSH:?set MACLAB_M4_SSH}"
here=$(cd "$(dirname "$0")/.." && pwd)
R=${UI_MAC_DIR:-maclab/uih264}
M() { ssh -o BatchMode=yes "$MACLAB_M4_SSH" "export PATH=\$HOME/maclab/flutterspike/flutter/bin:\$HOME/.gem/ruby/2.6.0/bin:\$PATH CI=1 LANG=en_US.UTF-8; $*"; }
locked() { M "ioreg -n Root -d1 -a | grep -A1 CGSSessionScreenIsLocked | grep -q true && { echo 'lab Mac console is LOCKED: stop and report' >&2; exit 3; }; true"; }
APP=build/macos/Build/Products/Release/h264proto.app
case ${1:-} in
sync) ssh -o BatchMode=yes "$MACLAB_M4_SSH" "mkdir -p $R/p"; rsync -a --delete --exclude build --exclude .dart_tool --exclude macos "$here"/ "$MACLAB_M4_SSH":$R/p/ ;;
build) # the generated runner is not committed: flutter create makes it, then Release gets the release app's entitlements (sandbox off)
	M "cd $R/p && { [ -d macos ] || flutter create --platforms=macos --project-name h264proto . >/dev/null; } && printf '%s\n' '<?xml version=\"1.0\" encoding=\"UTF-8\"?>' '<!DOCTYPE plist PUBLIC \"-//Apple//DTD PLIST 1.0//EN\" \"http://www.apple.com/DTDs/PropertyList-1.0.dtd\">' '<plist version=\"1.0\"><dict><key>com.apple.security.app-sandbox</key><false/></dict></plist>' > macos/Runner/Release.entitlements && flutter pub get 2>&1 | tail -2 && flutter build macos --release 2>&1 | tail -5 && du -sk $APP" ;;
measure) locked; M "cd $R/p && python3 tools/measure.py $APP '${2:?url}' ${3:?scenario focused|unfocused} ${4:-120}" ;;
shot) locked; M "screencapture -x ${2:?out}" ;;
pull) scp -q "$MACLAB_M4_SSH:$R/p/${2:?file}" "${3:?dest}" ;;
*) echo "usage: $0 sync|build|measure|shot|pull" >&2; exit 2 ;;
esac
