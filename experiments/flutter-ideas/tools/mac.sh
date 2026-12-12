#!/bin/bash
# Lab Mac helper for the four-ideas spike (the lab Mini only, never another Mac). Usage: tools/mac.sh sync|build|analyze|frames
# Needs ~/.config/d2lab/labmac.env (MACLAB_M4_SSH). The SDK, the build and the frames live under ~/maclab/flutterspike on the Mac.
set -eu
. "${LABMAC_ENV:-$HOME/.config/d2lab/labmac.env}" 2>/dev/null || true
: "${MACLAB_M4_SSH:?set MACLAB_M4_SSH}"
here=$(cd "$(dirname "$0")/.." && pwd)
dir='~/maclab/flutterspike/ideas'
fl='export PATH=$HOME/maclab/flutterspike/flutter/bin:$PATH CI=1'
case ${1:-} in
sync) rsync -a --exclude build --exclude .dart_tool --exclude run "$here"/ "$MACLAB_M4_SSH":maclab/flutterspike/ideas/ ;;
frames) rsync -a "${2:?dir of 000.jpg...}"/ "$MACLAB_M4_SSH":maclab/flutterspike/ideas/frames/ ;;
analyze) ssh -o BatchMode=yes "$MACLAB_M4_SSH" "cd $dir && $fl && flutter pub get --offline >/dev/null && flutter analyze 2>&1 | tail -30" ;;
build) ssh -o BatchMode=yes "$MACLAB_M4_SSH" "cd $dir && $fl && flutter pub get --offline >/dev/null && flutter build macos --release 2>&1 | tail -15" ;;
*) echo "usage: $0 sync|build|analyze|frames DIR" >&2; exit 2 ;;
esac
