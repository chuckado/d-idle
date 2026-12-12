#!/bin/sh
# councilfix: run the reviewer's Council oracle (cf_council.py) in one mode; prints its rows. cf_run.sh MODE
set -e
here=$(cd "$(dirname "$0")" && pwd)
. "${D2_EMU_DIR:-$HOME/d2d-lab/emu}/env.sh"
export D62_EMU=$EMU D2_MPQ_DIR D2_PATCH_INSTALLER PN3_TOOLS="$here" CV_JOIN=1 CV_SU=1
nice -n 19 "$PY" -u "$here/cf_council.py" --exe "$GAMEEXE" --mode "${1:-all}"
