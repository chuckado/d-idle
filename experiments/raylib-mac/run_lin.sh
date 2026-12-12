#!/bin/sh
# Linux render on a private Xvfb through tools/guirun.sh (never the owner's desktop): run_lin.sh APP_DIR ARGS...
set -eu
cd "$1"; shift
exec "$(dirname "$0")/../../tools/guirun.sh" --size 1280x800 --ttl 120 -- ./didle-raylib "$@"
