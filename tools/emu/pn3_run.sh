#!/bin/sh
# prnext3: the Council flail/cube oracle. tools/emu/run-on-worker.sh --ttl 600 pn3_run.sh > OUT.txt
set -e
here=$(cd "$(dirname "$0")" && pwd)
. "${D2_EMU_DIR:-$HOME/d2d-lab/emu}/env.sh"
export D62_EMU=$EMU D2_MPQ_DIR=${D2_MPQ_DIR:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/mpq} D2_PATCH_INSTALLER=${D2_PATCH_INSTALLER:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/patch/LODPatch_114d.exe}
nice -n 19 "$PY" -u "$here/pn3_council.py" --exe "$GAMEEXE"
