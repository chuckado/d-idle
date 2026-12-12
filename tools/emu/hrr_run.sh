#!/bin/bash
# hirereader2 (card 56500): the whole hire-list chain and the reader's arithmetic. Needs the emulator image (D2_EMU_DIR).
#   tools/emu/run-on-worker.sh --ttl 900 hrr_run.sh [CASES] > /tmp/d2agent-hirereader2/out.txt 2>&1
# For each seed: hrr_chain.py (game.exe's FUN_00576770 -> the client's packet handlers -> FUN_00663750 / FUN_006637f0
# on the client's list) then hrr_model.py (the table-only arithmetic) over its output; prints the two counts.
set -u
here=$(cd "$(dirname "$0")" && pwd)
N=${1:-504}
OUT=${D2_SCRATCH:-/tmp/d2agent-hirereader2}
mkdir -p "$OUT"
EMU_DIR=${D2_EMU_DIR:-$HOME/d2d-lab/emu}
UP=${UP:-$EMU_DIR/upstream}
export D2_MPQ_DIR=${D2_MPQ_DIR:-$EMU_DIR/mpq}
export D2_PATCH_INSTALLER=${D2_PATCH_INSTALLER:-$EMU_DIR/patch/LODPatch_114d.exe}
export PYTHONPATH=$here:$UP/tools/emu:${PYTHONPATH:-}
PY=${PY:-$EMU_DIR/venv/bin/python}
D2_SCRATCH=$OUT bash "$here/mpq-table.sh" hireling > "$OUT/hireling.txt"
for seed in 7 99 1234; do
	(cd "$UP/tools/emu" && nice "$PY" "$here/hrr_chain.py" "$N" "$seed") > "$OUT/chain_$seed.txt" 2> "$OUT/chain_$seed.err"
	echo "seed $seed: cases $(grep -c '^case' "$OUT/chain_$seed.txt")"
	python3 "$here/hrr_model.py" "$OUT/hireling.txt" "$OUT/chain_$seed.txt"
done
