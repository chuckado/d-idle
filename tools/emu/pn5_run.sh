#!/bin/bash
# prnext5: run pn5_imbue.py on the worker host against the emulator image (docs/emu-image.md) and a fork checkout.
#   FORK=~/d2d-lab/fork/wt-imbue tools/agentrun.sh prnext5 --ttl 1800 -- bash tools/emu/pn5_run.sh pn5_imbue.py diff 1-200
# FORK must hold upstream's tools/emu (drops.py with the Cube oracle) and build/tools/drop-dump/drop-dump with the `imbue` mode.
HERE=$(cd "$(dirname "$0")" && pwd)
EMU=${D2_EMU_DIR:-$HOME/d2d-lab/emu}
FORK=${FORK:-$HOME/d2d-lab/fork/wt-imbue}
export D2_MPQ_DIR=${D2_MPQ_DIR:-$EMU/mpq}
export D2_PATCH_INSTALLER=${D2_PATCH_INSTALLER:-$EMU/patch/LODPatch_114d.exe}
export D2_BUILD=${D2_BUILD:-$FORK/build}
export PYTHONPATH=$HERE:$FORK/tools/emu
cd "$FORK/tools/emu" || exit 2
script=$1
shift
case $script in /*) ;; *) script=$HERE/$script ;; esac
exec nice -n 19 "$EMU/venv/bin/python" "$script" "$@"
