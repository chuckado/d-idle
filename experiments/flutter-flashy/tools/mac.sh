#!/bin/bash
# Lab Mac helper for the flashy spike. Usage: tools/mac.sh sync|build|bench|proc-stop   (needs ~/.config/d2lab/labmac.env: MACLAB_M4_SSH)
set -eu
. "${LABMAC_ENV:-$HOME/.config/d2lab/labmac.env}" 2>/dev/null || true
: "${MACLAB_M4_SSH:?set MACLAB_M4_SSH}"
here=$(cd "$(dirname "$0")/.." && pwd)
case ${1:-} in
sync) rsync -a --exclude build --exclude .dart_tool "$here"/ "$MACLAB_M4_SSH":maclab/flutterspike/flashy/ ;;
build) ssh -o BatchMode=yes "$MACLAB_M4_SSH" 'cd ~/maclab/flutterspike/flashy && export PATH=$HOME/maclab/flutterspike/flutter/bin:$PATH CI=1 && flutter pub get --offline >/dev/null && flutter build macos --release 2>&1 | tail -2' ;;
bench) shift; ssh -o BatchMode=yes "$MACLAB_M4_SSH" "cd ~/maclab/flutterspike/flashy && BENCH=${FB:-flashy} D2_API=http://127.0.0.1:18952 perl -e 'alarm ${SECS:-90}; exec @ARGV' build/macos/Build/Products/Release/didle_ui.app/Contents/MacOS/didle_ui $*" ;;
*) echo "usage: $0 sync|build|bench" >&2; exit 2 ;;
esac
